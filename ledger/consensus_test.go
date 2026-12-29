package ledger

import (
	"encoding/hex"
	"os"
	"testing"

	"github.com/soden46/hyperlux-chain/wallet"
)

func resetConsensusTestGlobals() {
	Balances = map[string]int{}
	NonceTable = map[string]int{}
	Blockchain = []Block{}
	Validators = []ValidatorDef{}
	VotedVotes = map[string]map[string]VoteRecord{}
	Mempool = []Transaction{}
}

func setupTestValidators(t *testing.T, n int) []*wallet.Wallet {
	t.Helper()
	wallets := make([]*wallet.Wallet, n)
	Validators = nil
	for i := 0; i < n; i++ {
		w := wallet.GenerateWallet()
		wallets[i] = w
		Validators = append(Validators, ValidatorDef{
			Address: w.AddressEd,
			PubKey:  hex.EncodeToString(w.PubEd),
			Stake:   100000,
		})
	}
	return wallets
}

func makeVote(t *testing.T, height int, hash string, yes bool, w *wallet.Wallet) Vote {
	t.Helper()
	sig, err := SignVote(w, height, 0, "precommit", hash, yes)
	if err != nil {
		t.Fatalf("SignVote: %v", err)
	}
	return Vote{
		Height:        height,
		Round:         0,
		Type:          "precommit",
		Hash:          hash,
		Yes:           yes,
		ValidatorAddr: w.AddressEd,
		Signature:     sig,
	}
}

func makeQuorumCert(t *testing.T, votes []Vote) string {
	t.Helper()
	qc := QuorumCert{Votes: votes}
	return EncodeQuorumCert(&qc)
}

func makeValidTx(t *testing.T, w *wallet.Wallet, from, to string, amount, fee, nonce int) Transaction {
	t.Helper()
	tx := buildTx(t, w, from, to, amount, fee, nonce)
	tx.Fee = validFee(tx)
	return tx
}

func makeTestBlock(t *testing.T, proposer *wallet.Wallet, prevHash string, index int, txs []Transaction) Block {
	t.Helper()
	mr := ComputeMerkleRoot(txs)
	h := hashBlockHeader(index, 0, prevHash, mr, proposer.AddressEd)
	block := Block{
		Index:        index,
		Timestamp:    0,
		PrevHash:     prevHash,
		Hash:         h,
		MerkleRoot:   mr,
		Proposer:     proposer.AddressEd,
		Transactions: txs,
	}
	sig := proposer.SignEd([]byte(block.Hash))
	block.Signature = hex.EncodeToString(sig)
	return block
}

func setGenesis(t *testing.T) {
	t.Helper()
	Blockchain = []Block{GenesisBlock()}
}

func cleanupDB() {
	if db != nil {
		_ = db.Close()
		db = nil
	}
	os.RemoveAll("hyperlux_db")
	os.RemoveAll("validators.json")
	os.RemoveAll("peers.json")
}

// ================== TEST 1: Vote tampering ==================

func TestVote_SignatureTamperedRejected(t *testing.T) {
	resetConsensusTestGlobals()
	wallets := setupTestValidators(t, 3)
	v := makeVote(t, 1, "hash-abc", true, wallets[0])

	v.Signature = hex.EncodeToString(make([]byte, 64))
	if VerifyVote(v) {
		t.Fatal("vote dengan signature diubah harus ditolak")
	}
}

func TestVote_HeightTamperedRejected(t *testing.T) {
	resetConsensusTestGlobals()
	wallets := setupTestValidators(t, 3)
	v := makeVote(t, 1, "hash-abc", true, wallets[0])

	v.Height = 2
	if VerifyVote(v) {
		t.Fatal("vote dengan height diubah harus ditolak")
	}
}

func TestVote_HashTamperedRejected(t *testing.T) {
	resetConsensusTestGlobals()
	wallets := setupTestValidators(t, 3)
	v := makeVote(t, 1, "hash-abc", true, wallets[0])

	v.Hash = "hash-xyz"
	if VerifyVote(v) {
		t.Fatal("vote dengan hash diubah harus ditolak")
	}
}

func TestVote_YesNoTamperedRejected(t *testing.T) {
	resetConsensusTestGlobals()
	wallets := setupTestValidators(t, 3)
	v := makeVote(t, 1, "hash-abc", true, wallets[0])

	v.Yes = false
	if VerifyVote(v) {
		t.Fatal("vote dengan yes/no diubah harus ditolak")
	}
}

// ================== TEST 2: Quorum count n=3 ==================

func TestQuorumCert_TwoVotesRejected(t *testing.T) {
	resetConsensusTestGlobals()
	wallets := setupTestValidators(t, 3)
	qcStr := makeQuorumCert(t, []Vote{
		makeVote(t, 1, "hash-abc", true, wallets[0]),
		makeVote(t, 1, "hash-abc", true, wallets[1]),
	})
	qc, err := DecodeQuorumCert(qcStr)
	if err != nil {
		t.Fatalf("DecodeQuorumCert: %v", err)
	}
	if VerifyQuorumCert(qc, 1, "hash-abc") {
		t.Fatal("2 vote untuk n=3 harus ditolak (butuh 3)")
	}
}

func TestQuorumCert_ThreeVotesAccepted(t *testing.T) {
	resetConsensusTestGlobals()
	wallets := setupTestValidators(t, 3)
	qcStr := makeQuorumCert(t, []Vote{
		makeVote(t, 1, "hash-abc", true, wallets[0]),
		makeVote(t, 1, "hash-abc", true, wallets[1]),
		makeVote(t, 1, "hash-abc", true, wallets[2]),
	})
	qc, err := DecodeQuorumCert(qcStr)
	if err != nil {
		t.Fatalf("DecodeQuorumCert: %v", err)
	}
	if !VerifyQuorumCert(qc, 1, "hash-abc") {
		t.Fatal("3 vote untuk n=3 harus diterima")
	}
}

// ================== TEST 3: Duplicate, no, unregistered ==================

func TestQuorumCert_DuplicateVoteNotCounted(t *testing.T) {
	resetConsensusTestGlobals()
	wallets := setupTestValidators(t, 3)
	v1 := makeVote(t, 1, "hash-abc", true, wallets[0])
	v1Copy := makeVote(t, 1, "hash-abc", true, wallets[0]) // same validator, same vote
	qcStr := makeQuorumCert(t, []Vote{v1, v1Copy})
	qc, _ := DecodeQuorumCert(qcStr)
	if VerifyQuorumCert(qc, 1, "hash-abc") {
		t.Fatal("vote ganda dari validator yang sama tidak boleh dihitung 2x")
	}
}

func TestQuorumCert_NoVoteNotCounted(t *testing.T) {
	resetConsensusTestGlobals()
	wallets := setupTestValidators(t, 3)
	qcStr := makeQuorumCert(t, []Vote{
		makeVote(t, 1, "hash-abc", true, wallets[0]),
		makeVote(t, 1, "hash-abc", false, wallets[1]),
		makeVote(t, 1, "hash-abc", true, wallets[2]),
	})
	qc, _ := DecodeQuorumCert(qcStr)
	if VerifyQuorumCert(qc, 1, "hash-abc") {
		t.Fatal("2 YES + 1 NO untuk n=3 harus ditolak (butuh 3 YES)")
	}
}

func TestQuorumCert_UnregisteredValidatorRejected(t *testing.T) {
	resetConsensusTestGlobals()
	wallets := setupTestValidators(t, 3)
	unreg := wallet.GenerateWallet() // not in registry
	v := makeVote(t, 1, "hash-abc", true, unreg)
	if VerifyVote(v) {
		t.Fatal("vote dari validator tidak terdaftar harus ditolak")
	}

	// Mix: 2 registered + 1 unregistered YES
	qcStr := makeQuorumCert(t, []Vote{
		makeVote(t, 1, "hash-abc", true, wallets[0]),
		makeVote(t, 1, "hash-abc", true, wallets[1]),
		v,
	})
	qc, _ := DecodeQuorumCert(qcStr)
	if VerifyQuorumCert(qc, 1, "hash-abc") {
		t.Fatal("QuorumCert dengan validator tidak terdaftar harus ditolak")
	}
}

// ================== TEST 4: QuorumCert for different block ==================

func TestQuorumCert_DifferentBlockHashRejected(t *testing.T) {
	resetConsensusTestGlobals()
	wallets := setupTestValidators(t, 3)
	setGenesis(t)

	proposer := wallets[0]
	recipient := wallets[1]
	Balances[proposer.AddressEd] = 1000000
	NonceTable[proposer.AddressEd] = 0

	tx := makeValidTx(t, proposer, proposer.AddressEd, recipient.AddressEd, 100, 0, 1)
	block := makeTestBlock(t, proposer, Blockchain[0].Hash, 1, []Transaction{tx})

	// Votes for a DIFFERENT hash
	otherHash := "different-hash-12345"
	qcStr := makeQuorumCert(t, []Vote{
		makeVote(t, 1, otherHash, true, wallets[0]),
		makeVote(t, 1, otherHash, true, wallets[1]),
		makeVote(t, 1, otherHash, true, wallets[2]),
	})
	block.QuorumCert = qcStr

	balBefore := Balances[proposer.AddressEd]
	err := ApplyBlock(block)
	if err == nil {
		t.Fatal("ApplyBlock dengan QuorumCert untuk hash lain harus ditolak")
	}
	if Balances[proposer.AddressEd] != balBefore {
		t.Fatal("saldo tidak boleh berubah saat ApplyBlock gagal")
	}
	if len(Blockchain) != 1 {
		t.Fatal("chain tidak boleh bertambah saat ApplyBlock gagal")
	}

	// Positive control: same block with correct QuorumCert should be accepted
	qcStrCorrect := makeQuorumCert(t, []Vote{
		makeVote(t, 1, block.Hash, true, wallets[0]),
		makeVote(t, 1, block.Hash, true, wallets[1]),
		makeVote(t, 1, block.Hash, true, wallets[2]),
	})
	block2 := block
	block2.QuorumCert = qcStrCorrect
	if err := ApplyBlock(block2); err != nil {
		t.Fatalf("positif: ApplyBlock dengan cert benar harus sukses: %v", err)
	}
	if len(Blockchain) != 2 {
		t.Fatal("positif: chain harus bertambah saat cert benar")
	}
}

// ================== TEST 5: ApplyBlock without/invalid cert ==================

func TestApplyBlock_WithoutCertRejected(t *testing.T) {
	resetConsensusTestGlobals()
	wallets := setupTestValidators(t, 3)
	setGenesis(t)

	proposer := wallets[0]
	recipient := wallets[1]
	Balances[proposer.AddressEd] = 1000000
	NonceTable[proposer.AddressEd] = 0

	tx := makeValidTx(t, proposer, proposer.AddressEd, recipient.AddressEd, 100, 0, 1)
	block := makeTestBlock(t, proposer, Blockchain[0].Hash, 1, []Transaction{tx})
	// No QuorumCert

	balBefore := Balances[proposer.AddressEd]
	err := ApplyBlock(block)
	if err == nil {
		t.Fatal("ApplyBlock tanpa QuorumCert harus ditolak")
	}
	if Balances[proposer.AddressEd] != balBefore {
		t.Fatal("saldo tidak boleh berubah saat ApplyBlock gagal")
	}
	if len(Blockchain) != 1 {
		t.Fatal("chain tidak boleh bertambah saat ApplyBlock gagal")
	}

	// Positive control: same block with correct QuorumCert should be accepted
	qcStrCorrect := makeQuorumCert(t, []Vote{
		makeVote(t, 1, block.Hash, true, wallets[0]),
		makeVote(t, 1, block.Hash, true, wallets[1]),
		makeVote(t, 1, block.Hash, true, wallets[2]),
	})
	block2 := block
	block2.QuorumCert = qcStrCorrect
	if err := ApplyBlock(block2); err != nil {
		t.Fatalf("positif: ApplyBlock dengan cert benar harus sukses: %v", err)
	}
	if len(Blockchain) != 2 {
		t.Fatal("positif: chain harus bertambah saat cert benar")
	}
}

func TestApplyBlock_InvalidCertRejected(t *testing.T) {
	resetConsensusTestGlobals()
	wallets := setupTestValidators(t, 3)
	setGenesis(t)

	proposer := wallets[0]
	recipient := wallets[1]
	Balances[proposer.AddressEd] = 1000000
	NonceTable[proposer.AddressEd] = 0

	tx := makeValidTx(t, proposer, proposer.AddressEd, recipient.AddressEd, 100, 0, 1)
	block := makeTestBlock(t, proposer, Blockchain[0].Hash, 1, []Transaction{tx})
	block.QuorumCert = "invalid-cert-string"

	balBefore := Balances[proposer.AddressEd]
	err := ApplyBlock(block)
	if err == nil {
		t.Fatal("ApplyBlock dengan QuorumCert invalid harus ditolak")
	}
	if Balances[proposer.AddressEd] != balBefore {
		t.Fatal("saldo tidak boleh berubah saat ApplyBlock gagal")
	}
	if len(Blockchain) != 1 {
		t.Fatal("chain tidak boleh bertambah saat ApplyBlock gagal")
	}

	// Positive control: same block with correct QuorumCert should be accepted
	qcStrCorrect := makeQuorumCert(t, []Vote{
		makeVote(t, 1, block.Hash, true, wallets[0]),
		makeVote(t, 1, block.Hash, true, wallets[1]),
		makeVote(t, 1, block.Hash, true, wallets[2]),
	})
	block2 := block
	block2.QuorumCert = qcStrCorrect
	if err := ApplyBlock(block2); err != nil {
		t.Fatalf("positif: ApplyBlock dengan cert benar harus sukses: %v", err)
	}
	if len(Blockchain) != 2 {
		t.Fatal("positif: chain harus bertambah saat cert benar")
	}
}

// ================== TEST 6: ApplyBlock valid ==================

func TestApplyBlock_ValidStateChanges(t *testing.T) {
	resetConsensusTestGlobals()
	cleanupDB()
	defer cleanupDB()

	wallets := setupTestValidators(t, 3)
	setGenesis(t)

	proposer := wallets[0]
	recipient := wallets[1]
	Balances[proposer.AddressEd] = 1000000
	NonceTable[proposer.AddressEd] = 0

	tx := makeValidTx(t, proposer, proposer.AddressEd, recipient.AddressEd, 100, 10, 1)
	block := makeTestBlock(t, proposer, Blockchain[0].Hash, 1, []Transaction{tx})

	qcStr := makeQuorumCert(t, []Vote{
		makeVote(t, 1, block.Hash, true, wallets[0]),
		makeVote(t, 1, block.Hash, true, wallets[1]),
		makeVote(t, 1, block.Hash, true, wallets[2]),
	})
	block.QuorumCert = qcStr

	balProposerBefore := Balances[proposer.AddressEd]
	balRecipientBefore := Balances[recipient.AddressEd]
	nonceBefore := NonceTable[proposer.AddressEd]

	if err := ApplyBlock(block); err != nil {
		t.Fatalf("ApplyBlock valid harus sukses: %v", err)
	}

	// proposer: -100 (amount) - 10 (fee) + 10 (fee) + 5 (reward) = -100 + 5 = -95
	expectedProposer := balProposerBefore - 100 - 10 + 10 + 5
	if Balances[proposer.AddressEd] != expectedProposer {
		t.Fatalf("saldo proposer salah: got %d want %d", Balances[proposer.AddressEd], expectedProposer)
	}
	// recipient: +100
	if Balances[recipient.AddressEd] != balRecipientBefore+100 {
		t.Fatalf("saldo recipient salah: got %d want %d", Balances[recipient.AddressEd], balRecipientBefore+100)
	}
	// nonce
	if NonceTable[proposer.AddressEd] != nonceBefore+1 {
		t.Fatalf("nonce salah: got %d want %d", NonceTable[proposer.AddressEd], nonceBefore+1)
	}
	// chain
	if len(Blockchain) != 2 {
		t.Fatalf("chain harus memiliki 2 blok: got %d", len(Blockchain))
	}
	if Blockchain[1].Hash != block.Hash {
		t.Fatal("hash blok di chain tidak cocok")
	}
}

func TestApplyBlock_DoubleApplyRejected(t *testing.T) {
	resetConsensusTestGlobals()
	cleanupDB()
	defer cleanupDB()

	wallets := setupTestValidators(t, 3)
	setGenesis(t)

	proposer := wallets[0]
	Balances[proposer.AddressEd] = 1000000
	NonceTable[proposer.AddressEd] = 0

	tx := makeValidTx(t, proposer, proposer.AddressEd, testTo, 100, 0, 1)
	block := makeTestBlock(t, proposer, Blockchain[0].Hash, 1, []Transaction{tx})

	qcStr := makeQuorumCert(t, []Vote{
		makeVote(t, 1, block.Hash, true, wallets[0]),
		makeVote(t, 1, block.Hash, true, wallets[1]),
		makeVote(t, 1, block.Hash, true, wallets[2]),
	})
	block.QuorumCert = qcStr

	if err := ApplyBlock(block); err != nil {
		t.Fatalf("ApplyBlock pertama harus sukses: %v", err)
	}
	// Second apply of same block: index is now 1, block.Index is 1, but chain tip is index 1
	// ApplyBlock checks b.Index != last.Index+1, so 1 != 1+1=2 → rejected
	if err := ApplyBlock(block); err == nil {
		t.Fatal("ApplyBlock kedua untuk blok yang sama harus ditolak")
	}
}

// ================== TEST 7: Vote persistence ==================

func TestVotedHeights_PersistAfterReload(t *testing.T) {
	resetConsensusTestGlobals()
	cleanupDB()
	defer cleanupDB()

	wallets := setupTestValidators(t, 3)

	InitDB()

	if err := TryVote(5, 0, "precommit", wallets[0].AddressEd, "hash-abc"); err != nil {
		t.Fatalf("TryVote validator 0: %v", err)
	}
	if err := TryVote(5, 0, "precommit", wallets[1].AddressEd, "hash-abc"); err != nil {
		t.Fatalf("TryVote validator 1: %v", err)
	}

	// Idempotent retry with same hash should succeed (nil)
	if err := TryVote(5, 0, "precommit", wallets[0].AddressEd, "hash-abc"); err != nil {
		t.Fatalf("idempotent TryVote retry should succeed: %v", err)
	}

	// Different hash on same (height, round, type) should be rejected (double vote)
	if err := TryVote(5, 0, "precommit", wallets[0].AddressEd, "hash-xyz"); err == nil {
		t.Fatal("double vote with different hash should be rejected")
	}

	// SaveVotedVotes is called by TryVote internally via Sync write,
	// but call explicitly to match test flow
	SaveVotedVotes()

	// Simulate DB close and reopen
	db.Close()
	db = nil

	// Clear in-memory
	VotedVotesMu.Lock()
	VotedVotes = map[string]map[string]VoteRecord{}
	VotedVotesMu.Unlock()

	InitDB()
	LoadVotedVotes()

	// Setelah reload, suara sama harus sukses (idempotent) karena sudah tercatat di disk
	if err := TryVote(5, 0, "precommit", wallets[0].AddressEd, "hash-abc"); err != nil {
		t.Fatalf("validator 0 should be marked as voted after reload: %v", err)
	}
	if err := TryVote(5, 0, "precommit", wallets[1].AddressEd, "hash-abc"); err != nil {
		t.Fatalf("validator 1 should be marked as voted after reload: %v", err)
	}

	// Hash berbeda harus ditolak (double vote) setelah reload
	if err := TryVote(5, 0, "precommit", wallets[0].AddressEd, "hash-xyz"); err == nil {
		t.Fatal("double vote with different hash should be rejected after reload")
	}
}

// ================== TEST 8: Chain persistence after restart ==================

func TestChain_PersistAfterReload(t *testing.T) {
	resetConsensusTestGlobals()
	cleanupDB()
	defer cleanupDB()

	wallets := setupTestValidators(t, 3)
	setGenesis(t)

	proposer := wallets[0]
	Balances[proposer.AddressEd] = 1000000
	NonceTable[proposer.AddressEd] = 0

	tx := makeValidTx(t, proposer, proposer.AddressEd, testTo, 100, 0, 1)
	block := makeTestBlock(t, proposer, Blockchain[0].Hash, 1, []Transaction{tx})

	qcStr := makeQuorumCert(t, []Vote{
		makeVote(t, 1, block.Hash, true, wallets[0]),
		makeVote(t, 1, block.Hash, true, wallets[1]),
		makeVote(t, 1, block.Hash, true, wallets[2]),
	})
	block.QuorumCert = qcStr

	if err := ApplyBlock(block); err != nil {
		t.Fatalf("ApplyBlock harus sukses: %v", err)
	}

	chainLenBefore := len(Blockchain)
	lastHashBefore := Blockchain[len(Blockchain)-1].Hash
	balProposerBefore := Balances[proposer.AddressEd]

	// Simulate restart: close DB, clear in-memory, reload from DB
	db.Close()
	db = nil

	Blockchain = []Block{}
	Balances = map[string]int{}
	NonceTable = map[string]int{}

	InitDB()
	LoadBlockchain()
	LoadBalances()
	LoadNonceTable()

	if len(Blockchain) != chainLenBefore {
		t.Fatalf("panjang chain setelah reload salah: got %d want %d", len(Blockchain), chainLenBefore)
	}
	if Blockchain[len(Blockchain)-1].Hash != lastHashBefore {
		t.Fatal("hash blok terakhir setelah reload tidak cocok")
	}
	if Balances[proposer.AddressEd] != balProposerBefore {
		t.Fatalf("saldo proposer setelah reload salah: got %d want %d", Balances[proposer.AddressEd], balProposerBefore)
	}
}

// ================== TEST 9: Cert with different hash/height, balance filled ==================

func TestApplyBlock_CertDifferentHashRejected(t *testing.T) {
	resetConsensusTestGlobals()
	cleanupDB()
	defer cleanupDB()

	wallets := setupTestValidators(t, 3)
	setGenesis(t)

	proposer := wallets[0]
	recipient := wallets[1]
	Balances[proposer.AddressEd] = 1000000
	NonceTable[proposer.AddressEd] = 0

	tx := makeValidTx(t, proposer, proposer.AddressEd, recipient.AddressEd, 100, 10, 1)
	block := makeTestBlock(t, proposer, Blockchain[0].Hash, 1, []Transaction{tx})

	// Cert votes for a DIFFERENT hash
	otherHash := "different-hash-12345"
	qcStr := makeQuorumCert(t, []Vote{
		makeVote(t, 1, otherHash, true, wallets[0]),
		makeVote(t, 1, otherHash, true, wallets[1]),
		makeVote(t, 1, otherHash, true, wallets[2]),
	})
	block.QuorumCert = qcStr

	balBefore := Balances[proposer.AddressEd]
	err := ApplyBlock(block)
	if err == nil {
		t.Fatal("ApplyBlock dengan cert untuk hash lain harus ditolak")
	}
	if Balances[proposer.AddressEd] != balBefore {
		t.Fatal("saldo tidak boleh berubah saat ApplyBlock gagal")
	}
	if len(Blockchain) != 1 {
		t.Fatal("chain tidak boleh bertambah saat ApplyBlock gagal")
	}

	// Positive control: same block with correct cert
	qcStrCorrect := makeQuorumCert(t, []Vote{
		makeVote(t, 1, block.Hash, true, wallets[0]),
		makeVote(t, 1, block.Hash, true, wallets[1]),
		makeVote(t, 1, block.Hash, true, wallets[2]),
	})
	block2 := block
	block2.QuorumCert = qcStrCorrect
	if err := ApplyBlock(block2); err != nil {
		t.Fatalf("positif: ApplyBlock dengan cert benar harus sukses: %v", err)
	}
}

func TestApplyBlock_CertDifferentHeightRejected(t *testing.T) {
	resetConsensusTestGlobals()
	cleanupDB()
	defer cleanupDB()

	wallets := setupTestValidators(t, 3)
	setGenesis(t)

	proposer := wallets[0]
	recipient := wallets[1]
	Balances[proposer.AddressEd] = 1000000
	NonceTable[proposer.AddressEd] = 0

	tx := makeValidTx(t, proposer, proposer.AddressEd, recipient.AddressEd, 100, 10, 1)
	block := makeTestBlock(t, proposer, Blockchain[0].Hash, 1, []Transaction{tx})

	// Cert votes for a DIFFERENT height (99)
	qcStr := makeQuorumCert(t, []Vote{
		makeVote(t, 99, block.Hash, true, wallets[0]),
		makeVote(t, 99, block.Hash, true, wallets[1]),
		makeVote(t, 99, block.Hash, true, wallets[2]),
	})
	block.QuorumCert = qcStr

	balBefore := Balances[proposer.AddressEd]
	err := ApplyBlock(block)
	if err == nil {
		t.Fatal("ApplyBlock dengan cert untuk height lain harus ditolak")
	}
	if Balances[proposer.AddressEd] != balBefore {
		t.Fatal("saldo tidak boleh berubah saat ApplyBlock gagal")
	}
	if len(Blockchain) != 1 {
		t.Fatal("chain tidak boleh bertambah saat ApplyBlock gagal")
	}

	// Positive control: same block with correct cert
	qcStrCorrect := makeQuorumCert(t, []Vote{
		makeVote(t, 1, block.Hash, true, wallets[0]),
		makeVote(t, 1, block.Hash, true, wallets[1]),
		makeVote(t, 1, block.Hash, true, wallets[2]),
	})
	block2 := block
	block2.QuorumCert = qcStrCorrect
	if err := ApplyBlock(block2); err != nil {
		t.Fatalf("positif: ApplyBlock dengan cert benar harus sukses: %v", err)
	}
}

// ================== TEST 10: Concurrent ApplyBlock (single mutex) ==================

func TestApplyBlock_ConcurrentSameBlock(t *testing.T) {
	resetConsensusTestGlobals()
	cleanupDB()
	defer cleanupDB()

	wallets := setupTestValidators(t, 3)
	setGenesis(t)

	proposer := wallets[0]
	recipient := wallets[1]
	Balances[proposer.AddressEd] = 1000000
	NonceTable[proposer.AddressEd] = 0

	tx := makeValidTx(t, proposer, proposer.AddressEd, recipient.AddressEd, 100, 10, 1)
	block := makeTestBlock(t, proposer, Blockchain[0].Hash, 1, []Transaction{tx})

	qcStr := makeQuorumCert(t, []Vote{
		makeVote(t, 1, block.Hash, true, wallets[0]),
		makeVote(t, 1, block.Hash, true, wallets[1]),
		makeVote(t, 1, block.Hash, true, wallets[2]),
	})
	block.QuorumCert = qcStr

	// Launch 2 goroutines applying the SAME block concurrently
	type result struct {
		err error
	}
	ch := make(chan result, 2)
	go func() {
		ch <- result{err: ApplyBlock(block)}
	}()
	go func() {
		ch <- result{err: ApplyBlock(block)}
	}()

	var successCount int
	for i := 0; i < 2; i++ {
		r := <-ch
		if r.err == nil {
			successCount++
		}
	}

	if successCount != 1 {
		t.Fatalf("harusnya hanya 1 goroutine yang berhasil apply blok sama, got %d", successCount)
	}
	if len(Blockchain) != 2 {
		t.Fatalf("chain harus hanya bertambah 1 blok, got %d", len(Blockchain))
	}
}

// ================== TEST: TryVote with nil db ==================

func TestTryVote_DBNilError(t *testing.T) {
	resetConsensusTestGlobals()
	wallets := setupTestValidators(t, 3)

	// Ensure db is nil
	if db != nil {
		_ = db.Close()
		db = nil
	}

	err := TryVote(1, 0, "precommit", wallets[0].AddressEd, "hash-abc")
	if err == nil {
		t.Fatal("TryVote with nil db should return error")
	}
}


