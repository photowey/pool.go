# Pool 基准测试

[English](README.md) | [简体中文](README.zh_CN.md)

在[模块根目录](../README.zh_CN.md)运行。第一条命令快速检查所有场景，第二条测量执行器的往返成本。执行 `go test ./benchmarks` 可运行[示例](example_test.go)。

```sh
make bench-smoke
go test -run '^$' -bench='^BenchmarkExecutor' -benchmem -benchtime=1s -count=10 ./benchmarks
```

## 每次操作的计时范围

| 基准 | 计时内容 |
| --- | --- |
| `BenchmarkExecutorExecuteFixed` | 将复用的任务入队，等待任务发出完成信号。 |
| `BenchmarkExecutorSubmitFixed` | 提交有返回值的任务，等待 Future 并校验结果。 |
| `BenchmarkFutureAwaitCompleted` | 等待并校验一个已完成的 Future。 |
| `BenchmarkPromiseComplete` | 新建一个 Promise 并首次完成它。 |
| `BenchmarkFutureAllOf` | 聚合两个已完成的输入并等待完成。 |
| `BenchmarkFutureAll` | 聚合两个已完成的输入，等待并校验按输入顺序排列的结果。 |

每次执行器测试都使用两个工作协程和容量为 1024 的阻塞队列。调用方收到完成信号或结果后才提交下一个任务，因此测得的是单个任务的往返成本。创建和关闭协程池、准备可复用输入均在计时范围之外。

## 发布前比较

在参考版本运行第一条命令，在待测版本运行第二条。两次测量使用相同的机器、Go 版本和计时规则。`make bench-release` 默认在 1、2、4、8 个 CPU 下各采集 10 轮，每轮 100 ms。指定 `BENCH_BASELINE` 时会调用 `benchstat` 比较两份输出。

```sh
make bench-release BENCH_OUTPUT=/tmp/pool-old.txt
make bench-release BENCH_OUTPUT=/tmp/pool-new.txt BENCH_BASELINE=/tmp/pool-old.txt
```

旧版本的 `BenchmarkFutureAllOf` 实际测量了返回结果列表的 `All`。查看历史数据时，请将这组样本与当前的 `BenchmarkFutureAll` 对应。
