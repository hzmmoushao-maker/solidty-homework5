# 作业 5 常用命令。make <target> 即可。
ABIGEN ?= $(HOME)/go/bin/abigen

.PHONY: build test artifacts bindings e2e all clean

## 编译合约并运行 Foundry 测试
test:
	forge test

## Go 单元测试
gotest:
	go test ./...

## 端到端测试：本地 anvil 链（chain ID 11155111）跑通全部 4 个程序。
## 不需要 Infura Key / 测试币，可重复运行。
e2e:
	./scripts/e2e.sh

## 从 forge 输出提取 ABI 与字节码到 artifacts/
artifacts:
	forge inspect --json Counter abi > artifacts/Counter.abi
	forge inspect Counter bytecode | tr -d '\n' > artifacts/Counter.bin

## 用 abigen 重新生成 Go 绑定（contracts/counter.go）
bindings: artifacts
	$(ABIGEN) --abi artifacts/Counter.abi --bin artifacts/Counter.bin \
		--pkg contracts --type Counter --out contracts/counter.go

## 编译全部 Go 程序
build:
	go build ./...

## 一键：合约测试 + 提取 artifacts + 生成绑定 + 编译 Go
all: test bindings build
	@echo "全部完成。"

clean:
	forge clean
	rm -rf out cache
