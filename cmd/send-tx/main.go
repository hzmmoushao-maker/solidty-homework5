// send-tx：任务 1 — 在 Sepolia 上发送一笔简单的 ETH 转账交易。
//
// 用法：
//
//	go run ./cmd/send-tx                      # 从 .env 读 TO_ADDRESS，默认转 0.001 ETH
//	go run ./cmd/send-tx 0.01                 # 指定金额（ETH）
//	go run ./cmd/send-tx 0.01 0xAbC...        # 指定金额和接收方
//
// 流程：连接并校验 chain ID → 由私钥推导发送方 → 构造 EIP-1559 交易 →
// 本地签名 → 广播 → 等待收据并检查 status → 输出交易哈希与详情。
package main

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"homework5/internal/setup"
)

func main() {
	setup.LoadEnv()
	client := setup.Connect()
	defer client.Close()

	key := setup.PrivateKey()
	from := setup.SenderAddress(key)

	// 解析参数：金额与接收方。
	amountStr := "0.001"
	toStr := os.Getenv("TO_ADDRESS")
	if len(os.Args) >= 2 {
		amountStr = os.Args[1]
	}
	if len(os.Args) >= 3 {
		toStr = os.Args[2]
	}

	value, err := setup.EthToWei(amountStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：%v\n", err)
		os.Exit(1)
	}

	if toStr == "" || toStr == "0x_the_recipient_address_here" {
		fmt.Fprintln(os.Stderr, "错误：未配置接收方地址。")
		fmt.Fprintln(os.Stderr, "在 .env 中设置 TO_ADDRESS，或运行：go run ./cmd/send-tx <金额> <接收方地址>")
		os.Exit(1)
	}
	if !common.IsHexAddress(toStr) {
		fmt.Fprintf(os.Stderr, "错误：接收方地址不合法：%s\n", toStr)
		os.Exit(1)
	}
	to := common.HexToAddress(toStr)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	// 余额检查：不足时提前给出清晰提示（而不是等待上链超时）。
	if balance, err := client.BalanceAt(ctx, from, nil); err == nil {
		needed := new(big.Int).Add(value, big.NewInt(100000000000000)) // 粗略预留 1e14 wei gas
		if balance.Cmp(needed) < 0 {
			fmt.Fprintf(os.Stderr, "错误：余额不足。当前 %s ETH，需要约 %s ETH（含 gas）。\n",
				setup.WeiToEth(balance), setup.WeiToEth(needed))
			os.Exit(1)
		}
	}

	fmt.Printf("发送方 : %s\n接收方 : %s\n金额   : %s ETH\n", from.Hex(), to.Hex(), amountStr)

	// 构造 EIP-1559 动态费用交易（沿用 setup.NewTransactor 的费用策略）。
	opts := setup.NewTransactor(ctx, client, key)

	gasLimit := uint64(21000) // 普通 ETH 转账固定 21000
	tx := types.NewTx(&types.DynamicFeeTx{
		ChainID:   big.NewInt(int64(setup.SepoliaChainID)),
		Nonce:     opts.Nonce.Uint64(),
		GasTipCap: opts.GasTipCap,
		GasFeeCap: opts.GasFeeCap,
		Gas:       gasLimit,
		To:        &to,
		Value:     value,
		Data:      nil,
	})

	// 本地签名（EIP-155 规则，chain ID 参与签名防重放）。
	signedTx, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(int64(setup.SepoliaChainID))), key)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：签名失败：%v\n", err)
		os.Exit(1)
	}

	// 广播。
	if err := client.SendTransaction(ctx, signedTx); err != nil {
		fmt.Fprintf(os.Stderr, "错误：广播交易失败：%v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n✅ 交易已广播\n交易哈希: %s\n", signedTx.Hash().Hex())
	fmt.Printf("Sepolia Etherscan: https://sepolia.etherscan.io/tx/%s\n", signedTx.Hash().Hex())

	// 等待上链并验证 status（拿到 hash 不算成功）。
	receipt := setup.WaitReceipt(ctx, client, signedTx)
	fmt.Printf("\n🎉 交易已上链\n区块: #%d  status: %d（1=成功）  gas used: %d\n",
		receipt.BlockNumber, receipt.Status, receipt.GasUsed)
	fmt.Printf("有效 gas 价格: %s wei\n", receipt.EffectiveGasPrice)
}
