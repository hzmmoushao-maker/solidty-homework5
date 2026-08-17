// interact-counter：任务 2 — 用 abigen 绑定与已部署的 Counter 合约交互。
//
// 用法：
//
//	go run ./cmd/interact-counter           # 读取当前 count
//	go run ./cmd/interact-counter inc       # 调用 increment() 并等待上链
//	go run ./cmd/interact-counter dec       # 调用 decrement()
//	go run ./cmd/interact-counter inc 3     # 连续 increment 3 次
//
// 合约地址从 .env 的 COUNTER_ADDRESS 读取（由 deploy-counter 输出）。
package main

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"homework5/contracts"
	"homework5/internal/setup"
)

func main() {
	setup.LoadEnv()
	client := setup.Connect()
	defer client.Close()

	addrStr := os.Getenv("COUNTER_ADDRESS")
	if addrStr == "" {
		fmt.Fprintln(os.Stderr, "错误：未配置 COUNTER_ADDRESS。")
		fmt.Fprintln(os.Stderr, "先运行 go run ./cmd/deploy-counter 部署合约，再把输出的合约地址填入 .env 的 COUNTER_ADDRESS。")
		os.Exit(1)
	}
	if !common.IsHexAddress(addrStr) {
		fmt.Fprintf(os.Stderr, "错误：COUNTER_ADDRESS 不是合法地址：%s\n", addrStr)
		os.Exit(1)
	}
	address := common.HexToAddress(addrStr)

	// 部署前检查（client-boundary MUST）：目标地址上必须有合约代码，
	// 否则对 EOA 调用 increment 会静默成功但不改任何状态。
	code, err := client.CodeAt(context.Background(), address, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：读取合约代码失败：%v\n", err)
		os.Exit(1)
	}
	if len(code) == 0 {
		fmt.Fprintf(os.Stderr, "错误：地址 %s 上没有合约代码。请确认 COUNTER_ADDRESS 是否为已部署的 Counter。\n", address.Hex())
		os.Exit(1)
	}

	// NewCounter 由 abigen 生成：绑定到指定地址的合约实例。
	instance, err := contracts.NewCounter(address, client)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：构造合约绑定失败：%v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	// 读取当前值（只读 call，不上链、不花 gas）。
	before, err := instance.Count(&bind.CallOpts{Context: ctx})
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：读取 count 失败：%v\n", err)
		os.Exit(1)
	}
	fmt.Printf("合约地址: %s\n当前 count = %s\n", address.Hex(), before)

	if len(os.Args) < 2 {
		return // 只读模式
	}

	op := os.Args[1]
	times := 1
	if len(os.Args) >= 3 {
		n, err := strconv.Atoi(os.Args[2])
		if err != nil || n < 1 || n > 50 {
			fmt.Fprintln(os.Stderr, "错误：次数必须是 1~50 的整数。")
			os.Exit(1)
		}
		times = n
	}

	key := setup.PrivateKey()

	switch op {
	case "inc":
		for i := 0; i < times; i++ {
			fmt.Printf("\n[%d/%d] 调用 increment() ...\n", i+1, times)
			// 每笔交易需要新的 nonce；重新构造 transactor。
			opts := setup.NewTransactor(ctx, client, key)
			tx, err := instance.Increment(opts)
			if err != nil {
				fmt.Fprintf(os.Stderr, "错误：发送 increment 失败：%v\n", err)
				os.Exit(1)
			}
			fmt.Printf("交易哈希: %s\n", tx.Hash().Hex())
			receipt := setup.WaitReceipt(ctx, client, tx)
			fmt.Printf("已上链: 区块 #%d, gas used: %d\n", receipt.BlockNumber, receipt.GasUsed)
		}
	case "dec":
		for i := 0; i < times; i++ {
			fmt.Printf("\n[%d/%d] 调用 decrement() ...\n", i+1, times)
			opts := setup.NewTransactor(ctx, client, key)
			tx, err := instance.Decrement(opts)
			if err != nil {
				fmt.Fprintf(os.Stderr, "错误：发送 decrement 失败：%v\n", err)
				os.Exit(1)
			}
			fmt.Printf("交易哈希: %s\n", tx.Hash().Hex())
			receipt := setup.WaitReceipt(ctx, client, tx)
			fmt.Printf("已上链: 区块 #%d, gas used: %d\n", receipt.BlockNumber, receipt.GasUsed)
		}
	default:
		fmt.Fprintf(os.Stderr, "未知操作：%q（可用：inc / dec）\n", op)
		os.Exit(1)
	}

	after, err := instance.Count(&bind.CallOpts{Context: ctx})
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：读取 count 失败：%v\n", err)
		os.Exit(1)
	}
	fmt.Printf("\n调用后 count = %s（调用前 %s，期望 %s）%s\n",
		after, before, new(big.Int).Add(before, big.NewInt(int64(times))), successMark(after, before, op, times))
}

func successMark(after, before *big.Int, op string, times int) string {
	var diff *big.Int
	if op == "inc" {
		diff = new(big.Int).Sub(after, before)
	} else {
		diff = new(big.Int).Sub(before, after)
	}
	if diff.Cmp(big.NewInt(int64(times))) == 0 {
		return "✓"
	}
	return "✗（与期望不符，可能有他人同时调用）"
}
