# Fixed executors

```mermaid
flowchart TD
    A["Execute or Submit"] --> B{"Capacity available?"}
    B -->|"Yes"| C["Accepted"]
    B -->|"Reject"| R["ErrSaturated"]
    B -->|"Block"| W["Wait for capacity, cancellation or shutdown"]
    W -->|"Capacity"| C
    C --> D{"Canceled before start?"}
    D -->|"Yes"| X["CancelQueued if supported"]
    D -->|"No"| T["Run with request context"]
```

`NewFixed(n)` starts `n` workers. It requires a positive worker count and
defaults to an unbuffered queue with `RejectPolicyBlock`. `WithQueueSize(k)`
adds room for `k` waiting requests. A negative size returns `ErrInvalid`.

## Admission and completion

`Execute` accepts an `ExecuteRequest` with a `Runnable`. A nil return confirms
admission. `Submit` takes an `Executable[T]` and returns a `Future[T]` once
accepted. Use `errors.Is` to classify a rejected submission.

| Outcome | Meaning |
| --- | --- |
| `ErrSaturated` | Immediate rejection when the reject policy cannot enqueue |
| `ErrClosed` | Shutdown has closed admission |
| `ctx.Err()` | The request was already canceled or the blocking wait ended |
| `ErrInvalid` | Invalid configuration, executor or task |

Workers check cancellation before running a queued request. A task implementing
`QueuedCancelable` receives the cause. Typed submissions use that hook to
cancel their promise. Once work starts, it must cooperate with cancellation.

## Shutdown and hooks

`Shutdown(ctx)` closes admission, wakes blocked submitters and lets workers
drain accepted tasks. The final worker signals every waiter. A timeout ends
one wait. Retry shutdown with another context to wait for the same drain.

Metrics and panic hooks run synchronously and may overlap across goroutines.
Submission metrics run outside the send lock. A worker callback must avoid
waiting for its own executor to shut down. Panics from raw runnables, queued
cancellation or metric callbacks reach the configured panic handler. A panic
inside a typed task becomes an error on its future. Inspect the future for
the business outcome, even when the worker reports `task_completed`.
