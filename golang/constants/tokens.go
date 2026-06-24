package constants

// TokenInfo contains token configuration for a network.
type TokenInfo struct {
	Symbol   string
	Name     string
	Address  string
	Decimals int
	Version  string
	Protocol PaymentProtocol
}

// USDCAddresses maps networks to USDC token information.
var USDCAddresses = map[NetworkInfo]TokenInfo{
	EthereumMainnetInfo: {
		Symbol:   "USDC",
		Name:     "USD Coin",
		Address:  "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
		Decimals: 6,
		Version:  "2",
		Protocol: ProtocolEIP3009,
	},
	HashKeyMainnetInfo: {
		Symbol:   "USDC",
		Name:     "Bridged USDC",
		Address:  "0x054ed45810DbBAb8B27668922D110669c9D88D0a",
		Decimals: 6,
		Version:  "2",
		Protocol: ProtocolEIP3009,
	},
	SepoliaInfo: {
		Symbol:   "USDC",
		Name:     "USD Coin",
		Address:  "0x1c7D4B196Cb0C7B01d743Fbc6116a902379C7238",
		Decimals: 6,
		Version:  "2",
		Protocol: ProtocolEIP3009,
	},
	BaseSepoliaInfo: {
		Symbol:   "USDC",
		Name:     "USD Coin",
		Address:  "0x036CbD53842c5426634e7929541eC2318f3dCF7e",
		Decimals: 6,
		Version:  "2",
		Protocol: ProtocolEIP3009,
	},
	HashKeyTestnetInfo: {
		Symbol:   "USDC",
		Name:     "USD Coin",
		Address:  "0x8FE3cB719Ee4410E236Cd6b72ab1fCDC06eF53c6",
		Decimals: 6,
		Version:  "2",
		Protocol: ProtocolEIP3009,
	},
}

// USDTAddresses maps networks to USDT token information.
var USDTAddresses = map[NetworkInfo]TokenInfo{
	EthereumMainnetInfo: {
		Symbol:   "USDT",
		Name:     "Tether USD",
		Address:  "0xdac17f958d2ee523a2206206994597c13d831ec7",
		Decimals: 6,
		Version:  "1",
		Protocol: ProtocolPermit2,
	},
	HashKeyMainnetInfo: {
		Symbol:   "USDT",
		Name:     "Tether USD",
		Address:  "0xf1b50ed67a9e2cc94ad3c477779e2d4cbfff9029",
		Decimals: 6,
		Version:  "1",
		Protocol: ProtocolPermit2,
	},
	SepoliaInfo: {
		Symbol:   "USDT",
		Name:     "Tether USD",
		Address:  "0xff5588b3b38dff1b4b49bfdcbf985e84d8751a0e",
		Decimals: 6,
		Version:  "1",
		Protocol: ProtocolPermit2,
	},
	HashKeyTestnetInfo: {
		Symbol:   "USDT",
		Name:     "Tether USD",
		Address:  "0x372325443233fEbaC1F6998aC750276468c83CC6",
		Decimals: 6,
		Version:  "1",
		Protocol: ProtocolPermit2,
	},
}

// HSKAddresses maps networks to HSK token information.
var HSKAddresses = map[NetworkInfo]TokenInfo{
	EthereumMainnetInfo: {
		Symbol:   "HSK",
		Name:     "HashKey Token",
		Address:  "0xe7c6bf469e97eeb0bfb74c8dbff5bd47d4c1c98a",
		Decimals: 18,
		Version:  "1",
		Protocol: ProtocolPermit2,
	},
	SepoliaInfo: {
		Symbol:   "HSK",
		Name:     "HashKey Token",
		Address:  "0x31bdac8e4b897e470b70ebe286f94245baa793c2",
		Decimals: 18,
		Version:  "1",
		Protocol: ProtocolPermit2,
	},
}

// Permit2ContractAddress is the canonical Permit2 contract address (identical on every chain).
const Permit2ContractAddress = "0x000000000022D473030F116dDEE9F6B43aC78BA3"

// GetTokenInfo returns token information for a given network and symbol.
func GetTokenInfo(network NetworkInfo, symbol string) (TokenInfo, bool) {
	switch symbol {
	case "USDC":
		info, ok := USDCAddresses[network]
		return info, ok
	case "USDT":
		info, ok := USDTAddresses[network]
		return info, ok
	case "HSK":
		info, ok := HSKAddresses[network]
		return info, ok
	default:
		return TokenInfo{}, false
	}
}
