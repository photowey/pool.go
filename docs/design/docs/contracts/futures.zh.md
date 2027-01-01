# Future 与 Promise

```mermaid
stateDiagram-v2
    [*] --> 等待中
    等待中 --> 成功: Complete
    等待中 --> 失败: Fail
    等待中 --> 已取消: Cancel
```

生产者保留 `Promise[T]`，将 `Future()` 交给读取方。只有第一次完成操作返回 true，
后续操作返回 false。`Fail(nil)` 使用 `ErrInvalid`，`Cancel(nil)` 使用 `ErrCanceled`。
指定取消原因时，结果中的 `Err` 保存该原因，`Canceled` 为 true。

## 读取结果

| 操作 | 用途 |
| --- | --- |
| `Await(ctx)` | 等待值或错误，也可由上下文结束本次等待 |
| `Result()` | 非阻塞读取。即使结果是零值，也要检查表示是否就绪的布尔值 |
| `Done()` | 在 select 中等待通道关闭，随后用 `Result` 读取结果 |
| `Observe` | 注册完成回调并取得订阅 |

生产者先保存结果并关闭 `Done`，再在锁外调用观察者。完成后才注册的观察者在注册期间同步执行。
回调顺序未指定。`Unsubscribe` 移除尚未交付的订阅。完成方可能已经取走回调，
需要等待回调结束的资源清理应单独同步。

如果观察者发生 panic，Promise 会先通知其他观察者，再抛出第一个 panic。已发布的结果仍可读取。
如果由固定池的工作协程完成 Promise，配置的 panic 处理器会收到这个 panic。
完成后才注册的观察者在调用 `Observe` 的协程中执行。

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

程序先输出 `true false`，再输出 `42 <nil>`。依赖任务见[聚合与续接](composition.zh.md)。
