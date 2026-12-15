package base

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"maps"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// baseImportPath is the import path of this package, as the aliases in slice
// and kv spell it.
const baseImportPath = "github.com/binaryphile/fluentfp/internal/base"

// moduleRoot is the module's root directory, relative to this package.
const moduleRoot = "../.."

// scannedDirs returns the package directories, relative to the module root,
// whose aliases of base types are checked.
func scannedDirs() []string {
	return []string{"slice", "kv"}
}

// requiredAliases returns, per package, the base types that must have an alias
// there, so a skipped file or a misdetected import cannot pass silently.
func requiredAliases() map[string][]string {
	return map[string][]string{
		"slice": {"Mapper", "Entries", "String", "Int", "Float64"},
		"kv":    {"Entries"},
	}
}

// qualified is a package-qualified name in a signature, such as option.Option.
type qualified struct {
	name string // as written, e.g. "option.Option"
	path string // import path the qualifier resolves to, "" if unresolved
}

// signatureUse records what one method's signature names beyond builtins.
type signatureUse struct {
	method    string      // "Type.Name"
	types     []string    // types declared in this package that the signature names
	qualified []qualified // package-qualified names the signature names
}

// baseInfo is what the source walk of this package yields.
type baseInfo struct {
	declared map[string]bool     // type names declared here
	lines    map[string][]string // exported receiver type -> method lines, sorted by method name
	methods  []methodInfo        // every exported method, with its signature use
}

// aliasDecl is an alias of a base type, declared in slice or kv.
type aliasDecl struct {
	pkg  string // "slice" or "kv"
	file string
	name string // the alias's own name
	base string // the base type it aliases
	doc  *ast.CommentGroup
}

// TestAliasDocsListBaseMethods checks design D39: every alias in slice and kv
// of a type in this package lists that type's exported methods in its doc
// comment, because go doc and grep see only the alias declaration. A stale
// list fails with the replacement block, ready to paste.
//
// The source walk skips _test.go files, while reflect also counts methods
// declared in this package's _test.go files; a test file that declares an
// exported method on a base type makes the reflect check fail, which is the
// signal to move the method or to widen the walk.
func TestAliasDocsListBaseMethods(t *testing.T) {
	fset := token.NewFileSet()
	info := parseBase(t, fset)
	checkReflectMethods(t, info)

	dirs := scannedDirs()
	checkImporters(t, moduleRoot, dirs)

	var aliases []aliasDecl
	for _, dir := range dirs { // justified:MB
		dirPath := filepath.Join(moduleRoot, dir)
		found := parseAliases(t, fset, dirPath, dir)
		aliases = append(aliases, found...)
	}

	required := requiredAliases()
	checkRequiredAliases(t, aliases, required)
	checkSignatureNames(t, info, aliases)

	for _, a := range aliases { // justified:AS
		want, ok := info.lines[a.base]
		if !ok {
			t.Errorf("%s: alias %s names base.%s, which has no exported methods in internal/base", a.file, a.name, a.base)
			continue
		}
		checkAliasDoc(t, a, want)
	}
}

// parseDir parses the non-test .go files of dir with comments retained.
func parseDir(t *testing.T, fset *token.FileSet, dir string) []*ast.File {
	t.Helper()

	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatalf("glob %s: %v", dir, err)
	}

	var files []*ast.File
	for _, p := range paths { // justified:AS
		if strings.HasSuffix(p, "_test.go") {
			continue
		}

		f, err := parser.ParseFile(fset, p, nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", p, err)
		}

		files = append(files, f)
	}

	if len(files) == 0 {
		t.Fatalf("no non-test .go files in %s", dir)
	}

	return files
}

// importNames maps each import's local name in f to its path. An import whose
// path literal does not unquote fails the test.
func importNames(t *testing.T, fset *token.FileSet, f *ast.File) map[string]string {
	t.Helper()

	names := make(map[string]string)
	for _, spec := range f.Imports { // justified:MB test independence: do not route through base
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatalf("%s: unquote import %s: %v", fset.Position(spec.Pos()).Filename, spec.Path.Value, err)
		}

		name := path.Base(p)
		if spec.Name != nil {
			name = spec.Name.Name
		}

		names[name] = p
	}

	return names
}

// receiverTypeName returns the name of the type a receiver declares,
// unwrapping pointers and type arguments, or "" if it is not a plain name.
func receiverTypeName(expr ast.Expr) string {
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.ParenExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.Ident:
			return e.Name
		default:
			return ""
		}
	}
}

// methodLine renders a method as `Name(params) results`: the canonical
// go/types.ExprString form of its signature, on one line.
func methodLine(fd *ast.FuncDecl) string {
	return fd.Name.Name + strings.TrimPrefix(types.ExprString(fd.Type), "func")
}

// signatureUseOf collects the declared types and package-qualified names that
// the parameters and results of fd mention.
func signatureUseOf(fd *ast.FuncDecl, recv string, declared map[string]bool, imports map[string]string) signatureUse {
	use := signatureUse{method: recv + "." + fd.Name.Name}

	visit := func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if pkg, ok := n.X.(*ast.Ident); ok {
				use.qualified = append(use.qualified, qualified{
					name: pkg.Name + "." + n.Sel.Name,
					path: imports[pkg.Name],
				})
			}

			return false
		case *ast.Ident:
			if declared[n.Name] {
				use.types = append(use.types, n.Name)
			}
		}

		return true
	}

	var fields []*ast.Field
	fields = append(fields, fd.Type.Params.List...)
	if fd.Type.Results != nil {
		fields = append(fields, fd.Type.Results.List...)
	}

	for _, field := range fields { // justified:SM
		ast.Inspect(field.Type, visit)
	}

	return use
}

// specDecl is a type spec with the declaration that holds it.
type specDecl struct {
	spec *ast.TypeSpec
	decl *ast.GenDecl
}

// typeSpecsOf returns every type spec declared at the top level of f.
func typeSpecsOf(f *ast.File) []specDecl {
	var specs []specDecl
	for _, decl := range f.Decls { // justified:MB test independence: do not route through base
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}

		for i := range gd.Specs { // justified:IX
			ts := gd.Specs[i].(*ast.TypeSpec)
			specs = append(specs, specDecl{spec: ts, decl: gd})
		}
	}

	return specs
}

// declaredTypes returns the names of the types declared in files.
func declaredTypes(files []*ast.File) map[string]bool {
	declared := make(map[string]bool)
	for _, f := range files { // justified:MB test independence: do not route through base
		for _, sd := range typeSpecsOf(f) {
			declared[sd.spec.Name.Name] = true
		}
	}

	return declared
}

// methodInfo is an exported method of an exported receiver type.
type methodInfo struct {
	recv string
	name string
	line string
	use  signatureUse
}

// exportedMethod returns the declaration, and its receiver type name, when decl
// is an exported method of an exported receiver type.
func exportedMethod(decl ast.Decl) (fd *ast.FuncDecl, recv string, ok bool) {
	fd, ok = decl.(*ast.FuncDecl)
	if !ok || fd.Recv == nil || len(fd.Recv.List) != 1 || !ast.IsExported(fd.Name.Name) {
		return nil, "", false
	}

	recv = receiverTypeName(fd.Recv.List[0].Type)

	return fd, recv, ast.IsExported(recv)
}

// fileMethods returns the exported methods of exported types declared in f.
func fileMethods(f *ast.File, declared map[string]bool, imports map[string]string) []methodInfo {
	var methods []methodInfo
	for _, decl := range f.Decls { // justified:MB test independence: do not route through base
		fd, recv, ok := exportedMethod(decl)
		if !ok {
			continue
		}

		methods = append(methods, methodInfo{
			recv: recv,
			name: fd.Name.Name,
			line: methodLine(fd),
			use:  signatureUseOf(fd, recv, declared, imports),
		})
	}

	return methods
}

// linesByReceiver groups the method lines by receiver type, each group sorted
// by method name.
func linesByReceiver(methods []methodInfo) map[string][]string {
	byRecv := make(map[string][]methodInfo)
	for _, m := range methods { // justified:MB test independence: do not route through base
		byRecv[m.recv] = append(byRecv[m.recv], m)
	}

	lines := make(map[string][]string, len(byRecv))
	for recv, ms := range byRecv { // justified:MB test independence: do not route through base
		sort.Slice(ms, func(i, j int) bool { return ms[i].name < ms[j].name })

		for _, m := range ms { // justified:SM test independence: do not route through base
			lines[recv] = append(lines[recv], m.line)
		}
	}

	return lines
}

// parseBase walks the non-test source of this package for its declared types
// and exported methods.
func parseBase(t *testing.T, fset *token.FileSet) baseInfo {
	t.Helper()

	files := parseDir(t, fset, ".")
	declared := declaredTypes(files)

	var methods []methodInfo
	for _, f := range files { // justified:MB test independence: do not route through base
		imports := importNames(t, fset, f)
		found := fileMethods(f, declared, imports)
		methods = append(methods, found...)
	}

	return baseInfo{
		declared: declared,
		lines:    linesByReceiver(methods),
		methods:  methods,
	}
}

// checkReflectMethods cross-checks each type's parsed exported method names
// against reflect, so a method the source walk misses (one declared in a
// _test.go file, say) fails here instead of dropping out of the pasted block.
// It covers the union of the types reflect is asked about and the types the
// source walk found, and fails when either side lacks a type. The pointer's
// method set includes both value and pointer receivers.
func checkReflectMethods(t *testing.T, info baseInfo) {
	t.Helper()

	reflected := map[string]reflect.Type{
		"Mapper":  reflect.TypeOf((*Mapper[int])(nil)),
		"Entries": reflect.TypeOf((*Entries[string, int])(nil)),
		"String":  reflect.TypeOf((*String)(nil)),
		"Int":     reflect.TypeOf((*Int)(nil)),
		"Float64": reflect.TypeOf((*Float64)(nil)),
	}

	union := make(map[string]bool)
	for recv := range info.lines { // justified:MB test independence: do not route through base
		union[recv] = true
	}
	for recv := range reflected { // justified:MB test independence: do not route through base
		union[recv] = true
	}

	for _, recv := range slices.Sorted(maps.Keys(union)) { // justified:AS
		lines, parsed := info.lines[recv]
		typ, known := reflected[recv]

		switch {
		case !known:
			t.Errorf("base.%s has %d exported methods but no entry in the reflect table of checkReflectMethods; add one", recv, len(lines))
		case !parsed:
			t.Errorf("the reflect table of checkReflectMethods lists %s, but the source walk found no exported methods on it", recv)
		default:
			checkMethodNames(t, recv, methodNames(lines), reflectMethodNames(typ))
		}
	}
}

// methodNames returns the method name that begins each listed line.
func methodNames(lines []string) []string {
	names := make([]string, len(lines))
	for i, line := range lines { // justified:IX
		names[i], _, _ = strings.Cut(line, "(")
	}

	return names
}

// reflectMethodNames returns the exported method names of typ, in sorted order.
func reflectMethodNames(typ reflect.Type) []string {
	names := make([]string, typ.NumMethod())
	for i := range names { // justified:IX
		names[i] = typ.Method(i).Name
	}
	sort.Strings(names)

	return names
}

// checkMethodNames reports the method names that only the source walk or only
// reflect found for recv.
func checkMethodNames(t *testing.T, recv string, parsed, reflected []string) {
	t.Helper()

	for _, name := range subtract(reflected, parsed) { // justified:AS
		t.Errorf("base.%s: reflect counts method %s but the source walk missed it", recv, name)
	}

	for _, name := range subtract(parsed, reflected) { // justified:AS
		t.Errorf("base.%s: the source walk found method %s but reflect does not", recv, name)
	}
}

// localBaseName returns the local name under which the file's imports bring in
// this package, or "" if they do not.
func localBaseName(imports map[string]string) string {
	for _, name := range slices.Sorted(maps.Keys(imports)) { // justified:CF
		if imports[name] == baseImportPath {
			return name
		}
	}

	return ""
}

// aliasOf returns the base type that ts aliases through the import named
// local, if ts is such an alias.
func aliasOf(ts *ast.TypeSpec, local string) (base string, ok bool) {
	if !ts.Assign.IsValid() {
		return "", false
	}

	rhs := ts.Type
	switch e := rhs.(type) {
	case *ast.IndexExpr:
		rhs = e.X
	case *ast.IndexListExpr:
		rhs = e.X
	}

	sel, ok := rhs.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}

	x, ok := sel.X.(*ast.Ident)
	if !ok || x.Name != local {
		return "", false
	}

	return sel.Sel.Name, true
}

// fileAliases returns the aliases of base types declared in f through the
// import named local.
func fileAliases(fset *token.FileSet, f *ast.File, local, pkg string) []aliasDecl {
	var aliases []aliasDecl
	for _, sd := range typeSpecsOf(f) { // justified:MB test independence: do not route through base
		base, ok := aliasOf(sd.spec, local)
		if !ok {
			continue
		}

		doc := sd.spec.Doc
		if doc == nil {
			doc = sd.decl.Doc
		}

		aliases = append(aliases, aliasDecl{
			pkg:  pkg,
			file: fset.Position(sd.spec.Pos()).Filename,
			name: sd.spec.Name.Name,
			base: base,
			doc:  doc,
		})
	}

	return aliases
}

// parseAliases returns the aliases of base types declared in the non-test
// files of dir, found through the local name of each file's base import.
func parseAliases(t *testing.T, fset *token.FileSet, dir, pkg string) []aliasDecl {
	t.Helper()

	var aliases []aliasDecl
	for _, f := range parseDir(t, fset, dir) { // justified:MB test independence: do not route through base
		imports := importNames(t, fset, f)
		local := localBaseName(imports)
		if local == "" {
			continue
		}

		found := fileAliases(fset, f, local, pkg)
		aliases = append(aliases, found...)
	}

	return aliases
}

// checkRequiredAliases fails when a required base alias was not found under
// the base type's own name: a renamed alias such as `type Strings =
// base.String` does not satisfy String.
func checkRequiredAliases(t *testing.T, aliases []aliasDecl, required map[string][]string) {
	t.Helper()

	found := make(map[string]bool)
	for _, a := range aliases { // justified:MB test independence: do not route through base
		if a.name == a.base {
			found[a.pkg+"."+a.base] = true
		}
	}

	for _, pkg := range slices.Sorted(maps.Keys(required)) { // justified:AS
		for _, base := range required[pkg] {
			if !found[pkg+"."+base] {
				t.Errorf("package %s has no alias named %s of base.%s", pkg, base, base)
			}
		}
	}
}

// checkSignatureNames checks that the names a reader sees in the listed
// signatures resolve from the package they import: every base type named has
// an alias of the same name in slice, every base type with methods has some
// alias in slice, and every package-qualified name refers to a package outside
// internal/.
func checkSignatureNames(t *testing.T, info baseInfo, aliases []aliasDecl) {
	t.Helper()

	sliceSameName := make(map[string]bool)
	sliceBases := make(map[string]bool)
	for _, a := range aliases { // justified:MB test independence: do not route through base
		if a.pkg != "slice" {
			continue
		}

		sliceBases[a.base] = true
		if a.name == a.base {
			sliceSameName[a.name] = true
		}
	}

	for _, recv := range slices.Sorted(maps.Keys(info.lines)) { // justified:AS
		if !sliceBases[recv] {
			t.Errorf("base.%s has exported methods but no alias in package slice", recv)
		}
	}

	for _, m := range info.methods { // justified:AS
		use := m.use
		for _, name := range unique(use.types) {
			if !sliceSameName[name] {
				t.Errorf("%s names base type %s, but package slice has no alias %s", use.method, name, name)
			}
		}

		for _, q := range unique(use.qualified) {
			if q.path == "" {
				t.Errorf("%s names %s, which matches no import of its file", use.method, q.name)
			} else if isInternalPath(q.path) {
				t.Errorf("%s names %s from %s, which readers cannot import", use.method, q.name, q.path)
			}
		}
	}
}

// isInternalPath reports whether an import path has an internal/ element.
func isInternalPath(p string) bool {
	elements := strings.Split(p, "/")

	return slices.Contains(elements, "internal")
}

// docBlock extracts the method lines listed after the marker line
// `Methods of base.<base>:` in doc: the tab-indented lines after the marker,
// skipping blank lines, ending at the first non-blank, non-indented line.
// found is false when there is no doc or no marker.
func docBlock(doc *ast.CommentGroup, base string) (lines []string, found bool) {
	marker := "Methods of base." + base + ":"
	text := strings.Split(doc.Text(), "\n")

	i := slices.Index(text, marker)
	if i < 0 {
		return nil, false
	}

	for _, line := range text[i+1:] { // justified:CF
		switch {
		case line == "":
		case strings.HasPrefix(line, "\t"):
			code := strings.TrimPrefix(line, "\t")
			lines = append(lines, code)
		default:
			return lines, true
		}
	}

	return lines, true
}

// replacementBlock renders the marker and method lines in comment form, ready
// to paste into the alias's doc comment.
func replacementBlock(base string, lines []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// Methods of base.%s:\n//\n", base)
	for _, line := range lines { // justified:SM
		fmt.Fprintf(&b, "//\t%s\n", line)
	}

	return b.String()
}

// subtract returns the lines of a that are not in b. It is a plain loop, not
// this package's Mapper.KeepIf, so the test does not depend on the code under
// test.
func subtract(a, b []string) []string {
	in := make(map[string]bool, len(b))
	for _, line := range b { // justified:MB test independence: do not route through base
		in[line] = true
	}

	var rest []string
	for _, line := range a { // justified:AS
		if !in[line] {
			rest = append(rest, line)
		}
	}

	return rest
}

// checkAliasDoc requires the alias's listed methods to equal want exactly,
// in order, and on a mismatch reports what differs and prints the block.
func checkAliasDoc(t *testing.T, a aliasDecl, want []string) {
	t.Helper()

	got, found := docBlock(a.doc, a.base)
	if found && reflect.DeepEqual(got, want) {
		return
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s: alias %s of base.%s does not list its methods exactly", a.file, a.name, a.base)
	if !found {
		fmt.Fprintf(&b, " (no marker line %q)", "Methods of base."+a.base+":")
	}
	b.WriteString("\n")

	missing, extra := subtract(want, got), subtract(got, want)
	for _, line := range missing { // justified:SM
		fmt.Fprintf(&b, "  missing: %s\n", line)
	}
	for _, line := range extra { // justified:SM
		fmt.Fprintf(&b, "  extra:   %s\n", line)
	}
	if found && len(missing) == 0 && len(extra) == 0 {
		b.WriteString("  same lines, different order or duplicates\n")
	}

	block := replacementBlock(a.base, want)
	fmt.Fprintf(&b, "replace the list in the doc comment of %s with:\n%s", a.name, block)
	t.Error(b.String())
}

// skippedDir reports whether the module walk leaves a directory out: every
// directory named internal at any depth, testdata, vendor and node_modules,
// and dot and underscore directories. Skipping is safe because only packages
// outside internal/ can re-export base types to users, and the rest hold no
// such packages (the go tool ignores testdata and dot and underscore
// directories; vendor and node_modules hold other modules' code).
func skippedDir(name string) bool {
	switch name {
	case "internal", "vendor", "testdata", "node_modules":
		return true
	}

	return strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

// importersOfBase returns, sorted and relative to root, every directory under
// root holding a non-test .go file that imports this package.
func importersOfBase(t *testing.T, root string) []string {
	t.Helper()

	fset := token.NewFileSet()
	dirs := make(map[string]bool)

	visit := func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if p != root && skippedDir(d.Name()) {
				return filepath.SkipDir
			}

			return nil
		}

		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}

		f, err := parser.ParseFile(fset, p, nil, parser.ImportsOnly)
		if err != nil {
			return fmt.Errorf("parse %s: %w", p, err)
		}

		for _, importPath := range importNames(t, fset, f) { // justified:CF
			if importPath != baseImportPath {
				continue
			}

			rel, err := filepath.Rel(root, filepath.Dir(p))
			if err != nil {
				return err
			}

			dirs[filepath.ToSlash(rel)] = true
		}

		return nil
	}

	if err := filepath.WalkDir(root, visit); err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}

	return slices.Sorted(maps.Keys(dirs))
}

// checkImporters requires the set of package directories that import this
// package to equal the directories whose aliases the test scans, so an alias
// added in a new package cannot escape the check.
func checkImporters(t *testing.T, root string, scanned []string) {
	t.Helper()

	found := importersOfBase(t, root)
	unscanned := subtract(found, scanned)
	silent := subtract(scanned, found)

	for _, dir := range unscanned { // justified:AS
		t.Errorf("directory %s imports internal/base but is not scanned for alias docs; add it to scannedDirs", dir)
	}

	for _, dir := range silent { // justified:AS
		t.Errorf("directory %s is scanned for alias docs but does not import internal/base", dir)
	}
}

// unique returns xs without repeats, in first-seen order.
func unique[T comparable](xs []T) []T {
	seen := make(map[T]bool, len(xs))

	var out []T
	for _, x := range xs { // justified:SM first-seen order needs the seen set
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}

	return out
}
