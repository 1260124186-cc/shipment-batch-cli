# 修复前故障复现（Docker）

## 项目与标准命令

Shipment Batch CLI 将仓库提交的发运批次 JSON 转换为发运清单，供出库团队确认路线、联系人和货品数量。在仓库根目录可执行：

```sh
go build ./...
go run ./cmd/dispatchctl -input testdata/sample-batch.json
go test ./...
```

## 环境构建与编译

已实际执行以下命令：

```sh
docker buildx build --load --platform linux/amd64 -f benzhi.Dockerfile -t shipment-batch-cli:delivery-001-reset-base-amd64 .
docker run --rm --platform linux/amd64 --entrypoint sh shipment-batch-cli:delivery-001-reset-base-amd64 -c 'go build ./...'
docker buildx build --load --platform linux/arm64 -f benzhi.Dockerfile -t shipment-batch-cli:delivery-001-reset-base-arm64 .
docker run --rm --entrypoint sh shipment-batch-cli:delivery-001-reset-base-arm64 -c 'go build ./...'
```

linux/amd64 与 linux/arm64 的镜像构建和容器内编译均成功。

## 故障触发步骤

在仓库根目录执行：

```sh
docker run --rm --entrypoint sh shipment-batch-cli:delivery-001-reset-base-arm64 -c 'go test ./internal/service -run TestBuildAndStoreRejectsDuplicateIDsWithoutReplacingTheCurrentBatch -count=1'
```

## 实际错误输出

```text
--- FAIL: TestBuildAndStoreRejectsDuplicateIDsWithoutReplacingTheCurrentBatch (0.00s)
    planner_test.go:52: BuildAndStore() duplicate error = nil
FAIL
FAIL	github.com/1260124186-cc/shipment-batch-cli/internal/service	0.001s
FAIL
```

命令退出码：1。

## 期望行为

同一批次中出现相同运单号时，整批提交应返回错误，并且先前已保存的有效发运清单保持不变。
