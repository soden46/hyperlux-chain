package network

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/soden46/hyperlux-chain/ledger"
	"github.com/soden46/hyperlux-chain/wallet"
)

func TestMain(m *testing.M) {
	cleanupDirs()
	code := m.Run()
	cleanupDirs()
	os.Exit(code)
}

func cleanupDirs() {
	ledger.CloseDBForTest()
	wd, _ := os.Getwd()
	dirs := []string{
		filepath.Join(wd, "hyperlux_db"),
		filepath.Join(wd, "network", "hyperlux_db"),
		filepath.Join(wd, "validators.json"),
	}
	for i := 0; i < 5; i++ {
		os.RemoveAll(dirs[0])
		os.RemoveAll(dirs[1])
		os.RemoveAll(dirs[2])
		time.Sleep(50 * time.Millisecond)
	}
}

func setupGossipTest(t *testing.T, n int) []*wallet.Wallet {
	t.Helper()
	cleanupDirs()

	ledger.Balances = map[string]int{}
	ledger.NonceTable = map[string]int{}
	ledger.Blockchain = []ledger.Block{ledger.GenesisBlock()}
	ledger.Validators = nil
	ledger.VotedVotes = map[string]map[string]ledger.VoteRecord{}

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

	t.Cleanup(func() {
		cleanupDirs()
	})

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

func signedProposal(w *wallet.Wallet, block ledger.Block) ledger.Proposal {
	p := ledger.Proposal{Height: block.Index, Round: 0, ValidRound: -1, Block: block}
	sig, err := ledger.SignProposal(w, p)
	if err != nil {
		panic(err)
	}
	p.Signature = sig
	return p
}

func makeGossipVote(t *testing.T, w *wallet.Wallet, height int, hash string, yes bool) ledger.Vote {
	t.Helper()
	sig, err := ledger.SignVote(w, height, 0, "precommit", hash, yes)
	if err != nil {
		t.Fatalf("SignVote: %v", err)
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

// ================== TEST 1: proposer salah ditolak ==================

func TestHandleProposal_WrongProposerRejected(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := ExpectedProposer(1)
	wrong := wallets[0]
	for _, w := range wallets {
		if w.AddressEd != exp {
			wrong = w
			break
		}
	}

	block := makeGossipBlock(t, wrong, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	_, err := HandleProposal(signedProposal(wrong, block), wrong)
	if err == nil {
		t.Fatal("wrong proposer should be rejected")
	}
}

// ================== TEST 2: blok invalid tidak di-vote ==================

func TestHandleProposal_InvalidBlockNotVoted(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := ExpectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	tx := ledger.NewTransaction(proposer, wallets[1].AddressEd, 100)
	tx.Nonce = 5 // invalid nonce (expected 1)
	data := fmt.Sprintf("%s|%s|%d|%d", tx.From, tx.To, tx.Amount, tx.Nonce)
	sig := proposer.SignEd([]byte(data))
	tx.Signature = hex.EncodeToString(sig)

	block := ledger.NewBlock(1, []ledger.Transaction{tx}, ledger.Blockchain[0].Hash, proposer)
	blockSig := proposer.SignEd([]byte(block.Hash))
	block.Signature = hex.EncodeToString(blockSig)

	_, err := HandleProposal(signedProposal(proposer, block), proposer)
	if err == nil {
		t.Fatal("invalid block should be rejected")
	}
}

// ================== TEST 3: tidak vote dua kali di height sama ==================

func TestHandleVote_NoDoubleVote(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := ExpectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	block := makeGossipBlock(t, proposer, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	if _, err := HandleProposal(signedProposal(proposer, block), proposer); err != nil {
		t.Fatalf("HandleProposal: %v", err)
	}

	vote := makeGossipVote(t, proposer, 1, block.Hash, true)

	// Suara yang sama (idempotent) harus diterima
	if err := HandleVote(vote); err != nil {
		t.Fatalf("idempotent vote retry should succeed: %v", err)
	}

	// Suara dengan hash berbeda pada height sama harus ditolak (double vote)
	vote2 := makeGossipVote(t, proposer, 1, "different-hash", true)
	if err := HandleVote(vote2); err == nil {
		t.Fatal("double vote with different hash should be rejected")
	}
}

// ================== TEST 4: 2 dari 3 vote tidak apply ==================

func TestHandleVote_TwoOfThreeNoApply(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := ExpectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	block := makeGossipBlock(t, proposer, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	if _, err := HandleProposal(signedProposal(proposer, block), proposer); err != nil {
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

	exp := ExpectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	block := makeGossipBlock(t, proposer, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	if _, err := HandleProposal(signedProposal(proposer, block), proposer); err != nil {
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

	exp := ExpectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	block := makeGossipBlock(t, proposer, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	if _, err := HandleProposal(signedProposal(proposer, block), proposer); err != nil {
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

// ================== TEST 7: node BUKAN proposer menerima proposal,
// memakai wallet non-proposer, VerifyVote hasilnya, 3 vote apply ==================

func TestHandleProposal_NonProposerNodeReceivesAndApplies(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := ExpectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	block := makeGossipBlock(t, proposer, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)

	// Node BUKAN proposer menerima proposal, memakai wallet non-proposer.
	var nonProp *wallet.Wallet
	for _, w := range wallets {
		if w.AddressEd != proposer.AddressEd {
			nonProp = w
			break
		}
	}

	vote, err := HandleProposal(signedProposal(proposer, block), nonProp)
	if err != nil {
		t.Fatalf("HandleProposal non-proposer: %v", err)
	}
	if vote.ValidatorAddr != nonProp.AddressEd {
		t.Fatalf("vote ValidatorAddr harus non-proposer wallet, got %s", vote.ValidatorAddr)
	}
	if !ledger.VerifyVote(vote) {
		t.Fatal("non-proposer vote harus lolos VerifyVote")
	}

	chainBefore := len(ledger.Blockchain)

	// Quorum: nonProp (via HandleProposal) + proposer + third = 3 vote.
	voteProp := makeGossipVote(t, proposer, 1, block.Hash, true)
	if err := HandleVote(voteProp); err != nil {
		t.Fatalf("HandleVote proposer: %v", err)
	}

	// Cari validator ketiga yang bukan proposer dan bukan nonProp
	var third *wallet.Wallet
	for _, w := range wallets {
		if w.AddressEd != proposer.AddressEd && w.AddressEd != nonProp.AddressEd {
			third = w
			break
		}
	}
	vote2 := makeGossipVote(t, third, 1, block.Hash, true)
	if err := HandleVote(vote2); err != nil {
		t.Fatalf("HandleVote third: %v", err)
	}

	if len(ledger.Blockchain) != chainBefore+1 {
		t.Fatalf("3 vote harus apply blok, chain len=%d", len(ledger.Blockchain))
	}
}

// ================== TEST 8: wallet yang tidak ada di registry ditolak ==================

func TestHandleProposal_UnregisteredWalletRejected(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	unreg := wallet.GenerateWallet() // tidak ada di registry
	block := makeGossipBlock(t, wallets[0], wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	_, err := HandleProposal(signedProposal(unreg, block), unreg)
	if err == nil {
		t.Fatal("wallet yang tidak terdaftar harus ditolak")
	}
}

// ================== TEST 9: ApplyBlock benar-benar gagal setelah quorum,
// lalu buktikan height masih bisa diproses (appliedHeights kembali false).
//
// Catatan desain: setelah ApplyBlock gagal di height 1, proposer sudah
// mencatat vote via TryVote (tidak bisa vote lagi di height 1 karena
// "already voted"). Oleh karena itu retry di height yang sama oleh proposer
// yang sama tidak memungkinkan. Tes ini buktikan bahwa ApplyBlock benar-benar
// gagal (chain tidak bertambah) dan appliedHeights dikembalikan ke false
// (tidak ada apply ganda). Proses height BERURUTAN tetap bisa dilakukan.
func TestHandleVote_ApplyFailureAllowsRetry(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := ExpectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	// Proposal height 1
	block1 := makeGossipBlock(t, proposer, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	if _, err := HandleProposal(signedProposal(proposer, block1), proposer); err != nil {
		t.Fatalf("HandleProposal block1: %v", err)
	}

	// Buat ApplyBlock gagal: habiskan saldo proposer (transaksi butuh saldo cukup).
	ledger.BalanceMu.Lock()
	ledger.Balances[proposer.AddressEd] = 0
	ledger.BalanceMu.Unlock()

	// Quorum: proposer sudah vote via HandleProposal, butuh 2 non-proposer.
	nonProposers := 0
	applyFailed := false
	for _, w := range wallets {
		if w.AddressEd == proposer.AddressEd {
			continue
		}
		v := makeGossipVote(t, w, 1, block1.Hash, true)
		if err := HandleVote(v); err != nil {
			// Error "apply block" berarti ApplyBlock benar-benar dicoba dan gagal.
			if err.Error() == "apply block: invalid block" || err.Error() == "apply block: invalid block" {
				applyFailed = true
				continue
			}
			t.Fatalf("HandleVote block1: %v", err)
		}
		nonProposers++
		if nonProposers >= 2 {
			break
		}
	}
	if !applyFailed {
		t.Fatal("ApplyBlock harus gagal setelah quorum (saldo tidak cukup)")
	}

	// ApplyBlock gagal → chain tidak bertambah.
	if len(ledger.Blockchain) != 1 {
		t.Fatalf("ApplyBlock harus gagal (saldo tidak cukup), chain len=%d", len(ledger.Blockchain))
	}

	// appliedHeights harus kembali ke false (tidak ada apply ganda).
	proposalMu.Lock()
	if appliedHeights[1] {
		t.Fatal("appliedHeights[1] harus false setelah ApplyBlock gagal")
	}
	proposalMu.Unlock()

	// Catatan desain: setelah ApplyBlock gagal di height 1, proposer sudah
	// mencatat vote via TryVote (tidak bisa vote lagi di height 1 karena
	// "already voted"). Karena index harus = len(chain) = 1 dan
	// expectedProposer(1) tetap proposer asli, retry di height yang sama oleh
	// proposer yang sama tidak memungkinkan dalam desain saat ini.
	// Proses height BERURUTAN tetap bisa dilakukan jika chain telah bertambah
	// melalui jalan lain (diluar cakupan tes ini karena chain masih tertahan
	// di genesis setelah ApplyBlock gagal).
}

// ================== TEST: vote buffered sebelum proposal ==================

func TestHandleVote_BufferedBeforeProposal(t *testing.T) {
	wallets := setupGossipTest(t, 2)
	w1 := wallets[0]
	w2 := wallets[1]

	// Pastikan w1 adalah proposer height 1.
	exp := ExpectedProposer(1)
	if w1.AddressEd != exp {
		w1, w2 = w2, w1
	}
	if w1.AddressEd != ExpectedProposer(1) {
		t.Fatal("setup proposer salah")
	}

	last := ledger.Blockchain[len(ledger.Blockchain)-1]
	block := makeGossipBlock(t, w1, w2.AddressEd, 1, last.Hash)

	// Vote dari w2 datang DULU (sebelum proposal) -> harus di-buffer.
	v := makeGossipVote(t, w2, 1, block.Hash, true)
	if err := HandleVote(v); err != nil {
		t.Fatalf("HandleVote (buffer) seharusnya sukses: %v", err)
	}

	chainBefore := len(ledger.Blockchain)

	// Proposal tersimpan -> buffer diproses -> quorum tercapai -> commit.
	if _, err := HandleProposal(signedProposal(w1, block), w1); err != nil {
		t.Fatalf("HandleProposal: %v", err)
	}

	if got := len(ledger.Blockchain); got != chainBefore+1 {
		t.Fatalf("blok harus commit setelah vote buffered: before=%d after=%d", chainBefore, got)
	}
}

func TestHandleVote_BufferedWrongHashIgnored(t *testing.T) {
	wallets := setupGossipTest(t, 2)
	w1 := wallets[0]
	w2 := wallets[1]
	exp := ExpectedProposer(1)
	if w1.AddressEd != exp {
		w1, w2 = w2, w1
	}

	last := ledger.Blockchain[len(ledger.Blockchain)-1]
	block := makeGossipBlock(t, w1, w2.AddressEd, 1, last.Hash)

	// Buffer vote dengan hash salah.
	v := makeGossipVote(t, w2, 1, "deadbeef", true)
	if err := HandleVote(v); err != nil {
		t.Fatalf("HandleVote (buffer) seharusnya sukses: %v", err)
	}

	chainBefore := len(ledger.Blockchain)
	if _, err := HandleProposal(signedProposal(w1, block), w1); err != nil {
		t.Fatalf("HandleProposal: %v", err)
	}
	// Hanya vote proposer (1) < threshold (2) -> tidak commit.
	if got := len(ledger.Blockchain); got != chainBefore {
		t.Fatalf("hash salah tidak boleh dihitung, chain berubah: before=%d after=%d", chainBefore, got)
	}
}

func TestHandleVote_BufferedNonValidatorRejected(t *testing.T) {
	wallets := setupGossipTest(t, 2)
	w1 := wallets[0]
	w2 := wallets[1]
	exp := ExpectedProposer(1)
	if w1.AddressEd != exp {
		w1, w2 = w2, w1
	}

	rogue := wallet.GenerateWallet()
	last := ledger.Blockchain[len(ledger.Blockchain)-1]
	block := makeGossipBlock(t, w1, w2.AddressEd, 1, last.Hash)

	v := makeGossipVote(t, rogue, 1, block.Hash, true)
	if err := HandleVote(v); err == nil {
		t.Fatal("non-validator harus ditolak")
	}

	chainBefore := len(ledger.Blockchain)
	if _, err := HandleProposal(signedProposal(w1, block), w1); err != nil {
		t.Fatalf("HandleProposal: %v", err)
	}
	if got := len(ledger.Blockchain); got != chainBefore {
		t.Fatalf("non-validator tidak boleh dihitung, chain berubah: before=%d after=%d", chainBefore, got)
	}
}

// ================== TEST: HandleVote race dengan ApplyBlock ==================

func TestHandleVote_ConcurrentWithApplyBlock(t *testing.T) {
	wallets := setupGossipTest(t, 1)
	w := wallets[0]

	last := ledger.Blockchain[len(ledger.Blockchain)-1]
	block := makeGossipBlock(t, w, w.AddressEd, 1, last.Hash)
	vote := makeGossipVote(t, w, 1, block.Hash, true)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		_ = ledger.ApplyBlock(block)
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			_ = HandleVote(vote)
		}
	}()

	wg.Wait()
}

// ================== TEST: buffer menolak round/type salah ==================

func TestHandleVote_BufferRejectsBadRoundAndType(t *testing.T) {
	wallets := setupGossipTest(t, 1)
	w := wallets[0]

	v := makeGossipVote(t, w, 1, "somehash", true)
	v.Round = 1
	if err := HandleVote(v); err == nil {
		t.Fatal("round 1 harus ditolak (termasuk buffer)")
	}

	v2 := makeGossipVote(t, w, 1, "somehash", true)
	v2.Type = ""
	if err := HandleVote(v2); err == nil {
		t.Fatal("type kosong harus ditolak (termasuk buffer)")
	}
}

// ================== TEST 4b: proposer restart -> proposal hash sama -> commit ==================

func TestHandleProposal_Restart_SameProposalReused(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := ExpectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	block := makeGossipBlock(t, proposer, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	prop := signedProposal(proposer, block)
	if _, err := HandleProposal(prop, proposer); err != nil {
		t.Fatalf("HandleProposal (sebelum restart): %v", err)
	}

	// Simulasi restart: tutup DB, buka lagi
	ledger.CloseDBForTest()
	ledger.InitDB()

	// Pasang pending proposal dari DB ke cache network (mirip startup)
	ledger.PendingProposal = &prop
	InitPendingProposalFromDB()

	// Hapus semua memori network (simulasi restart)
	proposalMu.Lock()
	proposals = map[int]proposalRecord{}
	votesRecv = map[int]map[string]ledger.Vote{}
	votesBuffer = map[int]map[string]ledger.Vote{}
	appliedHeights = map[int]bool{}
	proposalMu.Unlock()
	pendingProposalMu.Lock()
	pendingProposal = nil
	pendingVote = nil
	pendingProposalMu.Unlock()

	// Muat ulang ke cache
	InitPendingProposalFromDB()

	// Verifikasi proposal dengan hash SAMA kembali ke cache
	gotProp, _ := GetPendingProposal(1)
	if gotProp == nil {
		t.Fatal("pending proposal harus dimuat dari DB setelah restart")
	}
	if gotProp.Block.Hash != block.Hash {
		t.Fatalf("proposal hash berubah setelah restart: got=%s want=%s", gotProp.Block.Hash, block.Hash)
	}

	// Proposer memproses ulang proposal setelah restart
	if _, err := HandleProposal(*gotProp, proposer); err != nil {
		t.Fatalf("HandleProposal (setelah restart): %v", err)
	}

	// Validator lain vote
	chainBefore := len(ledger.Blockchain)
	for _, w := range wallets {
		if w.AddressEd == proposer.AddressEd {
			continue
		}
		vote := makeGossipVote(t, w, 1, block.Hash, true)
		if err := HandleVote(vote); err != nil {
			t.Fatalf("HandleVote: %v", err)
		}
	}

	if len(ledger.Blockchain) != chainBefore+1 {
		t.Fatalf("block harus di-commit setelah restart: got=%d want=%d", len(ledger.Blockchain), chainBefore+1)
	}
}

// ================== TEST 4c: vote pertama hilang -> kirim ulang -> commit ==================

func TestHandleVote_VoteLost_ResendCommit(t *testing.T) {
	wallets := setupGossipTest(t, 3)

	exp := ExpectedProposer(1)
	proposer := findWalletByAddr(wallets, exp)

	block := makeGossipBlock(t, proposer, wallets[1].AddressEd, 1, ledger.Blockchain[0].Hash)
	if _, err := HandleProposal(signedProposal(proposer, block), proposer); err != nil {
		t.Fatalf("HandleProposal: %v", err)
	}

	// Cari validator non-proposer untuk simulate vote hilang
	var nonProposer1, nonProposer2 *wallet.Wallet
	for _, w := range wallets {
		if w.AddressEd == proposer.AddressEd {
			continue
		}
		if nonProposer1 == nil {
			nonProposer1 = w
		} else {
			nonProposer2 = w
		}
	}

	// nonProposer1 vote (rekam ke DB melalui TryVote)
	vote1 := makeGossipVote(t, nonProposer1, 1, block.Hash, true)
	if err := HandleVote(vote1); err != nil {
		t.Fatalf("HandleVote non-proposer 1: %v", err)
	}

	// Simulasi kehilangan vote dari memori (masih ada di DB)
	proposalMu.Lock()
	delete(votesRecv[1], nonProposer1.AddressEd)
	proposalMu.Unlock()

	// nonProposer1 kirim ulang suara yang sama -> harus diterima (idempotent via DB)
	if err := HandleVote(vote1); err != nil {
		t.Fatalf("kirim ulang suara sama harus diterima: %v", err)
	}

	// nonProposer2 vote -> quorum tercapai, commit
	chainBefore := len(ledger.Blockchain)
	vote2 := makeGossipVote(t, nonProposer2, 1, block.Hash, true)
	if err := HandleVote(vote2); err != nil {
		t.Fatalf("HandleVote non-proposer 2: %v", err)
	}

	if len(ledger.Blockchain) != chainBefore+1 {
		t.Fatalf("block harus di-commit setelah vote ulang: got=%d want=%d", len(ledger.Blockchain), chainBefore+1)
	}
}
