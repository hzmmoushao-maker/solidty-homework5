// Package setup 提供四个作业程序共用的连接、账户与交易构造辅助。
//
// 安全约定（client-boundary MUST）：
//   - 连接后强制校验 chain ID == Sepolia(11155111)，不匹配直接失败（fail closed）。
//   - 私钥只从环境变量 / .env 读取，永不写入源码或日志。
//   - 交易必须等待收据并检查 status，拿到 tx hash 不算成功。
package setup

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
)

// SepoliaChainID 是 Sepolia 测试网的链 ID（EIP-155 签名也依赖它）。
const SepoliaChainID uint64 = 11155111

// ethToWeiScale 是 1 ETH 对应的 wei 数（10^18）。
var ethToWeiScale = new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)

// LoadEnv 加载项目根目录的 .env（不存在时静默跳过，变量可来自真实环境）。
func LoadEnv() {
	_ = godotenv.Load() // 文件缺失不是错误；关键变量在下面各自 Must* 中校验
}

// RPCURL 返回 RPC 端点。优先读环境变量 RPC_URL（本地 anvil / 自定义端点 /
// 自动化测试用），否则回落到 Infura 的 Sepolia 端点。
// 无论哪种来源，Connect 都会强制校验 chain ID == Sepolia(11155111)，不会发错链。
func RPCURL() string {
	if u := strings.TrimSpace(os.Getenv("RPC_URL")); u != "" {
		return u
	}
	key := os.Getenv("INFURA_API_KEY")
	if key == "" || strings.Contains(key, "your_infura") {
		fmt.Fprintln(os.Stderr, "错误：未配置 INFURA_API_KEY。")
		fmt.Fprintln(os.Stderr, "请复制 .env.example 为 .env，填入 Infura 项目的 API Key（选择 Sepolia 网络）。")
		os.Exit(1)
	}
	return "https://sepolia.infura.io/v3/" + strings.TrimSpace(key)
}

// Connect 连接 Sepolia 并验证 chain ID。任何一步失败都直接退出，
// 保证后续代码不会误连到其他网络。
func Connect() *ethclient.Client {
	dialCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	client, err := ethclient.DialContext(dialCtx, RPCURL())
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：无法连接 Infura 端点：%v\n", err)
		os.Exit(1)
	}

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：无法获取 chain ID：%v\n", err)
		os.Exit(1)
	}
	if chainID.Uint64() != SepoliaChainID {
		// fail closed：不是预期的网络就拒绝继续，防止签名/交易发错链。
		fmt.Fprintf(os.Stderr, "错误：RPC 返回 chain ID %s，期望 Sepolia 的 %d；拒绝继续。\n", chainID, SepoliaChainID)
		os.Exit(1)
	}
	return client
}

// PrivateKey 从环境变量读取并解析发送方私钥；缺失时给出可操作的报错。
func PrivateKey() *ecdsa.PrivateKey {
	raw := strings.TrimPrefix(strings.TrimSpace(os.Getenv("PRIVATE_KEY")), "0x")
	if raw == "" || strings.Contains(raw, "your_test_account") {
		fmt.Fprintln(os.Stderr, "错误：未配置 PRIVATE_KEY。")
		fmt.Fprintln(os.Stderr, "请复制 .env.example 为 .env，填入测试账户私钥（建议专为作业新建、无真实资产的账户）。")
		os.Exit(1)
	}
	key, err := crypto.HexToECDSA(raw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：PRIVATE_KEY 不是合法的 64 位十六进制私钥：%v\n", err)
		os.Exit(1)
	}
	return key
}

// SenderAddress 由私钥推导发送方地址。
func SenderAddress(key *ecdsa.PrivateKey) common.Address {
	return crypto.PubkeyToAddress(key.PublicKey)
}

// NewTransactor 构造一个 EIP-1559 动态费用交易的 TransactOpts：
// 自动填 nonce、gas tip、max fee（baseFee*2 + tip）和签名器。
// GasLimit 保持 0，由 go-ethereum 自动估算。
func NewTransactor(ctx context.Context, client *ethclient.Client, key *ecdsa.PrivateKey) *bind.TransactOpts {
	chainID := new(big.Int).SetUint64(SepoliaChainID)
	opts, err := bind.NewKeyedTransactorWithChainID(key, chainID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：构造签名器失败：%v\n", err)
		os.Exit(1)
	}
	opts.Context = ctx

	from := SenderAddress(key)

	nonce, err := client.PendingNonceAt(ctx, from)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：获取 nonce 失败：%v\n", err)
		os.Exit(1)
	}
	opts.Nonce = new(big.Int).SetUint64(nonce)

	tip, err := client.SuggestGasTipCap(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：获取 gas tip 失败：%v\n", err)
		os.Exit(1)
	}
	opts.GasTipCap = tip

	// max fee = 2*baseFee + tip，给 base fee 波动留出余量。
	var baseFee *big.Int
	if head, err := client.HeaderByNumber(ctx, nil); err == nil && head.BaseFee != nil {
		baseFee = head.BaseFee
	} else if price, err := client.SuggestGasPrice(ctx); err == nil {
		baseFee = price
	} else {
		fmt.Fprintf(os.Stderr, "错误：无法获取 base fee / gas price：%v\n", err)
		os.Exit(1)
	}
	opts.GasFeeCap = new(big.Int).Add(new(big.Int).Mul(baseFee, big.NewInt(2)), tip)
	return opts
}

// EthToWei 把十进制 ETH 金额字符串精确转换成 wei（big.Int），
// 避免浮点误差参与链上金额计算。
func EthToWei(s string) (*big.Int, error) {
	f, ok := new(big.Float).SetPrec(256).SetString(s)
	if !ok {
		return nil, fmt.Errorf("无效的 ETH 金额：%q", s)
	}
	if f.Sign() < 0 {
		return nil, fmt.Errorf("金额不能为负：%q", s)
	}
	wei, _ := new(big.Float).SetPrec(256).Mul(f, new(big.Float).SetInt(ethToWeiScale)).Int(nil)
	return wei, nil
}

// WeiToEth32 把 wei 转成最多 32 列十进制字符串（仅用于展示）。
func WeiToEth(wei *big.Int) string {
	if wei == nil {
		return "<nil>"
	}
	f := new(big.Float).SetPrec(256).Quo(new(big.Float).SetInt(wei), new(big.Float).SetInt(ethToWeiScale))
	return f.Text('f', 9)
}

// WaitReceipt 等待交易上链并返回收据；status != 1 视为失败。
// 这是“交易成功”的唯一判定标准，拿到 tx hash 不算。
func WaitReceipt(ctx context.Context, client bind.DeployBackend, tx *types.Transaction) *types.Receipt {
	receipt, err := bind.WaitMined(ctx, client, tx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：等待交易上链失败：%v（tx=%s）\n", err, tx.Hash().Hex())
		os.Exit(1)
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		fmt.Fprintf(os.Stderr, "错误：交易 %s 已上链但执行失败（status=%d，reverted）\n", tx.Hash().Hex(), receipt.Status)
		os.Exit(1)
	}
	return receipt
}
