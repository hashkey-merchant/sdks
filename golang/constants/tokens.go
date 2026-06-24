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
	SepoliaInfo: {
		Symbol:   "USDC",
		Name:     "USDC",
		Address:  "0x1c7D4B196Cb0C7B01d743Fbc6116a902379C7238",
		Decimals: 6,
		Version:  "2",
		Protocol: ProtocolEIP3009,
	},
	BaseSepoliaInfo: {
		Symbol:   "USDC",
		Name:     "USDC",
		Address:  "0x036CbD53842c5426634e7929541eC2318f3dCF7e",
		Decimals: 6,
		Version:  "2",
		Protocol: ProtocolEIP3009,
	},
	BaseMainnetInfo: {
		Symbol:   "USDC",
		Name:     "USDC",
		Address:  "0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913",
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
		Address:  "0xff5588b3b38dff1b4b49bfdcbf985e84d8751a0e",
		Decimals: 6,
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
	default:
		return TokenInfo{}, false
	}
}
