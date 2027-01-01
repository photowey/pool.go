# Pool.go

Pool.go 为 Go 任务提供有界执行器。调用方可以提交一次性任务，通过 Future 读取类型化结果，也可以用 Promise 接入已有的异步生产者。

要求 **Go 1.26.4 或更高版本**。 运行时仅依赖标准库。

[快速开始](quick-start.zh.md){ .md-button .md-button--primary }
[了解架构](architecture.zh.md){ .md-button }

```mermaid
flowchart TD
    A["Execute"] --> Q["有界接收"]
    B["Submit"] --> Q
    Q --> W["固定工作协程"]
    W -->|"类型化结果"| P["Promise"]
    X["外部生产者"] --> P
    P --> F["只读 Future"]
    F --> R["Await · Result · Observe"]
    F --> C["聚合或续接"]
```

## 按问题查找

| 契约 | 入口 | 说明 |
| --- | --- | --- |
| [固定工作池](contracts/execution.zh.md) | `NewFixed` · `Execute` · `Submit` | 接收、背压、排队取消和关闭 |
| [Future 与 Promise](contracts/futures.zh.md) | `Future` · `Promise` · `Result` | 结果所有权、等待与观察者 |
| [聚合与续接](contracts/composition.zh.md) | `All` · `Any` · `ThenApply` · `ThenCompose` | 全部完成、首个成功、转换与恢复 |

[开发指南](development.zh.md)说明如何验证本地源码。[基准测试](benchmarks.zh.md)解释各场景的完成条件和计量单位。
