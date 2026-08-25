基于 Go 实现的数据中心机房动环监控平台项目，一款后端服务，完成机房供电、制冷、漏水、消防与能耗的采集、联动和告警。

DCIMS 面向数据中心机房运维场景：UPS 在市电波动时切换供电路径，PDU 按支路到总闸的顺序下电，精密空调在主备机之间无感切换，漏水检测按区段映射路由告警，温湿度传感器按校准偏移上报读数，烟感触发后先关防火阀再停空调，机柜用电按安装容量基线核算 PUE，全部操作写入审计。

## DCIMS 项目简介

## 构建与运行

```bash
go build -mod=vendor ./...
go test -mod=vendor -count=1 ./...
go vet -mod=vendor ./...
```

启动服务：

```bash
go run ./cmd/dcims -addr :18053 -data ./data
```

健康检查：`curl http://localhost:18053/healthz`

控制台页面：`/rooms`、`/power`、`/env`、`/alarms`

## Docker

```bash
bash build_benzhi_docker.sh dcims linux/amd64
docker run --rm -p 18053:18053 dcims bash -c 'go run ./cmd/dcims -addr :18053 -data /tmp/data'
```
