package reverseregistrar

//go:generate go run github.com/ethereum/go-ethereum/cmd/abigen@v1.17.10 --v2 --abi contract.abi --pkg reverseregistrar --type ReverseRegistrar --out contract.go
