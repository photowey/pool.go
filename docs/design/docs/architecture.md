# Architecture and ownership

```mermaid
flowchart TD
    F["pkg/pool"] --> A["internal/async"]
    F --> W["internal/fixed"]
    F --> P["internal/future"]
    A --> P
    A --> C["internal/core"]
    W --> C
    P --> C
```

Import `github.com/photowey/pool.go/pkg/pool`. The facade exposes one
public vocabulary for execution, observation and results. The four internal
packages keep separate ownership.

| Package | Responsibility |
| --- | --- |
| `core` | Requests, task interfaces, errors, options and observation hooks |
| `fixed` | Worker count, bounded queue, admission and shutdown |
| `future` | Single completion, subscriptions, ordered collection and first success |
| `async` | Adapt a typed task or continuation to a runnable and resolve its promise |

## Three different lifetimes

The executor owner decides when to close admission. A request context belongs
to one submission and its work. Each `Await` has its own waiting context.
Ending a wait leaves the request active. To limit work as well, pass a deadline
to `Submit` and make the task check that context.

A producer can also create a promise without an executor. Completing it
publishes the result and invokes observers. A continuation can then enqueue
new work, so keep its executor open until the chain finishes.

See [fixed executors](contracts/execution.md) and [result ownership](contracts/futures.md).
