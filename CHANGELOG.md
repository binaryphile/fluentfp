# Changelog

## Unreleased

- **Module**: require Go 1.27 (was 1.26); consumers need a Go 1.27 toolchain.
- **slice**, **kv**: each alias of an internal/base type (Mapper, Entries, String, Int, Float64) lists its methods with signatures in its doc comment, after a `Methods of base.<Name>:` marker, so grep and go doc on the alias find them; a test keeps the lists exact (design D39).

## v0.115.0

- **Module**: remove a stray 2.8 MB executable (`migration-sim`) that was committed at the repository root in v0.85.0; module downloads from this release on no longer include it.

- **BREAKING** (**rslt**): Rename `rslt.CollectOkAndErr` to `rslt.Partition` -- the operation is a partition (every result lands in exactly one of two output buckets), not a collector; the new name matches the FP convention (Haskell `partitionEithers`, Rust `partition_map`) and engages the structural difference from `CollectAll`/`CollectOk`/`CollectErr` (which return single-shape values) rather than asserting kinship via a compound suffix. Signature is otherwise unchanged.
- **slice**: `Mapper[T].Each`, `Mapper[T].EachIndexed`, and `String.Each` now return their receiver type for chaining. Source-compatible -- callers discarding the return value (the universal pre-change usage) keep working. Lazy types (`Stream[T]`, `Seq[T]`) keep `Each` as terminal because returning a consumed lazy iterator would mislead about the stream state.
  - Was: `Each(fn func(T))` / `EachIndexed(fn func(int, T))` / `(String).Each(fn func(string))`
  - Now: `Each(fn func(T)) Mapper[T]` / `EachIndexed(fn func(int, T)) Mapper[T]` / `(String).Each(fn func(string)) String`
  - Enables mid-pipeline side effects: `m.Each(audit).KeepIf(active).Each(persist)`
  - Not source-compatible for callers that assign the method to a variable of type `func(func(T))` or implement an interface requiring the old signature.
- **web**: `Adapt` now honors a caller-supplied `Content-Type` in `Response.Headers` or `*Error.Headers`. Was: always `application/json`. Now: the caller's value is preserved when set; the `application/json` default applies when absent.
  - **Behavior change**: callers that set Content-Type and relied on it being overwritten will see their value preserved instead. Callers that did not set Content-Type are unaffected.
  - Unblocks HAL+JSON (`application/hal+json`), Problem Details (`application/problem+json`), and other media types at the boundary.
  - Edge cases: multi-valued preserved unchanged; empty-string falls back to default; header-key case canonicalized by `http.Header.Get`.
  - See `docs/use-cases.md` UC-13 and `docs/design.md` D38 for the precedence rule and rationale.
- **web**: Add `OKResult`, `CreatedResult`, `NoContentResult`, `JSONResult`, `ErrResult` -- Result-shaped siblings of the plain response constructors (`OK`, `Created`, `NoContent`, `JSON`), for the common case where a `Handler` returns immediately with no post-construction header mutation. Shortcuts for the `rslt.Ok(web.Xxx(...))` / `rslt.Err[web.Response](err)` shapes; additive alongside the plain constructors, which are still needed whenever a caller mutates the `Response` (e.g. setting a cookie header) before wrapping it.
  - `web.OK` keeps its existing name -- a `web.OK` -> `web.Ok` rename was considered (to mirror `rslt.Ok`/`rslt.Err`'s casing) and reverted: `OK` here names the HTTP status term ("200 OK"), which is exactly the class of identifier Go's initialism convention governs (the canonical example is `ServeHTTP`, per the Go Wiki's Code Review Comments; only protobuf-generated code is exempted from that rule). `rslt.Ok`/`rslt.Err` aren't HTTP acronyms at all -- just short mnemonic words for the Result type's variants -- so they were never in tension with this rule.

## v0.114.0

- **combo**: add lazy `seq.Seq` generator variants of the combinatorics functions: `SeqCartesianProduct`, `SeqCartesianProductWith`, `SeqPermutations`, `SeqCombinations`, `SeqPowerSet`

## v0.113.0

- **BREAKING**: **ctxval**: rename `Key.From` to `Key.Lookup`, matching the package-level `Lookup`; `With` keeps its name

## v0.112.0

- **BREAKING**: **ctxval**: rename `Get` to `Lookup` to signal the `option.Option` return

## v0.111.0

- No user-visible changes (internal: README and showcase updates for the wrap method-chain API).

## v0.110.0

- **BREAKING**: **wrap**: remove the `Throttle(n)` and `Weighted(capacity, cost)` methods on `Fn`; the throttle implementations are unexported, so concurrency limiting is no longer available in `wrap` (use `toc` or a rate limiter)

## v0.109.0

- **BREAKING**: **wrap**: drop the `Features` struct and its factories (`Retry`, `Throttle`, `RetryConfig`, `ThrottleConfig`) and the `With`, `WithRetry`, `WithBreaker`, `WithThrottle`, `WithThrottleWeighted`, `WithMapError`, `WithOnError` methods
- **wrap**: `Fn` now has plain chainable methods `Retry`, `Breaker`, `Throttle`, `Weighted`, `MapError`, `OnError`, plus `Apply(...Decorator)` for custom decorators in caller-controlled order: `wrap.Func(fn).Retry(...).Breaker(b)`
- **Behavior change:** **wrap**: decorator order is now the order of the method calls, not a fixed library order

## v0.108.1

- **BREAKING**: **wrap**: `Fn.With` now takes a `Features` struct instead of variadic `Decorator`s; nil fields are skipped and the library fixes the decorator order (OnError, MapError, Retry, Breaker, Throttle)
- **wrap**: add `Features`, and the `Retry(...)` and `Throttle(n)` factories returning `*RetryConfig` and `*ThrottleConfig` (verify: all of this API is superseded in v0.109.0)

## v0.108.0

- **BREAKING**: rename package `call` to `wrap`; import `github.com/binaryphile/fluentfp/wrap`
- **BREAKING**: **wrap**: type `call.Func` is now `wrap.Fn`, constructor `call.From` is now `wrap.Func`
- **BREAKING**: **wrap**: decorator factories `CircuitBreaker`, `Retrier`, `Throttler`, `ThrottlerWeighted`, `ErrMapper` and `OnError` are no longer exported; use the chainable methods `Fn.With`, `WithRetry`, `WithBreaker`, `WithThrottle`, `WithThrottleWeighted`, `WithMapError`, `WithOnError`
- **BREAKING**: **wrap**: remove `ConstantBackoff`; rename `ExponentialBackoff` to `ExpBackoff`; standalone `Retry` is unexported

## v0.107.0

- No user-visible changes (internal: remove stale toc and pipeline entries from design docs).

## v0.106.0

- No user-visible changes (internal: godoc examples for either, seq, stream).

## v0.105.0

- No user-visible changes (internal: godoc examples for kv, must).

## v0.104.0

- No user-visible changes (internal: godoc examples for rslt).

## v0.103.0

- No user-visible changes (internal: godoc examples for option).

## v0.102.0

- **BREAKING**: remove the `pipeline` package (added in v0.98.0, unused)
- **BREAKING**: **call**: remove `Bracket` (added in v0.101.0)
- Also godoc examples for slice, call, ctxval, memo, heap, combo, pair.

## v0.101.0

- **call**: add `Bracket`, a `Decorator` that runs an acquire step before the wrapped function and its returned release closure after, via defer (removed again in v0.102.0)
- **BREAKING**: **pipeline**: remove `FanOutUnordered`

## v0.100.0

- **BREAKING**: **pipeline**: rename `Map` to `FanOut` and `MapUnordered` to `FanOutUnordered`; the argument order changes from `(ctx, in, fn, workers)` to `(ctx, in, workers, fn)`

## v0.99.0

- No user-visible changes (internal: README, design and use-case docs for pipeline).

## v0.98.0

- **pipeline**: new package for channel streaming with worker-pool backpressure: `Map` (ordered), `MapUnordered`, `Filter`, `Batch`, `Merge`, `Tee`, `FromSlice`, `Generate`; `Map` takes a `call.Func` so resilience decorators compose

## v0.97.0

- **slice**: add `CollectGroups` -- convert `GroupBy` output (`[]Group[K, T]`) to `map[K][]T`, merging duplicate keys; returns an empty writable map for empty input

## v0.96.0

- **BREAKING**: remove the `toc` package tree (`toc`, `toc/core`, `toc/analyze`); it is now a separate module at `codeberg.org/binaryphile/toc`. The protobuf schema and transport interfaces added during this release went with it.
- fluentfp's `go.mod` again has zero external dependencies (drops `hdrhistogram-go`)
- **slice**: add `ContainsAny`, `ContainsAll`, `Compact` (removes consecutive duplicates, like Unix uniq; unrelated to the old `Compact` that was renamed `NonZero` in v0.41.0), `GroupToMap`, `AssociateIndexed`, `MapIndexed`, `FilterMapIndexed`
- **Behavior change:** **slice**: `Associate` returns an empty writable map, not nil, for nil or empty input; map-builders follow the same rule
- Package comments and godoc behavioral contracts rewritten across packages.

## v0.95.0

- **toc**: add `PipelineSnapshot` and `Observer` (`AddStage`, `SetDiagnosis`, `Snapshot`, `Run`) for point-in-time capture of all stages, memory and analyzer classification, for dashboards

## v0.94.0

- **slice**: add `TryFold`, a left fold that stops at the first error and returns the accumulator from the failing call with the error

## v0.93.0

- No user-visible changes (internal: pipeline pattern catalog doc).

## v0.92.0

- **Behavior change:** **toc**: the caller's `context.Context` passed to `Submit` now reaches the stage function (for trace propagation); stage-level cancellation still stops workers, and caller cancellation after submit does not drop the item

## v0.91.0

- **toc**: add `BudgetAllocator`, a `memctl.Watch` callback that splits memory headroom across stages (drum gets a configurable share) via each stage's `LimitManager`

## v0.90.0

- **toc**: add `Stage.Limits()`, returning the stage-owned `LimitManager`; the recommended path for composing several controllers

## v0.89.0

- **toc**: add `LimitManager.Register` returning a `LimitHandle` with scoped `ProposeCount`, `ProposeWeight` and idempotent `Close`
- **toc**: add `Options.OversizePolicy` with `OversizeReject` (default) and `OversizeWait` for items exceeding `MaxWIPWeight`
- **memctl**: add `BudgetStrategy` interface and `DefaultBudget` for memory-aware worker sizing

## v0.88.0

- **toc**: add typed `LimitSource` constants (`LimitSourceProcessingRope`, `LimitSourceWeightRope`, `LimitSourceMemoryRope`)
- **toc**: `LimitSnapshot` gains `CountProposals` and `WeightProposals` maps
- **toc**: `MemoryRope` gains asymmetric damping: tightens instantly, relaxes by a `relaxRate` fraction per callback (verify: new parameter changes the `MemoryRope` signature)

## v0.87.0

- **toc**: add `LimitManager`: named per-source count and weight proposals, applying the minimum per dimension, with a permanent "default" baseline (`"default"` source name panics)
- **BREAKING**: **toc**: `RopeController` and `MemoryRope` now take a `*LimitManager` instead of raw setter functions (verify exact signatures)
- **BREAKING**: **toc**: `SetMaxWIPWeight(0)` is now a real zero limit that blocks all weighted admission; it no longer disables weight limiting. Negative values panic.
- **toc**: add `DisableMaxWIPWeight()` and `Stats.MaxWIPWeightEnabled`; `Stats.MaxWIPWeight` reports 0 when disabled. `Options.MaxWIPWeight = 0` still means disabled.

## v0.86.0

- **toc**: add `ScalingHistory` (`NewScalingHistory`, `Record`, `ScalingGain`, `DiminishingReturns`, `Reset`, `Len`)
- **toc**: add `NewWeightRopeController`, a weight-based processing rope
- **toc**: add `MemoryRope` with `MemoryRopeHandle` (`Callback`, `Stats`), a memory-headroom weight limit for use with `memctl.Watch`
- **Behavior change:** **toc**: `SetMaxWIP`'s ceiling now tracks the current target worker count (`Capacity + TargetWorkers()`) rather than the count at construction

## v0.85.0

- **BREAKING**: **toc/analyze**: remove the legacy `Analyzer` and `Snapshot`; use `toc/core`
- **BREAKING**: **toc/analyze**: `NewRebalancer` takes `func() *core.Diagnosis` instead of `*Analyzer`

## v0.84.0

- **toc/core**: new package: deterministic constraint analyzer with no goroutines or clocks. `StageObservation` input (abstract work units, `ObservationMask` for partial observability), `Analyzer.Step` returning a `Diagnosis`
- **toc**: add `Adapt`, mapping consecutive `Stats` snapshots to `StageObservation`
- Same `FocusingStep` commit as v0.83.0 appears again in this range (the v0.83.0 tag is on a side branch).

## v0.83.0

- **toc**: add `FocusingStep` type (`StepIdentify`, `StepExploit`, `StepSubordinate`, `StepElevate`, `StepPreventInertia`) and `ClassifyStep`

## v0.82.0

- **toc**: add `BufferCapacity(throughput, protectionTime)` and `MemoryFever` with `MemoryFeverZone` (green, yellow, red, unknown)
- **BREAKING**: **toc**: `IntervalStats.BufferZone` now takes `yellowAt, redAt` thresholds instead of fixed 0.33 and 0.66

## v0.81.0

- **toc**: add `RopeController`: periodic aggregate WIP limit between pipeline head and drum (single-head linear chain), adjusting the head stage's `SetMaxWIP`

## v0.80.0

- **BREAKING**: **toc**: rename `Stats.RopeWaitCount` and `RopeWaitNs` to `WIPWaitCount` and `WIPWaitNs`
- **toc**: add `Pipeline` DAG topology type (`AddStage`, `AddEdge`, `AddEdgeWithRatio`, `Freeze`, `HeadsTo`, `AncestorsOf`, `Incoming`, and others)
- **toc**: add `Goodput` and `ArrivalRate` to `IntervalStats`; `ToStats()` adapters on `BatcherStats` and `WeightedBatcherStats`
- **toc/analyze**: add `Analyzer.SetDrum`, `Snapshot.DrumStarvationCount`
- **Behavior change:** **toc/analyze**: a confirmed constraint is now sticky until a different stage reaches confirmation

## v0.79.0

- **toc/analyze**: add `Rebalancer`, a conservative one-worker-per-interval mover with cooldown, throughput guardrail, per-stage `WorkerPolicy` and kill switch

## v0.78.0

- **toc/analyze**: `Snapshot.Stages` is now an ordered slice rather than a map; zero-data intervals classify as `StateUnknown`; starved classification requires non-positive queue growth; no constraint is declared when the top two saturated stages are within 5% (verify: Snapshot was added one release earlier, so this is a change to a very recent API)

## v0.77.0

- **toc/analyze**: new package: read-only constraint analyzer classifying stages as starved, blocked, saturated, healthy or broken, with hysteresis on constraint identity

## v0.76.0

- No user-visible changes (internal: flaky tee test).

## v0.75.0

- **toc**: per-item service time distribution: opt in with `Options.TrackServiceTimeDist`; `ServiceTimeSummary` (p50/p95/p99, min/max, mean/stddev, under/overflow counts)
- First external dependency: `github.com/HdrHistogram/hdrhistogram-go` (removed again in v0.96.0)

## v0.74.0

- **toc**: add `IntervalStats.Delta` (throughput, error rate, utilization, queue growth, typed buffer zone, `ResetDetected`)

## v0.73.0

- No user-visible changes (internal: README mentions of `SetWorkers`).

## v0.72.0

- No user-visible changes (internal: fix to `SetWorkers` scale-down retirement and worker bookkeeping).

## v0.71.0

- **toc**: add `Stage.SetWorkers` for dynamic worker scaling (scale down retires newest first; returns `ErrStopping` after shutdown); `Stats.TargetWorkers` and `Stats.ActiveWorkers`

## v0.70.0

- **memctl**: new package: `Watch(ctx, opts, fn)` periodic memory sampling with `MemInfo` (system available, process RSS, Go runtime total, cgroup v2 current and limit), cgroup-aware `Headroom()`, `OnPanic` hook

## v0.69.0

- No user-visible changes (internal: docs for weighted admission, pause and reporter).

## v0.68.0

- **toc**: weighted admission: `Options.MaxWIPWeight`, `Stage.SetMaxWIPWeight`, `ErrWeightExceedsLimit` for oversize items; `Stats.MaxWIPWeight` and `AdmittedWeight`. Count and weight limits are enforced together; 0 means disabled.

## v0.67.0

- **Behavior change:** **toc**: reporter memory log label `go=` is now `go-total=`; reporter lifecycle race and panic stack-trace logging fixed

## v0.66.0

- **toc**: add interval reporter: `NewReporter` with `AddStage`, `WithLogger`, `Run(ctx)`; logs per-stage `Stats` plus process memory (RSS, Go heap) periodically

## v0.65.0

- **toc**: add `Stage.PauseAdmission`, `ResumeAdmission`, `Paused` and `Stats.Paused`; queued submitters are held, not rejected, while paused; `CloseInput` while paused rejects with `ErrClosed`

## v0.64.0

- No user-visible changes (internal: O(1) waiter removal in the admission queue).

## v0.63.0

- No user-visible changes (internal: toc test helpers moved out of production code).

## v0.62.0

- No user-visible changes (internal: deterministic interleaving tests for toc admission; test hooks).

## v0.61.0

- **toc**: add `Stats.WaiterCount` (submits currently blocked on the WIP limit) and `Stats.MaxWaiterCount` (high-water mark)
- **Behavior change:** **toc**: no admission of any kind (fast path or queued waiter) happens after `CloseInput`; a submit blocked on admission now unblocks when the stage is cancelled
- Net `SetMaxWIP(0)` behavior is unchanged from v0.60.0 (still clamps to 1); an interim pause-via-zero change was reverted within this release.

## v0.60.0

- **BREAKING**: **web**: `DecodeJSON` and `DecodeJSONWith` return `(T, error)` instead of `rslt.Result[T]`; wrap with `rslt.Of` to continue in Result chains
- **BREAKING**: **memo**, **must**: rename `Of` to `From`

## v0.59.0

- **toc**: add `Options.MaxWIP` (static admission limit, default `Capacity+Workers`) and `Stage.SetMaxWIP(n)` to adjust it at runtime; blocked `Submit`s wake when the limit rises, admission is FIFO and context-cancelable; the value is clamped to a floor of 1 and a ceiling of `Capacity+Workers`
- **toc**: add `Stats.MaxWIP`, `Stats.Admitted`, `Stats.RopeWaitCount`, `Stats.RopeWaitNs`

## v0.58.0

- **BREAKING**: **option**: rename `FlatMapResult` (added in v0.53.0) to `MapResult`
- **Behavior change:** **rslt**: `AsyncResult` is now non-comparable (cannot be a map key or compared with `==`), and calling `Wait`, `Done` or `String` on a zero value panics with a descriptive message instead of a nil dereference

## v0.57.0

- **rslt**: add `RunAsync(ctx, fn)` returning an `AsyncResult[R]` handle with `Wait`, `Done` and `String`; a panic in `fn` is recovered as `*PanicError` with stack trace; panics on nil `ctx` or `fn`; safe to copy and to `Wait` from several goroutines

## v0.56.0

- **call**: add `Func[T, R]` defined type with `With(...Decorator)` for decorator composition (innermost first: `With(A, B, C)` is `C(B(A(fn)))`), `From(fn)` constructor, and decorator constructors `CircuitBreaker`, `Retrier`, `Throttler`, `ThrottlerWeighted`, `ErrMapper`, `OnError`; the direct wrappers remain for one-off use
- **BREAKING**: **ctxval**: rename the package-level `From` to `Get` (`Key.From` is unchanged; renamed to `Key.Lookup` in v0.113.0)

## v0.55.0

- No user-visible changes (internal: orders example docs, `.gitignore`, `mk build`/`mk clean`).

## v0.54.0

- No user-visible changes (internal: orders example docs and code).

## v0.53.0

- **rslt**: add `LiftCtx(ctx, fn)` -- partially apply a context to a `func(context.Context, T) (R, error)`, giving a `func(T) Result[R]` for `FlatMap` chains
- **option**: add `FlatMapResult(opt, fn)` -- apply a fallible function to an `Option`, distinguishing absent from invalid (renamed `MapResult` in v0.58.0)
- **web**: add `PathParam(req, name)` -- `req.PathValue` as a non-empty `option.String`
- **toc**: add `FromChan` -- convert a plain `chan T` to `chan Result[T]` for `Tee` and `Pipe`

## v0.52.0

- **web**: add `TooManyRequests(msg)` error constructor (HTTP 429, code `TOO_MANY_REQUESTS`)

## v0.51.0

- **BREAKING**: rename package `cb` (introduced in v0.50.0) to `call`; `ErrOpen` is again `ErrCircuitOpen`
- **BREAKING**: **cb**: `Debouncer` returns to `hof` (it wraps `func(T)`, not the context-aware call shape)
- The split rule: `hof` holds higher-order functions over plain signatures; `call` holds decorators over `func(context.Context, T) (R, error)`.

## v0.50.0

- **BREAKING**: split `hof`: `CircuitBreaker` (`NewBreaker`, `WithBreaker`, `ConsecutiveFailures`), `Retry`, `Throttle`, `ThrottleWeighted`, `MapErr`, `OnErr`, `Backoff` helpers and `Debouncer` move to the new package `cb` (renamed `call` in v0.51.0); `ErrCircuitOpen` becomes `ErrOpen`; `hof` keeps `Pipe`, `Bind`, `BindR`, `Cross`, `Eq`
- **rslt**: add `Result.TapErr(fn)` -- chainable side effect on the error path, complement of `Tap`

## v0.49.0

- **BREAKING**: rename `Convert` to `Transform` on `Result`, `Option`, `Mapper`, `Seq`, `Stream` and `Either`; `Map` remains the cross-type standalone
- **rslt**: add `Result.Tap(fn)` -- chainable side effect on Ok, result unchanged

## v0.48.0

- **toc**: `Stats.BufferedDepth` accounting reordered so it is never transiently negative (replaces the v0.47.0 clamp)

## v0.47.0

- **option**: add `Option.OkOr(err)` and `Option.OkOrCall(fn)` -- bridge an `Option` to a `Result`, absence becoming the given error
- **rslt**: add `Result.Err()` -- the error, or nil
- **Behavior change:** **toc**: `Stats.BufferedDepth` is clamped to 0 (it could be transiently -1 on fast stages)

## v0.46.0

- No user-visible changes (internal: orders example).

## v0.45.0

- **slice**: add `Mapper.KeepIfWhen(cond, fn)` and `Mapper.RemoveIfWhen(cond, fn)` -- conditional filters that keep a method chain intact when the filter is optional

## v0.44.0

- **toc**: add `NewMerge` (nondeterministic fan-in with `Out`, `Wait`, `Stats`) and `NewJoin` (strict recombination of `Tee` branches)

## v0.43.0

- **toc**: add `NewTee` -- synchronous lockstep broadcast to N branches with backpressure, per-branch stats and three-way delivery accounting (`Branch`, `Wait`, `Stats`)
- **toc**: add opt-in `Options.TrackAllocations` with `Stats.ObservedAllocBytes` and `ObservedAllocObjects` (approximate, process-global counters)

## v0.42.0

- **toc**: new package: constrained stage runner (`Start`, `Pipe` with error passthrough) with `Submit`, `CloseInput`, `Out`, `Wait`, `Cause`, `Stats`; `NewBatcher` and `NewWeightedBatcher` (count or weight threshold); negative `Capacity` or `Workers` panic
- **web**: new package: typed JSON handlers returning `rslt.Result[Response]`, `Adapt` to `http.HandlerFunc`, `WithErrorMapper`, `DecodeJSON`/`DecodeJSONWith`, `Error` type, `BadRequest`, `NotFound`, `Conflict`, `Forbidden`, `StatusError`, `OK`, `Created`, `NoContent`, `JSON`, `Steps`
- **ctxval**: new package: typed context values, `With` and `From` returning `Option[T]`
- **hof**: add circuit breaker (`NewBreaker`, `WithBreaker`) and `MapErr`
- **option**: add `LiftErr`, `Atoi`, `ParseFloat64`, `ParseBool`

## v0.41.0

This release carries the work earlier drafts of this changelog listed as v0.39.0 through v0.59.0; those numbers were assigned before the tags were cut and were never tagged for this work.

Net breaking and behavior changes relative to the v0.40.0 tag (verified from exported signatures; the **BREAKING** markers in the carried-over entries below describe renames between untagged intermediate states and are not all breaks for a v0.40.0 user):

- **BREAKING**: `Max`/`Min` on `Int` and `Float64` return `option.Option[T]` (not-ok when empty) instead of a bare value
- **BREAKING**: remove `MapperTo`, `EntryMapper`, `slice.MapTo` and `kv.MapTo` with all their `To*` methods; use `slice.Map(items, fn)` (for filter-before-map: `slice.Map(slice.From(items).KeepIf(p), fn)`)
- **BREAKING**: **either**: the `Either.Map` method is now `Convert` (later renamed `Transform`; the standalone `either.Map` function is unchanged); the `GetOr`/`GetOrCall` methods are now `Or`/`OrCall`
- **BREAKING**: **slice**: `ParallelMap`, `ParallelKeepIf`, `ParallelEach` are now `PMap`, `PKeepIf`, `PEach`; `slice.PMap` takes `[]T` instead of `Mapper[T]`; `slice.Compact` is now `slice.NonZero` (to avoid confusion with `slices.Compact`)
- **BREAKING**: **option**: `NonZeroWith`/`NonEmptyWith`/`NonNilWith` are now `NonZeroCall`/`NonEmptyCall`/`NonNilCall`; `Getenv` is now `Env`; the `Option.OrFalse` method is now the function `option.OrFalse(o)`
- **BREAKING**: **must**: `Getenv` is now `NonEmptyEnv`
- **BREAKING**: remove the `value` package (`Of`, `Cond`, `LazyCond`, `FirstNonZero`, `FirstNonEmpty`, `FirstNonNil`, `NonZero`, ...); use `option.When`/`option.WhenCall`, `cmp.Or` and the `option` constructors
- **Behavior change:** **slice**: `PMap`, `PKeepIf` and `PEach` recover panics in worker goroutines, convert them to `*rslt.PanicError` and re-panic on the calling goroutine

### Carried over from earlier changelog drafts (v0.39.0 through v0.59.0, text preserved)

**either, rslt, option**

- **BREAKING**: Rename `GetOr`/`GetOrCall` to `Or`/`OrCall` on `either` and `rslt` -- aligns with `option.Or()`
- **rslt** -- Add `OrCall(fn func() R) R` for parity with option and either
- **BREAKING**: Rename `NonZeroWith`/`NonEmptyWith`/`NonNilWith` -> `NonZeroCall`/`NonEmptyCall`/`NonNilCall` -- aligns with `OrCall`/`GetOrCall` convention
- **option** -- SQL serialization: `sql.Scanner` and `driver.Valuer` for `Option[T]`
  - Ok(v) <-> column value, NotOk <-> NULL
  - Delegates to `sql.Null[T]` for type conversion
- **result** -- `Lift[A, R any](fn func(A) (R, error)) func(A) Result[R]` -- wrap fallible function to return Result (the package was renamed `rslt` in this release)
- **option** -- `FlatMap` method and standalone function (monadic bind)
  - `(o Option[T]) FlatMap(fn func(T) Option[T]) Option[T]` -- same-type chaining
  - `option.FlatMap[T, R](o, fn func(T) Option[R]) Option[R]` -- cross-type
- **rslt** -- `FlatMap` method and standalone function (monadic bind)
  - `(r Result[R]) FlatMap(fn func(R) Result[R]) Result[R]` -- same-type chaining
  - `rslt.FlatMap[R, S](res, fn func(R) Result[S]) Result[S]` -- cross-type
- **result** package -- `Result[R]` defined type with `Ok`/`Err` constructors, `Convert`/`Map`/`Fold`, `PanicError` with `Unwrap`, `CollectAll`/`CollectOk` (the package was renamed `rslt` in this release)

**hof** (package named `fn` before it was renamed `hof`; `Identity` later moved to `lof`)

- **hof** -- Side-effect wrapper: `OnErr`
  - `OnErr[T, R](fn, onErr)` -- wraps function to call onErr() on error
  - Composable with Throttle/ThrottleWeighted (same signature family)
  - Enables fail-fast FanOut: `hof.OnErr(City, cancel)`
  - (Check against the tag: the handler receives the error, `onErr func(error)`; the entry's `onErr()` is stale.)
- **BREAKING**: Move `Identity` from `hof` -> `lof` -- `Identity` is a plain function (`func(T) T`), not higher-order; belongs with other lower-order functions like `Len`, `IsNonEmpty`
- **hof** -- Concurrency control: `Throttle`, `ThrottleWeighted`
  - `Throttle[T, R](n, fn)` -- wraps function with count-based concurrency limit
  - `ThrottleWeighted[T, R](capacity, cost, fn)` -- wraps function with cost-based concurrency limit
  - Returned function is safe for concurrent use from multiple goroutines
  - Context cancellation during acquire returns `ctx.Err()` with partial rollback
- **BREAKING**: Remove `Dispatch2`/`Dispatch3` from `hof` -- single-value case is cleaner as plain Go (`a, b := f(x), g(x)`); collection-level equivalent already exists as `Unzip2`/`Unzip3`/`Unzip4`
- **BREAKING**: Rename `fn` -> `hof` -- avoids collision with `fn` parameter name used throughout codebase; `hof` (higher-order functions) pairs with `lof` (lower-order functions)
- **hof** -- Building block combinators: `Identity`, `Eq`
  - `Identity[T any](t T) T` -- returns argument unchanged; use `hof.Identity[string]` as function value for key extractors
  - `Eq[T comparable](target T) func(T) bool` -- equality predicate factory for `Every`/`Any` patterns
- **hof** package -- function combinators for composition and partial application
  - `Pipe` -- left-to-right composition
  - `Bind`, `BindR` -- partial application (fix first/second arg)
  - `Cross` -- apply separate fns to separate args
  - Based on Stone's "Algorithms: A Functional Programming Approach"

**slice**

- **slice** -- Weighted concurrent traversal: `FanOutWeighted`, `FanOutEachWeighted`
  - `FanOutWeighted[T, R](ctx, capacity, ts, cost, fn)` -- bounds by total cost budget, not item count
  - `FanOutEachWeighted[T](ctx, capacity, ts, cost, fn)` -- side-effect variant
  - Channel-based multi-token semaphore, zero external dependencies
  - Same cancellation guarantees as `FanOut`, with partial acquire rollback
- **slice** -- `Flatten[T any](tss [][]T) Mapper[T]` -- concatenate nested slices into a single flat slice
- **slice** -- Set operations: `Intersect`, `Difference`, `Union`
  - `Intersect[T comparable](a, b Mapper[T]) Mapper[T]` -- elements in both, deduped, order from a
  - `Difference[T comparable](a, b Mapper[T]) Mapper[T]` -- elements in a not in b, deduped, order from a
  - `Union[T comparable](a, b Mapper[T]) Mapper[T]` -- deduped combination, a first then b extras
- **slice** -- Standalone functions accept `Mapper[T]` instead of `[]T`
  - 20 functions updated: `Chunk`, `Compact`, `Contains`, `FanOut`, `FanOutEach`, `FindAs`, `Fold`, `GroupBy`, `KeyBy`, `Map`, `MapAccum`, `Partition`, `SortBy`, `SortByDesc`, `ToSet`, `ToSetBy`, `UniqueBy`, `Unzip2`, `Unzip3`, `Unzip4`
  - Not a breaking change -- Go allows passing `[]T` where `Mapper[T]` is expected
  - (Check against the tag: not found. A later commit in the same range changed these standalone parameters back to `[]T`, and `Compact` is `NonZero` in this release.)
- **slice** -- `Partition` method on `Mapper[T]` and `MapperTo[R, T]`
  - Method equivalent of standalone `Partition` for fluent chains
  - Enables: `slice.From(users).KeepIf(pred).Partition(fn)`
  - (`MapperTo` was removed in this release; the `Mapper[T]` method remains.)
- **slice** -- `KeyByString`, `KeyByInt` methods on `Mapper[T]` and `MapperTo[R, T]`
  - Method equivalents of standalone `KeyBy` for the two most common key types
  - Enables fluent chains: `slice.From(users).KeepIf(pred).KeyByString(fn)`
  - (`MapperTo` was removed in this release; the `Mapper[T]` methods remain.)
- **slice** -- `FanOut[T, R](ctx, n, ts, fn)` bounded concurrent traversal with per-item results, semaphore scheduling, panic recovery, context-aware cancellation
- **FanOutEach** -- `slice.FanOutEach[T](ctx, n, ts, fn)` side-effect variant returning `[]error`

**stream**

- **stream** -- `Prepend` and `PrependLazy` constructors
  - `Prepend(v, s)` -- cons: v as head, s as eager tail
  - `PrependLazy(v, tail)` -- cons: v as head, lazy tail thunk (memoized, retry-on-panic)
- **stream** package -- lazy memoized sequences with state-machine memoization (thunks execute outside locks)
  - Constructors: `From`, `Of`, `Generate`, `Repeat`, `Unfold`
  - Lazy operations: `KeepIf`, `Convert`, `Take`, `TakeWhile`, `Drop`, `DropWhile`, `Map`
  - Terminal operations: `Each`, `Collect`, `Find`, `Any`, `Seq`, `Fold`
  - Head-eager, tail-lazy. Pure/in-memory sources only.

**Max/Min**

- **Behavior change:** `Max`/`Min` on `Int` and `Float64` return `option.Option[T]` again, not-ok when the slice is empty, reversing v0.24.0 (breaking change; added to this entry later, since the release did not record it)

### Additional user-visible changes in the v0.40.0..v0.41.0 range that the old entries miss

- **seq**: new package: lazy operations on `iter.Seq[T]` via the defined type `Seq[T]` (nil-safe zero value): constructors `From`, `Of`, `Empty`, `Generate`, `Repeat`, `Unfold`, `FromIter`, `FromNext`, `FromChannel`; lazy ops including `KeepIf`, `RemoveIf`, `Convert`, `Take`, `Drop`, `TakeWhile`, `DropWhile`, `Intersperse`; terminals including `Collect`, `Find`, `Any`, `Every`, `None`, `Reduce`, `Each`, `ToChannel`; standalone `Map`, `Fold`, `FlatMap`, `Concat`, `Zip`, `Scan`, `FilterMap`, `Enumerate`, `Unique`, `UniqueBy`, `Contains`, `Chunk`
- **stream**: add `FlatMap`, `Concat`, `Zip`, `Scan`, `Paginate` (cursor-based pagination: the step function returns `(T, option.Option[S])`), `Every`, `None`
- **heap**: new package: persistent pairing heap (`New`, `From`, `Insert`, `DeleteMin`, `Merge`, `Min`, `Pop`, `Collect`)
- **memo**: new package: memoization with pluggable cache (`Of`, `Fn`, `FnErr`, `FnWith`, `FnErrWith`, `NewMap`, `NewLRU`)
- **combo**: new package: `CartesianProduct`, `CartesianProductWith`, `Permutations`, `Combinations`, `PowerSet`, returning `slice.Mapper`
- **hof**: add `Debouncer` (`NewDebouncer`, `MaxWait`; `Call`, `Cancel`, `Flush`, `Close`; trailing-edge coalescing)
- **hof**: add `Retry(maxAttempts, backoff, shouldRetry, fn)` with `ConstantBackoff` and `ExponentialBackoff`; a nil `shouldRetry` retries every error, and a non-retryable error stops immediately
- **either**: add `FlatMap` (method and standalone), `FlatMapLeft`, `Swap`
- **rslt**: add `Of`, `Err`, `Fold`, `Map`, `IfOk`, `IfErr`, `GetErr`, `IsOk`, `IsErr`, `MapErr`, `MustGet`, `Unpack`, `CollectErr`, `CollectOkAndErr`
- **option**: add `When`, `WhenCall`, `OrElse` (lazy fallback chains), `NonErr` (`(T, error)` to `Option[T]`, ok when err is nil), `OrWrap`, `ZipWith`, `Env`
- **kv**: add `Invert`, `Merge`, `PickByKeys`, `OmitByKeys`, `MapKeys`, `ToPairs`, `FromPairs`
- **lof**: add `Asc`, `Desc`, `IntAsc`, `IntDesc`, `StringAsc`, `StringDesc`, `StringIdentity`, `IntIdentity`, `Inc`
- **must**: add `ErrEnvUnset`, `ErrEnvEmpty`, `ErrNilFunction`; `must.Of` wraps `ErrNilFunction` when given a nil function
- **slice**: add `FanOutAll`, `FanOutWeightedAll` (all-or-nothing `FanOut` with early cancellation); `FilterMap`, `FlatMap`, `PFlatMap`, `Reduce`, `Associate`, `Enumerate`, `Unique`, `MinBy`, `MaxBy`, `Zip`, `ZipWith`, `Scan`, `Range`, `RangeFrom`, `RangeStep`, `RepeatN`, `Window`, `IndexOf`, `LastIndexOf`, `IsSortedBy`, `GroupSame`, `NonEmpty` and the `Group` accessors `GetKey`, `GetItems`, `Len`
- **slice**: `Mapper` gains `Drop`, `DropLast`, `DropWhile`, `DropLastWhile`, `TakeWhile`, `FindLast`, `LastIndexWhere`, `IsSorted`, `Intersperse`, `Shuffle`, `Sample`, `Samples`, `Partition`; `String` gains `Join` and `NonEmpty`

## v0.40.0

- **kv**: add `MapValues(m, fn)` -- transform map values, returning `Entries` for chaining; add `Entries.KeepIf` and `Entries.RemoveIf` (predicates over key and value)

## v0.39.0

- No user-visible changes (internal: showcase entry for `KeyBy`).

## v0.38.0

- **KeyBy** — `slice.KeyBy[T any, K comparable](ts, fn)` builds `map[K]T` from a slice by extracted key (last value wins for duplicates)

## v0.37.0

- No user-visible changes (internal: docs).

## v0.36.0

- **Partition** — `slice.Partition[T any](ts, fn)` splits a slice by predicate in one pass, returning `(Mapper[T], Mapper[T])`
- **Last** — `.Last()` method on `Mapper` and `MapperTo`, returns `option.Option[T]`, complement to `.First()`

## v0.35.0

- **BREAKING**: `GroupBy` returns `Mapper[Group[K, T]]` instead of `Entries[K, []T]` — groups chain directly (no `.Values()` bridge), preserve first-seen key order, and retain grouping keys throughout the chain
- **Group[K, T]** type — struct with `Key` and `Items` fields for GroupBy results

### Also in v0.35.0 (listed in earlier drafts of this changelog as v0.34.0, which was never tagged)

- **BREAKING**: Types (`Mapper`, `MapperTo`, `Entries`, `Float64`, `Int`, `String`) now defined in `internal/base` and re-exported via type aliases in `slice` and `kv`. All methods available through aliases — no API change for consumers.
- **BREAKING**: `GroupBy` moves from `kv` to `slice` — takes slice input, returns `Entries[K, []T]` for chaining
- **Entries** type alias added to `slice` package — enables `slice.GroupBy(items, fn).Values().KeepIf(pred)` in one import
- `kv` no longer depends on `slice` — both depend only on `internal/base`

### Also in v0.35.0 (listed in earlier drafts of this changelog as v0.33.0, which was never tagged)

- **Sort** method on `Mapper` and `MapperTo` — sorted copy by comparator, enables chaining
- **Asc**, **Desc** — build comparators from key extractors for use with `Sort`

### Also in v0.35.0 (listed in earlier drafts of this changelog as v0.32.0, which was never tagged)

- **BREAKING**: Rename `NonZeroMap`/`NonEmptyMap`/`NonNilMap` to `NonZeroWith`/`NonEmptyWith`/`NonNilWith` — `With` suffix reads as English ("non-zero, with a transform")
- **BREAKING**: Move `slice.FromMap` → `kv.Values`, `slice.FromMapWith` → `kv.MapTo[T](m).Map(fn)` — map operations belong in a map-oriented package
- **kv** package — `Map(m, fn)` (inferred), `MapTo[T](m).Map(fn)` (explicit), `From(m).Values()`, `From(m).Keys()`, standalone `Values`, `Keys`

## v0.31.0

- Showcase: add pipeline entry (chenjiandongx/sniffer `TopNProcesses` — `SortByDesc` + `Take` + `value.Of` function selection), improve discoverability with cross-links from README, package READMEs, and analysis.md

## v0.30.0

- **BREAKING**: Rename `pair.X` to `pair.Pair`, fields `V1`/`V2` to `First`/`Second`, type params `V1`/`V2` to `A`/`B` — consistency with `option.Option`, `context.Context`; Smalltalk-style readability; matches Kotlin/C++ field convention

### Also in v0.30.0 (listed in earlier drafts of this changelog as v0.29.0, which was never tagged)

- **BREAKING**: Rename `KeepOkIf` to `KeepIf`, `ToNotOkIf` to `RemoveIf` — drop redundant "Ok"/"NotOk" qualifiers; receiver type already communicates option context; parallels `Mapper.KeepIf`/`Mapper.RemoveIf`
- **BREAKING**: Rename `Basic[T]` to `Option[T]` — the natural name, now that the "advanced option" concept is dropped
- **BREAKING**: Rename `IfNonZero`/`IfNonEmpty`/`IfNonNil` to `NonZero`/`NonEmpty`/`NonNil` — drop `If` prefix; conditionality communicated by `Option[T]` return type
- **NonZeroMap**, **NonEmptyMap**, **NonNilMap** — check presence and transform in one call (option package)
- **GroupBy** — `kv.GroupBy` groups slice elements by extracted key into `Entries[K, []T]` (chains via `.Values()`)
- **FromMap** — extract map values as a Mapper for further transformation
- **FromSet** — extract set members (true keys) as a Mapper
- **Map** — standalone `slice.Map[T, R](ts, fn)` for type-inferred cross-type mapping without `MapTo[R]`
- **FirstNonEmpty**, **FirstNonNil** — string-specific and pointer-specific variants of `FirstNonZero` (value package)

## v0.28.0

- **BREAKING**: Rename `TakeFirst` to `Take` — aligns with universal convention (Kotlin, Scala, Rust, samber/lo)
- Fix `Take` panic on negative n — now clamps to 0
- **TakeLast** on `Mapper` and `MapperTo` — last n elements as subslice view
- **Reverse** on `Mapper` and `MapperTo` — new slice in reverse order
- **UniqueBy** — dedup by extracted key, preserving first occurrence
- **ToSetBy** — build `map[K]bool` from extracted keys
- Add `IndexWhere` and `FindAs` to doc.go and CLAUDE.md (existed in code, missing from docs)

## v0.27.0

- Fix parallel operations to return non-nil empty slices for nil/empty input, matching sequential method behavior
- Remove redundant panic checks in `PKeepIf` (both `Mapper` and `MapperTo`)
- Add parallel operations to doc.go export verifications and CLAUDE.md API docs

## v0.26.0

- **FlatMap** on `Mapper[T]` and `MapperTo[R,T]` — expand each element into zero or more outputs, concatenate in order
- `value.Of` loop example in "When to Use Loops" README section
- CLAUDE.md branching strategy simplified to main-only

## v0.25.0

- **MapAccum** — thread state through a slice, producing both a final state and a mapped output

## v0.24.0

- `Max`/`Min` on `Int` and `Float64` return plain values instead of `option.Option[T]` (breaking change)

## v0.23.0

- `Max`/`Min`/`Sum` methods on `Int`; `Max`/`Min` on `Float64`
- `Int` converted to concrete defined type (was alias)
- Generic `ToSet[T comparable]` for slice-to-set conversion
- `String.ToSet` for `map[string]bool` construction
- Parallel operations: `PMap`, `PKeepIf`, `PEach`

## v0.22.0

- `option.OrDo` — side-effect on not-ok

## v0.21.0

- `slice.FindAs[R, T]` — type-assertion search

## v0.20.0

- `First()` method on `Mapper` and `MapperTo`

## v0.19.0

- `Sum()` on `Float64`

## v0.18.0

- Remove standalone `Find` function; keep only `Mapper.Find` method (breaking change)

## v0.17.0

- `Find` method on `Mapper` for chaining

## v0.16.0

- Standalone `Find` returning `option.Option[T]`

## v0.15.0

- `option.Lift` — lift functions to accept options

## v0.14.0

- `option` JSON marshaling support
- Replace `ternary` package with `value` package (breaking change)

## v0.13.0

- `StrIf`, `IntIf`, `BoolIf` type aliases in ternary

## v0.12.0

- Rename `MapperTo.To` to `MapperTo.Map` (breaking change)

## v0.11.1

- No user-visible changes (internal: docs and examples).

## v0.11.0

- Rename `GetOrElse`/`LeftOrElse` to `GetOr`/`LeftOr` on `either` (breaking change)

## v0.10.0

- Rename option constructors for clarity (breaking change)
- `must` package: `Get`, `BeNil`, `Of`, `Getenv`

## v0.9.1

- No user-visible changes (internal: docs).

## v0.9.0

- Rename `option.ToSame` to `option.Convert` (breaking change)
- `lof` package: `Println`, `Len`, `StringLen`, `IfNotEmpty`

## v0.8.1

- **either**: add `MustGet`/`MustGetLeft`, `Call`/`CallLeft` and `GetOrCall`/`LeftOrCall` methods, and standalone `Map` and `MapLeft` for type-changing transforms of either side -- parity with `option`

## v0.8.0

- `either` package: `Left`, `Right`, `Fold`, `Map`, `Get`, `IsLeft`/`IsRight`
- `ToInt32`/`ToInt64` on `Mapper`

## v0.7.0

- `option.IfNotZero` for non-comparable types

## v0.6.0

- `Fold`, `Unzip2`/`3`/`4`, `pair.ZipWith`
- Named vs inline function guidelines

## v0.5.0

- `ToFloat32`/`ToFloat64` on `Mapper`
- `must` package

## v0.4

- `pair` package: `Zip`, `ZipWith`
- `lof` (lower-order functions) package

## v0.1

- Initial release: `slice` package with `Mapper[T]`, `MapperTo[R,T]`
- `option` package: `Option[T]`, `String`, `Int`, `Bool`
