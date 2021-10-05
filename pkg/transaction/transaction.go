package transaction

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type TxParams struct {
	To             string
	Value          *big.Int
	GasLimit       uint64
	GasPrice       *big.Int
	GasFeeCap      *big.Int
	GasTipCap      *big.Int
	Nonce          uint64
	ChainID        *big.Int
	IsEIP1559      bool
}

func NewTransaction(params TxParams) *types.Transaction {
	to := common.HexToAddress(params.To)
	
	if params.IsEIP1559 {
		return types.NewTx(&types.DynamicFeeTx{
			ChainID:   params.ChainID,
			Nonce:     params.Nonce,
			GasTipCap: params.GasTipCap,
			GasFeeCap: params.GasFeeCap,
			Gas:       params.GasLimit,
			To:        &to,
			Value:     params.Value,
			Data:      nil,
		})
	}
	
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