package ledger

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/soden46/hyperlux-chain/wallet"
)

const testTo = "hlcEd0000000000000000000000000000000000"

func resetLedgerState() {
	Balances = map[string]int{}
	NonceTable = map[string]int{}
	Mempool = []Transaction{}
}

func buildTx(t *testing.T, w *wallet.Wallet, from, to string, amount, fee, nonce int) Transaction {
	t.Helper()
	data := txSignData(from, to, amount, nonce)
	sig := w.SignEd([]byte(data))
	tx := Transaction{
		From:      from,
		To:        to,
		Amount:    amount,
		Fee:       fee,
		Nonce:     nonce,
		Signature: hex.EncodeToString(sig),
		PubKey:    hex.EncodeToString(w.PubEd),
	}
	return tx
}

func validFee(tx Transaction) int {
	c := tx
	c.Fee = 0
	return CalculateFee(c)
}

func TestVerifyTransaction_ValidAccepted(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	tx := NewTransaction(w, testTo, 100)
	if !VerifyTransaction(tx) {
		t.Fatal("transaksi valid harus diterima")
	}
}

func TestVerifyTransaction_FromMismatchRejected(t *testing.T) {
	resetLedgerState()
	wA := wallet.GenerateWallet()
	wB := wallet.GenerateWallet()
	tx := buildTx(t, wA, wB.AddressEd, testTo, 100, 0, 1)
	tx.Fee = validFee(tx)
	if VerifyTransaction(tx) {
		t.Fatal("From yang bukan pemilik PubKey harus ditolak")
	}
}

func TestVerifyTransaction_AmountZeroOrNegativeRejected(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	for _, amt := range []int{0, -1, -100} {
		tx := buildTx(t, w, w.AddressEd, testTo, amt, 0, 1)
		tx.Fee = validFee(tx)
		if VerifyTransaction(tx) {
			t.Fatalf("amount %d harus ditolak", amt)
		}
	}
}

func TestVerifyTransaction_FeeTamperedRejected(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	tx := NewTransaction(w, testTo, 100)
	origFee := tx.Fee
	for _, fee := range []int{origFee - 1, origFee + 1, -1, -100} {
		tx.Fee = fee
		if VerifyTransaction(tx) {
			t.Fatalf("fee %d harus ditolak", fee)
		}
	}
	tx.Fee = origFee
	if !VerifyTransaction(tx) {
		t.Fatal("fee asli harus diterima")
	}
}

func TestVerifyTransaction_PubKeyInvalidRejectedNoPanic(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	tx := NewTransaction(w, testTo, 100)
	badPubKeys := []string{
		"",
		"deadbeef",
		hex.EncodeToString(make([]byte, ed25519.PublicKeySize-1)),
		hex.EncodeToString(make([]byte, ed25519.PublicKeySize+1)),
	}
	for _, bad := range badPubKeys {
		tx.PubKey = bad
		if VerifyTransaction(tx) {
			t.Fatalf("pubkey %q harus ditolak", bad)
		}
	}
}

func TestVerifyTransaction_AmountMaxIntRejected(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	tx := buildTx(t, w, w.AddressEd, testTo, math.MaxInt, 0, 1)
	tx.Fee = validFee(tx)
	if VerifyTransaction(tx) {
		t.Fatal("amount math.MaxInt harus ditolak (integer overflow)")
	}
}

func TestProcessTxListParallelInvalidTxsDoNotChangeState(t *testing.T) {
	resetLedgerState()

	type caze struct {
		name string
		tx   Transaction
	}
	var cases []caze

	w1 := wallet.GenerateWallet()
	tx1 := NewTransaction(w1, testTo, 100)
	tx1.Fee = -1
	cases = append(cases, caze{name: "fee-negatif", tx: tx1})

	w2 := wallet.GenerateWallet()
	tx2 := NewTransaction(w2, testTo, 100)
	tx2.Amount = 0
	cases = append(cases, caze{name: "amount-nol", tx: tx2})

	w3 := wallet.GenerateWallet()
	tx3 := buildTx(t, w3, w3.AddressEd, testTo, math.MaxInt, 0, 1)
	tx3.Fee = validFee(tx3)
	cases = append(cases, caze{name: "amount-maxint", tx: tx3})

	w4 := wallet.GenerateWallet()
	w5 := wallet.GenerateWallet()
	tx4 := buildTx(t, w4, w5.AddressEd, testTo, 100, 0, 1)
	tx4.Fee = validFee(tx4)
	cases = append(cases, caze{name: "from-salah", tx: tx4})

	for _, c := range cases {
		Balances[c.tx.From] = 1000000
		NonceTable[c.tx.From] = 0
	}

	txs := make([]Transaction, 0, len(cases))
	for _, c := range cases {
		txs = append(txs, c.tx)
	}

	accepted := ProcessTxListParallel(txs)
	if len(accepted) != 0 {
		t.Fatal("semua tx invalid harus ditolak oleh ProcessTxListParallel")
	}
	for _, c := range cases {
		if Balances[c.tx.From] != 1000000 {
			t.Fatalf("saldo berubah untuk %s", c.name)
		}
		if NonceTable[c.tx.From] != 0 {
			t.Fatalf("nonce berubah untuk %s", c.name)
		}
	}
}

// ===================== Mempool: pending nonce rejection =====================

func TestValidateAndAddToMempool_RejectsPendingNonce(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	Balances[w.AddressEd] = 1000000
	NonceTable[w.AddressEd] = 0

	tx1 := NewTransaction(w, testTo, 100)
	if err := ValidateAndAddToMempool(tx1); err != nil {
		t.Fatalf("tx1 harus diterima: %v", err)
	}

	// tx2 dengan From + Nonce yang sama (sudah pending) harus ditolak
	tx2 := buildTx(t, w, w.AddressEd, testTo, 100, tx1.Fee, tx1.Nonce)
	if err := ValidateAndAddToMempool(tx2); err == nil {
		t.Fatal("tx dengan From + Nonce yang sudah pending harus ditolak")
	}

	// Mempool hanya berisi 1 tx
	if len(Mempool) != 1 {
		t.Fatalf("mempool harus berisi 1 tx, isi=%d", len(Mempool))
	}
}

func TestValidateAndAddToMempool_SequentialNoncesAccepted(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	Balances[w.AddressEd] = 1000000
	NonceTable[w.AddressEd] = 0

	tx1 := NewTransaction(w, testTo, 100) // nonce 1
	if err := ValidateAndAddToMempool(tx1); err != nil {
		t.Fatalf("tx1 harus diterima: %v", err)
	}

	// Setelah tx1 (nonce 1) masuk mempool, NonceTable masih 0.
	// Untuk menguji sequential, perbarui NonceTable manual seperti saat blok di-apply.
	NonceTable[w.AddressEd] = tx1.Nonce

	tx2 := buildTx(t, w, w.AddressEd, testTo, 100, tx1.Fee, tx1.Nonce+1) // nonce 2
	if err := ValidateAndAddToMempool(tx2); err != nil {
		t.Fatalf("tx2 dengan nonce berikutnya harus diterima: %v", err)
	}

	if len(Mempool) != 2 {
		t.Fatalf("mempool harus berisi 2 tx, isi=%d", len(Mempool))
	}
}

// ===================== TAHAP 2: address 20-byte SHA-256 =====================

func TestAddressFormat_40HexAfterPrefix(t *testing.T) {
	w := wallet.GenerateWallet()
	addr := w.AddressEd

	// Format: "hlcEd" + 40 hex chars (20 bytes SHA-256)
	if len(addr) != 5+40 {
		t.Fatalf("address panjang salah: got %d, want 45 (hlcEd + 40 hex)", len(addr))
	}
	if addr[:5] != "hlcEd" {
		t.Fatalf("address prefix salah: %s", addr)
	}
	for _, c := range addr[5:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Fatalf("address harus hex lowercase, got %c in %s", c, addr)
		}
	}
}

func TestVerifyTransaction_OldFormatAddressRejected(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	// Old format: "hlcEd" + 8 hex chars (4 byte pubkey)
	oldAddr := "hlcEd" + w.AddressEd[5:13]
	tx := buildTx(t, w, oldAddr, testTo, 100, 0, 1)
	tx.Fee = validFee(tx)
	if VerifyTransaction(tx) {
		t.Fatal("tx dengan From format lama (4 byte) harus ditolak")
	}
}

func TestVerifyTransaction_FromOtherPubKeyRejected(t *testing.T) {
	resetLedgerState()
	wA := wallet.GenerateWallet()
	wB := wallet.GenerateWallet()
	// From = wB.AddressEd (milik pubkey lain), tapi PubKey = wA.PubEd
	tx := buildTx(t, wA, wB.AddressEd, testTo, 100, 0, 1)
	tx.Fee = validFee(tx)
	if VerifyTransaction(tx) {
		t.Fatal("tx dengan From milik pubkey lain harus ditolak")
	}
}

func TestPruneMempool_RemovesDuplicates(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	Balances[w.AddressEd] = 1000000
	NonceTable[w.AddressEd] = 0

	tx1 := NewTransaction(w, testTo, 100)
	_ = ValidateAndAddToMempool(tx1)

	// Duplikat persis (dihasilkan ulang dengan hash yang sama)
	txDup := buildTx(t, w, w.AddressEd, testTo, 100, tx1.Fee, tx1.Nonce)
	MempoolMu.Lock()
	Mempool = append(Mempool, txDup)
	MempoolMu.Unlock()

	PruneMempool()

	if len(Mempool) != 1 {
		t.Fatalf("setelah prune, mempool harus 1 tx (duplikat dibuang), isi=%d", len(Mempool))
	}
}

func TestPruneMempool_RemovesStaleNonce(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	Balances[w.AddressEd] = 1000000
	NonceTable[w.AddressEd] = 0

	tx1 := NewTransaction(w, testTo, 100) // nonce 1
	_ = ValidateAndAddToMempool(tx1)

	// tx2 dengan nonce 5 (basi/loncat) — langsung dimasukkan ke Mempool untuk diuji prune
	tx2 := buildTx(t, w, w.AddressEd, testTo, 100, tx1.Fee, 5)
	MempoolMu.Lock()
	Mempool = append(Mempool, tx2)
	MempoolMu.Unlock()

	PruneMempool()

	if len(Mempool) != 1 {
		t.Fatalf("setelah prune, nonce basi harus dibuang, isi=%d", len(Mempool))
	}
}

func TestPruneMempool_RemovesInsufficientBalance(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	Balances[w.AddressEd] = 10 // saldo tidak cukup untuk tx 100 + fee
	NonceTable[w.AddressEd] = 0

	tx := buildTx(t, w, w.AddressEd, testTo, 100, 0, 1)
	tx.Fee = validFee(tx)
	MempoolMu.Lock()
	Mempool = append(Mempool, tx)
	MempoolMu.Unlock()

	PruneMempool()

	if len(Mempool) != 0 {
		t.Fatalf("setelah prune, tx saldo kurang harus dibuang, isi=%d", len(Mempool))
	}
}

func TestPruneMempool_RemovesInvalidSignature(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	Balances[w.AddressEd] = 1000000
	NonceTable[w.AddressEd] = 0

	tx := NewTransaction(w, testTo, 100)
	tx.Signature = "deadbeef" // signature palsu
	MempoolMu.Lock()
	Mempool = append(Mempool, tx)
	MempoolMu.Unlock()

	PruneMempool()

	if len(Mempool) != 0 {
		t.Fatalf("setelah prune, tx signature salah harus dibuang, isi=%d", len(Mempool))
	}
}

// ===================== TAHAP 2: LoadValidators address mismatch =====================

func TestLoadValidators_CorruptJSONErrorAndUnchanged(t *testing.T) {
	resetLedgerState()
	dir := t.TempDir()
	t.Chdir(dir)

	corrupt := []byte("{not valid json")
	if err := os.WriteFile(validatorsDBFile, corrupt, 0644); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(validatorsDBFile)

	err := LoadValidators()
	if err == nil {
		t.Fatal("expected error for corrupt validators.json")
	}
	after, _ := os.ReadFile(validatorsDBFile)
	if string(before) != string(after) {
		t.Fatal("validators.json must not be modified on error")
	}
}

// ===================== PruneMempool: one tx per From+Nonce =====================

func TestPruneMempool_OneTxPerFromNonce(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	Balances[w.AddressEd] = 1000000
	NonceTable[w.AddressEd] = 0

	// Dua tx BEDA (berbeda To/amount, sehingga hash berbeda) dengan From+Nonce sama.
	tx1 := NewTransaction(w, testTo, 100)
	tx2 := buildTx(t, w, w.AddressEd, "hlcEd0000000000000000000000000000000001", 200, tx1.Fee, tx1.Nonce)

	MempoolMu.Lock()
	Mempool = append(Mempool, tx1, tx2)
	MempoolMu.Unlock()

	PruneMempool()

	if len(Mempool) != 1 {
		t.Fatalf("setelah prune, maksimal satu tx per From+Nonce, isi=%d", len(Mempool))
	}
}

// ===================== Concurrency: NonceTable writer vs mempool =====================

func TestMempoolConcurrentNonceTableWriter(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	Balances[w.AddressEd] = 1000000
	NonceTable[w.AddressEd] = 0

	done := make(chan struct{})
	go func() {
		defer close(done)
		// Beberapa iterasi: tulis NonceTable (dengan lock) lalu jalankan
		// ValidateAndAddToMempool dan PruneMempool secara bersamaan.
		for i := 0; i < 50; i++ {
			NonceTableMu.Lock()
			NonceTable[w.AddressEd] = i
			NonceTableMu.Unlock()

			tx := buildTx(t, w, w.AddressEd, testTo, 100, 0, i+1)
			_ = ValidateAndAddToMempool(tx)

			PruneMempool()
		}
	}()

	// Baca sisi lain saat goroutine di atas berjalan.
	for i := 0; i < 100; i++ {
		NonceTableMu.RLock()
		_ = NonceTable[w.AddressEd]
		NonceTableMu.RUnlock()

		MempoolMu.RLock()
		_ = len(Mempool)
		MempoolMu.RUnlock()
	}

	<-done
}

// ===================== TAHAP 3: Chain ID =====================

func TestChainID_TransactionWrongChainRejected(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	Balances[w.AddressEd] = 1000000
	NonceTable[w.AddressEd] = 0

	tx := NewTransaction(w, testTo, 100)
	// Resign dengan chain ID lain
	wrongData := fmt.Sprintf("%s|%s|%d|%d|wrong-chain", tx.From, tx.To, tx.Amount, tx.Nonce)
	sig := w.SignEd([]byte(wrongData))
	tx.Signature = hex.EncodeToString(sig)

	if VerifyTransaction(tx) {
		t.Fatal("tx dengan chain ID lain harus ditolak")
	}
}

func TestChainID_VoteWrongChainRejected(t *testing.T) {
	resetLedgerState()
	w := wallet.GenerateWallet()
	Validators = []ValidatorDef{
		{Address: w.AddressEd, PubKey: hex.EncodeToString(w.PubEd), Stake: 1000},
	}

	wrongData := fmt.Sprintf("vote|wrong-chain|%d|%s|yes", 1, "somehash")
	sig := w.SignEd([]byte(wrongData))

	v := Vote{
		Height:        1,
		Hash:          "somehash",
		Yes:           true,
		ValidatorAddr: w.AddressEd,
		Signature:     hex.EncodeToString(sig),
	}
	if VerifyVote(v) {
		t.Fatal("vote dengan chain ID lain harus ditolak")
	}
}

