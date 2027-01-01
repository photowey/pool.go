# Pool benchmarks

[English](README.md) | [简体中文](README.zh_CN.md)

Run from the [module root](../README.md). The first command exercises every
scenario. The second measures executor round trips. Run the
[example](example_test.go) with `go test ./benchmarks`.

```sh
make bench-smoke
go test -run '^$' -bench='^BenchmarkExecutor' -benchmem -benchtime=1s -count=10 ./benchmarks
```

## What one operation measures

| Benchmark | Timed work |
| --- | --- |
| `BenchmarkExecutorExecuteFixed` | Enqueue a reusable runnable and receive its completion signal. |
| `BenchmarkExecutorSubmitFixed` | Submit a typed task, await its future and check the result. |
| `BenchmarkFutureAwaitCompleted` | Await and check one previously completed future. |
| `BenchmarkPromiseComplete` | Create a promise and complete it for the first time. |
| `BenchmarkFutureAllOf` | Join two completed inputs and await completion. |
| `BenchmarkFutureAll` | Join two completed inputs, await and check the ordered values. |

Each executor run owns two workers and a 1024-slot blocking queue. The caller
waits for one task before sending the next. This measures round-trip cost with
one task in flight. Pool construction, shutdown and reusable inputs are outside
the timer.

## Release comparison

Run the first command on the reference revision and the second on the candidate.
Use the same machine, Go version and measurement rules. `make bench-release`
collects ten 100 ms samples for each of 1, 2, 4 and 8 CPUs. Setting
`BENCH_BASELINE` also runs `benchstat` on the two files.

```sh
make bench-release BENCH_OUTPUT=/tmp/pool-old.txt
make bench-release BENCH_OUTPUT=/tmp/pool-new.txt BENCH_BASELINE=/tmp/pool-old.txt
```

Older revisions used the name `BenchmarkFutureAllOf` for the typed `All`
operation. Match those samples to `BenchmarkFutureAll` when reviewing history.
