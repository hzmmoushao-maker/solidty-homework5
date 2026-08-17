// deploy-counter：任务 2 — 用 abigen 生成的绑定在 Sepolia 部署 Counter 合约。
//
// 用法：
//
//	go run ./cmd/deploy-counter            # 初始值 0
//	go run ./cmd/deploy-counter 42         # 指定初始计数值
//
// 部署完成后把合约地址打印出来，并提示回填 .env 的 COUNTER_ADDRESS。
package main

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"time"

	"homework5/contracts"
	"homework5/internal/setup"
)

func main() {
	setup.LoadEnv()
	client := setup.Connect()
	defer client.Close()

	key := setup.PrivateKey()
	from := setup.SenderAddress(key)

	initialCount := uint64(0)
	if len(os.Args) >= 2 {
		n, err := strconv.ParseUint(os.Args[1], 10, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "用法：%s [初始计数值]\n", os.Args[0])
			os.Exit(1)
		}
		initialCount = n
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	opts := setup.NewTransactor(ctx, client, key)
	fmt.Printf("部署 Counter(initialCount=%d)\n部署者: %s\n", initialCount, from.Hex())

	// DeployCounter 由 abigen 生成：发送部署交易、等待收据、返回绑定实例。
	address, tx, instance, err := contracts.DeployCounter(opts, client, new(big.Int).SetUint64(initialCount))
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：部署失败：%v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n✅ 部署交易已发送\n交易哈希: %s\n", tx.Hash().Hex())
	fmt.Printf("Sepolia Etherscan: https://sepolia.etherscan.io/tx/%s\n", tx.Hash().Hex())

	receipt := setup.WaitReceipt(ctx, client, tx)
	fmt.Printf("\n🎉 部署完成\n合约地址: %s\n区块: #%d  gas used: %d\n",
		address.Hex(), receipt.BlockNumber, receipt.GasUsed)

	// 部署后状态验证（ENG-12）：确认初始 count 与构造参数一致。
	count, err := instance.Count(nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "警告：读取初始 count 失败：%v\n", err)
		os.Exit(1)
	}
	fmt.Printf("部署后验证: count = %s（期望 %d）%s\n",
		count, initialCount, map[bool]string{true: "✓", false: "✗ 不一致！"}[count.Uint64() == initialCount])

	fmt.Println("\n下一步：把合约地址填入 .env 的 COUNTER_ADDRESS，然后运行 go run ./cmd/interact-counter")
}
