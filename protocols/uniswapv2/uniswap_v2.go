// Package uniswapv2 provides swap event parsing for Uniswap V2 and compatible protocols.
package uniswapv2

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// swapWithFeeSig is Swap(address indexed sender, uint256 amount0In, uint256 amount1In,
// uint256 amount0Out, uint256 amount1Out, address indexed to, uint256 fee) (5 static words = 160 bytes).
var swapWithFeeSig = common.HexToHash("0x606ecd02b3e3b4778f8e97b2e03351de14224efaa5fa64e62200afc9395c2499")

// V2Swap implements SwapEvent for Uniswap V2-style pools.
type V2Swap struct {
	pool       common.Address
	amount0In  *big.Int
	amount1In  *big.Int
	amount0Out *big.Int
	amount1Out *big.Int
}

// PairID returns the pool address.
func (s *V2Swap) PairID() common.Address {
	return s.pool
}

// IsToken0To1 returns true if the swap direction is token0 -> token1.
func (s *V2Swap) IsToken0To1() bool {
	delta0 := new(big.Int).Sub(s.amount0Out, s.amount0In) // > 0 means token0 is sent out
	delta1 := new(big.Int).Sub(s.amount1Out, s.amount1In) // > 0 means token1 is sent out
	return delta0.Sign() < 0 && delta1.Sign() > 0
}

// AmountIn returns the input amount for the swap.
func (s *V2Swap) AmountIn() *big.Int {
	delta0 := new(big.Int).Sub(s.amount0Out, s.amount0In)
	delta1 := new(big.Int).Sub(s.amount1Out, s.amount1In)
	if delta0.Sign() < 0 {
		return new(big.Int).Abs(delta0)
	}
	return new(big.Int).Abs(delta1)
}

// AmountOut returns the output amount for the swap.
func (s *V2Swap) AmountOut() *big.Int {
	delta0 := new(big.Int).Sub(s.amount0Out, s.amount0In)
	delta1 := new(big.Int).Sub(s.amount1Out, s.amount1In)
	if delta0.Sign() > 0 {
		return delta0
	}
	if delta1.Sign() > 0 {
		return delta1
	}
	return big.NewInt(0)
}

// TraderTokenDeltas returns the trader's signed net token0/token1 balance changes
// (positive = received by trader, negative = paid by trader).
func (s *V2Swap) TraderTokenDeltas() (dT0, dT1 *big.Int) {
	dT0 = new(big.Int).Sub(s.amount0Out, s.amount0In)
	dT1 = new(big.Int).Sub(s.amount1Out, s.amount1In)
	return dT0, dT1
}

// AmountsReliable reports that V2 AmountIn/AmountOut and TraderTokenDeltas carry true
// swap amounts.
func (s *V2Swap) AmountsReliable() bool { return true }

// ParseSwap parses a Uniswap V2 swap log into a V2Swap struct.
// Standard V2 Swap(address indexed sender, uint256, uint256, uint256, uint256, address indexed to)
// requires 3 topics and >= 128 bytes of data; the 7-argument fee variant (0x606ecd02...)
// requires 3 topics and >= 160 bytes of data.
// Returns nil if the log is not a valid swap event.
func ParseSwap(log *types.Log) *V2Swap {
	if log == nil || len(log.Topics) != 3 {
		return nil
	}
	minData := 128
	if log.Topics[0] == swapWithFeeSig {
		minData = 160
	}
	if len(log.Data) < minData {
		return nil
	}

	amount0In := new(big.Int).SetBytes(log.Data[:32])
	amount1In := new(big.Int).SetBytes(log.Data[32:64])
	amount0Out := new(big.Int).SetBytes(log.Data[64:96])
	amount1Out := new(big.Int).SetBytes(log.Data[96:128])

	return &V2Swap{
		pool:       log.Address,
		amount0In:  amount0In,
		amount1In:  amount1In,
		amount0Out: amount0Out,
		amount1Out: amount1Out,
	}
}
