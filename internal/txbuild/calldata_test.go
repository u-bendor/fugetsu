package txbuild

import (
	"math/big"
	"testing"
)

func TestEncodeCalldata(t *testing.T) {
	recipient := "0x1111111111111111111111111111111111111111"
	minOut := big.NewInt(1000)

	depData, err := EncodeDepositNative(recipient, minOut)
	if err != nil {
		t.Fatal(err)
	}
	// 0x (2) + selector (8) + 2 * 32-byte words (128) = 138 chars
	if len(depData) != 138 || depData[:10] != selDepositNative {
		t.Fatalf("unexpected deposit calldata: %s", depData)
	}

	shares := new(big.Int).Mul(big.NewInt(5), big.NewInt(1e18))
	redData, err := EncodeRedeemNative(shares, recipient, minOut)
	if err != nil {
		t.Fatal(err)
	}
	// 0x (2) + selector (8) + 3 * 32-byte words (192) = 202 chars
	if len(redData) != 202 || redData[:10] != selRedeemNative {
		t.Fatalf("unexpected redeem calldata: %s", redData)
	}
}
