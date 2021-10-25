package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"

	"ethereum-signer/pkg/crypto"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	rpcURL := os.Getenv("RPC_URL")
	if rpcURL == "" {
		log.Fatal("RPC_URL environment variable is required")
	}

	var address string
	if len(os.Args) > 1 {
		address = os.Args[1]
	} else {
		privateKeyHex := os.Getenv("PRIVATE_KEY")
		if privateKeyHex == "" {
			log.Fatal("PRIVATE_KEY environment variable is required when no address is provided")
		}

		privateKey, err := crypto.PrivateKeyFromHex(privateKeyHex)
		if err != nil {
			log.Fatal("Invalid private key:", err)
		}

		address = crypto.GetPublicKeyAddress(privateKey)
	}

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatal("Failed to connect to RPC:", err)
	}
	defer client.Close()

	addr := common.HexToAddress(address)
	balance, err := client.BalanceAt(context.Background(), addr, nil)
	if err != nil {
		log.Fatal("Failed to get balance:", err)
	}

	ethBalance := new(big.Float).Quo(new(big.Float).SetInt(balance), big.NewFloat(1e18))

	fmt.Printf("=== Ethereum Balance Checker ===\n")
	fmt.Printf("Address: %s\n", address)
	fmt.Printf("Balance: %s ETH\n", ethBalance.String())
	fmt.Printf("Balance (Wei): %s\n", balance.String())
}