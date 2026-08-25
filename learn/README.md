# learn/ — 教学练习目录

这是教学模式下逐步编写的练习程序，与 `cmd/` 下的参考答案对应。

| 目录 | 知识点 | 对应参考答案 |
|---|---|---|
| 01-dial | ethclient.Dial、环境变量、chain ID 校验 | internal/setup 的 Connect |
| 02-block | BlockByNumber、区块头字段 | cmd/query-block |
| 03-tx | 构造/签名/发送交易 | cmd/send-tx |

## 运行方式

```bash
cd 项目根目录
set -a; source .env; set +a   # 注意：zsh 里 source 不会导出，必须 set -a
go run ./learn/01-dial
```

## 踩过的坑（真实记录）

- **zsh 的 `source .env` 不会把变量传给子进程**（如 `go run`）。
  `source` 只把变量加载进当前 shell；要让子进程继承，必须先 `set -a` 再
  source（或改用 `export INFURA_API_KEY=...`）。
  验证方法：`source .env && sh -c 'echo $INFURA_API_KEY'` 为空即中招。
