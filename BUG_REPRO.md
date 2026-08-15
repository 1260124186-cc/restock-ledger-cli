# 修复前故障复现（Docker）

## 项目与标准命令

本项目将门店提交的补货申请 CSV 转为按优先级排序的待补货台账，供采购人员查看各 SKU 的待补数量和优先级。在仓库根目录可执行：

```sh
go build ./...
go run ./cmd/restock-ledger -input testdata/replenishment.csv
go test ./...
```

修复前，构建和示例 CSV 的 CLI 启动可完成；包含季节标记 SKU 默认处理场景的测试会失败。

## 环境构建与编译

已实际执行以下 linux/amd64 命令：

```sh
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t restock-ledger-cli:bug-004-regression-amd64 .
docker run --rm --platform linux/amd64 restock-ledger-cli:bug-004-regression-amd64 go build ./...
```

已实际执行以下 linux/arm64 命令：

```sh
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t restock-ledger-cli:bug-004-regression-arm64 .
docker run --rm --platform linux/arm64 restock-ledger-cli:bug-004-regression-arm64 go build ./...
```

两个平台的镜像构建和容器内编译均成功；故障由下一节命令触发。

## 故障触发步骤

在仓库根目录先按上一节构建 linux/arm64 镜像，然后执行：

```sh
docker run --rm --platform linux/arm64 restock-ledger-cli:bug-004-regression-arm64 env GOTRACEBACK=none go test ./internal/domain ./internal/service
```

## 实际错误输出

```text
--- FAIL: TestNewReportWithNilPolicyUsesRequestPriority (0.00s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered, repanicked]
[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x12767c]
FAIL	github.com/1260124186-cc/restock-ledger-cli/internal/domain	0.045s
--- FAIL: TestLedgerGenerateUsesDefaultPriorityPolicy (0.00s)
panic: runtime error: invalid memory address or nil pointer dereference [recovered, repanicked]
[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x12774c]
FAIL	github.com/1260124186-cc/restock-ledger-cli/internal/service	0.011s
FAIL
```

退出状态为 `1`。

## 期望行为

带季节标记的 SKU 在未显式提供优先级策略时，也应稳定生成台账；默认优先级规则应体现在输出中，进程不应异常退出。
