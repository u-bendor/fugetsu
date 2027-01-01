package rpc

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientQueries(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req rpcRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		params := req.Params[0].(map[string]interface{})
		data := params["data"].(string)

		var hexOut string
		switch {
		case data == selTotalReserve:
			hexOut = "0x0000000000000000000000000000000000000000000000056bc75e2d63100000" // 100 ETH
		case len(data) == 74 && data[:10] == selPreviewEntryFee:
			hexOut = "0x000000000000000000000000000000000000000000000000000000000000001e" // 30 bps
		case len(data) == 74 && data[:10] == selPreviewExitFee:
			hexOut = "0x00000000000000000000000000000000000000000000000000000000000001f4" // 500 bps
		default:
			t.Fatalf("unexpected calldata: %s", data)
		}
		_ = json.NewEncoder(w).Encode(rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: hexOut})
	}))
	defer srv.Close()

	c, err := NewClient(srv.URL, "0x1111111111111111111111111111111111111111")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	res, err := c.TotalReserve(ctx)
	if err != nil || res.Cmp(new(big.Int).Mul(big.NewInt(100), big.NewInt(1e18))) != 0 {
		t.Fatalf("unexpected reserve: %v, err: %v", res, err)
	}
	entryBps, err := c.PreviewEntryFeeBps(ctx, big.NewInt(1e18))
	if err != nil || entryBps != 30 {
		t.Fatalf("unexpected entry bps: %d, err: %v", entryBps, err)
	}
	exitBps, err := c.PreviewExitFeeBps(ctx, "0x2222222222222222222222222222222222222222")
	if err != nil || exitBps != 500 {
		t.Fatalf("unexpected exit bps: %d, err: %v", exitBps, err)
	}
}
