# 作业 5：区块链读写 + 合约代码生成（Sepolia + Go）

用 Go（go-ethereum）完成两个任务：
1. **任务 1 区块链读写**：查询 Sepolia 区块信息、发送一笔签名转账交易。
2. **任务 2 合约代码生成**：Solidity 计数器合约 → abigen 生成 Go 绑定 → 部署并调用。

## 项目结构

```
.
├── contracts/
│   ├── Counter.sol        # 任务 2 的计数器合约
│   └── counter.go         # abigen 自动生成（勿手改）
├── test/
│   └── Counter.t.sol      # 合约单元测试（forge test）
├── artifacts/
│   ├── Counter.abi        # forge inspect 提取的 ABI（JSON）
│   └── Counter.bin        # 部署字节码（hex）
├── cmd/
│   ├── query-block/       # 任务 1：查区块
│   ├── send-tx/           # 任务 1：转账
│   ├── deploy-counter/    # 任务 2：部署合约
│   └── interact-counter/  # 任务 2：increment / 读取 count
├── internal/setup/        # 公共辅助：连接、chain ID 校验、签名器、等待收据
├── foundry.toml           # solc 0.8.30, optimizer 200 runs
├── Makefile               # make test / bindings / build
└── .env.example           # 复制为 .env 填入你的配置
```

## 0. 环境准备

### 工具版本

| 工具 | 版本 | 安装 |
|---|---|---|
| Go | 1.26.4 | `brew install go` |
| Foundry (forge) | 1.7.1 | `curl -L https://foundry.paradigm.xyz \| bash && foundryup` |
| go-ethereum | v1.17.5 | `go get github.com/ethereum/go-ethereum@v1.17.5` |
| abigen | v1.17.5 | `go install github.com/ethereum/go-ethereum/cmd/abigen@v1.17.5` |

> abigen 与 go.mod 中 go-ethereum 保持同一版本，避免生成的绑定与库 API 不匹配。

### Infura API Key（任务 1&2 都需要）

1. 在 <https://infura.io> 注册（免费层即可）。
2. 控制台 → **Create New Project** → 项目类型选 **Web3 API**。
3. 项目设置页选择网络 **Sepolia**，复制 **API Key**（注意是 API KEY，不是 PROJECT ID 时以控制台实际字段为准，端点形如 `https://sepolia.infura.io/v3/<API_KEY>`）。
4. 复制 `.env.example` 为 `.env`，填入：
   ```bash
   INFURA_API_KEY=你的key
   ```

### 测试账户与测试币

1. 专门为作业新建一个钱包账户（不要用存有真实资产的钱包）。
2. 导出私钥填入 `.env` 的 `PRIVATE_KEY`（MetaMask：账户详情 → 导出私钥；或 `cast wallet new` 生成）。
3. 领取 Sepolia 测试币（各有每日限额，可多试几个）：
   - <https://sepoliafaucet.com>
   - <https://www.alchemy.com/faucets/ethereum-sepolia>
   - <https://faucet.quicknode.com/ethereum/sepolia>
4. 在 `.env` 的 `TO_ADDRESS` 填接收方地址（可以是你自己的另一个测试地址）。

## 1. 任务 1：区块链读写

### 1.1 查询区块

```bash
go run ./cmd/query-block            # 最新区块
go run ./cmd/query-block 8000000    # 指定高度
```

输出示例（字段以实际运行为准）：

```
=== Sepolia 区块 #8000000 ===
区块高度     : 8000000
区块哈希     : 0x…
时间戳       : 1712345678（2024-04-05 12:34:56 UTC）
交易数量     : 123
…
```

程序读取 `HeaderByNumber` + `BlockByNumber`，打印哈希、父哈希、时间戳、交易数、gas、base fee，并列出最多前 5 笔交易的发送方/接收方/金额。

### 1.2 发送转账交易

```bash
go run ./cmd/send-tx                      # 给 .env 的 TO_ADDRESS 转 0.001 ETH
go run ./cmd/send-tx 0.01                 # 指定金额
go run ./cmd/send-tx 0.01 0xAbC...        # 指定金额和接收方
```

流程（对应作业要求的“构造 → 签名 → 发送 → 输出哈希”）：

1. 连接 Infura 并**校验 chain ID == 11155111**（不是 Sepolia 直接拒绝）。
2. 由 `PRIVATE_KEY` 推导发送方地址，检查余额是否足够。
3. 构造 EIP-1559 动态费用交易（`types.DynamicFeeTx`）：nonce、gas tip、max fee。
4. 用 `types.SignTx` 本地签名（EIP-155，chain ID 参与签名防重放）。
5. `SendTransaction` 广播，**立即打印交易哈希**。
6. 等待收据（`bind.WaitMined`），检查 `status == 1` 才算成功。
7. 输出区块号、gas used、effective gas price。

> “拿到 tx hash”不等于成功——程序会等到收据并验证 status，revert 会以非零退出码报错。

## 2. 任务 2：合约代码生成

### 2.1 合约与编译

`contracts/Counter.sol`（solc 0.8.30）：

```solidity
contract Counter {
    uint256 public count;
    event CounterIncremented(address indexed caller, uint256 newValue);
    function increment() external { count += 1; emit CounterIncremented(msg.sender, count); }
    …
}
```

完整源码见 `contracts/Counter.sol`（含 decrement、下溢自定义 error、NatSpec 注释）。

```bash
forge test                          # 10 个测试（含 fuzz）
make artifacts                      # 提取 ABI/字节码 → artifacts/
```

### 2.2 abigen 生成绑定

```bash
make bindings    # = abigen --abi artifacts/Counter.abi --bin artifacts/Counter.bin \
                 #     --pkg contracts --type Counter --out contracts/counter.go
```

生成的 `contracts/counter.go` 提供 `DeployCounter`、`NewCounter`、`Increment`、`Decrement`、`Count` 等方法。

### 2.3 部署

```bash
go run ./cmd/deploy-counter          # 初始值 0
go run ./cmd/deploy-counter 42       # 初始值 42
```

输出合约地址后**回填 `.env`**：`COUNTER_ADDRESS=0x…`。

### 2.4 交互

```bash
go run ./cmd/interact-counter        # 读取当前 count
go run ./cmd/interact-counter inc    # increment() ×1
go run ./cmd/interact-counter inc 3  # 连续 increment 3 次
go run ./cmd/interact-counter dec    # decrement()
```

程序会先校验目标地址上确实有合约代码（防 “对 EOA 调用静默成功”），再读 count、发交易、等收据、复读 count 并对比期望值。

## 3. 验证门禁

| 门禁 | 命令 | 状态 |
|---|---|---|
| 合约编译 | `forge build` | ✅ solc 0.8.30，0 error 0 warning |
| 合约测试 | `forge test` | ✅ 10/10 通过（含 2 fuzz × 256 runs） |
| Go 单元测试 | `go test ./...` | ✅ |
| Go 编译 | `go build ./...` | ✅ |
| Go vet | `go vet ./...` | ✅ |
| 格式化 | `gofmt -l .` | ✅ 无待格式化文件 |
| 绑定再生成 | `make bindings` | ✅ 与 `contracts/counter.go` 一致 |
| **端到端 E2E** | `make e2e`（即 `./scripts/e2e.sh`） | ✅ 18/18 通过 |

### 端到端测试说明（`scripts/e2e.sh`）

用 `anvil --chain-id 11155111` 起一条**本地链**做自动化测试——chain ID 与 Sepolia 相同（程序里的 fail-closed 校验照常生效），但交易只在本地生效：

- 不需要 Infura API Key，不需要测试币，可无限次重复跑；
- 完整跑通 4 个程序的全流程：查区块 → 转账 → 部署合约 → increment/decrement/只读；
- 每一步用 `cast` 做**独立交叉验证**（不信程序自己的输出）：交易 status、余额增量、合约代码存在、`count()` 状态值；
- 额外覆盖异常路径：连到错误 chain ID 的链时程序必须拒绝执行。

支持的 RPC 覆盖：程序优先读环境变量 `RPC_URL`，未设置时才用 Infura 的 Sepolia 端点；无论哪种来源，都会校验 chain ID == 11155111。

### 链上实测记录（Sepolia，2026-08-17）

**query-block（已完成 ✅）**

- 最新区块 #11507000（133 笔交易）、指定区块 #11500000（129 笔交易）
- 交叉验证：程序输出的区块哈希 / 交易根 / 时间戳与 `cast block` 独立查询完全一致
  - #11500000 hash `0xb04aa39a0c5487e893c30b2579b0c288f4ba5d73086eb0cb3d69a4e775e408a0`
  - 时间戳 1786869108 = 2026-08-16 08:31:48 UTC
- RPC：公共端点 `ethereum-sepolia-rpc.publicnode.com`（chain ID 校验通过 11155111）

**send-tx / deploy-counter / interact-counter（待测试币到账后执行）**

## 4. 安全说明

- **私钥只存在 `.env`**（已被 `.gitignore` 排除），程序从环境变量读取，不写死、不打印。
- 发送前强制校验 chain ID，避免误连其他网络。
- 金额用 `big.Int`/`big.Float` 精确换算，无浮点直接参与链上数值。
- 所有交易等待收据并验证 status；revert 视为失败退出。
- 合约是教学演示实现，未加权限控制（任何人可 increment），请勿用于生产。

## 5. 常见问题

- **`未配置 INFURA_API_KEY`**：确认已 `cp .env.example .env` 并填值；环境变量也可直接 `export`。
- **连接超时**：Infura 免费层有请求限额，稍后重试；确认端点是 `sepolia.infura.io`。
- **`insufficient funds`**：去水龙头领测试币；或减小转账金额（默认 0.001 ETH）。
- **交易 pending 很久**：Sepolia 偶尔拥堵，gas tip 参考了 `SuggestGasTipCap`，一般 1~2 个区块内打包。
- **nonce 冲突**：`NewTransactor` 每次调用都取 pending nonce；如果其他工具同时用同一账户发交易可能冲突，等上一笔上链即可。
