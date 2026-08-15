# 修复前故障复现（Docker）

## 项目与标准命令

Shipment Batch CLI 将仓库提交的发运批次 JSON 转换为发运清单，并输出路线、收货联系人和货品数量。

在仓库根目录执行：

```sh
go build ./...
go run ./cmd/dispatchctl -input testdata/sample-batch.json
go test ./...
```

`go build ./...` 可以完成；示例 JSON 中存在未填写收货联系人的发运单，执行运行命令会异常中断。相关测试命令也会失败。

## 环境构建与编译

已实际执行以下 linux/arm64 命令，镜像构建和容器内编译均成功：

```sh
docker buildx build --load --platform linux/arm64 -f benzhi.Dockerfile -t shipment-batch-cli:proof-002-base-arm64 .
docker run --rm --platform linux/arm64 --entrypoint sh shipment-batch-cli:proof-002-base-arm64 -c 'go build ./...'
```

已实际执行以下 linux/amd64 命令，镜像构建和容器内编译均成功：

```sh
docker buildx build --load --platform linux/amd64 -f benzhi.Dockerfile -t shipment-batch-cli:proof-002-base-amd64 .
docker run --rm --platform linux/amd64 --entrypoint sh shipment-batch-cli:proof-002-base-amd64 -c 'go build ./...'
```

## 故障触发步骤

在仓库根目录先执行 linux/arm64 镜像构建命令，再执行：

```sh
docker run --rm --platform linux/arm64 --entrypoint sh shipment-batch-cli:proof-002-base-arm64 -c "go test ./internal/domain ./internal/service -run 'Test(NewManifestUsesReceivingDeskForMissingContact|RenderReportKeepsTheStoredContactSnapshot|RenderReportDoesNotShareContactsWithReturnedManifests)' -count=1"
```

该命令连续执行 20 次均稳定失败。

## 实际错误输出

命令退出状态：1。

```text
--- FAIL: TestNewManifestUsesReceivingDeskForMissingContact (0.00s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered, repanicked]
[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x126ca0]

goroutine 7 [running]:
testing.tRunner.func1.2({0x15b980, 0x2c8d50})
	/usr/local/go/src/testing/testing.go:1974 +0x1a0
testing.tRunner.func1()
	/usr/local/go/src/testing/testing.go:1977 +0x318
panic({0x15b980?, 0x2c8d50?})
	/usr/local/go/src/runtime/panic.go:860 +0x12c
github.com/1260124186-cc/shipment-batch-cli/internal/domain.TestNewManifestUsesReceivingDeskForMissingContact(0x3fb889b7e248)
	/app/internal/domain/manifest_test.go:15 +0x140
testing.tRunner(0x3fb889b7e248, 0x194460)
	/usr/local/go/src/testing/testing.go:2036 +0xc4
created by testing.(*T).Run in goroutine 1
	/usr/local/go/src/testing/testing.go:2101 +0x3a8
FAIL	github.com/1260124186-cc/shipment-batch-cli/internal/domain	0.007s
--- FAIL: TestRenderReportKeepsTheStoredContactSnapshot (0.00s)
    report_test.go:58: report = "dispatches=1\nS-210 route=YOKOHAMA-STANDARD contact=Changed after planning items=1\n"
--- FAIL: TestRenderReportDoesNotShareContactsWithReturnedManifests (0.00s)
    report_test.go:86: report = "dispatches=1\nS-211 route=YOKOHAMA-STANDARD contact=Changed returned manifest items=1\n"
FAIL
FAIL	github.com/1260124186-cc/shipment-batch-cli/internal/service	0.005s
FAIL
```

## 期望行为

同一份输入应完成发运报表生成。缺省收货联系人应显示稳定的默认名称；在清单生成后，调用方再修改联系人名称不应改变此前已保存并重新读取的报表内容。
