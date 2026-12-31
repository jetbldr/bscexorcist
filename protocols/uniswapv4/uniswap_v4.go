// Package uniswapv4 provides swap event parsing for Uniswap V4 and compatible protocols.
package uniswapv4

import (
	"math/big"

	"github.com/48Club/bscexorcist/protocols/tools"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// V4Swap implements SwapEvent for Uniswap V4-style pools.
// Uniswap V4 PoolManager.Swap emits trader-perspective deltas:
// negative amount = trader pays token into the pool, positive amount = trader receives token.
type V4Swap struct {
	poolID  [32]byte // poolID is a 32-byte identifier for the pool, used as a unique pool identifier
	amount0 *big.Int
	amount1 *big.Int
}

// PairID returns a pseudo-address derived from the first 20 bytes of poolID.
func (s *V4Swap) PairID() common.Address {
	// Use the first 20 bytes of poolID as a virtual address
	return common.BytesToAddress(s.poolID[:20])
}

// IsToken0To1 returns true if the swap direction is token0 -> token1
// (trader pays token0: amount0 < 0, receives token1: amount1 > 0).
func (s *V4Swap) IsToken0To1() bool {
	return s.amount0.Sign() < 0 && s.amount1.Sign() > 0
}

// AmountIn returns the positive input magnitude for a valid bilateral swap, or 0 otherwise.
func (s *V4Swap) AmountIn() *big.Int {
	if s.amount0.Sign() < 0 && s.amount1.Sign() > 0 {
		return new(big.Int).Neg(s.amount0)
	}
	if s.amount1.Sign() < 0 && s.amount0.Sign() > 0 {
		return new(big.Int).Neg(s.amount1)
	}
	return big.NewInt(0)
}

// AmountOut returns the positive output magnitude for a valid bilateral swap, or 0 otherwise.
func (s *V4Swap) AmountOut() *big.Int {
	if s.amount0.Sign() < 0 && s.amount1.Sign() > 0 {
		return new(big.Int).Set(s.amount1)
	}
	if s.amount1.Sign() < 0 && s.amount0.Sign() > 0 {
		return new(big.Int).Set(s.amount0)
	}
	return big.NewInt(0)
}

// TraderTokenDeltas returns the trader's signed net token0/token1 balance changes
// (positive = received by trader, negative = paid by trader). Uniswap V4 Swap events
// emit trader-perspective deltas directly, so return independent copies.
func (s *V4Swap) TraderTokenDeltas() (dT0, dT1 *big.Int) {
	return new(big.Int).Set(s.amount0), new(big.Int).Set(s.amount1)
}

// AmountsReliable reports that V4 AmountIn/AmountOut and TraderTokenDeltas carry true
// swap amounts.
func (s *V4Swap) AmountsReliable() bool { return true }

// ParseSwap parses a Uniswap V4 Swap log into a V4Swap struct.
// Swap(bytes32 indexed id, address indexed sender, int128 amount0, int128 amount1, uint160 sqrtPriceX96, uint128 liquidity, int24 tick, uint24 fee)
// Requires 3 topics and at least 6 * 32 = 192 bytes of data.
// Returns nil if the log is not a valid swap event.
func ParseSwap(log *types.Log) *V4Swap {
	if log == nil || len(log.Topics) != 3 || len(log.Data) < 192 {
		return nil
	}

	var poolID [32]byte
	copy(poolID[:], log.Topics[1].Bytes())

	amount0 := tools.DecodeSignedInt256(log.Data[:32])
	amount1 := tools.DecodeSignedInt256(log.Data[32:64])

	return &V4Swap{
		poolID:  poolID,
		amount0: amount0,
		amount1: amount1,
	}
}
