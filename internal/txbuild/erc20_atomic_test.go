package txbuild

import (
	"math/big"
	"testing"
)

func TestEncodeDepositERC20Atomic(t *testing.T) {
	token := "0x2222222222222222222222222222222222222222"
	recip := "0x3333333333333333333333333333333333333333"
	swapData := []byte{0xde, 0xad, 0xbe, 0xef}

	out, err := EncodeDepositERC20Atomic(token, big.NewInt(1000000), big.NewInt(500), big.NewInt(490), recip, swapData)
	if err != nil {
		t.Fatal(err)
	}
	// 0x(2) + sel(8) + 6 head words(384) + len word(64) + 1 padded data word(64) = 522 chars
	if len(out) != 522 || out[:10] != selDepositERC20Atomic {
		t.Fatalf("unexpected atomic calldata len=%d val=%s", len(out), out)
	}
}
