package main

import (
	"fmt"
	"log"

	"ethereum-signer/pkg/crypto"
)

func main() {
	privateKey, err := crypto.GeneratePrivateKey()
	if err != nil {
		log.Fatal("Failed to generate private key:", err)
	}

	privateKeyHex := crypto.PrivateKeyToHex(privateKey)
	address := crypto.GetPublicKeyAddress(privateKey)

	fmt.Printf("=== Ethereum Key Generator ===\n")
	fmt.Printf("Generated new Ethereum wallet:\n")
	fmt.Printf("Private Key: %s\n", privateKeyHex)
	fmt.Printf("Address: %s\n", address)
	fmt.Printf("\n=== Configuration ===\n")
	fmt.Printf("Add this to your .env file:\n")
	fmt.Printf("PRIVATE_KEY=%s\n", privateKeyHex)
}