package ethregistrar

//go:generate go run github.com/ethereum/go-ethereum/cmd/abigen@v1.17.10 --v2 --abi contract.abi --pkg ethregistrar --type ETHRegistrar --out contract.go
