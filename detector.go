// Package bscexorcist provides sandwich attack detection for BSC transaction bundles.
package bscexorcist

import (
	"fmt"
	"math/big"

	"github.com/48Club/bscexorcist/protocols"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// sandwichTolPercent is the allowed mismatch, in percent of the larger side, between
// the asset acquired by the front-run and the asset disposed by the back-run. A genuine
// attacker unwinds almost exactly what it acquired (residual ~0; real captures sit
// within a few percent), so a small tolerance separates true sandwiches from unrelated
// trades that merely share a pool and direction.
const sandwichTolPercent = 15

// swapDirections records each swap direction observed in one transaction on a pool.
// Swap counts do not measure the volume traded in either direction, so retaining both
// directions as a 2-bit set prevents dust reverse swaps (1v1 ties or 1v2+ count flips)
// from hiding or inverting a transaction's real direction.
type swapDirections struct {
	token0To1 bool
	token1To0 bool
}

// swapLeg is one transaction's aggregated activity on a single pool: the set of swap
// directions observed, the trader's signed net receipt of token0/token1 (positive =
// received), and whether every swap's amounts are reliable for conservation checks.
type swapLeg struct {
	dirs     swapDirections
	dT0, dT1 *big.Int
	reliable bool
}

// DetectSandwichForBundle analyzes a bundle of transaction logs to identify potential sandwich attacks.
// Returns an error if a sandwich pattern is detected in any pool within the bundle.
func DetectSandwichForBundle(bundleLogs [][]*types.Log) error {
	if len(bundleLogs) < 3 {
		return nil
	}

	poolLegs := make(map[common.Address][]swapLeg)
	for _, txLogs := range bundleLogs {
		// Each entry represents one transaction's aggregated activity on a pool, so a
		// split swap or multi-hop route within one tx can only contribute one leg of a
		// match on this pool. A genuine sandwich keeps its front-run, victim, and
		// back-run in separate transactions, so per-tx aggregation never hides a real
		// attack while preventing single-tx multi-swaps from fabricating Buy-Buy-Sell.
		for poolID, leg := range legsPerPool(txLogs) {
			poolLegs[poolID] = append(poolLegs[poolID], leg)
		}
	}

	for pool, legs := range poolLegs {
		if isSandwich(legs) {
			return fmt.Errorf("sandwich attack detected on pool: %s", pool.Hex())
		}
	}

	return nil
}

// legsPerPool aggregates all valid swaps in a single transaction into one leg per pool:
// the 2-bit set of observed swap directions plus the trader's signed net token0/token1
// receipt. Direction is never voted by swap count, so dust reverse swaps in the same
// transaction cannot tie-drop or flip a leg's direction.
//
// For reliable-amount protocols (Uniswap V2/V3/V4, PancakeSwap V4), each swap log is
// validated individually using its raw signed trader token deltas (dT0, dT1): a valid
// bilateral trade must strictly exchange one token for the other (dT0 < 0 && dT1 > 0 or
// dT0 > 0 && dT1 < 0). Anomalous one-sided (zero-amount on one side), all-zero, or
// same-sign events are ignored rather than fabricating counterparty amounts, stitching
// unrelated one-sided logs into a bilateral leg, or downgrading the pool to unreliable
// direction-only fallback.
//
// A leg is reliable only if every participating swap on the pool is reliable (a pool is
// single-protocol, so this is all-or-nothing in practice).
func legsPerPool(txLogs []*types.Log) map[common.Address]swapLeg {
	type accum struct {
		dirs     swapDirections
		dT0, dT1 *big.Int
		reliable bool
	}
	byPool := make(map[common.Address]*accum)
	for _, swap := range protocols.ParseSwapEvents(txLogs) {
		poolID := swap.PairID()
		if swap.AmountsReliable() {
			var dT0, dT1 *big.Int
			if dp, ok := swap.(protocols.TokenDeltaProvider); ok {
				dT0, dT1 = dp.TraderTokenDeltas()
			} else {
				amtIn, amtOut := swap.AmountIn(), swap.AmountOut()
				if amtIn == nil || amtOut == nil || amtIn.Sign() == 0 || amtOut.Sign() == 0 {
					continue
				}
				var in, out big.Int
				in.Abs(amtIn)
				out.Abs(amtOut)
				if swap.IsToken0To1() {
					dT0 = new(big.Int).Neg(&in)
					dT1 = new(big.Int).Set(&out)
				} else {
					dT0 = new(big.Int).Set(&out)
					dT1 = new(big.Int).Neg(&in)
				}
			}
			if dT0 == nil || dT1 == nil {
				continue
			}
			s0, s1 := dT0.Sign(), dT1.Sign()
			is0To1 := s0 < 0 && s1 > 0
			is1To0 := s0 > 0 && s1 < 0
			if !is0To1 && !is1To0 {
				continue
			}
			a := byPool[poolID]
			if a == nil {
				a = &accum{dT0: new(big.Int), dT1: new(big.Int), reliable: true}
				byPool[poolID] = a
			}
			if is0To1 {
				a.dirs.token0To1 = true
			} else {
				a.dirs.token1To0 = true
			}
			a.dT0.Add(a.dT0, dT0)
			a.dT1.Add(a.dT1, dT1)
		} else {
			a := byPool[poolID]
			if a == nil {
				a = &accum{dT0: new(big.Int), dT1: new(big.Int), reliable: false}
				byPool[poolID] = a
			}
			a.reliable = false
			if swap.IsToken0To1() {
				a.dirs.token0To1 = true
			} else {
				a.dirs.token1To0 = true
			}
		}
	}

	legs := make(map[common.Address]swapLeg, len(byPool))
	for poolID, a := range byPool {
		legs[poolID] = swapLeg{
			dirs:     a.dirs,
			dT0:      a.dT0,
			dT1:      a.dT1,
			reliable: a.reliable,
		}
	}
	return legs
}

// isSandwich reports whether a pool's per-transaction legs (in execution order) form a
// sandwich, distinguishing a real attack from unrelated trades that merely share a pool
// and direction (e.g. one searcher's incidental swap plus another's multi-leg arbitrage).
//
// For reliable-amount pools the verdict is asset conservation around a bracketed victim: a
// front-run whose acquired asset is sold back by a later back-run, with the victim trading
// the same direction in between. This is sender-agnostic — the bought amount equals the
// sold-back amount regardless of which addresses sign the legs — so it still catches
// sandwiches spread across multiple addresses. A conserving bracket is a front leg and
// victim in one direction followed by a back leg in the other, so it already entails the
// Buy-Buy-Sell / Sell-Sell-Buy shape; the separate directional pre-check is therefore
// redundant here and is skipped (it would only ever agree).
//
// DODO/FourMeme amounts cannot be reconciled (indexed by token, or zero), so there is
// nothing to conserve; those pools fall back to flagging on the observed swap directions
// alone, preserving mixed directions per transaction.
func isSandwich(legs []swapLeg) bool {
	if len(legs) < 3 {
		return false
	}

	for _, l := range legs {
		if !l.reliable {
			dirs := make([]swapDirections, len(legs))
			for i, leg := range legs {
				dirs[i] = leg.dirs
			}
			return hasDirectionalPattern(dirs)
		}
	}

	// A buy side of token0->token1 makes token1 the asset (Buy-Buy-Sell); the reverse
	// makes token0 the asset (Sell-Sell-Buy). Try both orientations.
	return conserves(legs, true) || conserves(legs, false)
}

// conserves checks the asset-conservation condition for one orientation. buySide selects
// the front/victim direction; the asset token is token1 when buySide is true, else token0.
//
// For each candidate victim leg it builds the front-run as the single contiguous run of
// same-direction legs nearest the victim (walking backward), and the back-run as the
// contiguous run of opposite-direction legs nearest it (walking forward), then flags when
// some front run total matches some back run total within tolerance. Accumulating inward
// from the victim and trying each partial sum absorbs a front-run or back-run split across
// several adjacent transactions, while a nearer partial sum winning excludes an incidental
// same-direction trade that sits further out.
//
// The run is genuinely contiguous: a non-qualifying leg that falls *inside* the run ends
// it, so legs on opposite sides of an interruption are never stitched into one total —
// e.g. buy 40, sell 10, buy 60 yields front candidates 40 and 60, never 100. An unrelated
// trade may, however, sit between the run and the victim (a leading gap is skipped): real
// bundles do interleave an unrelated swap between the front-run and the victim, yet keep
// the front-run itself in consecutive transactions.
//
// For mixed-direction transactions on reliable pools, signed net token flows (dT0, dT1)
// determine economic direction and magnitude rather than swap counts:
//   - a net buy of the asset requires observing the buy direction AND paying the quote
//     token while receiving the asset (dQuote < 0 && dAsset > 0);
//   - a net sell of the asset requires observing the sell direction AND receiving the
//     quote token while paying the asset (dQuote > 0 && dAsset < 0).
//
// This ensures:
//  1. A genuine front-run or back-run padded with dust reverse swaps (1v1 tie or 1v2+
//     majority flip) still keeps its true net direction and conserved inventory size.
//  2. A self-hedging round-trip (net zero or pure fee loss where both dT0, dT1 <= 0)
//     qualifies in neither direction and cannot fabricate a front, victim, or back-run.
func conserves(legs []swapLeg, buySide bool) bool {
	isNetBuy := func(l swapLeg) bool {
		if l.dT0 == nil || l.dT1 == nil {
			return false
		}
		if buySide {
			return l.dirs.token0To1 && l.dT0.Sign() < 0 && l.dT1.Sign() > 0
		}
		return l.dirs.token1To0 && l.dT0.Sign() > 0 && l.dT1.Sign() < 0
	}
	isNetSell := func(l swapLeg) bool {
		if l.dT0 == nil || l.dT1 == nil {
			return false
		}
		if buySide {
			return l.dirs.token1To0 && l.dT0.Sign() > 0 && l.dT1.Sign() < 0
		}
		return l.dirs.token0To1 && l.dT0.Sign() < 0 && l.dT1.Sign() > 0
	}
	assetDelta := func(l swapLeg) *big.Int {
		if buySide {
			return l.dT1
		}
		return l.dT0
	}

	for vi := range legs {
		// A sandwiched victim trades the same net direction as the front-run and
		// net-acquires the asset (paying quote token, receiving asset token).
		if !isNetBuy(legs[vi]) {
			continue
		}
		// front-run partial sums: the contiguous run of legs that net-acquired the asset
		// in the front direction, nearest the victim first (ascending). A leading gap of
		// unrelated legs is skipped; the first non-qualifying leg after the run starts
		// ends it.
		var front []*big.Int
		acc := new(big.Int)
		for i := vi - 1; i >= 0; i-- {
			if isNetBuy(legs[i]) {
				acc = new(big.Int).Add(acc, assetDelta(legs[i]))
				front = append(front, acc)
			} else if len(front) > 0 {
				break // interruption inside the run
			}
		}
		// back-run partial sums: the contiguous run of legs that net-disposed the asset
		// in the opposite direction, nearest the victim first (ascending), same gap/break
		// rule.
		var back []*big.Int
		acc = new(big.Int)
		for i := vi + 1; i < len(legs); i++ {
			if isNetSell(legs[i]) {
				acc = new(big.Int).Sub(acc, assetDelta(legs[i])) // accumulate the positive magnitude
				back = append(back, acc)
			} else if len(back) > 0 {
				break // interruption inside the run
			}
		}
		// Both runs are ascending, so a within-tolerance pair (if any) is found by a
		// two-pointer sweep: advancing the smaller side can only discard a value that is
		// already too small to match anything remaining on the other side.
		i, j := 0, 0
		for i < len(front) && j < len(back) {
			if withinTol(front[i], back[j]) {
				return true
			}
			if front[i].Cmp(back[j]) < 0 {
				i++
			} else {
				j++
			}
		}
	}
	return false
}

// withinTol reports whether positive x and y are within sandwichTolPercent of each other,
// measured against the larger of the two. Non-positive or nil values never match.
func withinTol(x, y *big.Int) bool {
	if x == nil || y == nil || x.Sign() <= 0 || y.Sign() <= 0 {
		return false
	}
	max := x
	if y.Cmp(max) > 0 {
		max = y
	}
	var diff, lhs, rhs big.Int
	diff.Sub(x, y)
	diff.Abs(&diff)
	// diff/max <= sandwichTolPercent/100  <=>  diff*100 <= sandwichTolPercent*max
	lhs.Mul(&diff, big.NewInt(100))
	rhs.Mul(big.NewInt(sandwichTolPercent), max)
	return lhs.Cmp(&rhs) <= 0
}

// hasDirectionalPattern reports whether per-transaction swap direction sets contain a
// Buy-Buy-Sell (i.token0To1 && j.token0To1 && k.token1To0) or Sell-Sell-Buy
// (i.token1To0 && j.token1To0 && k.token0To1) subsequence across three distinct
// transactions (i < j < k).
//
// A single left-to-right pass suffices: before counting the current transaction k, buys
// and sells hold the exact counts of prior transactions (< k) that exhibited each
// direction. Checking completion before updating counters guarantees three distinct
// transactions even when a transaction exhibits both directions.
func hasDirectionalPattern(directions []swapDirections) bool {
	if len(directions) < 3 {
		return false
	}
	buys, sells := 0, 0
	for _, d := range directions {
		if d.token1To0 && buys >= 2 {
			return true // Buy-Buy-Sell
		}
		if d.token0To1 && sells >= 2 {
			return true // Sell-Sell-Buy
		}
		if d.token0To1 {
			buys++
		}
		if d.token1To0 {
			sells++
		}
	}
	return false
}
