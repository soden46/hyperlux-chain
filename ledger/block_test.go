package ledger

import (
	"encoding/hex"
	"fmt"
	"os"
	"testing"

	"github.com/soden46/hyperlux-chain/wallet"
)

func resetBlockState() {
	Balances = map[string]int{}
	NonceTable = map[string]int{}
	Mempool = []Transaction{}
	Blockchain = []Block{GenesisBlock()}
	Validators = []ValidatorDef{}
}

func makeProposer(t *testing.T) *wallet.Wallet {
	t.Helper()
	w := wallet.GenerateWallet()
	Validators = append(Validators, ValidatorDef{
		Address: w.AddressEd,
		PubKey:  hex.EncodeToString(w.PubEd),
		Stake:   100000,
	})
	Balances[w.AddressEd] = 1000000
	NonceTable[w.AddressEd] = 0
	return w
}

func buildSignedBlock(t *testing.T, proposer *wallet.Wallet, txs []Transaction, index int, prevHash string) Block {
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

func validBlockTx(t *testing.T, proposer *wallet.Wallet, nonce int) Transaction {
	t.Helper()
	tx := buildTx(t, proposer, proposer.AddressEd, testTo, 100, 0, nonce)
	tx.Fee = validFee(tx)
	return tx
}

func TestValidateBlock_ValidAccepted(t *testing.T) {
	resetBlockState()
	proposer := makeProposer(t)
	tx := validBlockTx(t, proposer, 1)
	block := buildSignedBlock(t, proposer, []Transaction{tx}, 1, Blockchain[0].Hash)

	balBefore := Balances[proposer.AddressEd]
	nonceBefore := NonceTable[proposer.AddressEd]

	if !ValidateBlock(block) {
		t.Fatal("blok valid harus diterima")
	}
	if Balances[proposer.AddressEd] != balBefore {
		t.Fatal("ValidateBlock tidak boleh mengubah saldo")
	}
	if NonceTable[proposer.AddressEd] != nonceBefore {
		t.Fatal("ValidateBlock tidak boleh mengubah nonce")
	}
}

func TestValidateBlock_GenesisDeterministik(t *testing.T) {
	g1 := GenesisBlock()
	g2 := GenesisBlock()
	if g1.Hash != g2.Hash {
		t.Fatal("genesis harus deterministik (hash sama)")
	}
	if g1.Timestamp != 0 {
		t.Fatal("genesis timestamp harus 0")
	}
}

func TestValidateBlock_BadIndexRejected(t *testing.T) {
	resetBlockState()
	proposer := makeProposer(t)
	tx := validBlockTx(t, proposer, 1)
	block := buildSignedBlock(t, proposer, []Transaction{tx}, 99, Blockchain[0].Hash)
	if ValidateBlock(block) {
		t.Fatal("index salah harus ditolak")
	}
}

func TestValidateBlock_BadPrevHashRejected(t *testing.T) {
	resetBlockState()
	proposer := makeProposer(t)
	tx := validBlockTx(t, proposer, 1)
	block := buildSignedBlock(t, proposer, []Transaction{tx}, 1, "salah-prev-hash")
	if ValidateBlock(block) {
		t.Fatal("prevHash salah harus ditolak")
	}
}

func TestValidateBlock_BadMerkleRootRejected(t *testing.T) {
	resetBlockState()
	proposer := makeProposer(t)
	tx := validBlockTx(t, proposer, 1)
	block := buildSignedBlock(t, proposer, []Transaction{tx}, 1, Blockchain[0].Hash)
	block.MerkleRoot = "salah-merkle"
	if ValidateBlock(block) {
		t.Fatal("merkleRoot salah harus ditolak")
	}
}

func TestValidateBlock_BadHashRejected(t *testing.T) {
	resetBlockState()
	proposer := makeProposer(t)
	tx := validBlockTx(t, proposer, 1)
	block := buildSignedBlock(t, proposer, []Transaction{tx}, 1, Blockchain[0].Hash)
	block.Hash = "salah-hash"
	if ValidateBlock(block) {
		t.Fatal("hash salah harus ditolak")
	}
}

func TestValidateBlock_UnregisteredProposerRejected(t *testing.T) {
	resetBlockState()
	proposer := wallet.GenerateWallet() // tidak terdaftar
	tx := validBlockTx(t, proposer, 1)
	block := buildSignedBlock(t, proposer, []Transaction{tx}, 1, Blockchain[0].Hash)
	if ValidateBlock(block) {
		t.Fatal("proposer yang tidak terdaftar harus ditolak")
	}
}

func TestValidateBlock_BadSignatureRejected(t *testing.T) {
	resetBlockState()
	proposer := makeProposer(t)
	tx := validBlockTx(t, proposer, 1)
	block := buildSignedBlock(t, proposer, []Transaction{tx}, 1, Blockchain[0].Hash)
	block.Signature = "deadbeef"
	if ValidateBlock(block) {
		t.Fatal("signature blok salah harus ditolak")
	}
}

func TestValidateBlock_InvalidTxRejected(t *testing.T) {
	resetBlockState()
	proposer := makeProposer(t)
	tx := buildTx(t, proposer, proposer.AddressEd, testTo, 0, 0, 1)
	tx.Fee = validFee(tx) // amount 0 tetap invalid meski fee valid
	block := buildSignedBlock(t, proposer, []Transaction{tx}, 1, Blockchain[0].Hash)
	if ValidateBlock(block) {
		t.Fatal("transaksi invalid harus menolak blok")
	}
}

func TestValidateBlock_BadNonceRejected(t *testing.T) {
	resetBlockState()
	proposer := makeProposer(t)
	tx := buildTx(t, proposer, proposer.AddressEd, testTo, 100, 0, 5) // nonce 5, diharapkan 1
	tx.Fee = validFee(tx)
	block := buildSignedBlock(t, proposer, []Transaction{tx}, 1, Blockchain[0].Hash)
	if ValidateBlock(block) {
		t.Fatal("nonce berurutan salah harus ditolak")
	}
}

func TestValidateBlock_InsufficientBalanceRejected(t *testing.T) {
	resetBlockState()
	proposer := makeProposer(t)
	Balances[proposer.AddressEd] = 10 // saldo tidak cukup
	tx := validBlockTx(t, proposer, 1)
	block := buildSignedBlock(t, proposer, []Transaction{tx}, 1, Blockchain[0].Hash)
	if ValidateBlock(block) {
		t.Fatal("saldo tidak cukup harus ditolak")
	}
}

// ===================== InitLedger uses GenesisBlock =====================

func TestInitLedger_UsesGenesisBlock(t *testing.T) {
	t.Chdir(t.TempDir()) // isolasi DB dari repo
	resetBlockState()
	VotedVotes = map[string]map[string]VoteRecord{}
	Blockchain = []Block{} // kosongkan untuk memicu pembuatan genesis

	t.Cleanup(func() {
		dbMu.Lock()
		_ = db.Close()
		db = nil
		dbMu.Unlock()
		os.RemoveAll("hyperlux_db")
	})

	_ = InitLedger()

	if len(Blockchain) != 1 {
		t.Fatalf("blockchain harus berisi 1 genesis block, isi=%d", len(Blockchain))
	}
	g := Blockchain[0]
	expected := GenesisBlock()
	if g.Hash != expected.Hash {
		t.Fatal("block[0] harus sama dengan GenesisBlock()")
	}
	if g.Index != 0 {
		t.Fatal("genesis index harus 0")
	}
	if g.PrevHash != "0" {
		t.Fatal("genesis prevHash harus '0'")
	}
}

// TestInitLedger_Idempotent memastikan memanggil InitLedberg dua kali
// tidak menambah genesis ganda.
func TestInitLedger_Idempotent(t *testing.T) {
	t.Chdir(t.TempDir()) // isolasi DB dari repo
	resetBlockState()
	VotedVotes = map[string]map[string]VoteRecord{}
	Blockchain = []Block{}

	t.Cleanup(func() {
		dbMu.Lock()
		_ = db.Close()
		db = nil
		dbMu.Unlock()
		os.RemoveAll("hyperlux_db")
	})

	_ = InitLedger()
	firstLen := len(Blockchain)

	_ = InitLedger()
	if len(Blockchain) != firstLen {
		t.Fatalf("InitLedger dipanggil dua kali tidak boleh menambah genesis, awal=%d akhir=%d", firstLen, len(Blockchain))
	}
}

// ================== TEST: format vote/proposal ==================

func TestVoteFormat_FieldTamperingRejected(t *testing.T) {
	w := makeProposer(t)
	v := Vote{
		Height:        1,
		Round:         0,
		Type:          "precommit",
		Hash:          "somehash",
		Yes:           true,
		ValidatorAddr: w.AddressEd,
	}
	sig, err := SignVote(w, v.Height, v.Round, v.Type, v.Hash, v.Yes)
	if err != nil {
		t.Fatal(err)
	}
	v.Signature = sig

	cases := []struct {
		name string
		mut  func(*Vote)
	}{
		{"height", func(v *Vote) { v.Height = 2 }},
		{"round", func(v *Vote) { v.Round = 1 }},
		{"type", func(v *Vote) { v.Type = "prevote" }},
		{"hash", func(v *Vote) { v.Hash = "otherhash" }},
		{"yes", func(v *Vote) { v.Yes = false }},
		{"validator", func(v *Vote) { v.ValidatorAddr = "hlcEd0000000000000000000000000000000000000000" }},
		{"signature", func(v *Vote) { v.Signature = "deadbeef" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			vv := v
			c.mut(&vv)
			if VerifyVote(vv) {
				t.Fatal("field yang diubah harus ditolak")
			}
		})
	}
}

func TestVoteFormat_EmptyTypeAndNonZeroRoundRejectedByHandleVote(t *testing.T) {
	// Dicakup di network; di ledger, VerifyVote tetap memverifikasi signature
	// dengan type/round apa adanya. Test ini memastikan type kosong tidak
	// dianggap precommit secara implisit oleh signer.
	w := makeProposer(t)
	v := Vote{Height: 1, Round: 0, Type: "", Hash: "somehash", Yes: true, ValidatorAddr: w.AddressEd}
	sig, _ := SignVote(w, v.Height, v.Round, v.Type, v.Hash, v.Yes)
	v.Signature = sig
	if !VerifyVote(v) {
		t.Fatal("signature dengan type kosong harus valid di ledger-level")
	}
}

func TestProposalFormat_FieldTamperingRejected(t *testing.T) {
	w := makeProposer(t)
	p := Proposal{
		Height:     1,
		Round:      0,
		ValidRound: -1,
		Block:      Block{Index: 1, Proposer: w.AddressEd, Hash: "somehash"},
	}
	sig, err := SignProposal(w, p)
	if err != nil {
		t.Fatal(err)
	}
	p.Signature = sig

	cases := []struct {
		name string
		mut  func(*Proposal)
	}{
		{"height", func(p *Proposal) { p.Height = 2 }},
		{"round", func(p *Proposal) { p.Round = 1 }},
		{"validRound", func(p *Proposal) { p.ValidRound = 0 }},
		{"blockHash", func(p *Proposal) { p.Block.Hash = "otherhash" }},
		{"proposer", func(p *Proposal) { p.Block.Proposer = "hlcEd0000000000000000000000000000000000000000" }},
		{"signature", func(p *Proposal) { p.Signature = "deadbeef" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			pp := p
			c.mut(&pp)
			if VerifyProposal(pp) {
				t.Fatal("field yang diubah harus ditolak")
			}
		})
	}
}

func TestProposalSignatureNotAcceptedAsVote(t *testing.T) {
	w := makeProposer(t)
	p := Proposal{
		Height:     1,
		Round:      0,
		ValidRound: -1,
		Block:      Block{Index: 1, Proposer: w.AddressEd, Hash: "somehash"},
	}
	sig, _ := SignProposal(w, p)
	v := Vote{
		Height:        1,
		Round:         0,
		Type:          "precommit",
		Hash:          "somehash",
		Yes:           true,
		ValidatorAddr: w.AddressEd,
		Signature:     sig,
	}
	if VerifyVote(v) {
		t.Fatal("signature proposal tidak boleh dipakai sebagai vote")
	}
}

func TestVoteFormat_WrongChainRejected(t *testing.T) {
	// ChainID konstan; signature dengan chain lain harus gagal.
	w := makeProposer(t)
	wrongData := fmt.Sprintf("vote|%s|%d|%d|%s|%s|%s", "wrong-chain", 1, 0, "precommit", "somehash", "yes")
	sig := w.SignEd([]byte(wrongData))
	v := Vote{
		Height:        1,
		Round:         0,
		Type:          "precommit",
		Hash:          "somehash",
		Yes:           true,
		ValidatorAddr: w.AddressEd,
		Signature:     hex.EncodeToString(sig),
	}
	if VerifyVote(v) {
		t.Fatal("vote dengan chain ID lain harus ditolak")
	}
}
