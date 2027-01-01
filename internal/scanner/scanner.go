package scanner

import (
	"context"
	"encoding/hex"
	"math/big"
	"strings"
	"time"

	"fugetsu.protocol/client/internal/rpc"
	"fugetsu.protocol/client/internal/store"
)

func ParseDepositLog(lg rpc.RawLog) (store.StealthReceipt, bool) {
	if len(lg.Topics) < 2 {
		return store.StealthReceipt{}, false
	}
	raw, err := hex.DecodeString(strings.TrimPrefix(lg.Data, "0x"))
	if err != nil || len(raw) < 64 {
		return store.StealthReceipt{}, false
	}
	var recip string
	if lg.Topics[0] == rpc.TopicDeposited {
		recip = "0x" + strings.ToLower(lg.Topics[1][len(lg.Topics[1])-40:])
	} else if lg.Topics[0] == rpc.TopicAtomicSwapDeposited && len(lg.Topics) >= 3 {
		recip = "0x" + strings.ToLower(lg.Topics[2][len(lg.Topics[2])-40:])
	} else {
		return store.StealthReceipt{}, false
	}
	netWei := new(big.Int).SetBytes(raw[0:32]).String()
	sharesWei := new(big.Int).SetBytes(raw[32:64]).String()
	return store.StealthReceipt{
		TxHash: lg.TxHash, StealthAddress: recip,
		NetHardWei: netWei, SharesWei: sharesWei, TimestampUnix: time.Now().Unix(),
	}, true
}

func SyncRange(ctx context.Context, client *rpc.Client, db *store.BoltStore, fromBlock, toBlock uint64, filterAddr string) (int, error) {
	const step uint64 = 500
	target := strings.ToLower(filterAddr)
	matched := 0
	for start := fromBlock; start <= toBlock; start += step {
		end := start + step - 1
		if end > toBlock {
			end = toBlock
		}
		logs, err := client.GetLogs(ctx, start, end)
		if err != nil {
			return matched, err
		}
		for _, lg := range logs {
			rec, ok := ParseDepositLog(lg)
			if !ok || (target != "" && rec.StealthAddress != target) {
				continue
			}
			if err := db.PutReceipt(rec); err != nil {
				return matched, err
			}
			matched++
		}
	}
	return matched, nil
}
