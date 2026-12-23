package network

import (
	"encoding/json"
	"fmt"
	"sort"
	"sync"

	"github.com/soden46/hyperlux-chain/ledger"
	"github.com/soden46/hyperlux-chain/wallet"
)

func StartGossip() {
	sb, sm := getSubs()
	if sb == nil && sm == nil {
		fmt.Println("🗣️ Gossip (local-only): P2P not active")
		return
	}
	fmt.Println("🗣️ Gossip protocol started")

	go func() {
		if sb == nil { return }
		for {
			msg, err := sb.Next(nil)
			if err != nil { return }
			var blk ledger.Block
			if err := json.Unmarshal(msg.Data, &blk); err != nil {
				continue
			}
			// TODO: verifikasi blok (validator sig, root, dll)
			ledger.Blockchain = append(ledger.Blockchain, blk)
			ledger.SaveBlockchain()
			fmt.Printf("📥 Received block %d from peer (hash=%.12s...)\n", blk.Index, blk.Hash)
		}
	}()

	go func() {
		if sm == nil { return }
		for {
			msg, err := sm.Next(nil)
			if err != nil { return }
			mb, err := decodeMiniBlock(msg.Data)
			if err != nil || !VerifyMiniBlock(mb) {
				continue
			}
			select {
			case miniBlockBus <- mb:
			default:
			}
		}
	}()
}

// ================= Step 4: Proposal / Vote handling =================

type proposalRecord struct {
	block  ledger.Block
	hash   string
	height int
}

var (
	proposalMu     sync.Mutex
	proposals      = map[int]proposalRecord{}
	votesRecv      = map[int]map[string]ledger.Vote{}
	appliedHeights = map[int]bool{}
)

// sortedValidators returns validators sorted by address for round-robin.
func sortedValidators() []ledger.ValidatorDef {
	vs := make([]ledger.ValidatorDef, len(ledger.Validators))
	copy(vs, ledger.Validators)
	sort.Slice(vs, func(i, j int) bool {
		return vs[i].Address < vs[j].Address
	})
	return vs
}

// expectedProposer returns the round-robin proposer for the given height.
func expectedProposer(height int) string {
	vs := sortedValidators()
	if len(vs) == 0 {
		return ""
	}
	return vs[height%len(vs)].Address
}

// HandleProposal processes a block proposal from a peer.
// It validates proposer (round-robin), validates block under ChainMu,
// records a vote via TryVote, and signs the vote. It does NOT apply the block.
func HandleProposal(block ledger.Block, w *wallet.Wallet) error {
	exp := expectedProposer(block.Index)
	if exp == "" {
		return fmt.Errorf("no validators registered")
	}
	if block.Proposer != exp {
		return fmt.Errorf("proposer mismatch: got %s want %s", block.Proposer, exp)
	}

	ledger.ChainMu.Lock()
	valid := ledger.ValidateBlock(block)
	ledger.ChainMu.Unlock()
	if !valid {
		return fmt.Errorf("invalid block")
	}

	if err := ledger.TryVote(block.Index, block.Proposer); err != nil {
		return fmt.Errorf("try vote: %w", err)
	}

	sig, err := ledger.SignVote(w, block.Index, block.Hash, true)
	if err != nil {
		return fmt.Errorf("sign vote: %w", err)
	}
	vote := ledger.Vote{
		Height:        block.Index,
		Hash:          block.Hash,
		Yes:           true,
		ValidatorAddr: block.Proposer,
		Signature:     sig,
	}

	proposalMu.Lock()
	defer proposalMu.Unlock()
	proposals[block.Index] = proposalRecord{block: block, hash: block.Hash, height: block.Index}
	if votesRecv[block.Index] == nil {
		votesRecv[block.Index] = map[string]ledger.Vote{}
	}
	votesRecv[block.Index][block.Proposer] = vote

	return nil
}

// HandleVote processes an incoming vote from a peer.
// It verifies signature, height/hash match against stored proposal,
// one vote per validator. When quorum reached, builds QuorumCert and
// applies the block exactly once.
func HandleVote(vote ledger.Vote) error {
	proposalMu.Lock()
	rec, ok := proposals[vote.Height]
	if !ok {
		proposalMu.Unlock()
		return fmt.Errorf("no proposal for height %d", vote.Height)
	}
	if votesRecv[vote.Height] == nil {
		votesRecv[vote.Height] = map[string]ledger.Vote{}
	}
	if _, exists := votesRecv[vote.Height][vote.ValidatorAddr]; exists {
		proposalMu.Unlock()
		return fmt.Errorf("validator %s already voted at height %d", vote.ValidatorAddr, vote.Height)
	}

	if !ledger.VerifyVote(vote) {
		proposalMu.Unlock()
		return fmt.Errorf("invalid vote signature")
	}

	if vote.Height != rec.height || vote.Hash != rec.hash {
		proposalMu.Unlock()
		return fmt.Errorf("vote height/hash mismatch")
	}

	votesRecv[vote.Height][vote.ValidatorAddr] = vote

	yesCount := 0
	for _, v := range votesRecv[vote.Height] {
		if v.Yes {
			yesCount++
		}
	}

	n := len(ledger.Validators)
	threshold := 2*n/3 + 1
	quorumReached := yesCount >= threshold

	var shouldApply bool
	var votesToApply []ledger.Vote
	var blockToApply ledger.Block
	if quorumReached && !appliedHeights[vote.Height] {
		appliedHeights[vote.Height] = true
		shouldApply = true
		for _, v := range votesRecv[vote.Height] {
			if v.Yes {
				votesToApply = append(votesToApply, v)
			}
		}
		blockToApply = rec.block
		delete(proposals, vote.Height)
		delete(votesRecv, vote.Height)
	}
	proposalMu.Unlock()

	if shouldApply {
		qc := ledger.QuorumCert{Votes: votesToApply}
		qcStr := ledger.EncodeQuorumCert(&qc)
		blockToApply.QuorumCert = qcStr
		if err := ledger.ApplyBlock(blockToApply); err != nil {
			return fmt.Errorf("apply block: %w", err)
		}
		fmt.Printf("✅ Block %d applied via quorum cert (%d/%d YES)\n", blockToApply.Index, yesCount, n)
	}
	return nil
}
