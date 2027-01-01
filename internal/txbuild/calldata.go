package txbuild

import (
	"encoding/hex"
	"errors"
	"math/big"
	"strings"
)

const (
	selDepositNative = "0x02279b4a"
	selRedeemNative  = "0x7b903341"
)

func EncodeDepositNative(recipient string, minSharesOut *big.Int) (string, error) {
	cleanAddr := strings.TrimPrefix(strings.ToLower(recipient), "0x")
	if len(cleanAddr) != 40 || minSharesOut == nil || minSharesOut.Sign() < 0 {
		return "", errors.New("txbuild: invalid depositNative parameters")
	}
	var minBuf [32]byte
	minSharesOut.FillBytes(minBuf[:])
	return selDepositNative + strings.Repeat("0", 24) + cleanAddr + hex.EncodeToString(minBuf[:]), nil
}

func EncodeRedeemNative(shares *big.Int, recipient string, minHardAssetOut *big.Int) (string, error) {
	cleanAddr := strings.TrimPrefix(strings.ToLower(recipient), "0x")
	if len(cleanAddr) != 40 || shares == nil || shares.Sign() <= 0 || minHardAssetOut == nil || minHardAssetOut.Sign() < 0 {
		return "", errors.New("txbuild: invalid redeemNative parameters")
	}
	var sharesBuf, minBuf [32]byte
	shares.FillBytes(sharesBuf[:])
	minHardAssetOut.FillBytes(minBuf[:])
	return selRedeemNative + hex.EncodeToString(sharesBuf[:]) + strings.Repeat("0", 24) + cleanAddr + hex.EncodeToString(minBuf[:]), nil
}
