package scanner

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"fugetsu.protocol/client/internal/rpc"
	"fugetsu.protocol/client/internal/store"
)

func TestSyncRange(t *testing.T) {
	recip := "0x0000000000000000000000001111111111111111111111111111111111111111"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"jsonrpc": "2.0", "id": 3,
			"result": []rpc.RawLog{{
				Topics: []string{rpc.TopicDeposited, recip},
				Data:   "0x0000000000000000000000000000000000000000000000000de0b6b3a76400000000000000000000000000000000000000000000000000000de0b6b3a764000000000000000000000000000000000000000000000000000000071afd498d0000",
				TxHash: "0xabc123",
			}},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c, _ := rpc.NewClient(srv.URL, "0x2222222222222222222222222222222222222222")
	db, err := store.Open(filepath.Join(t.TempDir(), "test.bolt"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	n, err := SyncRange(context.Background(), c, db, 1, 10, "0x1111111111111111111111111111111111111111")
	if err != nil || n != 1 {
		t.Fatalf("expected 1 match, got %d, err=%v", n, err)
	}
}
