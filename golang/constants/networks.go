package constants

// NetworkName represents a blockchain network name
type networkName string

const (
	// NetworkNameEthereumMainnet is Ethereum mainnet
	networkNameEthereumMainnet networkName = "ethereum-mainnet"
	// NetworkNameSepolia is Ethereum Sepolia testnet
	networkNameSepolia networkName = "sepolia"
	// NetworkNameBaseSepolia is Base Sepolia testnet
	networkNameBaseSepolia networkName = "base-sepolia"
	// NetworkNameBaseMainnet is Base mainnet
	networkNameBaseMainnet networkName = "base"
	// NetworkNameHashKeyTestnet is HashKey Chain testnet
	networkNameHashKeyTestnet networkName = "hashkey-testnet"
)

// NetworkInfo contains comprehensive network information
type NetworkInfo struct {
	Name    networkName // e.g., "sepolia"
	ChainID int64       // e.g., 11155111
	Network string      // CAIP-2 format: "eip155:{chainId}"
}

var (
	EthereumMainnetInfo = NetworkInfo{
		Name:    networkNameEthereumMainnet,
		ChainID: 1,
		Network: "eip155:1",
	}
	SepoliaInfo = NetworkInfo{
		Name:    networkNameSepolia,
		ChainID: 11155111,
		Network: "eip155:11155111",
	}
	BaseSepoliaInfo = NetworkInfo{
		Name:    networkNameBaseSepolia,
		ChainID: 84532,
		Network: "eip155:84532",
	}
	BaseMainnetInfo = NetworkInfo{
		Name:    networkNameBaseMainnet,
		ChainID: 8453,
		Network: "eip155:8453",
	}
	HashKeyTestnetInfo = NetworkInfo{
		Name:    networkNameHashKeyTestnet,
		ChainID: 133,
		Network: "eip155:133",
	}
)
