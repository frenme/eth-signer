package transaction

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type TxParams struct {
	To       string
	Value    *big.Int
	GasLimit uint64
	GasPrice *big.Int
	Nonce    uint64
	ChainID  *big.Int
}

func NewTransaction(params TxParams) *types.Transaction {
	to := common.HexToAddress(params.To)
	
	return types.NewTransaction(
		params.Nonce,
		to,
		params.Value,
		params.GasLimit,
		params.GasPrice,
		nil,
	)
}

func NewLegacyTransaction(params TxParams) *types.LegacyTx {
	to := common.HexToAddress(params.To)
	
	return &types.LegacyTx{
		Nonce:    params.Nonce,
		To:       &to,
		Value:    params.Value,
		Gas:      params.GasLimit,
		GasPrice: params.GasPrice,
		Data:     nil,
	}
}