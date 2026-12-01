//go:generate go run github.com/ethereum/go-ethereum/cmd/abigen@v1.17.2 --v2 --abi=../../forbiddenaddresslist/forbiddenaddresslist.abi --pkg=forbiddenaddresslist --type=ForbiddenAddressList --out=autogen.go

package forbiddenaddresslist
