package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"fugetsu.protocol/client/internal/rpc"
	"fugetsu.protocol/client/internal/scanner"
	"fugetsu.protocol/client/internal/store"
)

func runSync(args []string) {
	fs := flag.NewFlagSet("sync", flag.ExitOnError)
	rpcURL := fs.String("rpc", os.Getenv("FUGETSU_RPC_URL"), "JSON-RPC endpoint")
	vaultAddr := fs.String("vault", os.Getenv("FUGETSU_VAULT_ADDR"), "Vault contract address")
	fromBlk := fs.Uint64("from", 0, "Start block number")
	filterAddr := fs.String("filter", "", "Optional stealth address filter")
	_ = fs.Parse(args)

	client, err := rpc.NewClient(*rpcURL, *vaultAddr)
	if err != nil {
		log.Fatal(err)
	}
	db, err := store.Open("fugetsu.bolt")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	latest, err := client.BlockNumber(ctx)
	if err != nil {
		log.Fatal(err)
	}
	n, err := scanner.SyncRange(ctx, client, db, *fromBlk, latest, *filterAddr)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Synced blocks [%d..%d], matched receipts: %d\n", *fromBlk, latest, n)
}
