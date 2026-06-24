package constants

type networkName string

const (
	networkNameEthereumMainnet networkName = "ethereum-mainnet"
	networkNameHashKeyMainnet  networkName = "hashkey"
	networkNameSepolia         networkName = "sepolia"
	networkNameBaseSepolia     networkName = "base-sepolia"
	networkNameBaseMainnet     networkName = "base"
	networkNameHashKeyTestnet  networkName = "hashkey-testnet"
)

// NetworkInfo describes a blockchain network. Network uses CAIP-2 form "eip155:<chainId>".
type NetworkInfo struct {
	Name    networkName
	ChainID int64
	Network string
}

var (
	EthereumMainnetInfo = NetworkInfo{
		Name:    networkNameEthereumMainnet,
		ChainID: 1,
		Network: "eip155:1",
	}
	HashKeyMainnetInfo = NetworkInfo{
		Name:    networkNameHashKeyMainnet,
		ChainID: 177,
		Network: "eip155:177",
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
