# 修复前故障复现（Docker）

## 项目与标准命令
Shipment Batch CLI 将发运批次 JSON 转换为可执行的发运清单，并输出包含路线、联系人和货品数量的报表。仓库根目录可执行以下标准命令：

```sh
go build ./...
go run ./cmd/dispatchctl -input testdata/sample-batch.json
go test ./...
```

## 环境构建与编译
已分别在 linux/arm64 和 linux/amd64 构建镜像，并在容器内完成 `go build ./...`：

```sh
docker buildx build --load --platform linux/arm64 -f benzhi.Dockerfile -t shipment-batch-cli:benzhi-linux-arm64 .
docker run --rm --entrypoint sh shipment-batch-cli:benzhi-linux-arm64 -c 'go build ./...'
docker buildx build --load --platform linux/amd64 -f benzhi.Dockerfile -t shipment-batch-cli:benzhi-linux-amd64 .
docker run --rm --entrypoint sh shipment-batch-cli:benzhi-linux-amd64 -c 'go build ./...'
```

两个平台的镜像构建和容器内编译均成功；目标故障在下节命令中触发。

## 故障触发步骤
在仓库根目录执行：

```sh
go test ./internal/service -run 'Test(BuildAndStoreStopsBeforePersistenceWhenTheContextIsCanceled|RenderReportHonorsCanceledContext)' -count=1
```

## 实际错误输出
```text
--- FAIL: TestBuildAndStoreStopsBeforePersistenceWhenTheContextIsCanceled (0.00s)
    planner_test.go:43: BuildAndStore() error = <nil>, want context canceled
--- FAIL: TestRenderReportHonorsCanceledContext (0.00s)
    report_test.go:41: RenderReport() error = <nil>, want context canceled
FAIL
FAIL	github.com/1260124186-cc/shipment-batch-cli/internal/service	1.483s
FAIL
```

命令以退出码 1 结束。

## 期望行为
当调用方已取消或超时，发运处理应停止并返回与取消相符的错误，不应继续产生可被读取和输出的完成结果。
