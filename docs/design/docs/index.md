# Pool.go

Pool.go runs Go tasks on a bounded executor. Submit a runnable, await a typed result through a future, or connect an existing asynchronous producer with a promise.

Requires **Go 1.26.4 or later**. The runtime uses only the standard library.

[Quick start](quick-start.md){ .md-button .md-button--primary }
[Architecture](architecture.md){ .md-button }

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

## Find a contract

| Contract | Entry points | Behavior |
| --- | --- | --- |
| [Fixed executors](contracts/execution.md) | `NewFixed` · `Execute` · `Submit` | Admission, backpressure, queued cancellation and shutdown |
| [Futures and promises](contracts/futures.md) | `Future` · `Promise` · `Result` | Result ownership, waiting and observers |
| [Aggregation and continuations](contracts/composition.md) | `All` · `Any` · `ThenApply` · `ThenCompose` | All inputs, first success, transformation and recovery |

See [Development](development.md) for local checks and [Benchmarks](benchmarks.md) for completion criteria and units.
