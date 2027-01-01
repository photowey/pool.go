# Benchmark methodology

```sh
make bench-smoke
go test -run '^$' -bench='^Benchmark(Executor|Future|Promise)' -benchmem -benchtime=1s -count=10 ./benchmarks
```

The smoke test runs each benchmark for 100 iterations. For performance
comparisons collect repeated runs on the same host, Go version and CPU
settings. Compare paired output with `benchstat before.txt after.txt`.

## What the timer includes

| Group | Operation |
| --- | --- |
| `ExecutorExecuteFixed` | Submit a reusable runnable and receive its completion signal |
| `ExecutorSubmitFixed` | Submit one typed task and check its awaited result |
| `FutureAwaitCompleted` | Read an already completed future |
| `PromiseComplete` | Allocate a promise and complete it once |
| `FutureAllOf` and `FutureAll` | Join two ready inputs, then check completion or ordered values |

The executor cases use two workers, a queue of 1024 and one outstanding
task. Setup and shutdown are outside the timer. The numbers describe a
round trip. Older `BenchmarkFutureAllOf` results measured the typed `All`
operation. Compare those with `BenchmarkFutureAll`.

The full scenario list is in `benchmarks/README.md`. Run `make bench` for
the complete suite.
