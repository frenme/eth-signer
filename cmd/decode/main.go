package main

import (
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: decode <hex_transaction>")
	}

	txHex := os.Args[1]
	if strings.HasPrefix(txHex, "0x") {
		txHex = txHex[2:]
	}

	txBytes, err := hex.DecodeString(txHex)
	if err != nil {
		log.Fatal("Failed to decode hex:", err)
	}

	var tx types.Transaction
	err = rlp.DecodeBytes(txBytes, &tx)
	if err != nil {
		log.Fatal("Failed to decode transaction:", err)
	}

	fmt.Printf("=== Transaction Decoder ===\n")
	fmt.Printf("Hash: %s\n", tx.Hash().Hex())
	fmt.Printf("Type: %d\n", tx.Type())
	fmt.Printf("Nonce: %d\n", tx.Nonce())
	fmt.Printf("To: %s\n", tx.To().Hex())
	fmt.Printf("Value: %s Wei\n", tx.Value().String())
	fmt.Printf("Gas Limit: %d\n", tx.Gas())

	switch tx.Type() {
	case types.DynamicFeeTxType:
		fmt.Printf("EIP-1559 Transaction:\n")
		fmt.Printf("Max Fee Per Gas: %s\n", tx.GasFeeCap().String())
		fmt.Printf("Max Priority Fee Per Gas: %s\n", tx.GasTipCap().String())
	case types.LegacyTxType:
		fmt.Printf("Legacy Transaction:\n")
		fmt.Printf("Gas Price: %s\n", tx.GasPrice().String())
	}

	if tx.ChainId() != nil {
		fmt.Printf("Chain ID: %s\n", tx.ChainId().String())
	}

	fmt.Printf("Data: %s\n", hex.EncodeToString(tx.Data()))
}