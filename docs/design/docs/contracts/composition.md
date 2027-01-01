# Aggregation and continuations

```mermaid
flowchart LR
    A["Price"] --> G["All"]
    B["Inventory"] --> G
    G -->|"Success"| T["ThenApply"]
    T --> C["ThenCompose"]
    C --> X["Exceptionally"]
```

## Collect existing work

| Function | Completion rule | Empty input |
| --- | --- | --- |
| `All[T]` | Wait for all, preserve input order in `[]T` | Empty slice |
| `AllOf` | Wait for heterogeneous inputs and return `struct{}` | Success |
| `Any[T]` | First successful typed result | `ErrInvalid` |
| `AnyOf` | First successful value as `any` | `ErrInvalid` |

A nil input contributes `ErrInvalid`. All-family operations wait for remaining
inputs and join failures. Any-family operations keep waiting after a failure.
If nobody succeeds, the result contains the joined errors. A canceled input
marks the unsuccessful aggregate as canceled, including when the input has a
custom cause. Other tasks continue after a winner completes. Use their own
contexts to cancel them.

## Start dependent work

`ThenApply` transforms a successful value. `ThenCompose` observes a returned
future and flattens the result. `Exceptionally` recovers a failure or
cancellation, passing successful values through. Check the registration error
and then await the child. Submission of dependent work can fail later, for
example if the executor closes before the parent completes.

An observer may run on the worker completing its parent. With a single worker
and an unbuffered blocking queue, submitting another task to that same pool
can block its only worker. Use a separate executor or an explicit rejection
policy for bounded feedback paths. A queue absorbs bursts until it fills.

Run `go run ./examples/executor` for an order workflow with independent steps
and a receipt. Run `go test -run '^Example' ./pkg/pool` for focused examples.
