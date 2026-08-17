#!/usr/bin/env bash
# e2e.sh —— 端到端自动化测试：本地 anvil 链上完整跑通全部 4 个程序。
#
# 原理：anvil --chain-id 11155111 起一条本地链（chain ID 与 Sepolia 相同，
# 程序里的 fail-closed 校验照常生效），交易只在本地生效：
#   - 不需要 Infura API Key
#   - 不需要测试币（用 anvil 自带的有钱开发账户）
#   - 可无限次重复跑，出问题不花钱
#
# 每一步用 cast 做独立交叉验证（不信程序自己的输出）。
# 任一步失败立即退出（set -e），并打印失败步骤。
#
# 用法：./scripts/e2e.sh

set -euo pipefail
cd "$(dirname "$0")/.."

# anvil 默认开发账户（仅本地测试链有效，无真实资产）。
ANVIL_PK="0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
ANVIL_RICH="0xf39fd6e51aad88f6f4ce6ab8827279cfffb92266"

PORT=8545
RPC="http://127.0.0.1:${PORT}"

PASS=0; FAIL=0
step() { printf '\n\033[1;36m== %s ==\033[0m\n' "$*"; }
ok()   { printf '\033[1;32mPASS %s\033[0m\n' "$*"; PASS=$((PASS+1)); }
bad()  { printf '\033[1;31mFAIL %s\033[0m\n' "$*"; FAIL=$((FAIL+1)); exit 1; }

# 端口占用则先清掉旧进程。
if lsof -ti :$PORT >/dev/null 2>&1; then
  echo "端口 $PORT 被占用，先结束旧进程。"
  lsof -ti :$PORT | xargs kill -9 2>/dev/null || true
  sleep 1
fi

step "启动本地 anvil 链（chain ID 11155111）"
anvil --chain-id 11155111 --port $PORT --silent &
ANVIL_PID=$!
trap 'kill $ANVIL_PID 2>/dev/null || true' EXIT

# 等 RPC 就绪。
for i in $(seq 1 30); do
  if cast chain-id --rpc-url "$RPC" 2>/dev/null | grep -q 11155111; then break; fi
  sleep 0.5
done
cast chain-id --rpc-url "$RPC" | grep -q 11155111 && ok "anvil 已就绪 (chain id 11155111)" || bad "anvil 未就绪"

# 测试环境变量（只影响当前脚本进程，不会写入任何文件）。
export RPC_URL="$RPC"
export INFURA_API_KEY=""
export PRIVATE_KEY="$ANVIL_PK"
export TO_ADDRESS="0x70997970C51812dc3A010C7d01b50e0d17dc79C8"  # anvil 第 2 个开发账户
unset COUNTER_ADDRESS 2>/dev/null || true

step "1/6 Go 单元测试"
go test ./internal/... && ok "go test 通过" || bad "go test 失败"

step "2/6 query-block：查询区块"
OUT=$(go run ./cmd/query-block) && ok "query-block 运行成功" || bad "query-block 运行失败"
echo "$OUT" | head -8
echo "$OUT" | grep -q "区块哈希" && ok "输出包含区块哈希" || bad "输出缺少区块哈希"
echo "$OUT" | grep -q "交易数量" && ok "输出包含交易数量" || bad "输出缺少交易数量"

step "3/6 send-tx：ETH 转账"
BAL_BEFORE=$(cast balance "$TO_ADDRESS" --rpc-url "$RPC")
OUT=$(go run ./cmd/send-tx 0.01) && ok "send-tx 运行成功" || bad "send-tx 运行失败"
echo "$OUT"
TX_HASH=$(echo "$OUT" | grep -oE '0x[0-9a-f]{64}' | head -1)
[ -n "$TX_HASH" ] && ok "拿到交易哈希 $TX_HASH" || bad "未拿到交易哈希"
# cast 交叉验证：交易确实上链且成功。
RECEIPT_STATUS=$(cast receipt "$TX_HASH" status --rpc-url "$RPC" 2>/dev/null || true)
if echo "$RECEIPT_STATUS" | grep -Eq "success|^true$|^1 "; then
  ok "cast 确认交易 status=1（成功）"
else
  bad "cast 验证交易失败（status=$RECEIPT_STATUS)"
fi
# 余额交叉验证：接收方余额增量 == 0.01 ETH（用 python 做大整数减法）。
BAL_AFTER=$(cast balance "$TO_ADDRESS" --rpc-url "$RPC")
DELTA=$(python3 -c "print(int('$BAL_AFTER') - int('$BAL_BEFORE'))")
EXPECTED=$(cast to-wei 0.01)
if [ "$DELTA" = "$EXPECTED" ]; then
  ok "接收方余额增量 = 0.01 ETH（转账到账）"
else
  bad "接收方余额增量异常: $DELTA（期望 $EXPECTED）"
fi

step "4/6 deploy-counter：部署合约"
OUT=$(go run ./cmd/deploy-counter 42) && ok "deploy-counter 运行成功" || bad "deploy-counter 运行失败"
echo "$OUT"
COUNTER=$(echo "$OUT" | grep -E "^合约地址" | grep -oE '0x[0-9a-fA-F]{40}')
[ -n "$COUNTER" ] && ok "合约地址 $COUNTER" || bad "未解析到合约地址"
# cast 交叉验证：地址上有代码、count() == 42。
[ "$(cast codesize "$COUNTER" --rpc-url "$RPC")" != "0" ] && ok "合约地址上有代码" || bad "地址上没有代码"
COUNT=$(cast call "$COUNTER" "count()(uint256)" --rpc-url "$RPC")
if echo "$COUNT" | grep -q "42"; then
  ok "cast 读取 count() = 42（部署后状态验证）"
else
  bad "count() != 42，实际：$COUNT"
fi

step "5/6 interact-counter：increment / decrement / 只读"
export COUNTER_ADDRESS="$COUNTER"
OUT=$(go run ./cmd/interact-counter inc) && ok "interact-counter inc 运行成功" || bad "interact-counter inc 失败"
echo "$OUT"
COUNT=$(cast call "$COUNTER" "count()(uint256)" --rpc-url "$RPC")
if echo "$COUNT" | grep -q "43"; then
  ok "cast 读取 count() = 43（increment 生效）"
else
  bad "count() != 43，实际：$COUNT"
fi
# 只读模式。
OUT=$(go run ./cmd/interact-counter)
if echo "$OUT" | grep -q "count = 43"; then
  ok "只读模式输出 count = 43"
else
  bad "只读模式输出异常：$OUT"
fi
# decrement 路径。
go run ./cmd/interact-counter dec >/dev/null
COUNT=$(cast call "$COUNTER" "count()(uint256)" --rpc-url "$RPC")
if echo "$COUNT" | grep -q "42"; then
  ok "decrement 后 count() = 42"
else
  bad "decrement 后 count 异常：$COUNT"
fi

step "6/6 异常路径：fail-closed 校验"
anvil --chain-id 31337 --port 8546 --silent &
BAD_PID=$!
sleep 2
OUT=$(RPC_URL=http://127.0.0.1:8546 go run ./cmd/query-block 2>&1) && bad "错误 chain ID 未被拒绝" || true
if echo "$OUT" | grep -q "拒绝继续"; then
  ok "错误 chain ID 被正确拒绝（fail-closed 生效）"
else
  bad "fail-closed 未生效，输出：$OUT"
fi
kill $BAD_PID 2>/dev/null || true

step "汇总"
printf '通过: \033[1;32m%d\033[0m  失败: \033[1;31m%d\033[0m\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ] && echo "全部通过" || exit 1
