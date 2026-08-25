package main

import (
	"context"
	"fmt"
	"os"

	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	key := os.Getenv("INFURA_API_KEY")
	if key == "" {
		fmt.Fprintln(os.Stderr, "未设置 INFURA_API_KEY，先 source .env")
		os.Exit(1)
	}

	client, err := ethclient.Dial("https://sepolia.infura.io/v3/" + key)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Dial 失败：", err)
		os.Exit(1)
	}
	defer client.Close()

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, "查询 chain ID 失败：", err)
		os.Exit(1)
	}
	fmt.Println("已连接，chain ID =", chainID)
}
