package txbuild

import (
	"encoding/hex"
	"errors"
	"math/big"
	"strings"
)

const selDepositERC20Atomic = "0x5ab68bb8"

func EncodeDepositERC20Atomic(tokenIn string, amountIn, minHardOut, minSharesOut *big.Int, recipient string, swapCalldata []byte) (string, error) {
	cleanToken := strings.TrimPrefix(strings.ToLower(tokenIn), "0x")
	cleanRecip := strings.TrimPrefix(strings.ToLower(recipient), "0x")
	if len(cleanToken) != 40 || len(cleanRecip) != 40 {
		return "", errors.New("txbuild: invalid address or selector")
	}
	if amountIn == nil || amountIn.Sign() <= 0 || minHardOut == nil || minHardOut.Sign() < 0 || minSharesOut == nil || minSharesOut.Sign() < 0 {
		return "", errors.New("txbuild: invalid numeric parameters")
	}

	var amtBuf, hardBuf, sharesBuf, offsetBuf, lenBuf [32]byte
	amountIn.FillBytes(amtBuf[:])
	minHardOut.FillBytes(hardBuf[:])
	minSharesOut.FillBytes(sharesBuf[:])
	offsetBuf[31] = 0xc0
	big.NewInt(int64(len(swapCalldata))).FillBytes(lenBuf[:])

	padLen := (32 - (len(swapCalldata) % 32)) % 32
	paddedSwap := make([]byte, len(swapCalldata)+padLen)
	copy(paddedSwap, swapCalldata)

	return selDepositERC20Atomic +
		strings.Repeat("0", 24) + cleanToken +
		hex.EncodeToString(amtBuf[:]) +
		hex.EncodeToString(hardBuf[:]) +
		hex.EncodeToString(sharesBuf[:]) +
		strings.Repeat("0", 24) + cleanRecip +
		hex.EncodeToString(offsetBuf[:]) +
		hex.EncodeToString(lenBuf[:]) +
		hex.EncodeToString(paddedSwap), nil
}
