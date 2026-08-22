# task152-sterilecycle

无菌循环放行校核台将设备上报的温度、压力和阀位样本按模板阶段归并，输出可追溯的阶段证据、复核结果和冻结放行报告。数据保存在 SQLite，服务重启后可继续读取批次、样本、分析和审计事件。

```bash
go test ./...
go vet ./...
go build ./...
go run ./cmd/sterilecycle --smoke-test
go run ./cmd/sterilecycle --addr=:8080 --db=sterilecycle.db
```

启动后访问 `http://localhost:8080/`，点击“加载示例循环”即可向服务写入示例模板、批次和样本。主要接口包括：

- `POST /api/templates` 创建循环模板，`POST /api/templates/{id}/{version}/activate` 启用版本。
- `GET /api/templates/{id}/versions` 查看版本记录，`POST /api/templates/{id}/{version}/disable` 停用指定版本。
- `POST /api/batches` 启动批次，`POST /api/batches/{id}/samples` 写入样本。
- `GET /api/batches/{id}` 查询状态、阶段分析、复核和审计。
- `POST /api/batches/{id}/reviews` 提交复核，`POST /api/batches/{id}/release` 冻结放行报告。
- `GET /api/batches/{id}/samples`、`/samples/active` 和 `/samples/deferred` 分别查询全部、参与判定和延后审计的样本。
- `GET /api/batches/{id}/analysis`、`/reviews`、`/audit-events`、`/reports` 和 `/status` 分别读取单项工艺证据与状态。

样本以批次、传感器和序列号去重。已经放行或超出恢复窗口的样本会保留审计信息，但不会改写冻结报告。
