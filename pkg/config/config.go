package config

import (
	"math/big"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	PrivateKey      string
	ToAddress       string
	AmountWei       *big.Int
	GasLimit        uint64
	GasPrice        *big.Int
	GasFeeCap       *big.Int
	GasTipCap       *big.Int
	UseEIP1559      bool
	ChainID         *big.Int
	RpcURL          string
	AutoNonce       bool
	AutoGasPrice    bool
	SendTransaction bool
}

func LoadFromEnv() *Config {
	config := &Config{}
	
	config.PrivateKey = os.Getenv("PRIVATE_KEY")
	config.ToAddress = os.Getenv("TO_ADDRESS")
	config.RpcURL = os.Getenv("RPC_URL")
	
	amountWei := os.Getenv("AMOUNT_WEI")
	if amountWei == "" {
		amountWei = "1000000000000000000"
	}
	config.AmountWei = new(big.Int)
	config.AmountWei.SetString(amountWei, 10)
	
	gasLimitStr := os.Getenv("GAS_LIMIT")
	if gasLimitStr == "" {
		gasLimitStr = "21000"
	}
	config.GasLimit, _ = strconv.ParseUint(gasLimitStr, 10, 64)
	
	gasPriceStr := os.Getenv("GAS_PRICE")
	if gasPriceStr == "" {
		gasPriceStr = "20000000000"
	}
	config.GasPrice = new(big.Int)
	config.GasPrice.SetString(gasPriceStr, 10)
	
	gasFeeCapStr := os.Getenv("GAS_FEE_CAP")
	if gasFeeCapStr == "" {
		gasFeeCapStr = "30000000000"
	}
	config.GasFeeCap = new(big.Int)
	config.GasFeeCap.SetString(gasFeeCapStr, 10)
	
	gasTipCapStr := os.Getenv("GAS_TIP_CAP")
	if gasTipCapStr == "" {
		gasTipCapStr = "2000000000"
	}
	config.GasTipCap = new(big.Int)
	config.GasTipCap.SetString(gasTipCapStr, 10)
	
	chainIDStr := os.Getenv("CHAIN_ID")
	if chainIDStr == "" {
		chainIDStr = "1"
	}
	config.ChainID = new(big.Int)
	config.ChainID.SetString(chainIDStr, 10)
	
	config.UseEIP1559 = strings.ToLower(os.Getenv("USE_EIP1559")) == "true"
	config.AutoNonce = strings.ToLower(os.Getenv("AUTO_NONCE")) == "true"
	config.AutoGasPrice = strings.ToLower(os.Getenv("AUTO_GAS_PRICE")) == "true"
	config.SendTransaction = strings.ToLower(os.Getenv("SEND_TRANSACTION")) == "true"
	
	return config
}