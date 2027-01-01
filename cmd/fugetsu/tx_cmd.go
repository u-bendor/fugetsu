package main

import (
	"flag"
	"fmt"
	"log"
	"math/big"

	"fugetsu.protocol/client/internal/txbuild"
)

func runTx(args []string) {
	fs := flag.NewFlagSet("tx", flag.ExitOnError)
	action := fs.String("action", "deposit", "deposit or redeem")
	recipient := fs.String("recipient", "", "One-time stealth recipient address")
	amountStr := fs.String("amount", "0", "Shares amount in wei (for redeem)")
	minOutStr := fs.String("min-out", "0", "Minimum output in wei")
	_ = fs.Parse(args)

	minOut, ok := new(big.Int).SetString(*minOutStr, 10)
	if !ok {
		log.Fatal("invalid -min-out")
	}
	switch *action {
	case "deposit":
		data, err := txbuild.EncodeDepositNative(*recipient, minOut)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Calldata: %s\n", data)
	case "redeem":
		shares, ok := new(big.Int).SetString(*amountStr, 10)
		if !ok {
			log.Fatal("invalid -amount")
		}
		data, err := txbuild.EncodeRedeemNative(shares, *recipient, minOut)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Calldata: %s\n", data)
	default:
		log.Fatal("action must be deposit or redeem")
	}
}
