# Pool.go

[English](README.md) | [简体中文](README.zh_CN.md) | [使用手册](docs/design/docs/index.zh.md)

Pool.go 为 Go 任务提供有界执行器。调用方可以提交一次性任务，通过 Future 读取类型化结果，也可以用 Promise 接入已有的异步生产者。

要求 **Go 1.26.4 或更高版本**。 运行时仅依赖标准库。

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

## 使用方式

```sh
go get github.com/photowey/pool.go/pkg/pool
```

在本仓库运行[示例](examples/executor/main.go)，或将[快速开始](docs/design/docs/quick-start.zh.md)中的程序复制到自己的模块。

```sh
go run ./examples/executor
go test -run '^Example' ./pkg/...
```

## 行为契约

| 契约 | 入口 | 说明 |
| --- | --- | --- |
| [固定工作池](docs/design/docs/contracts/execution.zh.md) | `NewFixed` · `Execute` · `Submit` | 接收、背压、排队取消和关闭 |
| [Future 与 Promise](docs/design/docs/contracts/futures.zh.md) | `Future` · `Promise` · `Result` | 结果所有权、等待与观察者 |
| [聚合与续接](docs/design/docs/contracts/composition.zh.md) | `All` · `Any` · `ThenApply` · `ThenCompose` | 全部完成、首个成功、转换与恢复 |

## 参与开发

- [架构与所有权](docs/design/docs/architecture.zh.md)
- [源码检查与本地联调](docs/design/docs/development.zh.md)
- [基准场景与计时边界](benchmarks/README.zh_CN.md)
- [文档维护](docs/design/README.zh.md)
- [Apache License 2.0](LICENSE)
