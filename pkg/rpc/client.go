package rpc

import (
	"context"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rlp"
)

type Client struct {
	client *ethclient.Client
}

func NewClient(rpcURL string) (*Client, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RPC: %w", err)
	}
	
	return &Client{client: client}, nil
}

func NewClientWithTimeout(rpcURL string, timeoutSeconds int) (*Client, error) {
	ctx := context.Background()
	if timeoutSeconds > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(timeoutSeconds)*time.Second)
		defer cancel()
	}
	
	client, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RPC: %w", err)
	}
	
	return &Client{client: client}, nil
}

func (c *Client) GetNonce(address string) (uint64, error) {
	addr := common.HexToAddress(address)
	nonce, err := c.client.PendingNonceAt(context.Background(), addr)
	if err != nil {
		return 0, fmt.Errorf("failed to get nonce: %w", err)
	}
	return nonce, nil
}

func (c *Client) GetGasPrice() (*big.Int, error) {
	gasPrice, err := c.client.SuggestGasPrice(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get gas price: %w", err)
	}
	return gasPrice, nil
}

func (c *Client) GetChainID() (*big.Int, error) {
	chainID, err := c.client.ChainID(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %w", err)
	}
	return chainID, nil
}

func (c *Client) SendTransaction(signedTxHex string) (string, error) {
	if strings.HasPrefix(signedTxHex, "0x") {
		signedTxHex = signedTxHex[2:]
	}
	
	txBytes, err := hex.DecodeString(signedTxHex)
	if err != nil {
		return "", fmt.Errorf("failed to decode transaction hex: %w", err)
	}
	
	var tx types.Transaction
	err = rlp.DecodeBytes(txBytes, &tx)
	if err != nil {
		return "", fmt.Errorf("failed to decode transaction: %w", err)
	}
	
	err = c.client.SendTransaction(context.Background(), &tx)
	if err != nil {
		return "", fmt.Errorf("failed to send transaction: %w", err)
	}
	
	return tx.Hash().Hex(), nil
}

func (c *Client) Close() {
	c.client.Close()
}