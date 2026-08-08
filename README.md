# go-jitter

别为了看个文件大小、生成个 uuid 去下 App，一条命令的事。

## 用法

```bash
go-jitter 5 100 2 10000   # 生成 5 次退避间隔：base=100ms, 倍数=2, 上限=10s
```

库里的 `Backoff` 结构提供 `Next()`（下一次等多久）和 `Reset()`，
间隔会按 `base * factor^attempt` 增长并带 ±20% 抖动，且不超过 cap。
