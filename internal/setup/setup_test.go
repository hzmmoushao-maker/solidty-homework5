package setup

import (
	"math/big"
	"testing"
)

func TestEthToWei(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string // wei 的十进制字符串
		wantErr bool
	}{
		{"1 ETH", "1", "1000000000000000000", false},
		{"0.001 ETH", "0.001", "1000000000000000", false},
		{"0.01", "0.01", "10000000000000000", false},
		{"1.5", "1.5", "1500000000000000000", false},
		{"最大精度 18 位小数", "0.000000000000000001", "1", false},
		{"零", "0", "0", false},
		{"前导零", "007", "7000000000000000000", false},
		{"负数拒绝", "-1", "", true},
		{"非法输入拒绝", "abc", "", true},
		{"空串拒绝", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := EthToWei(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("EthToWei(%q) 期望报错，实际得到 %s", tt.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("EthToWei(%q) 意外报错：%v", tt.in, err)
			}
			if got.String() != tt.want {
				t.Errorf("EthToWei(%q) = %s，期望 %s", tt.in, got, tt.want)
			}
		})
	}
}

func TestWeiToEth(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"1000000000000000000", "1.000000000"},
		{"1000000000000000", "0.001000000"},
		{"0", "0.000000000"},
	}
	for _, tt := range tests {
		wei, _ := new(big.Int).SetString(tt.in, 10)
		if got := WeiToEth(wei); got != tt.want {
			t.Errorf("WeiToEth(%s) = %q，期望 %q", tt.in, got, tt.want)
		}
	}
	if got := WeiToEth(nil); got != "<nil>" {
		t.Errorf("WeiToEth(nil) = %q，期望 <nil>", got)
	}
}

func TestSepoliaChainID(t *testing.T) {
	if SepoliaChainID != 11155111 {
		t.Errorf("SepoliaChainID = %d，期望 11155111", SepoliaChainID)
	}
}
