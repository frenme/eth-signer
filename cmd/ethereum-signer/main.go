package main

import (
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"

	"ethereum-signer/internal/version"
	"ethereum-signer/pkg/crypto"
	"ethereum-signer/pkg/rpc"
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
	
	if !crypto.IsValidAddress(toAddress) {
		log.Fatal("Invalid TO_ADDRESS format")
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

	gasFeeCapStr := os.Getenv("GAS_FEE_CAP")
	if gasFeeCapStr == "" {
		gasFeeCapStr = "30000000000"
	}

	gasTipCapStr := os.Getenv("GAS_TIP_CAP")
	if gasTipCapStr == "" {
		gasTipCapStr = "2000000000"
	}

	useEIP1559 := strings.ToLower(os.Getenv("USE_EIP1559")) == "true"

	chainIDStr := os.Getenv("CHAIN_ID")
	if chainIDStr == "" {
		chainIDStr = "1"
	}

	privateKey, err := crypto.PrivateKeyFromHex(privateKeyHex)
	if err != nil {
		log.Fatal("Invalid private key:", err)
	}

	fromAddress := crypto.GetPublicKeyAddress(privateKey)
	fmt.Printf("=== Ethereum Transaction Signer v%s ===\n", version.GetVersion())
	fmt.Printf("From address: %s\n", fromAddress)

	amount := new(big.Int)
	amount.SetString(amountWei, 10)

	gasLimit, _ := strconv.ParseUint(gasLimitStr, 10, 64)
	gasPrice := new(big.Int)
	gasPrice.SetString(gasPriceStr, 10)

	gasFeeCap := new(big.Int)
	gasFeeCap.SetString(gasFeeCapStr, 10)

	gasTipCap := new(big.Int)
	gasTipCap.SetString(gasTipCapStr, 10)

	chainID := new(big.Int)
	chainID.SetString(chainIDStr, 10)

	var nonce uint64 = 0
	autoNonce := strings.ToLower(os.Getenv("AUTO_NONCE")) == "true"
	autoGasPrice := strings.ToLower(os.Getenv("AUTO_GAS_PRICE")) == "true"
	shouldSend := strings.ToLower(os.Getenv("SEND_TRANSACTION")) == "true"
	rpcURL := os.Getenv("RPC_URL")

	if (autoNonce || autoGasPrice) && rpcURL != "" {
		fmt.Printf("Connecting to RPC: %s\n", rpcURL)
		client, err := rpc.NewClient(rpcURL)
		if err != nil {
			log.Printf("Warning: Failed to connect to RPC: %v", err)
		} else {
			defer client.Close()

			if autoNonce {
				fetchedNonce, err := client.GetNonce(fromAddress)
				if err != nil {
					log.Printf("Warning: Failed to get nonce from RPC: %v", err)
				} else {
					nonce = fetchedNonce
					fmt.Printf("Auto-fetched nonce: %d\n", nonce)
				}
			}

			if autoGasPrice {
				fetchedGasPrice, err := client.GetGasPrice()
				if err != nil {
					log.Printf("Warning: Failed to get gas price from RPC: %v", err)
				} else {
					gasPrice = fetchedGasPrice
					fmt.Printf("Auto-fetched gas price: %s\n", gasPrice.String())
				}
			}
		}
	}

	txParams := transaction.TxParams{
		To:        toAddress,
		Value:     amount,
		GasLimit:  gasLimit,
		GasPrice:  gasPrice,
		GasFeeCap: gasFeeCap,
		GasTipCap: gasTipCap,
		Nonce:     nonce,
		ChainID:   chainID,
		IsEIP1559: useEIP1559,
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

	fmt.Printf("\n=== Transaction Details ===\n")
	fmt.Printf("To: %s\n", toAddress)
	fmt.Printf("Amount (Wei): %s\n", amount.String())
	fmt.Printf("Gas Limit: %d\n", gasLimit)
	
	if useEIP1559 {
		fmt.Printf("EIP-1559 Transaction:\n")
		fmt.Printf("Max Fee Per Gas: %s\n", gasFeeCap.String())
		fmt.Printf("Max Priority Fee Per Gas: %s\n", gasTipCap.String())
	} else {
		fmt.Printf("Legacy Transaction:\n")
		fmt.Printf("Gas Price: %s\n", gasPrice.String())
	}
	
	fmt.Printf("Chain ID: %s\n", chainID.String())
	fmt.Printf("Nonce: %d\n", nonce)
	fmt.Printf("\nSigned transaction hash: %s\n", signedTx.Hash().Hex())
	fmt.Printf("Serialized transaction (RLP hex): %s\n", serializedTx)

	if shouldSend && rpcURL != "" {
		fmt.Printf("\nSending transaction...\n")
		client, err := rpc.NewClient(rpcURL)
		if err != nil {
			log.Printf("Failed to connect to RPC for sending: %v", err)
			return
		}
		defer client.Close()

		txHash, err := client.SendTransaction(serializedTx)
		if err != nil {
			log.Printf("Failed to send transaction: %v", err)
			return
		}

		fmt.Printf("Transaction sent! Hash: %s\n", txHash)
	} else {
		fmt.Printf("\nTransaction not sent. To send, set SEND_TRANSACTION=true and provide RPC_URL\n")
	}
}