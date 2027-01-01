package rpc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type RawLog struct {
	Topics      []string `json:"topics"`
	Data        string   `json:"data"`
	BlockNumber string   `json:"blockNumber"`
	TxHash      string   `json:"transactionHash"`
}

func (c *Client) BlockNumber(ctx context.Context) (uint64, error) {
	reqBody, _ := json.Marshal(rpcRequest{JSONRPC: "2.0", Method: "eth_blockNumber", Params: []interface{}{}, ID: 2})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRPCResponseBytes))
	if err != nil {
		return 0, err
	}
	var res rpcResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return 0, err
	}
	if res.Error != nil {
		return 0, fmt.Errorf("rpc error %d: %s", res.Error.Code, res.Error.Message)
	}
	return strconv.ParseUint(strings.TrimPrefix(res.Result, "0x"), 16, 64)
}

const (
	TopicDeposited           = "0x91ede45f04a37a7c170f5c1207df3b6bc748dc1e04ad5e917a241d0f52feada3"
	TopicRedeemed            = "0x764aeeb2d1ec3f2945d6486e2f7e3fae9ac5fe11aa56b7a9d90c92212e33050c"
	TopicAtomicSwapDeposited = "0xaafba8b4bb106d97266ca888b450f31434a41948b647d8164cf46c3cf7244d52"
	maxLogsResponseBytes     = 256 * 1024
)

type logsResponse struct {
	JSONRPC string   `json:"jsonrpc"`
	ID      uint64   `json:"id"`
	Result  []RawLog `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *Client) GetLogs(ctx context.Context, fromBlock, toBlock uint64) ([]RawLog, error) {
	if toBlock < fromBlock {
		return nil, errors.New("rpc: invalid block range")
	}
	filter := map[string]interface{}{
		"address":   c.vault,
		"fromBlock": fmt.Sprintf("0x%x", fromBlock),
		"toBlock":   fmt.Sprintf("0x%x", toBlock),
	}
	reqBody, _ := json.Marshal(rpcRequest{JSONRPC: "2.0", Method: "eth_getLogs", Params: []interface{}{filter}, ID: 3})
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
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxLogsResponseBytes))
	if err != nil {
		return nil, err
	}
	var out logsResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	if out.Error != nil {
		return nil, fmt.Errorf("rpc error %d: %s", out.Error.Code, out.Error.Message)
	}
	return out.Result, nil
}
