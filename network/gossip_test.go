package network

import (
	"encoding/hex"
	"fmt"
	"os"
	"testing"

	"github.com/soden46/hyperlux-chain/ledger"
	"github.com/soden46/hyperlux-chain/wallet"
)

func setupGossipTest(t *testing.T, n int) []*wallet.Wallet {
	t.Helper()
	os.RemoveAll("hyperlux_db")
	os.RemoveAll("validators.json")

	ledger.Balances = map[string]int{}
	ledger.NonceTable = map[string]int{}
	ledger.Blockchain = []ledger.Block{ledger.GenesisBlock()}
	ledger.Validators = nil
	ledger.VotedAtHeight = map[int]map[string]bool{}

	proposalMu.Lock()
	proposals = map[int]proposalRecord{}
	votesRecv = map[int]map[string]ledger.Vote{}
	appliedHeights = map[int]bool{}
	proposalMu.Unlock()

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

	return wallets
}

func findWalletByAddr(wallets []*wallet.Wallet, addr string) *wallet.Wallet {
	for _, w := range wallets {
		if w.AddressEd == addr {
			return w
		}
	}
	return nil
}

func makeGossipBlock(t *testing.T, proposer *wallet.Wallet, recipient string, index int, prevHash string) ledger.Block {
	t.Helper()
	tx := ledger.NewTransaction(proposer, recipient, 100)
	block := ledger.NewBlock(index, []ledger.Transaction{tx}, prevHash, proposer)
	sig := proposer.SignEd([]byte(block.Hash))
	block.Signature = hex.EncodeToString(sig)
	return block
}

func makeGossipVote(t *testing.T, w *wallet.Wallet, height int, hash string, yes bool) ledger.Vote {
	t.Helper()
	sig, err := ledger.SignVote(w, height, hash, yes)
	if err != nil {
		t.Fatalf("SignVote: %v", err)
	}
	return ledger.Vote{
		Height:        height,
		Hash:          hash,
		Yes:           yes,
		ValidatorAddr: w.AddressEd,
		Signature:     sig,
	}
}

// ================== TEST 1: proposer salah ditolak ==================

func TestHandleProposal_WrongProposerRejected(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := expectedProposer(1)
	wrong := wallets[0]
	for _, w := range wallets {
		if w.AddressEd != exp {
			wrong = w
			break
		}
	}

	block := makeGossipBlock(t, wrong, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	err := HandleProposal(block, wrong)
	if err == nil {
		t.Fatal("wrong proposer should be rejected")
	}
}

// ================== TEST 2: blok invalid tidak di-vote ==================

func TestHandleProposal_InvalidBlockNotVoted(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := expectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	tx := ledger.NewTransaction(proposer, wallets[1].AddressEd, 100)
	tx.Nonce = 5 // invalid nonce (expected 1)
	data := fmt.Sprintf("%s|%s|%d|%d", tx.From, tx.To, tx.Amount, tx.Nonce)
	sig := proposer.SignEd([]byte(data))
	tx.Signature = hex.EncodeToString(sig)

	block := ledger.NewBlock(1, []ledger.Transaction{tx}, ledger.Blockchain[0].Hash, proposer)
	blockSig := proposer.SignEd([]byte(block.Hash))
	block.Signature = hex.EncodeToString(blockSig)

	err := HandleProposal(block, proposer)
	if err == nil {
		t.Fatal("invalid block should be rejected")
	}
}

// ================== TEST 3: tidak vote dua kali di height sama ==================

func TestHandleVote_NoDoubleVote(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := expectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	block := makeGossipBlock(t, proposer, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	if err := HandleProposal(block, proposer); err != nil {
		t.Fatalf("HandleProposal: %v", err)
	}

	vote := makeGossipVote(t, proposer, 1, block.Hash, true)
	if err := HandleVote(vote); err == nil {
		t.Fatal("double vote should be rejected")
	}
}

// ================== TEST 4: 2 dari 3 vote tidak apply ==================

func TestHandleVote_TwoOfThreeNoApply(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := expectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	block := makeGossipBlock(t, proposer, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	if err := HandleProposal(block, proposer); err != nil {
		t.Fatalf("HandleProposal: %v", err)
	}

	chainBefore := len(ledger.Blockchain)

	voted := 0
	for _, w := range wallets {
		if w.AddressEd == proposer.AddressEd {
			continue
		}
		vote := makeGossipVote(t, w, 1, block.Hash, true)
		if err := HandleVote(vote); err != nil {
			t.Fatalf("HandleVote: %v", err)
		}
		voted++
		if voted >= 1 {
			break
		}
	}

	if len(ledger.Blockchain) != chainBefore {
		t.Fatal("2 of 3 votes should not apply block")
	}
}

// ================== TEST 5: 3 vote apply tepat sekali ==================

func TestHandleVote_ThreeVotesApplyOnce(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := expectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	block := makeGossipBlock(t, proposer, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	if err := HandleProposal(block, proposer); err != nil {
		t.Fatalf("HandleProposal: %v", err)
	}

	chainBefore := len(ledger.Blockchain)

	voted := 0
	for _, w := range wallets {
		if w.AddressEd == proposer.AddressEd {
			continue
		}
		vote := makeGossipVote(t, w, 1, block.Hash, true)
		if err := HandleVote(vote); err != nil {
			t.Fatalf("HandleVote: %v", err)
		}
		voted++
		if voted >= 2 {
			break
		}
	}

	if len(ledger.Blockchain) != chainBefore+1 {
		t.Fatalf("3 votes should apply block once, chain len=%d", len(ledger.Blockchain))
	}
}

// ================== TEST 6: vote palsu diabaikan ==================

func TestHandleVote_FakeVoteIgnored(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := expectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	block := makeGossipBlock(t, proposer, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	if err := HandleProposal(block, proposer); err != nil {
		t.Fatalf("HandleProposal: %v", err)
	}

	chainBefore := len(ledger.Blockchain)

	fakeVote := ledger.Vote{
		Height:        1,
		Hash:          block.Hash,
		Yes:           true,
		ValidatorAddr: wallets[1].AddressEd,
		Signature:     "deadbeef",
	}
	if err := HandleVote(fakeVote); err == nil {
		t.Fatal("fake vote should be rejected")
	}

	if len(ledger.Blockchain) != chainBefore {
		t.Fatal("fake vote should not apply block")
	}
}
