package ledger

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"math"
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
	data := fmt.Sprintf("%s|%s|%d|%d", from, to, amount, nonce)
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
