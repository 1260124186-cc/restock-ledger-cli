# 补货台账 CLI 的 Docker 说明

本项目将门店提交的补货申请 CSV 转为按优先级排序的待补货台账，帮助采购人员快速识别各 SKU 的缺口。项目没有外部网络或数据库依赖，输入和输出均为本地 CSV 或标准输出。

在仓库根目录执行：

```sh
go build ./...
go run ./cmd/restock-ledger -input testdata/replenishment.csv
go test ./...
```

`go.mod` 固定 Go `1.26.2`，`benzhi.Dockerfile` 使用相同版本的官方 Go Alpine 镜像，并通过 `GOTOOLCHAIN=local` 禁止容器在构建时自动切换工具链。镜像始终在容器内从源码执行 `go mod download` 和 `go build ./...`，不会复制宿主机二进制。

标准双架构验收命令如下：

```sh
./build_benzhi_docker.sh linux/amd64
./build_benzhi_docker.sh linux/arm64
```

脚本会构建指定平台的 `restock-ledger-cli:benzhi` 镜像、启动一个保持运行的容器、在容器内执行 `go build ./...`，再使用 `testdata/replenishment.csv` 启动 CLI。所有命令以退出码 `0` 为通过标准；CLI 正常启动后应输出 SKU、待补数量和优先级三列。

也可手工逐步执行：

```sh
docker buildx build --platform linux/amd64 --load -f benzhi.Dockerfile -t restock-ledger-cli:benzhi .
docker run -d --name restock-ledger-amd64 --platform linux/amd64 restock-ledger-cli:benzhi
docker exec restock-ledger-amd64 go build ./...
docker exec restock-ledger-amd64 go test ./...
docker exec restock-ledger-amd64 go run ./cmd/restock-ledger -input testdata/replenishment.csv
docker rm -f restock-ledger-amd64
```

将上面的 `linux/amd64` 和容器名替换为 `linux/arm64` 与 `restock-ledger-arm64`，即可完成 arm64 的同样验收。`go build`、测试和项目启动均成功，且 CLI 输出实际台账，即表示该平台通过。
