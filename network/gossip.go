package network

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"sync"
	"time"

	"github.com/soden46/hyperlux-chain/ledger"
	"github.com/soden46/hyperlux-chain/wallet"
)

// maxGossipMsgSize adalah batas ukuran pesan gossip (4 MB).
const maxGossipMsgSize = 4 * 1024 * 1024

// receivedMsg adalah hasil decoding pesan dari pubsub subscription.
type receivedMsg struct {
	Data []byte
	From string
}

// gossipEnvelope enveloppes pesan gossip dengan tipe dan payload.
type gossipEnvelope struct {
	Type string `json:"type"`
	Data []byte `json:"data"`
}

// jsonMsg marshalkan nilai ke gossipEnvelope JSON.
func jsonMsg(t string, v interface{}) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return json.Marshal(gossipEnvelope{Type: t, Data: data})
}

// ================= Gossip =================

func StartGossip() {
	sb, sm, sp, sv, stx := getSubs()
	if sb == nil && sm == nil && sp == nil && sv == nil && stx == nil {
		fmt.Println("🗣️ Gossip (local-only): P2P not active")
		return
	}
	fmt.Println("🗣️ Gossip protocol started")

	// Loop blok dari peer -> HandleProposal (tidak append langsung).
	go func() {
		if sb == nil {
			return
		}
		for {
			msg, err := sb.Next(context.Background())
			if err != nil {
				return
			}
			rm, ok := msg.(receivedMsg)
			if !ok {
				continue
			}
			if len(rm.Data) > maxGossipMsgSize {
				fmt.Printf("⚠️ Gossip block too large: %d bytes (max %d)\n", len(rm.Data), maxGossipMsgSize)
				continue
			}
			if rm.From == GetGossipNodeID() {
				continue
			}
			var blk ledger.Block
			if err := json.Unmarshal(rm.Data, &blk); err != nil {
				continue
			}
			w := nodeWallet()
			if w == nil {
				fmt.Printf("📥 Block %d from peer ignored (no local wallet)\n", blk.Index)
				continue
			}
			// Legacy block topic is superseded by the signed proposal topic.
			continue
		}
	}()

	// Loop proposal -> HandleProposal -> siarkan vote hasilnya.
	go func() {
		if sp == nil {
			return
		}
		for {
			msg, err := sp.Next(context.Background())
			if err != nil {
				return
			}
			rm, ok := msg.(receivedMsg)
			if !ok {
				continue
			}
			if len(rm.Data) > maxGossipMsgSize {
				fmt.Printf("⚠️ Gossip proposal too large: %d bytes (max %d)\n", len(rm.Data), maxGossipMsgSize)
				continue
			}
			if rm.From == GetGossipNodeID() {
				continue
			}
			var env gossipEnvelope
			if err := json.Unmarshal(rm.Data, &env); err != nil {
				continue
			}
			if env.Type != "proposal" {
				continue
			}
			var prop ledger.Proposal
			if err := json.Unmarshal(env.Data, &prop); err != nil {
				continue
			}
			if !ledger.VerifyProposal(prop) {
				continue
			}
			w := nodeWallet()
			if w == nil {
				fmt.Printf("📥 Proposal %d ignored (no local wallet)\n", prop.Block.Index)
				continue
			}
			vote, err := HandleProposal(prop, w)
			if err != nil {
				fmt.Printf("📥 Proposal %d rejected: %v\n", prop.Block.Index, err)
				continue
			}
			if err := BroadcastVote(vote); err != nil {
				fmt.Printf("⚠️ Gagal siarkan vote: %v\n", err)
			}
			fmt.Printf("📥 Proposal %d dari peer, vote siarkan\n", prop.Block.Index)
		}
	}()

	// Loop vote -> HandleVote.
	go func() {
		if sv == nil {
			return
		}
		for {
			msg, err := sv.Next(context.Background())
			if err != nil {
				return
			}
			rm, ok := msg.(receivedMsg)
			if !ok {
				continue
			}
			if len(rm.Data) > maxGossipMsgSize {
				fmt.Printf("⚠️ Gossip vote too large: %d bytes (max %d)\n", len(rm.Data), maxGossipMsgSize)
				continue
			}
			if rm.From == GetGossipNodeID() {
				continue
			}
			var env gossipEnvelope
			if err := json.Unmarshal(rm.Data, &env); err != nil {
				continue
			}
			if env.Type != "vote" {
				continue
			}
			var v ledger.Vote
			if err := json.Unmarshal(env.Data, &v); err != nil {
				continue
			}
			if err := HandleVote(v); err != nil {
				fmt.Printf("📥 Vote ditolak: %v\n", err)
				continue
			}
			fmt.Printf("📥 Vote height %d dari peer diterima\n", v.Height)
		}
	}()

	// Loop transaksi -> GatewayAcceptTx (tidak disiarkan ulang terus-menerus).
	go func() {
		if stx == nil {
			return
		}
		for {
			msg, err := stx.Next(context.Background())
			if err != nil {
				return
			}
			rm, ok := msg.(receivedMsg)
			if !ok {
				continue
			}
			if len(rm.Data) > maxGossipMsgSize {
				fmt.Printf("⚠️ Gossip tx too large: %d bytes (max %d)\n", len(rm.Data), maxGossipMsgSize)
				continue
			}
			if rm.From == GetGossipNodeID() {
				continue
			}
			var env gossipEnvelope
			if err := json.Unmarshal(rm.Data, &env); err != nil {
				continue
			}
			if env.Type != "tx" {
				continue
			}
			var tx ledger.Transaction
			if err := json.Unmarshal(env.Data, &tx); err != nil {
				continue
			}
			if err := GatewayAcceptTx(tx); err != nil {
				fmt.Printf("📥 Tx ditolak: %v\n", err)
				continue
			}
			fmt.Printf("📥 Tx dari peer diterima via gateway\n")
		}
	}()

	// Loop mini-block (langsung).
	go func() {
		if sm == nil {
			return
		}
		for {
			msg, err := sm.Next(context.Background())
			if err != nil {
				return
			}
			rm, ok := msg.(receivedMsg)
			if !ok {
				continue
			}
			mb, err := decodeMiniBlock(rm.Data)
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
	proposalMu        sync.Mutex
	proposals         = map[int]proposalRecord{}
	votesRecv         = map[int]map[string]ledger.Vote{}
	votesBuffer       = map[int]map[string]ledger.Vote{}
	appliedHeights    = map[int]bool{}
	pendingProposalMu sync.Mutex
	pendingProposal   *ledger.Proposal
	pendingVote       *ledger.Vote
)

// SortedValidators returns validators sorted by address for round-robin.
func SortedValidators() []ledger.ValidatorDef {
	vs := make([]ledger.ValidatorDef, len(ledger.Validators))
	copy(vs, ledger.Validators)
	sort.Slice(vs, func(i, j int) bool {
		return vs[i].Address < vs[j].Address
	})
	return vs
}

// ExpectedProposer returns the round-robin proposer for the given height.
func ExpectedProposer(height int) string {
	vs := SortedValidators()
	if len(vs) == 0 {
		return ""
	}
	return vs[height%len(vs)].Address
}

// isValidatorAddr reports whether addr is a registered validator.
func isValidatorAddr(addr string) bool {
	for _, v := range ledger.Validators {
		if v.Address == addr {
			return true
		}
	}
	return false
}

// Test-only reset helpers for cross-package test setup.
func ProposalMuResetForTest() {
	proposalMu.Lock()
	proposals = map[int]proposalRecord{}
	votesRecv = map[int]map[string]ledger.Vote{}
	votesBuffer = map[int]map[string]ledger.Vote{}
	appliedHeights = map[int]bool{}
	proposalMu.Unlock()
}

func VotesRecvResetForTest() {
	proposalMu.Lock()
	votesRecv = map[int]map[string]ledger.Vote{}
	votesBuffer = map[int]map[string]ledger.Vote{}
	proposalMu.Unlock()
}

func AppliedHeightsResetForTest() {
	proposalMu.Lock()
	appliedHeights = map[int]bool{}
	proposalMu.Unlock()
}

// nodeWallet returns a local validator wallet if the node has one, else nil.
func nodeWallet() *wallet.Wallet {
	for _, w := range ledger.ValidatorWallets {
		return w
	}
	return nil
}

// processBufferedVotes moves buffered votes for height into votesRecv when
// their hash matches the stored proposal, then attempts finalization.
func processBufferedVotes(height int) {
	proposalMu.Lock()
	rec, ok := proposals[height]
	if !ok {
		proposalMu.Unlock()
		return
	}
	if votesRecv[height] == nil {
		votesRecv[height] = map[string]ledger.Vote{}
	}
	if buf, ok := votesBuffer[height]; ok {
		for addr, v := range buf {
			if _, exists := votesRecv[height][addr]; exists {
				continue
			}
			if !isValidatorAddr(v.ValidatorAddr) {
				continue
			}
			if !ledger.VerifyVote(v) {
				continue
			}
			if v.Height != rec.height || v.Hash != rec.hash {
				continue
			}
			if err := ledger.TryVote(v.Height, v.Round, v.Type, v.ValidatorAddr, v.Hash); err != nil {
				continue
			}
			votesRecv[height][addr] = v
		}
		delete(votesBuffer, height)
	}
	proposalMu.Unlock()
	_ = TryFinalize(height)
}

// HandleProposal processes a block proposal from a peer.
// It validates that the sender wallet is registered, validates proposer
// (round-robin), validates block under ChainMu, records a vote via TryVote,
// and signs the vote. It does NOT apply the block.
// Returns the vote and error.
func HandleProposal(prop ledger.Proposal, w *wallet.Wallet) (ledger.Vote, error) {
	if w == nil {
		return ledger.Vote{}, fmt.Errorf("nil wallet")
	}
	if !isValidatorAddr(w.AddressEd) {
		return ledger.Vote{}, fmt.Errorf("wallet %s not in validator registry", w.AddressEd)
	}
	if prop.Round != 0 {
		return ledger.Vote{}, fmt.Errorf("unsupported proposal round %d", prop.Round)
	}
	if prop.ValidRound != -1 {
		return ledger.Vote{}, fmt.Errorf("unsupported valid round %d", prop.ValidRound)
	}
	if prop.Height != prop.Block.Index {
		return ledger.Vote{}, fmt.Errorf("proposal height mismatch")
	}
	if !ledger.VerifyProposal(prop) {
		return ledger.Vote{}, fmt.Errorf("invalid proposal signature")
	}

	block := prop.Block

	exp := ExpectedProposer(block.Index)
	if exp == "" {
		return ledger.Vote{}, fmt.Errorf("no validators registered")
	}
	if block.Proposer != exp {
		return ledger.Vote{}, fmt.Errorf("proposer mismatch: got %s want %s", block.Proposer, exp)
	}

	ledger.ChainMu.Lock()
	valid := ledger.ValidateBlock(block)
	ledger.ChainMu.Unlock()
	if !valid {
		return ledger.Vote{}, fmt.Errorf("invalid block")
	}

	if err := ledger.TryVote(block.Index, 0, "precommit", w.AddressEd, block.Hash); err != nil {
		return ledger.Vote{}, fmt.Errorf("try vote: %w", err)
	}

	// Simpan proposal yang sedang berjalan ke disk sebelum suara dikirim,
	// agar setelah restart proposer dapat mengirim ulang proposal yang sama.
	if err := ledger.SavePendingProposal(prop); err != nil {
		return ledger.Vote{}, fmt.Errorf("save pending proposal: %w", err)
	}

	sig, err := ledger.SignVote(w, block.Index, 0, "precommit", block.Hash, true)
	if err != nil {
		return ledger.Vote{}, fmt.Errorf("sign vote: %w", err)
	}
	vote := ledger.Vote{
		Height:        block.Index,
		Round:         0,
		Type:          "precommit",
		Hash:          block.Hash,
		Yes:           true,
		ValidatorAddr: w.AddressEd,
		Signature:     sig,
	}

	proposalMu.Lock()
	proposals[block.Index] = proposalRecord{block: block, hash: block.Hash, height: block.Index}
	if votesRecv[block.Index] == nil {
		votesRecv[block.Index] = map[string]ledger.Vote{}
	}
	votesRecv[block.Index][w.AddressEd] = vote
	proposalMu.Unlock()

	// Simpan vote pending ke cache untuk rebroadcast setelah restart
	SetPendingVote(vote)

	processBufferedVotes(block.Index)

	return vote, nil
}

// SetPendingProposal menyimpan proposal pending ke cache network,
// agar dapat dikirim ulang setelah restart atau saat peer baru bergabung.
func SetPendingProposal(prop ledger.Proposal) {
	pendingProposalMu.Lock()
	pendingProposal = &prop
	pendingProposalMu.Unlock()
}

// SetPendingVote menyimpan vote pending ke cache network.
func SetPendingVote(vote ledger.Vote) {
	pendingProposalMu.Lock()
	pendingVote = &vote
	pendingProposalMu.Unlock()
}

// GetPendingProposal mengembalikan proposal dan vote pending jika tingginya cocok,
// else nil, nil (supaya proposer buat proposal baru bila tinggi sudah berubah).
func GetPendingProposal(height int) (*ledger.Proposal, *ledger.Vote) {
	pendingProposalMu.Lock()
	defer pendingProposalMu.Unlock()
	if pendingProposal == nil || pendingProposal.Height != height {
		return nil, nil
	}
	return pendingProposal, pendingVote
}

// InitPendingProposalFromDB memuat pending proposal dari DB ke cache network saat startup.
// - Verifikasi signature; kalau invalid, node gagal start.
// - Kalau height sudah commit, hapus dari DB dan memory.
// - Data rusak (signature gagal) = node gagal start, jangan diabaikan.
func InitPendingProposalFromDB() {
	prop := ledger.PendingProposal
	if prop == nil {
		return
	}

	// Verifikasi signature proposal
	if !ledger.VerifyProposal(*prop) {
		log.Fatalf("❌ Pending proposal signature invalid (height=%d, hash=%.12s...); data rusak, node gagal start",
			prop.Height, prop.Block.Hash)
	}

	// Cek apakah height sudah commit di chain
	ledger.ChainMu.Lock()
	chainHeight := len(ledger.Blockchain)
	ledger.ChainMu.Unlock()
	if prop.Height < chainHeight {
		// Sudah commit, hapus pending proposal
		if err := ledger.ClearPendingProposal(); err != nil {
			log.Fatalf("❌ Gagal hapus pending proposal yang sudah commit: %v", err)
		}
		ledger.PendingProposal = nil
		fmt.Printf("🗑️ Pending proposal height %d sudah commit, dihapus\n", prop.Height)
		return
	}

	// Pasang ke cache network
	pendingProposalMu.Lock()
	pendingProposal = prop
	pendingProposalMu.Unlock()

	fmt.Printf("📥 Pending proposal dimuat dari DB: height=%d hash=%.12s...\n", prop.Height, prop.Block.Hash)
}

// RebroadcastPending mengirim ulang proposal dan vote yang sedang pending
// secara berkala hingga blok ter-commit. Digunakan setelah restart dan
// saat peer baru bergabung.
func RebroadcastPending() {
	pendingProposalMu.Lock()
	prop := pendingProposal
	vote := pendingVote
	pendingProposalMu.Unlock()

	if prop == nil {
		return
	}

	// Siarkan proposal
	if err := BroadcastProposal(*prop); err != nil {
		fmt.Printf("⚠️ Rebroadcast proposal gagal: %v\n", err)
		return
	}

	// Re-sign dan siarkan vote jika punya wallet lokal
	if vote != nil {
		w := nodeWallet()
		if w != nil {
			sig, err := ledger.SignVote(w, vote.Height, vote.Round, vote.Type, vote.Hash, vote.Yes)
			if err != nil {
				fmt.Printf("⚠️ Re-sign vote gagal: %v\n", err)
				return
			}
			vote.Signature = sig
			if err := BroadcastVote(*vote); err != nil {
				fmt.Printf("⚠️ Rebroadcast vote gagal: %v\n", err)
			}
		}
	}

	fmt.Printf("🔁 Rebroadcast pending height=%d hash=%.12s...\n", prop.Block.Index, prop.Block.Hash)
}

// ClearPendingProposal menghapus proposal pending setelah blok ter-commit.
func ClearPendingProposal() {
	pendingProposalMu.Lock()
	pendingProposal = nil
	pendingVote = nil
	pendingProposalMu.Unlock()
	if err := ledger.ClearPendingProposal(); err != nil {
		fmt.Printf("⚠️ Clear pending proposal gagal: %v\n", err)
	}
}

// StartRebroadcastLoop menjalankan rebroadcast proposal + vote pending
// secara berkala hingga blok ter-commit.
func StartRebroadcastLoop() {
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			RebroadcastPending()
		}
	}()
}

// TryFinalize checks quorum for height and applies block if reached.
func TryFinalize(height int) error {
	proposalMu.Lock()
	rec, ok := proposals[height]
	if !ok {
		proposalMu.Unlock()
		return fmt.Errorf("no proposal for height %d", height)
	}
	if votesRecv[height] == nil {
		proposalMu.Unlock()
		return nil
	}
	yesCount := 0
	for _, v := range votesRecv[height] {
		if v.Yes {
			yesCount++
		}
	}
	n := len(ledger.Validators)
	threshold := 2*n/3 + 1
	if n == 0 {
		proposalMu.Unlock()
		return nil
	}

	var votesToApply []ledger.Vote
	var blockToApply ledger.Block
	shouldApply := false
	if yesCount >= threshold && !appliedHeights[height] {
		appliedHeights[height] = true
		shouldApply = true
		for _, v := range votesRecv[height] {
			if v.Yes {
				votesToApply = append(votesToApply, v)
			}
		}
		blockToApply = rec.block
	}
	proposalMu.Unlock()

	if !shouldApply {
		return nil
	}
	qc := ledger.QuorumCert{Votes: votesToApply}
	qcStr := ledger.EncodeQuorumCert(&qc)
	blockToApply.QuorumCert = qcStr
	if err := ledger.ApplyBlock(blockToApply); err != nil {
		proposalMu.Lock()
		appliedHeights[height] = false
		proposalMu.Unlock()
		return fmt.Errorf("apply block: %w", err)
	}
	proposalMu.Lock()
	delete(proposals, height)
	delete(votesRecv, height)
	delete(votesBuffer, height)
	proposalMu.Unlock()
	ClearPendingProposal()
	ledger.RemoveCommittedFromMempool(blockToApply.Transactions)
	fmt.Printf("✅ Block %d applied via quorum cert (%d/%d YES)\n", blockToApply.Index, yesCount, n)
	return nil
}

// HandleVote memproses suara masuk dari peer.
// - round wajib 0 dan type wajib "precommit" (string kosong ditolak), termasuk
//   suara yang masuk buffer sebelum proposal tersimpan.
// - Suara kedua dengan hash berbeda pada (height, round, type) yang sama
//   ditolak (double vote). Hash sama boleh dikirim ulang (idempotent).
// - Suara disimpan ke disk (sync) sebelum diproses lebih lanjut, termasuk saat
//   buffer, untuk toleransi crash.
func HandleVote(vote ledger.Vote) error {
	// Baca tinggi chain di bawah ChainMu terlebih dahulu, sebelum
	// proposalMu, untuk menghindari data race dan urutan lock yang salah.
	ledger.ChainMu.Lock()
	nextHeight := len(ledger.Blockchain)
	ledger.ChainMu.Unlock()

	if vote.Round != 0 {
		return fmt.Errorf("unsupported round %d (only 0)", vote.Round)
	}
	if vote.Type != "precommit" {
		return fmt.Errorf("unsupported vote type %q", vote.Type)
	}

	proposalMu.Lock()
	rec, ok := proposals[vote.Height]

	// Jika belum ada proposal, buffer suara untuk tinggi berikutnya saja.
	if !ok {
		if vote.Height != nextHeight {
			proposalMu.Unlock()
			return fmt.Errorf("no proposal for height %d", vote.Height)
		}
		if !isValidatorAddr(vote.ValidatorAddr) {
			proposalMu.Unlock()
			return fmt.Errorf("validator %s not in registry", vote.ValidatorAddr)
		}
		if !ledger.VerifyVote(vote) {
			proposalMu.Unlock()
			return fmt.Errorf("invalid vote signature")
		}
		if votesBuffer[vote.Height] == nil {
			votesBuffer[vote.Height] = map[string]ledger.Vote{}
		}
		if existing, exists := votesBuffer[vote.Height][vote.ValidatorAddr]; exists {
			if existing.Hash != vote.Hash {
				proposalMu.Unlock()
				return fmt.Errorf("double vote at height %d by %s", vote.Height, vote.ValidatorAddr)
			}
			proposalMu.Unlock()
			return nil // idempotent: kirim ulang suara yang sama
		}
		if err := ledger.TryVote(vote.Height, vote.Round, vote.Type, vote.ValidatorAddr, vote.Hash); err != nil {
			proposalMu.Unlock()
			return err
		}
		votesBuffer[vote.Height][vote.ValidatorAddr] = vote
		proposalMu.Unlock()
		return nil
	}

	if !isValidatorAddr(vote.ValidatorAddr) {
		proposalMu.Unlock()
		return fmt.Errorf("validator %s not in registry", vote.ValidatorAddr)
	}

	if votesRecv[vote.Height] == nil {
		votesRecv[vote.Height] = map[string]ledger.Vote{}
	}
	if existing, exists := votesRecv[vote.Height][vote.ValidatorAddr]; exists {
		if existing.Hash != vote.Hash {
			proposalMu.Unlock()
			return fmt.Errorf("double vote at height %d by %s", vote.Height, vote.ValidatorAddr)
		}
		proposalMu.Unlock()
		return nil // idempotent: kirim ulang suara yang sama
	}

	if !ledger.VerifyVote(vote) {
		proposalMu.Unlock()
		return fmt.Errorf("invalid vote signature")
	}

	if vote.Height != rec.height || vote.Hash != rec.hash {
		proposalMu.Unlock()
		return fmt.Errorf("vote height/hash mismatch")
	}

	if err := ledger.TryVote(vote.Height, vote.Round, vote.Type, vote.ValidatorAddr, vote.Hash); err != nil {
		proposalMu.Unlock()
		return err
	}

	votesRecv[vote.Height][vote.ValidatorAddr] = vote
	proposalMu.Unlock()

	return TryFinalize(vote.Height)
}
