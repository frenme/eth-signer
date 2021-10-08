package signer

import (
	"crypto/ecdsa"
	"encoding/hex"
	"math/big"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

type Signer struct {
	chainID *big.Int
}

func NewSigner(chainID *big.Int) *Signer {
	return &Signer{
		chainID: chainID,
	}
}

func (s *Signer) SignTransaction(tx *types.Transaction, privateKey *ecdsa.PrivateKey) (*types.Transaction, error) {
	var signer types.Signer
	
	switch tx.Type() {
	case types.DynamicFeeTxType:
		signer = types.NewLondonSigner(s.chainID)
	default:
		signer = types.NewEIP155Signer(s.chainID)
	}
	
	return types.SignTx(tx, signer, privateKey)
}

func (s *Signer) SerializeToRLP(tx *types.Transaction) ([]byte, error) {
	return rlp.EncodeToBytes(tx)
}

func (s *Signer) SerializeToHex(tx *types.Transaction) (string, error) {
	rlpBytes, err := s.SerializeToRLP(tx)
	if err != nil {
		return "", err
	}
	return "0x" + hex.EncodeToString(rlpBytes), nil
}