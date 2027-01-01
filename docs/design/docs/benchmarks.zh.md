# 基准测试方法

```sh
make bench-smoke
go test -run '^$' -bench='^Benchmark(Executor|Future|Promise)' -benchmem -benchtime=1s -count=10 ./benchmarks
```

冒烟测试让每个场景执行 100 次。比较性能时，在同一机器上固定 Go 版本与 CPU 设置，
分别采集多轮结果，再用 `benchstat before.txt after.txt` 比较。

## 计时范围

| 组别 | 每次操作 |
| --- | --- |
| `ExecutorExecuteFixed` | 提交可复用任务并接收完成信号 |
| `ExecutorSubmitFixed` | 提交类型化任务并检查等待结果 |
| `FutureAwaitCompleted` | 读取已经完成的 Future |
| `PromiseComplete` | 创建一个 Promise 并完成一次 |
| `FutureAllOf` 和 `FutureAll` | 汇合两个已就绪输入，分别校验完成状态或有序结果 |

执行器场景使用两个工作协程和长度为 1024 的队列，同时只有一个在途任务。
初始化与关闭在计时区间之外，测量值表示一次往返的成本。
历史 `BenchmarkFutureAllOf` 实际测量类型化 `All` 操作，对应现在的 `BenchmarkFutureAll`。

完整场景见 `benchmarks/README.zh_CN.md`，运行 `make bench` 可执行全套基准。
