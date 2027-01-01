package rpc

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"
)

const (
	selTotalReserve     = "0x4c68df67"
	selPreviewEntryFee  = "0x3a3fbc30"
	selPreviewExitFee   = "0xe634d4a0"
	maxRPCResponseBytes = 64 * 1024
)

type Client struct {
	endpoint string
	vault    string
	http     *http.Client
}

type rpcRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
	ID      uint64        `json:"id"`
}

type rpcResponse struct {
	JSONRPC string `json:"jsonrpc"`
	ID      uint64 `json:"id"`
	Result  string `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func NewClient(endpoint, vaultAddr string) (*Client, error) {
	if endpoint == "" || !strings.HasPrefix(vaultAddr, "0x") || len(vaultAddr) != 42 {
		return nil, errors.New("rpc: invalid endpoint or vault address")
	}
	return &Client{
		endpoint: endpoint,
		vault:    strings.ToLower(vaultAddr),
		http: &http.Client{
			Timeout: 8 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:      4,
				IdleConnTimeout:   30 * time.Second,
				ForceAttemptHTTP2: true,
			},
		},
	}, nil
}

func (c *Client) ethCall(ctx context.Context, callData string) ([]byte, error) {
	reqBody, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0",
		Method:  "eth_call",
		Params:  []interface{}{map[string]string{"to": c.vault, "data": callData}, "latest"},
		ID:      1,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRPCResponseBytes))
	if err != nil {
		return nil, err
	}
	var rpcResp rpcResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return nil, err
	}
	if rpcResp.Error != nil {
		return nil, fmt.Errorf("rpc error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}
	return hex.DecodeString(strings.TrimPrefix(rpcResp.Result, "0x"))
}

func (c *Client) TotalReserve(ctx context.Context) (*big.Int, error) {
	raw, err := c.ethCall(ctx, selTotalReserve)
	if err != nil {
		return nil, err
	}
	if len(raw) < 32 {
		return nil, errors.New("rpc: invalid totalReserve payload")
	}
	return new(big.Int).SetBytes(raw[:32]), nil
}

func (c *Client) PreviewEntryFeeBps(ctx context.Context, amountWei *big.Int) (uint64, error) {
	if amountWei == nil || amountWei.Sign() < 0 {
		return 0, errors.New("rpc: invalid incoming amount")
	}
	var buf [32]byte
	amountWei.FillBytes(buf[:])
	raw, err := c.ethCall(ctx, selPreviewEntryFee+hex.EncodeToString(buf[:]))
	if err != nil {
		return 0, err
	}
	if len(raw) < 32 {
		return 0, errors.New("rpc: invalid previewEntryFeeBps payload")
	}
	return new(big.Int).SetBytes(raw[:32]).Uint64(), nil
}

func (c *Client) PreviewExitFeeBps(ctx context.Context, account string) (uint64, error) {
	clean := strings.TrimPrefix(strings.ToLower(account), "0x")
	if len(clean) != 40 {
		return 0, errors.New("rpc: invalid account address")
	}
	raw, err := c.ethCall(ctx, selPreviewExitFee+strings.Repeat("0", 24)+clean)
	if err != nil {
		return 0, err
	}
	if len(raw) < 32 {
		return 0, errors.New("rpc: invalid previewExitFeeBps payload")
	}
	return new(big.Int).SetBytes(raw[:32]).Uint64(), nil
}
