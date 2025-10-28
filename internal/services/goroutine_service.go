package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
)

type RpcRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      int           `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
}

type PortfolioResult struct {
	Address string      `json:"address"`
	SOL     interface{} `json:"sol"`
	Tokens  interface{} `json:"tokens"`
}

func RunConcurrentFetch(ctx context.Context, rpcURL, address string) (PortfolioResult, error) {
	client := &http.Client{}

	var (
		balanceRes     map[string]any
		tokensRes      map[string]any
		balErr, tokErr error
		wg             sync.WaitGroup
	)

	wg.Add(2)

	go func() {
		defer wg.Done()
		req := RpcRequest{"2.0", 1, "getBalance", []interface{}{address}}
		balErr = postRPC(ctx, client, rpcURL, req, &balanceRes)
	}()

	go func() {
		defer wg.Done()
		params := []interface{}{
			address,
			map[string]string{"programId": "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA"},
			map[string]string{"encoding": "jsonParsed"},
		}
		req := RpcRequest{"2.0", 1, "getTokenAccountsByOwner", params}
		tokErr = postRPC(ctx, client, rpcURL, req, &tokensRes)
	}()

	wg.Wait()

	if balErr != nil || tokErr != nil {
		return PortfolioResult{}, errors.New("RPC error")
	}

	return PortfolioResult{
		Address: address,
		SOL:     balanceRes,
		Tokens:  tokensRes,
	}, nil
}

func postRPC(ctx context.Context, client *http.Client, url string, req RpcRequest, out any) error {
	body, _ := json.Marshal(req)
	httpReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return json.NewDecoder(resp.Body).Decode(out)
}
