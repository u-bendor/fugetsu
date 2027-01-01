package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
)

// StealthMetaAddress holds a user's long-term scan and spend public keys (P-256 ECDH dual-key model).
type StealthMetaAddress struct {
	ScanPub  *ecdsa.PublicKey
	SpendPub *ecdsa.PublicKey
}

// EphemeralStealthOutput contains the derived one-time stealth tag, ephemeral public key, and deterministic 20-byte EVM recipient address.
type EphemeralStealthOutput struct {
	EphemeralPubHex string
	ViewTag         byte
	StealthAddress  string
}

// GenerateStealthKeypair creates a fresh P-256 keypair using OS CSPRNG without external CGO dependencies.
func GenerateStealthKeypair() (*ecdsa.PrivateKey, error) {
	return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
}

// DeriveOneTimeStealthAddress computes an unlinkable one-time recipient address via ECDH shared secret and view-tag pruning.
func DeriveOneTimeStealthAddress(meta StealthMetaAddress) (*EphemeralStealthOutput, error) {
	if meta.ScanPub == nil || meta.SpendPub == nil {
		return nil, errors.New("nil stealth public key")
	}
	ephPriv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}

	sharedX, _ := meta.ScanPub.Curve.ScalarMult(meta.ScanPub.X, meta.ScanPub.Y, ephPriv.D.Bytes())
	if sharedX == nil {
		return nil, errors.New("ecdh scalar multiplication failed")
	}

	secretHash := sha256.Sum256(sharedX.Bytes())
	viewTag := secretHash[0]

	offsetScalar := new(big.Int).SetBytes(secretHash[:])
	offsetX, offsetY := meta.SpendPub.Curve.ScalarBaseMult(offsetScalar.Bytes())
	stealthX, stealthY := meta.SpendPub.Curve.Add(meta.SpendPub.X, meta.SpendPub.Y, offsetX, offsetY)

	pubBytes := append(stealthX.Bytes(), stealthY.Bytes()...)
	addrHash := sha256.Sum256(pubBytes)
	evmAddr := "0x" + hex.EncodeToString(addrHash[12:32])

	ephBytes := elliptic.MarshalCompressed(ephPriv.Curve, ephPriv.PublicKey.X, ephPriv.PublicKey.Y)
	return &EphemeralStealthOutput{
		EphemeralPubHex: fmt.Sprintf("0x%s", hex.EncodeToString(ephBytes)),
		ViewTag:         viewTag,
		StealthAddress:  evmAddr,
	}, nil
}
