# Pool.go

[English](README.md) | [简体中文](README.zh_CN.md) | [Manual](docs/design/docs/index.md)

Pool.go runs Go tasks on a bounded executor. Submit a runnable, await a typed result through a future, or connect an existing asynchronous producer with a promise.

Requires **Go 1.26.4 or later**. The runtime uses only the standard library.

```mermaid
flowchart TD
    A["Execute"] --> Q["Bounded admission"]
    B["Submit"] --> Q
    Q --> W["Fixed workers"]
    W -->|"Typed result"| P["Promise"]
    X["External producer"] --> P
    P --> F["Read-only Future"]
    F --> R["Await · Result · Observe"]
    F --> C["Aggregate or continue"]
```

## Usage

```sh
go get github.com/photowey/pool.go/pkg/pool
```

Run the [example](examples/executor/main.go) in this checkout, or copy the [quick start](docs/design/docs/quick-start.md) into your own module.

```sh
go run ./examples/executor
go test -run '^Example' ./pkg/...
```

## Contracts

| Contract | Entry points | Behavior |
| --- | --- | --- |
| [Fixed executors](docs/design/docs/contracts/execution.md) | `NewFixed` · `Execute` · `Submit` | Admission, backpressure, queued cancellation and shutdown |
| [Futures and promises](docs/design/docs/contracts/futures.md) | `Future` · `Promise` · `Result` | Result ownership, waiting and observers |
| [Aggregation and continuations](docs/design/docs/contracts/composition.md) | `All` · `Any` · `ThenApply` · `ThenCompose` | All inputs, first success, transformation and recovery |

## Development

- [Architecture and ownership](docs/design/docs/architecture.md)
- [Source checks and local integration](docs/design/docs/development.md)
- [Benchmark scenarios and timing](benchmarks/README.md)
- [Manual maintenance](docs/design/README.md)
- [Apache License 2.0](LICENSE)
