//go:generate go run github.com/ethereum/go-ethereum/cmd/abigen@v1.17.2 --v2 --abi=../../../tee/custodianwalletmanager/custodianwalletmanager.abi --pkg=custodianwalletmanager --type=CustodianWalletManager --out=autogen.go

package custodianwalletmanager
