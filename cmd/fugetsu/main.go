package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"runtime/debug"
	"time"

	"fugetsu.protocol/client/internal/crypto"
	"fugetsu.protocol/client/internal/rpc"
	"fugetsu.protocol/client/internal/store"
)

func main() {
	debug.SetMemoryLimit(20 * 1024 * 1024)
	debug.SetGCPercent(30)

	if len(os.Args) < 2 {
		fmt.Println("Usage: fugetsu <keygen|status|quote|tx|sync>")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "keygen":
		runKeygen()
	case "status":
		runStatus()
	case "quote":
		runQuote(os.Args[2:])
	case "tx":
		runTx(os.Args[2:])
	case "sync":
		runSync(os.Args[2:])
	default:
		fmt.Println("Unknown command. Available: keygen, status, quote, tx, sync")
		os.Exit(1)
	}
}

func runKeygen() {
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
}

func runStatus() {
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
}

func runQuote(args []string) {
	fs := flag.NewFlagSet("quote", flag.ExitOnError)
	rpcURL := fs.String("rpc", os.Getenv("FUGETSU_RPC_URL"), "JSON-RPC endpoint")
	vaultAddr := fs.String("vault", os.Getenv("FUGETSU_VAULT_ADDR"), "Vault contract address")
	amountWeiStr := fs.String("amount-wei", "1000000000000000000", "Incoming amount in wei")
	account := fs.String("account", "", "Account address for exit fee preview")
	_ = fs.Parse(args)
	amountWei, ok := new(big.Int).SetString(*amountWeiStr, 10)
	if !ok {
		log.Fatal("invalid -amount-wei value")
	}
	client, err := rpc.NewClient(*rpcURL, *vaultAddr)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	reserve, err := client.TotalReserve(ctx)
	if err != nil {
		log.Fatal(err)
	}
	entryBps, err := client.PreviewEntryFeeBps(ctx, amountWei)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Total Reserve (Wei): %s\nEntry Fee: %d bps (%.2f%%)\n", reserve.String(), entryBps, float64(entryBps)/100.0)

	if *account != "" {
		exitBps, err := client.PreviewExitFeeBps(ctx, *account)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Exit Fee (%s): %d bps (%.2f%%)\n", *account, exitBps, float64(exitBps)/100.0)
	}
}
