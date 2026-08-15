# Shipment Batch CLI Docker 说明

Shipment Batch CLI 把仓库提交的发运批次 JSON 转换为可执行的发运清单，供出库团队确认路线、收货联系人和货品数量。它只依赖本地 JSON 文件和内存存储，不需要网络服务或数据库。

在仓库根目录可直接执行：

```sh
go build ./...
go run ./cmd/dispatchctl -input testdata/sample-batch.json
go test ./...
```

## 固定环境

项目的 `go.mod` 固定 Go 语言版本和工具链为 `1.26.2`，`benzhi.Dockerfile` 使用 `golang:1.26.2-bookworm`，并设置 `GOTOOLCHAIN=local`，因此容器始终使用镜像内已有的工具链。镜像在容器内从仓库源码下载模块并构建，不复制宿主机编译结果。

`build_benzhi_docker.sh` 依次构建镜像、在容器内运行 `go build ./...`，再以示例 JSON 启动 CLI。两个标准验收命令是：

```sh
./build_benzhi_docker.sh linux/arm64
./build_benzhi_docker.sh linux/amd64
```

也可以手动分步执行：

```sh
docker buildx build --load --platform linux/arm64 -f benzhi.Dockerfile -t shipment-batch-cli:manual-arm64 .
docker run --rm --entrypoint sh shipment-batch-cli:manual-arm64 -c 'go build ./...'
docker run --rm shipment-batch-cli:manual-arm64 -input /app/testdata/sample-batch.json
docker run --rm --entrypoint sh shipment-batch-cli:manual-arm64 -c 'go test ./...'
```

将上述命令中的 `linux/arm64` 和镜像标签替换为 `linux/amd64`，可进行另一平台的同样验收。所有构建和测试命令以退出码 `0` 为通过；项目启动命令还应打印两条发运记录，其中 `dispatches=2`，并包含 `S-100` 和 `S-101`。
