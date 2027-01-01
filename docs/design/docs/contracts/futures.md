# Futures and promises

```mermaid
stateDiagram-v2
    [*] --> Pending
    Pending --> Succeeded: Complete
    Pending --> Failed: Fail
    Pending --> Canceled: Cancel
```

Keep the `Promise[T]` with the producer. Give its `Future()` to readers.
Exactly one terminal call returns true. Later attempts return false. `Fail(nil)`
uses `ErrInvalid` and `Cancel(nil)` uses `ErrCanceled`. A custom cancellation
cause is stored in `Result.Err` with `Canceled` set to true.

## Read a result

| Operation | Use |
| --- | --- |
| `Await(ctx)` | Wait for the value or error, or end this wait when the context expires |
| `Result()` | Check readiness without blocking. Inspect the boolean even for zero values |
| `Done()` | Select on the closed channel, then call `Result` for the outcome |
| `Observe` | Register a completion callback and receive a subscription |

The producer stores the result and closes `Done` before dispatching observers
outside the lock. A late observer runs synchronously during registration.
Observer order is unspecified. `Unsubscribe` removes a pending registration.
Completion may already have taken the callback, so coordinate any required
cleanup separately.

If an observer panics, the promise finishes notifying the other observers
before propagating the first panic. The published result remains available.
When a fixed worker completes the promise, its panic handler receives that
panic. A late observer runs on the caller of `Observe`.

```go
package main

import (
    "context"
    "fmt"

    "github.com/photowey/pool.go/pkg/pool"
)

func main() {
    producer := pool.NewPromise[int]()
    consumer := producer.Future()
    fmt.Println(producer.Complete(42), producer.Complete(99))
    fmt.Println(consumer.Await(context.Background()))
}
```

This prints `true false` followed by `42 <nil>`. See
[composition](composition.md) for dependent work.
