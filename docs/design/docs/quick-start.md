# Quick start

In a Go module using Go 1.26.4 or later, add the package.

```sh
go get github.com/photowey/pool.go/pkg/pool
```

## Submit a calculation

Save this program as `main.go`. Running `go run .` prints `42`.

```go
package main

import (
    "context"
    "fmt"

    "github.com/photowey/pool.go/pkg/pool"
)

func main() {
    ctx := context.Background()
    workers, err := pool.NewFixed(2, pool.WithQueueSize(8))
    if err != nil {
        panic(err)
    }
    defer func() {
        if err := workers.Shutdown(ctx); err != nil {
            panic(err)
        }
    }()

    total, err := pool.Submit(ctx, workers, pool.Func[int](func(context.Context) (int, error) {
        return 6 * 7, nil
    }), pool.WithTaskName("total"))
    if err != nil {
        panic(err)
    }
    value, err := total.Await(ctx)
    if err != nil {
        panic(err)
    }
    fmt.Println(value)
}
```

An error from `Submit` means submission failed. After acceptance, `Await` returns the value, a task error or an error from the waiting context. The owner calls `Shutdown` and checks its result.

## Run the repository examples

```sh
go run ./examples/executor
go test -run '^Example' ./pkg/...
```

See [Fixed executors](contracts/execution.md) and [Futures and promises](contracts/futures.md).
