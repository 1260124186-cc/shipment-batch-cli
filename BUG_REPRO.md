# 修复前故障复现（Docker）

## 项目与标准命令
Shipment Batch CLI 将本地发运批次 JSON 转换为发运清单，供出库团队确认路线、收货联系人和货品数量。在仓库根目录可执行：

```sh
go build ./...
go run ./cmd/dispatchctl -input testdata/sample-batch.json
go test ./...
```

## 环境构建与编译
修复前状态在两个平台均成功构建镜像，且容器内 `go build ./...` 均成功。实际执行的命令为：

```sh
docker buildx build --load --platform linux/arm64 -f benzhi.Dockerfile -t shipment-batch-cli:benzhi-linux-arm64 .
docker run --rm --entrypoint sh shipment-batch-cli:benzhi-linux-arm64 -c 'go build ./...'
docker buildx build --load --platform linux/amd64 -f benzhi.Dockerfile -t shipment-batch-cli:benzhi-linux-amd64 .
docker run --rm --entrypoint sh shipment-batch-cli:benzhi-linux-amd64 -c 'go build ./...'
```

## 故障触发步骤
在仓库根目录执行以下命令：

```sh
go test ./internal/store ./internal/service -run 'Test(FileBatchSourceRequiresClosingBeforeTheNextDocument|ImportBatchesReadsEveryClosedDocument)' -count=1
```

## 实际错误输出
```text
--- FAIL: TestFileBatchSourceRequiresClosingBeforeTheNextDocument (0.00s)
    source_test.go:33: OpenNext() after close error = close the current batch document before opening another
FAIL
FAIL	github.com/1260124186-cc/shipment-batch-cli/internal/store	0.776s
--- FAIL: TestImportBatchesReadsEveryClosedDocument (0.00s)
    import_test.go:28: ImportBatches() error = open batch document: close the current batch document before opening another
FAIL
FAIL	github.com/1260124186-cc/shipment-batch-cli/internal/service	1.502s
FAIL
RUN=01 EXIT=1
```

## 期望行为
第一个有效批次文档处理完成后，系统应能够继续打开第二个有效批次文档。连续导入两份有效 JSON 时，导入应成功完成并返回已导入的两份批次，不应中断或保留当前文档未关闭的状态。
