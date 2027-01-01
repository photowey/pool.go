# 快速开始

在使用 Go 1.26.4 或更高版本的模块中添加依赖。

```sh
go get github.com/photowey/pool.go/pkg/pool
```

## 提交并等待计算结果

将下面的程序保存为 `main.go`，执行 `go run .`，输出为 `42`。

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

`Submit` 的错误表示提交失败。成功提交后，`Await` 返回计算的结果、任务错误或等待上下文的错误。创建执行器的一方负责调用 `Shutdown` 并检查返回值。

## 运行仓库示例

```sh
go run ./examples/executor
go test -run '^Example' ./pkg/...
```

详见[固定工作池](contracts/execution.zh.md)和[Future 与 Promise](contracts/futures.zh.md)。
