# 固定工作池

```mermaid
flowchart TD
    A["Execute 或 Submit"] --> B{"有可用容量？"}
    B -->|"有"| C["已接收"]
    B -->|"拒绝策略"| R["ErrSaturated"]
    B -->|"阻塞策略"| W["等待容量、取消或关闭"]
    W -->|"获得容量"| C
    C --> D{"开始前已取消？"}
    D -->|"是"| X["支持时调用 CancelQueued"]
    D -->|"否"| T["携带请求上下文执行 Run"]
```

`NewFixed(n)` 启动 `n` 个工作协程，要求数量为正。默认队列无缓冲，策略为
`RejectPolicyBlock`。`WithQueueSize(k)` 增加 `k` 个排队位置，负数会返回 `ErrInvalid`。

## 接收与完成

`Execute` 接收携带 `Runnable` 的 `ExecuteRequest`，返回 nil 表示已接收。
`Submit` 接收 `Executable[T]`，成功提交后返回 `Future[T]`。使用 `errors.Is` 区分提交失败的原因。

| 结果 | 含义 |
| --- | --- |
| `ErrSaturated` | 拒绝策略下无法立即入队 |
| `ErrClosed` | 执行器已停止接收 |
| `ctx.Err()` | 请求在提交前已取消，或阻塞等待期间上下文结束 |
| `ErrInvalid` | 配置、执行器或任务无效 |

工作协程在开始执行前检查排队请求的取消状态。实现 `QueuedCancelable` 的任务会收到取消原因。
类型化提交通过这个回调取消对应的 Promise。任务开始运行后，需要主动响应上下文取消。

## 关闭与回调

`Shutdown(ctx)` 停止接收，唤醒阻塞中的提交方，并让工作协程处理完已接收的请求。
最后一个工作协程退出时通知全部等待者。超时会结束本次等待，调用方可换一个上下文再次等待。

指标和 panic 回调同步执行，多个协程可能同时调用。提交指标在释放发送锁后上报。
工作协程内的回调应避免同步等待自己的执行器关闭。普通任务、排队取消回调或指标回调的 panic
会交给配置的 panic 处理器。类型化任务的 panic 会转为 Future 上的错误。
即使收到 `task_completed` 指标，业务结果仍应从 Future 读取。
