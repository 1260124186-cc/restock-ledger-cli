# 修复前故障复现（Docker）

## 项目与标准命令

本项目将门店提交的补货申请 CSV 转换为按优先级排序的待补货台账，供采购人员查看各 SKU 的待补数量。仓库根目录的标准命令如下：

```sh
go build ./...
go run ./cmd/restock-ledger -input testdata/replenishment.csv
go test ./...
```

## 环境构建与编译

已在以下两个平台完成镜像构建，并在容器内执行 `go build ./...` 成功：

```sh
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t restock-ledger-cli:bug-003-repro-amd64 .
docker run --rm --platform linux/amd64 restock-ledger-cli:bug-003-repro-amd64 go build ./...
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t restock-ledger-cli:bug-003-repro-arm64 .
docker run --rm --platform linux/arm64 restock-ledger-cli:bug-003-repro-arm64 go build ./...
```

两个平台的镜像构建和容器内编译均成功，目标故障在下节命令中触发。

## 故障触发步骤

在仓库根目录先按上节命令构建 `linux/arm64` 镜像，再执行：

```sh
docker run --rm --platform linux/arm64 restock-ledger-cli:bug-003-repro-arm64 go test ./internal/store ./internal/service
```

## 实际错误输出

```text
--- FAIL: TestCSVStoreRejectsMalformedRequestRows (0.00s)
    csv_test.go:44: Load() error = nil, want malformed-row error
FAIL
FAIL	github.com/1260124186-cc/restock-ledger-cli/internal/store	0.003s
--- FAIL: TestLedgerGenerateWrapsLoadError (0.00s)
    ledger_test.go:37: Generate() error = nil
FAIL
FAIL	github.com/1260124186-cc/restock-ledger-cli/internal/service	0.002s
FAIL
```

命令退出状态：1。

## 期望行为

当补货 CSV 的数量格式不合法时，命令应以非零状态结束并向采购人员明确报告导入失败，不应返回遗漏该行的台账。对于其他无法读取或解析输入的情况，也应返回可观察的失败结果，而不是显示为空台账或成功完成。
