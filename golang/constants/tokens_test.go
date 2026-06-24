package constants

import "testing"

func TestGetTokenInfo_USDC(t *testing.T) {
	info, ok := GetTokenInfo(SepoliaInfo, "USDC")
	if !ok {
		t.Fatalf("expected Sepolia USDC to be supported")
	}
	if info.Symbol != "USDC" {
		t.Errorf("symbol = %q, want USDC", info.Symbol)
	}
	if info.Address != "0x1c7D4B196Cb0C7B01d743Fbc6116a902379C7238" {
		t.Errorf("unexpected USDC address: %q", info.Address)
	}
	if info.Decimals != 6 {
		t.Errorf("decimals = %d, want 6", info.Decimals)
	}
}

func TestGetTokenInfo_USDT(t *testing.T) {
	info, ok := GetTokenInfo(SepoliaInfo, "USDT")
	if !ok {
		t.Fatalf("expected Sepolia USDT to be supported")
	}
	if info.Symbol != "USDT" {
		t.Errorf("symbol = %q, want USDT", info.Symbol)
	}
}

func TestGetTokenInfo_Unsupported(t *testing.T) {
	if _, ok := GetTokenInfo(SepoliaInfo, "DOGE"); ok {
		t.Errorf("DOGE should not be supported")
	}
	if _, ok := GetTokenInfo(EthereumMainnetInfo, "USDC"); ok {
		t.Errorf("Ethereum mainnet USDC is not in the map; expected ok=false")
	}
}

func TestNetworkInfo_Sepolia(t *testing.T) {
	if SepoliaInfo.ChainID != 11155111 {
		t.Errorf("Sepolia chain ID = %d, want 11155111", SepoliaInfo.ChainID)
	}
	if SepoliaInfo.Network != "eip155:11155111" {
		t.Errorf("Sepolia network = %q", SepoliaInfo.Network)
	}
}
