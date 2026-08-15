# 修复前故障复现（Docker）

## 项目与标准命令

补货台账 CLI 会将门店提交的补货申请 CSV 转换为按优先级排列的待补货台账，供采购人员查看 SKU 的待补数量。请在仓库根目录执行：

```sh
go build ./...
go run ./cmd/restock-ledger -input testdata/replenishment.csv
go test ./...
```

本题不是构建失败问题。修复前 `go build ./...` 和正常输入的 CLI 启动均可成功，故障通过下方的导出错误处理测试稳定触发。

## 环境构建与编译

在仓库根目录实际执行以下命令构建两个平台镜像：

```sh
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t restock-ledger-cli:bug-005-base-amd64 .
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t restock-ledger-cli:bug-005-base-arm64 .
```

两个平台镜像均构建成功。随后实际执行：

```sh
docker run --rm --platform linux/amd64 restock-ledger-cli:bug-005-base-amd64 go build ./...
docker run --rm --platform linux/arm64 restock-ledger-cli:bug-005-base-arm64 go build ./...
```

两个容器内的 `go build ./...` 均成功。

## 故障触发步骤

在仓库根目录执行以下 Docker 命令：

```sh
docker run --rm --platform linux/amd64 restock-ledger-cli:bug-005-base-amd64 go test ./internal/store ./internal/service
```

该命令在基线状态连续执行 20 次均失败。

## 实际错误输出

```text
--- FAIL: TestWriteReportReturnsCloseError (0.00s)
    report_test.go:32: WriteReport() error = nil, want close error
FAIL
FAIL	github.com/1260124186-cc/restock-ledger-cli/internal/store	0.038s
--- FAIL: TestLedgerExportReturnsStoreError (0.00s)
    ledger_test.go:45: Export() error = nil, want output error
FAIL
FAIL	github.com/1260124186-cc/restock-ledger-cli/internal/service	0.037s
FAIL

退出状态：1
```

## 期望行为

当输出目标不可写，或报表在写入、刷新、收尾保存阶段无法完整落盘时，CLI 应向使用者返回失败并以非零状态退出，不应继续显示成功的台账结果。正确行为下，已生成的报表文件应完整可用；无法可靠保存时不应让采购人员误以为报表已落盘。
