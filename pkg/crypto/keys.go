package crypto

import (
	"crypto/ecdsa"
	"encoding/hex"
	"errors"

	"github.com/ethereum/go-ethereum/crypto"
)

func GeneratePrivateKey() (*ecdsa.PrivateKey, error) {
	return crypto.GenerateKey()
}

func PrivateKeyFromHex(hexKey string) (*ecdsa.PrivateKey, error) {
	if hexKey == "" {
		return nil, errors.New("private key cannot be empty")
	}
	
	if len(hexKey) == 66 && hexKey[:2] == "0x" {
		hexKey = hexKey[2:]
	}
	
	if len(hexKey) != 64 {
		return nil, errors.New("private key must be 64 hex characters")
	}
	
	keyBytes, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, err
	}
	
	return crypto.ToECDSA(keyBytes)
}

func PrivateKeyToHex(privateKey *ecdsa.PrivateKey) string {
	return hex.EncodeToString(crypto.FromECDSA(privateKey))
}

func GetPublicKeyAddress(privateKey *ecdsa.PrivateKey) string {
	return crypto.PubkeyToAddress(privateKey.PublicKey).Hex()
}

func IsValidAddress(address string) bool {
	if len(address) != 42 {
		return false
	}
	if address[:2] != "0x" {
		return false
	}
	_, err := hex.DecodeString(address[2:])
	return err == nil
}