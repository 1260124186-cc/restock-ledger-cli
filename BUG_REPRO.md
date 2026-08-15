# 修复前故障复现（Docker）

## 项目与标准命令

本项目将门店提交的补货申请 CSV 转换为按优先级排序的待补货台账，供采购人员查看各 SKU 的待补数量。仓库根目录的标准命令为：

```sh
go build ./...
go run ./cmd/restock-ledger -input testdata/replenishment.csv
go test ./...
```

## 环境构建与编译

已实际执行以下 linux/amd64 命令，镜像构建与容器内编译均成功：

```sh
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t restock-ledger-cli:benzhi .
docker run --rm --platform linux/amd64 restock-ledger-cli:benzhi go build ./...
```

已实际执行以下 linux/arm64 镜像构建命令，并通过项目标准 Docker 脚本完成容器启动、容器内 `go build ./...` 和 CLI 启动，均成功：

```sh
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t restock-ledger-cli:benzhi .
./build_benzhi_docker.sh linux/arm64
```

## 故障触发步骤

在仓库根目录执行：

```sh
go test -count=1 ./internal/store ./internal/service
```

## 实际错误输出

```text
--- FAIL: TestCSVStoreStopsWhenContextIsCancelled (0.00s)
    csv_test.go:45: Load() error = <nil>, want context.Canceled
FAIL
FAIL	github.com/1260124186-cc/restock-ledger-cli/internal/store	0.733s
--- FAIL: TestLedgerGeneratePassesCallerContextToStore (0.00s)
    ledger_test.go:57: Generate() error = replenishment input has no request rows, want context.Canceled
FAIL
FAIL	github.com/1260124186-cc/restock-ledger-cli/internal/service	1.399s
FAIL
```

命令退出状态为 `1`。

## 期望行为

调用方取消处理或达到超时时，补货台账处理应及时停止并返回取消或超时错误，不应继续读取输入后返回台账结果。未取消的正常 CSV 输入仍应正常生成台账。
