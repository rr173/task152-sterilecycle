# 无菌循环放行校核服务

该服务接收灭菌循环的传感器时序样本，校核阶段温度、持续时间和传感器一致性，并生成可追溯的放行结论。

```bash
go build ./...
go run ./cmd/sterilecycle --smoke-test
go run ./cmd/sterilecycle --addr=:8080 --db=sterilecycle.db
go test ./...
```

使用 `bash build_benzhi_docker.sh task152-sterilecycle linux/amd64` 或替换为 `linux/arm64` 构建镜像。容器内可执行 `go run ./cmd/sterilecycle --smoke-test` 验证服务，无需外部设备或服务。
