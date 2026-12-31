// Package uniswapv3 provides swap event parsing for Uniswap V3 and compatible protocols.
package uniswapv3

import (
	"math/big"

	"github.com/48Club/bscexorcist/protocols/tools"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

var (
	// PancakeSwap V3 Swap: 2 extra uint128 protocol fee words (7 static words = 224 bytes).
	pancakeV3SwapSig = common.HexToHash("0x19b47279256b2a23a1665c810c8d55a1758940ee09377d4f8d26497a3577dc83")
	// AlgebraPool Swap: 2 extra uint24 fee words (7 static words = 224 bytes).
	algebraV3SwapSig = common.HexToHash("0x121cb44ee54098b1a04743c487e7460d8dd429b27f88b1f4d4767396e1a59f79")
)

// V3Swap implements SwapEvent for Uniswap V3-style pools.
type V3Swap struct {
	pool       common.Address
	amount0    *big.Int
	amount1    *big.Int
	zeroForOne bool
}

// PairID returns the pool address.
func (s *V3Swap) PairID() common.Address {
	return s.pool
}

// IsToken0To1 returns true if the swap direction is token0 -> token1.
func (s *V3Swap) IsToken0To1() bool {
	return s.zeroForOne
}

// AmountIn returns the input amount for the swap.
func (s *V3Swap) AmountIn() *big.Int {
	if s.zeroForOne {
		return new(big.Int).Abs(s.amount0)
	}
	return new(big.Int).Abs(s.amount1)
}

// AmountOut returns the output amount for the swap.
func (s *V3Swap) AmountOut() *big.Int {
	if s.zeroForOne {
		return new(big.Int).Abs(s.amount1)
	}
	return new(big.Int).Abs(s.amount0)
}

// TraderTokenDeltas returns the trader's signed net token0/token1 balance changes
// (positive = received by trader, negative = paid by trader). Uniswap V3 Swap events
// record pool-perspective deltas, so trader deltas are their negations.
func (s *V3Swap) TraderTokenDeltas() (dT0, dT1 *big.Int) {
	return new(big.Int).Neg(s.amount0), new(big.Int).Neg(s.amount1)
}

// AmountsReliable reports that V3 AmountIn/AmountOut and TraderTokenDeltas carry true
// swap amounts.
func (s *V3Swap) AmountsReliable() bool { return true }

// ParseSwap parses a Uniswap V3 (or PancakeSwap V3 / Algebra) swap log into a V3Swap struct.
// All supported V3 Swap variants carry 3 topics (signature, indexed sender, indexed recipient).
// Standard Uniswap V3 requires >= 160 bytes (5 words); PancakeSwap V3 and Algebra require
// >= 224 bytes (7 words).
// Returns nil if the log is not a valid swap event.
func ParseSwap(log *types.Log) *V3Swap {
	if log == nil || len(log.Topics) != 3 {
		return nil
	}
	minData := 160
	if log.Topics[0] == pancakeV3SwapSig || log.Topics[0] == algebraV3SwapSig {
		minData = 224
	}
	if len(log.Data) < minData {
		return nil
	}

	amount0 := tools.DecodeSignedInt256(log.Data[:32])
	amount1 := tools.DecodeSignedInt256(log.Data[32:64])

	return &V3Swap{
		pool:       log.Address,
		amount0:    amount0,
		amount1:    amount1,
		zeroForOne: amount0.Cmp(amount1) > 0,
	}
}
