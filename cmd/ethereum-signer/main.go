package main

import (
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"

	"ethereum-signer/pkg/crypto"
	"ethereum-signer/pkg/signer"
	"ethereum-signer/pkg/transaction"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	privateKeyHex := os.Getenv("PRIVATE_KEY")
	if privateKeyHex == "" {
		log.Fatal("PRIVATE_KEY environment variable is required")
	}

	toAddress := os.Getenv("TO_ADDRESS")
	if toAddress == "" {
		log.Fatal("TO_ADDRESS environment variable is required")
	}

	amountWei := os.Getenv("AMOUNT_WEI")
	if amountWei == "" {
		amountWei = "1000000000000000000"
	}

	gasLimitStr := os.Getenv("GAS_LIMIT")
	if gasLimitStr == "" {
		gasLimitStr = "21000"
	}

	gasPriceStr := os.Getenv("GAS_PRICE")
	if gasPriceStr == "" {
		gasPriceStr = "20000000000"
	}

	chainIDStr := os.Getenv("CHAIN_ID")
	if chainIDStr == "" {
		chainIDStr = "1"
	}

	privateKey, err := crypto.PrivateKeyFromHex(privateKeyHex)
	if err != nil {
		log.Fatal("Invalid private key:", err)
	}

	fromAddress := crypto.GetPublicKeyAddress(privateKey)
	fmt.Printf("From address: %s\n", fromAddress)

	amount := new(big.Int)
	amount.SetString(amountWei, 10)

	gasLimit, _ := strconv.ParseUint(gasLimitStr, 10, 64)
	gasPrice := new(big.Int)
	gasPrice.SetString(gasPriceStr, 10)

	chainID := new(big.Int)
	chainID.SetString(chainIDStr, 10)

	txParams := transaction.TxParams{
		To:       toAddress,
		Value:    amount,
		GasLimit: gasLimit,
		GasPrice: gasPrice,
		Nonce:    0,
		ChainID:  chainID,
	}

	tx := transaction.NewTransaction(txParams)
	
	signer := signer.NewSigner(chainID)
	signedTx, err := signer.SignTransaction(tx, privateKey)
	if err != nil {
		log.Fatal("Failed to sign transaction:", err)
	}

	serializedTx, err := signer.SerializeToHex(signedTx)
	if err != nil {
		log.Fatal("Failed to serialize transaction:", err)
	}

	fmt.Printf("Transaction details:\n")
	fmt.Printf("To: %s\n", toAddress)
	fmt.Printf("Amount (Wei): %s\n", amount.String())
	fmt.Printf("Gas Limit: %d\n", gasLimit)
	fmt.Printf("Gas Price: %s\n", gasPrice.String())
	fmt.Printf("Chain ID: %s\n", chainID.String())
	fmt.Printf("Nonce: %d\n", 0)
	fmt.Printf("\nSigned transaction hash: %s\n", signedTx.Hash().Hex())
	fmt.Printf("Serialized transaction (RLP hex): %s\n", serializedTx)
}