# 修复前故障复现（Docker）

## 项目与标准命令

Shipment Batch CLI 将仓库提交的发运批次 JSON 转换为出库使用的发运清单，展示路线、收货联系人和货品数量。在仓库根目录可执行：

```sh
go build ./...
go run ./cmd/dispatchctl -input testdata/sample-batch.json
go test ./...
```

## 环境构建与编译

已实际执行以下 linux/arm64 命令：

```sh
docker buildx build --load --platform linux/arm64 -f benzhi.Dockerfile -t shipment-batch-cli:proof-003-base-arm64 .
docker run --rm --platform linux/arm64 --entrypoint sh shipment-batch-cli:proof-003-base-arm64 -c 'go build ./...'
```

已实际执行以下 linux/amd64 命令：

```sh
docker buildx build --load --platform linux/amd64 -f benzhi.Dockerfile -t shipment-batch-cli:proof-003-base-amd64 .
docker run --rm --platform linux/amd64 --entrypoint sh shipment-batch-cli:proof-003-base-amd64 -c 'go build ./...'
```

两个平台的镜像构建和容器内编译均成功；下述故障在目标测试中触发。

## 故障触发步骤

在仓库根目录执行：

```sh
docker run --rm --entrypoint sh shipment-batch-cli:proof-003-base-arm64 -c "go test ./internal/domain ./internal/store -run 'Test(NewManifestKeepsItsOwnItemSnapshot|MemoryManifestStoreKeepsItsOwnItemSnapshot)' -count=1"
```

## 实际错误输出

```text
--- FAIL: TestNewManifestKeepsItsOwnItemSnapshot (0.00s)
    manifest_test.go:33: manifest item quantity = 9, want 2
FAIL
FAIL	github.com/1260124186-cc/shipment-batch-cli/internal/domain	0.002s
--- FAIL: TestMemoryManifestStoreKeepsItsOwnItemSnapshot (0.00s)
    memory_test.go:29: stored item quantity = 7, want 2
FAIL
FAIL	github.com/1260124186-cc/shipment-batch-cli/internal/store	0.001s
FAIL
退出状态：1
```

## 期望行为

调用方在计划生成后调整原始货品数量时，已经返回的发运清单应保持原有数量；清单交给存储后再被调用方调整时，已保存的出库记录也应保持原有数量。
