# 架构与所有权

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

应用从 `github.com/photowey/pool.go/pkg/pool` 导入执行、观察和结果接口。
内部按状态归属分为四个包。

| 包 | 职责 |
| --- | --- |
| `core` | 请求、任务接口、错误、选项和观测回调 |
| `fixed` | 工作协程数、有界队列、接收与关闭 |
| `future` | 单次完成、订阅、有序收集和首个成功结果 |
| `async` | 将类型化任务和续接操作适配为可运行任务，并完成对应的 Promise |

## 三种生命周期

执行器所有者决定何时停止接收任务。请求上下文作用于一次提交和对应的工作。
每次 `Await` 可以使用自己的等待上下文。结束等待后，请求仍可继续执行。
如需限制工作时长，应将截止时间传给 `Submit`，并在任务内部检查该上下文。

生产者也可以脱离执行器创建 Promise。完成 Promise 时会发布结果并调用观察者。
续接操作可能在这一刻提交新任务，因此应让执行器保持可用，直至整条链完成。

参见[固定工作池](contracts/execution.zh.md)与[结果所有权](contracts/futures.zh.md)。
