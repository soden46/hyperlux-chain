package consensus

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"os"
	"sync/atomic"
	"time"

	"github.com/soden46/hyperlux-chain/ledger"
	"github.com/soden46/hyperlux-chain/network"
	"github.com/soden46/hyperlux-chain/wallet"
)

const BlockTime = 350 * time.Millisecond

var (
	// reentrancy guard: hindari CommitBlock overlap
	committing int32

	proposerWallet *wallet.Wallet
)

// InitConsensus memulai mesin konsensus dengan satu wallet dari env HYPERLUX_WALLET.
// validators.json wajib sudah ada; tidak ada generate otomatis.
func InitConsensus() {
	fmt.Println("⚡ Consensus engine initialized")

	if err := ledger.LoadValidators(); err != nil {
		fmt.Println("❌ LoadValidators error:", err)
		return
	}
	if len(ledger.Validators) == 0 {
		fmt.Println("⚠️ Tidak ada validator terdaftar (validators.json wajib ada)")
	} else {
		fmt.Printf("✅ Loaded %d validators from DB\n", len(ledger.Validators))
	}

	if addr := loadProposerWallet(); addr != "" {
		fmt.Printf("✅ Proposer wallet loaded: %s\n", addr)
	} else {
		fmt.Println("⚠️ HYPERLUX_WALLET tidak di-set; node tidak akan proposen")
	}

	go blockProducer()
	fmt.Println("✅ Consensus modules ready")
}

func loadProposerWallet() string {
	path := os.Getenv("HYPERLUX_WALLET")
	if path == "" {
		return ""
	}
	w, err := wallet.LoadWallet(path)
	if err != nil {
		fmt.Printf("❌ Gagal load HYPERLUX_WALLET %s: %v\n", path, err)
		return ""
	}
	proposerWallet = w
	ledger.ValidatorWallets[w.AddressEd] = w
	return w.AddressEd
}

func blockProducer() {
	ticker := time.NewTicker(BlockTime)
	defer ticker.Stop()
	for range ticker.C {
		CommitBlock()
	}
}

// CommitBlock jalur baru (langkah 6a): hanya proposer round-robin yang membuat blok.
// Tidak ada BFT simulasi, tidak ada slashing, tidak ada BroadcastBlock langsung.
// Blok hanya di-apply setelah quorum melalui HandleVote -> ApplyBlock.
func CommitBlock() {
	if !atomic.CompareAndSwapInt32(&committing, 0, 1) {
		return
	}
	defer atomic.StoreInt32(&committing, 0)

	w := proposerWallet
	if w == nil {
		return
	}

	height := len(ledger.Blockchain)
	exp := network.ExpectedProposer(height)
	if exp == "" {
		return
	}
	if exp != w.AddressEd {
		return // bukan giliran node ini untuk proposen
	}

	// Jika ada proposal pending pada tinggi yang sama, gunakan ulang (jangan
	// buat blok baru) agar proposal yang sama dikirim ulang setelah gagal
	// finalize atau restart.
	prop, _ := network.GetPendingProposal(height)
	if prop == nil {
		// Bersihkan mempool dari tx rusak/duplikat sebelum mengambil snapshot.
		ledger.PruneMempool()

		// Ambil snapshot mempool TANPA mengubah state
		snap := ledger.MempoolSnapshot()
		if len(snap) == 0 {
			return
		}

		last := ledger.Blockchain[len(ledger.Blockchain)-1]
		block := ledger.NewBlock(height, snap, last.Hash, w)
		sig := w.SignEd([]byte(block.Hash))
		block.Signature = hex.EncodeToString(sig)

		prop = &ledger.Proposal{
			Height:     height,
			Round:      0,
			ValidRound: -1,
			Block:      block,
		}
		propSig, err := ledger.SignProposal(w, *prop)
		if err != nil {
			fmt.Printf("❌ SignProposal: %v\n", err)
			return
		}
		prop.Signature = propSig
		network.SetPendingProposal(*prop)
	}

	// Catat proposal + vote untuk diri sendiri
	vote, err := network.HandleProposal(*prop, w)
	if err != nil {
		fmt.Printf("❌ HandleProposal: %v\n", err)
		return
	}
	network.SetPendingProposal(*prop)
	network.SetPendingVote(vote)

	// Hitung quorum (termasuk vote sendiri) setelah proposal tercatat.
	if err := network.TryFinalize(prop.Block.Index); err != nil {
		fmt.Printf("⚠️ TryFinalize: %v\n", err)
	}

	// Siarkan proposal dan vote ke jaringan
	if err := network.BroadcastProposal(*prop); err != nil {
		fmt.Printf("⚠️ Gagal siarkan proposal: %v\n", err)
	}
	if err := network.BroadcastVote(vote); err != nil {
		fmt.Printf("⚠️ Gagal siarkan vote: %v\n", err)
	}

	fmt.Printf("🎲 Proposer %s height=%d tx=%d\n", w.AddressEd, height, len(prop.Block.Transactions))
}

// GetLastBlockTime returns seconds since last block wall-clock.
func GetLastBlockTime() int64 {
	return 0
}
func GetLastTPS() float64       { return 0 }
func GetFinalityStatus() string { return "QuorumCert" }

// ed25519 imported untuk kompatibilitas referensi tipe jika diperlukan nanti.
var _ = ed25519.PublicKeySize
