# 修复前故障复现（Docker）

## 项目与标准命令

补货台账 CLI 将门店补货申请 CSV 转换为按优先级排列的待补货台账，供采购人员查看每个 SKU 的待补数量。在修复前的基线版本仓库根目录执行：

```sh
go build ./...
go run ./cmd/restock-ledger -input testdata/replenishment.csv
go test ./...
```

其中 `go build ./...` 和使用 `testdata/replenishment.csv` 启动 CLI 可以成功；`go test ./...` 会因分批 SKU 的汇总行为失败。

## 环境构建与编译

基线版本已实际执行以下命令。两个平台的镜像构建和容器内 `go build ./...` 均成功：

```sh
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t restock-ledger-cli:bug002-base-amd64 .
docker run --rm --platform linux/amd64 restock-ledger-cli:bug002-base-amd64 go build ./...
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t restock-ledger-cli:bug002-base-arm64 .
docker run --rm --platform linux/arm64 restock-ledger-cli:bug002-base-arm64 go build ./...
```

## 故障触发步骤

在修复前的基线版本仓库根目录，先构建目标镜像，再运行针对分批 SKU 汇总行为的测试：

```sh
docker buildx build --platform linux/arm64 --load -f benzhi.Dockerfile -t restock-ledger-cli:bug002-base .
docker run --rm restock-ledger-cli:bug002-base go test ./internal/domain ./internal/service
```

该命令连续执行 20 次均以退出码 `1` 失败。

## 实际错误输出

```text
--- FAIL: TestConsolidateDoesNotMutateLoadedRequests (0.00s)
    request_test.go:39: Consolidate() mutated input: got []domain.Request{domain.Request{SKU:"A-1", Requested:10, Reserved:2, Priority:"high"}, domain.Request{SKU:"A-1", Requested:6, Reserved:1, Priority:"high"}}, want []domain.Request{domain.Request{SKU:"A-1", Requested:4, Reserved:1, Priority:"normal"}, domain.Request{SKU:"A-1", Requested:6, Reserved:1, Priority:"high"}}
FAIL
FAIL	github.com/1260124186-cc/restock-ledger-cli/internal/domain	0.002s
--- FAIL: TestLedgerGenerateCombinesSplitSKUs (0.00s)
    ledger_test.go:52: report = "A-1\t8\thigh\nA-1\t5\thigh\n", want "A-1\t8\thigh\n"
FAIL
FAIL	github.com/1260124186-cc/restock-ledger-cli/internal/service	0.004s
FAIL
```

命令退出码：`1`。

## 期望行为

同一 SKU 的多条分批申请应在台账中合并为一条记录，待补数量应基于所有批次的申请数和已预留数计算。生成台账后，原始申请数据仍应保留各批次提交时的数量，供后续复核使用。
