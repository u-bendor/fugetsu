package main

import (
	"fmt"
	"log"
	"os"
	"runtime/debug"

	"fugetsu.protocol/client/internal/crypto"
	"fugetsu.protocol/client/internal/store"
)

func main() {
	debug.SetMemoryLimit(20 * 1024 * 1024)
	debug.SetGCPercent(30)

	if len(os.Args) < 2 {
		fmt.Println("Usage: fugetsu <keygen|status>")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "keygen":
		scanPriv, err := crypto.GenerateStealthKeypair()
		if err != nil {
			log.Fatal(err)
		}
		spendPriv, err := crypto.GenerateStealthKeypair()
		if err != nil {
			log.Fatal(err)
		}
		out, err := crypto.DeriveOneTimeStealthAddress(crypto.StealthMetaAddress{
			ScanPub:  &scanPriv.PublicKey,
			SpendPub: &spendPriv.PublicKey,
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("One-Time Recipient: %s (ViewTag: 0x%02x)\n", out.StealthAddress, out.ViewTag)
	case "status":
		db, err := store.Open("fugetsu.bolt")
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()
		count := 0
		_ = db.StreamReceipts(func(r store.StealthReceipt) error {
			count++
			return nil
		})
		fmt.Printf("Vault Ledger Ready. Local Receipts Count: %d\n", count)
	default:
		fmt.Println("Unknown command. Available: keygen, status")
		os.Exit(1)
	}
}
