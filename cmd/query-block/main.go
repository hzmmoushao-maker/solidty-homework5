// query-block：任务 1 — 查询 Sepolia 区块信息。
//
// 用法：
//
//	go run ./cmd/query-block            # 查询最新区块
//	go run ./cmd/query-block 7000000    # 查询指定高度区块
//	go run ./cmd/query-block latest
//
// 输出区块哈希、父哈希、时间戳、交易数量、矿工（coinbase）、难度、Gas 限制等。
package main

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"homework5/internal/setup"
)

func main() {
	setup.LoadEnv()
	client := setup.Connect()
	defer client.Close()

	var (
		number *big.Int
		label  string
	)
	switch len(os.Args) {
	case 1:
		number = nil // nil = latest
		label = "最新区块"
	case 2:
		arg := os.Args[1]
		if arg == "latest" || arg == "pending" {
			label = arg
			if arg == "latest" {
				number = nil
			} else {
				number = big.NewInt(-1) // rpc.PendingBlockNumber
			}
		} else {
			n, err := strconv.ParseUint(arg, 10, 64)
			if err != nil {
				fmt.Fprintf(os.Stderr, "用法：%s [区块号|latest|pending]\n", os.Args[0])
				os.Exit(1)
			}
			number = new(big.Int).SetUint64(n)
			label = fmt.Sprintf("区块 #%d", n)
		}
	default:
		fmt.Fprintf(os.Stderr, "用法：%s [区块号|latest|pending]\n", os.Args[0])
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	header, err := client.HeaderByNumber(ctx, number)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：查询区块头失败：%v\n", err)
		os.Exit(1)
	}

	// HeaderByNumber 只返回区块头；再取完整区块以获得交易列表。
	block, err := client.BlockByNumber(ctx, number)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：查询完整区块失败：%v\n", err)
		os.Exit(1)
	}

	fmt.Printf("=== Sepolia %s ===\n", label)
	fmt.Printf("区块高度     : %s\n", header.Number)
	fmt.Printf("区块哈希     : %s\n", header.Hash().Hex())
	fmt.Printf("父区块哈希   : %s\n", header.ParentHash.Hex())
	fmt.Printf("状态根       : %s\n", header.Root.Hex())
	fmt.Printf("交易根       : %s\n", header.TxHash.Hex())
	fmt.Printf("时间戳       : %d（%s）\n",
		header.Time, time.Unix(int64(header.Time), 0).UTC().Format("2006-01-02 15:04:05 UTC"))
	fmt.Printf("交易数量     : %d\n", block.Transactions().Len())
	fmt.Printf("出块者       : %s\n", header.Coinbase.Hex())
	fmt.Printf("Gas 限制     : %d\n", header.GasLimit)
	fmt.Printf("Gas 已使用   : %d（%.2f%%）\n", header.GasUsed,
		float64(header.GasUsed)/float64(header.GasLimit)*100)
	baseFeeGwei, _ := new(big.Float).Quo(new(big.Float).SetInt(header.BaseFee), big.NewFloat(1e9)).Float64()
	fmt.Printf("Base Fee     : %s wei（≈%.4f gwei）\n", header.BaseFee.String(), baseFeeGwei)
	fmt.Printf("难度         : %s\n", header.Difficulty.String())
	fmt.Printf("Nonce        : %s\n", fmt.Sprintf("%#x", header.Nonce))
	fmt.Printf("叔块哈希     : %s\n", header.UncleHash.Hex())

	if block.Transactions().Len() > 0 {
		fmt.Println("\n--- 最多展示前 5 笔交易 ---")
		signer := types.LatestSignerForChainID(big.NewInt(int64(setup.SepoliaChainID)))
		for i, tx := range block.Transactions() {
			if i >= 5 {
				fmt.Printf("...（其余 %d 笔略）\n", block.Transactions().Len()-5)
				break
			}
			sender, err := types.Sender(signer, tx)
			if err != nil {
				sender = common.Address{}
			}
			to := "<合约创建>"
			if tx.To() != nil {
				to = tx.To().Hex()
			}
			valueEth, _ := new(big.Float).Quo(new(big.Float).SetInt(tx.Value()), big.NewFloat(1e18)).Float64()
			fmt.Printf("[%d] %s\n    发送方: %s → 接收方: %s\n    金额: %.6f ETH, gas: %d, nonce: %d\n",
				i, tx.Hash().Hex(), sender.Hex(), to, valueEth, tx.Gas(), tx.Nonce())
		}
	}
}
