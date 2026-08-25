基于 Go 实现的船舶压载水处理系统项目，一款船舶环保设备控制服务，完成压载水注入/排放处理、过滤/紫外消毒、流量计量与排放联锁管理。

## 运行

```bash
go build -mod=vendor -o bwt ./cmd/bwt
./bwt -addr 0.0.0.0:8090 -dir ./data -web ./web
```

## 结构

- cmd/bwt：HTTP 控制台入口
- internal/process：压载水处理流程编排
- internal/filter：过滤单元
- internal/uv：紫外消毒单元
- internal/flow：流量计量
- internal/valve：注入/排放阀控制
- internal/lock：排放联锁
- internal/record：处理记录
