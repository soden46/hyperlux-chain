package consensus

import (
	"encoding/hex"
	"fmt"
	"os"
	"testing"

	"github.com/soden46/hyperlux-chain/ledger"
	"github.com/soden46/hyperlux-chain/network"
	"github.com/soden46/hyperlux-chain/wallet"
)

func setupConsensusTest(t *testing.T, n int) []*wallet.Wallet {
	t.Helper()
	os.RemoveAll("hyperlux_db")
	os.RemoveAll("network/hyperlux_db")
	os.RemoveAll("validators.json")

	ledger.Balances = map[string]int{}
	ledger.NonceTable = map[string]int{}
	ledger.Blockchain = []ledger.Block{ledger.GenesisBlock()}
	ledger.Validators = nil
	ledger.VotedVotes = map[string]map[string]ledger.VoteRecord{}

	network.ProposalMuResetForTest()
	network.VotesRecvResetForTest()
	network.AppliedHeightsResetForTest()

	wallets := make([]*wallet.Wallet, n)
	for i := 0; i < n; i++ {
		w := wallet.GenerateWallet()
		wallets[i] = w
		ledger.Validators = append(ledger.Validators, ledger.ValidatorDef{
			Address: w.AddressEd,
			PubKey:  hex.EncodeToString(w.PubEd),
			Stake:   100000,
		})
	}

	ledger.InitDB()
	for _, w := range wallets {
		ledger.Balances[w.AddressEd] = 1000000
		ledger.NonceTable[w.AddressEd] = 0
	}

	t.Cleanup(func() {
		os.RemoveAll("hyperlux_db")
		os.RemoveAll("network/hyperlux_db")
		os.RemoveAll("validators.json")
	})

	return wallets
}

func makeTestBlock(t *testing.T, proposer *wallet.Wallet, recipient string, index int, prevHash string) ledger.Block {
	t.Helper()
	tx := ledger.NewTransaction(proposer, recipient, 100)
	block := ledger.NewBlock(index, []ledger.Transaction{tx}, prevHash, proposer)
	sig := proposer.SignEd([]byte(block.Hash))
	block.Signature = hex.EncodeToString(sig)
	return block
}

// ================== TEST: ExpectedProposer round-robin ==================

func TestExpectedProposer_RoundRobin(t *testing.T) {
	setupConsensusTest(t, 3)

	// Alamat terurut menentukan urutan proposer
	for i := 0; i < 6; i++ {
		exp := network.ExpectedProposer(i)
		if exp == "" {
			t.Fatalf("ExpectedProposer(%d) tidak boleh kosong", i)
		}
	}
	// height 0 dan height 3 harus sama proposer (3 validator)
	if network.ExpectedProposer(0) != network.ExpectedProposer(3) {
		t.Fatal("ExpectedProposer(0) harus sama dengan ExpectedProposer(3)")
	}
}

// ================== TEST: Hanya proposer yang membuat blok ==================

func TestCommitBlock_OnlyProposerProposes(t *testing.T) {
	wallets := setupConsensusTest(t, 3)

	height := len(ledger.Blockchain)
	exp := network.ExpectedProposer(height)
	proposer := findWalletByAddr(wallets, exp)
	if proposer == nil {
		t.Fatal("proposer tidak ditemukan")
	}

	// Simulasi CommitBlock untuk proposer yang benar
	snap := ledger.MempoolSnapshot()
	last := ledger.Blockchain[len(ledger.Blockchain)-1]
	block := ledger.NewBlock(height, snap, last.Hash, proposer)
	sig := proposer.SignEd([]byte(block.Hash))
	block.Signature = hex.EncodeToString(sig)

	vote, err := network.HandleProposal(ledger.Proposal{Height: block.Index, Round: 0, ValidRound: -1, Block: block, Signature: func() string { sig,_ := ledger.SignProposal(proposer, ledger.Proposal{Height:block.Index,Round:0,ValidRound:-1,Block:block}); return sig }()}, proposer)
	if err != nil {
		t.Fatalf("HandleProposal proposer: %v", err)
	}
	if vote.ValidatorAddr != proposer.AddressEd {
		t.Fatalf("vote ValidatorAddr harus proposer, got %s", vote.ValidatorAddr)
	}
}

// ================== TEST: Bukan proposer ditolak ==================

func TestCommitBlock_NonProposerRejected(t *testing.T) {
	wallets := setupConsensusTest(t, 3)

	height := len(ledger.Blockchain)
	exp := network.ExpectedProposer(height)

	// Cari wallet yang bukan proposer
	var nonProp *wallet.Wallet
	for _, w := range wallets {
		if w.AddressEd != exp {
			nonProp = w
			break
		}
	}

	last := ledger.Blockchain[len(ledger.Blockchain)-1]
	block := ledger.NewBlock(height, nil, last.Hash, nonProp)
	sig := nonProp.SignEd([]byte(block.Hash))
	block.Signature = hex.EncodeToString(sig)

	_, err := network.HandleProposal(ledger.Proposal{Height: block.Index, Round: 0, ValidRound: -1, Block: block, Signature: func() string { sig,_ := ledger.SignProposal(nonProp, ledger.Proposal{Height:block.Index,Round:0,ValidRound:-1,Block:block}); return sig }()}, nonProp)
	if err == nil {
		t.Fatal("bukan proposer harus ditolak oleh HandleProposal")
	}
}

// ================== TEST: Quorum -> ApplyBlock ==================

func TestCommitBlock_QuorumAppliesBlock(t *testing.T) {
	wallets := setupConsensusTest(t, 3)

	height := len(ledger.Blockchain)
	exp := network.ExpectedProposer(height)
	proposer := findWalletByAddr(wallets, exp)

	tx := ledger.NewTransaction(proposer, wallets[1].AddressEd, 100)
	last := ledger.Blockchain[len(ledger.Blockchain)-1]
	block := ledger.NewBlock(height, []ledger.Transaction{tx}, last.Hash, proposer)
	sig := proposer.SignEd([]byte(block.Hash))
	block.Signature = hex.EncodeToString(sig)

	// Proposer mencatat proposal + vote-nya
	vote, err := network.HandleProposal(ledger.Proposal{Height: block.Index, Round: 0, ValidRound: -1, Block: block, Signature: func() string { sig,_ := ledger.SignProposal(proposer, ledger.Proposal{Height:block.Index,Round:0,ValidRound:-1,Block:block}); return sig }()}, proposer)
	if err != nil {
		t.Fatalf("HandleProposal: %v", err)
	}

	chainBefore := len(ledger.Blockchain)

	// 2 non-proposer vote YES untuk mencapai quorum (3/3)
	voted := 0
	for _, w := range wallets {
		if w.AddressEd == proposer.AddressEd {
			continue
		}
		v := networkVote(w, 1, block.Hash, true)
		if err := network.HandleVote(v); err != nil {
			t.Fatalf("HandleVote: %v", err)
		}
		voted++
		if voted >= 2 {
			break
		}
	}

	if len(ledger.Blockchain) != chainBefore+1 {
		t.Fatalf("quorum harus apply blok, chain len=%d", len(ledger.Blockchain))
	}
	_ = vote
}

// ================== TEST: Memo tidak diubah oleh snapshot ==================

func TestCommitBlock_MempoolSnapshotNoStateChange(t *testing.T) {
	setupConsensusTest(t, 3)

	before := ledger.GetMempoolSize()
	_ = ledger.MempoolSnapshot()
	after := ledger.GetMempoolSize()
	if before != after {
		t.Fatal("MempoolSnapshot tidak boleh mengubah ukuran mempool")
	}
}

func networkVote(w *wallet.Wallet, height int, hash string, yes bool) ledger.Vote {
	sig, err := ledger.SignVote(w, height, 0, "precommit", hash, yes)
	if err != nil {
		panic(fmt.Sprintf("SignVote: %v", err))
	}
	return ledger.Vote{
		Height:        height,
		Round:         0,
		Type:          "precommit",
		Hash:          hash,
		Yes:           yes,
		ValidatorAddr: w.AddressEd,
		Signature:     sig,
	}
}

func findWalletByAddr(wallets []*wallet.Wallet, addr string) *wallet.Wallet {
	for _, w := range wallets {
		if w.AddressEd == addr {
			return w
		}
	}
	return nil
}

// ================== TEST: 1 validator end-to-end ==================

func TestCommitBlock_OneValidatorAppliesTx(t *testing.T) {
	wallets := setupConsensusTest(t, 1)
	proposer := wallets[0]

	// Pastikan tx masuk mempool dengan nonce berikutnya.
	tx := ledger.NewTransaction(proposer, wallets[0].AddressEd, 100)
	if err := ledger.ValidateAndAddToMempool(tx); err != nil {
		t.Fatalf("ValidateAndAddToMempool: %v", err)
	}
	if ledger.GetMempoolSize() != 1 {
		t.Fatalf("mempool harus 1 tx, got %d", ledger.GetMempoolSize())
	}

	// Set proposer wallet seperti saat InitConsensus (HYPERLUX_WALLET).
	proposerWallet = proposer
	beforeHeight := len(ledger.Blockchain)
	beforeNonce := ledger.NonceTable[proposer.AddressEd]

	CommitBlock()

	if got := len(ledger.Blockchain); got != beforeHeight+1 {
		t.Fatalf("tinggi chain harus bertambah 1: before=%d after=%d", beforeHeight, got)
	}
	if got := ledger.NonceTable[proposer.AddressEd]; got != beforeNonce+1 {
		t.Fatalf("nonce harus naik 1: before=%d after=%d", beforeNonce, got)
	}
	if got := ledger.GetMempoolSize(); got != 0 {
		t.Fatalf("mempool harus kosong setelah commit, got %d", got)
	}
}
