# Changelog

All notable changes to this project are documented in this file.

## [v1.1.1] - 2027-01-02

### Fixed

- The English and Simplified Chinese READMEs now link directly to the corresponding pages in the [online manual](https://photowey.github.io/pool.go/).
- GitHub Actions validates both languages and the README links in CI, then publishes the manual from the latest stable release tag to GitHub Pages.

## [v1.1.0] - 2027-01-02

This release fixes shutdown deadlocks and missed Future notifications. The public Go API is compatible with v1.0.0 and requires Go 1.26.4 or later.

### Fixed

- A submission hook can call `Shutdown` after admission without holding the queue lock. Concurrent shutdown callers now wait for the same workers to finish.
- Panics in queue cancellation and metrics hooks reach the configured panic handler. Workers can continue processing subsequent tasks.
- A Promise now notifies all registered observers before propagating the first observer panic. The published result stays available to readers and dependent futures.
- `Any` and `AnyOf` allow a completion callback to resolve another input. If every input fails, the aggregate preserves custom cancellation causes and the cancellation flag.
- Concurrent option reuse and delayed continuations no longer share mutable option state.

### Benchmarks and documentation

- Separate executor round trips from Future operations. The old `BenchmarkFutureAllOf` measured typed `All`. Compare those samples with `BenchmarkFutureAll`.
- Add English and Simplified Chinese guides covering admission, cancellation, shutdown and composition, with runnable examples.

## [v1.0.0] - 2026-06-29

### Added

- Added a single public facade package: `pkg/pool`.
- Added bounded fixed-size execution with `pool.ExecuteRequest`, explicit
  queue sizing, and reject policies.
- Added typed `pool.Future[T]`, producer-owned `pool.Promise[T]`, and ready
  future helpers.
- Added future composition helpers: `All`, `AllOf`, `Any`, `AnyOf`,
  `ThenApply`, `ThenCompose`, and `Exceptionally`.
- Added executor metrics and panic handler contracts.
- Added private implementation packages under root `internal/`.
- Added package examples, a runnable example, benchmarks, and release-readiness
  Makefile targets.
- Added design, API guide, and architecture documentation.
