package ledger

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"runtime"
	"sort"

	"github.com/soden46/hyperlux-chain/wallet"
)

// ChainID adalah identitas jaringan yang dimasukkan ke data yang di-sign
// untuk transaksi, vote, dan hash blok agar tanda tangan tidak berlaku
// lintas chain yang berbeda.
const ChainID = "hyperlux-1"

// txSignData membentuk payload yang di-sign untuk transaksi (satu fungsi
// untuk sign dan verify).
func txSignData(from, to string, amount, nonce int) string {
	return fmt.Sprintf("%s|%s|%d|%d|%s", from, to, amount, nonce, ChainID)
}

// ===================== Data Types =====================

type Transaction struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Amount    int    `json:"amount"`
	Fee       int    `json:"fee"`
	Nonce     int    `json:"nonce"`
	Signature string `json:"signature"`
	PubKey    string `json:"pubkey"`
}

// ===================== TX Construction =====================

func NewTransaction(w *wallet.Wallet, to string, amount int) Transaction {
	nonce := GetNextNonce(w.AddressEd)

	data := txSignData(w.AddressEd, to, amount, nonce)
	sig := w.SignEd([]byte(data))

	tx := Transaction{
		From:      w.AddressEd,
		To:        to,
		Amount:    amount,
		Nonce:     nonce,
		Signature: hex.EncodeToString(sig),
		PubKey:    hex.EncodeToString(w.PubEd),
	}
	tx.Fee = CalculateFee(tx)
	return tx
}

func GetNextNonce(addr string) int {
	NonceTableMu.RLock()
	defer NonceTableMu.RUnlock()
	return NonceTable[addr] + 1
}

// NewTransactionWithNonce seperti NewTransaction tetapi nonce ditentukan
// caller (digunakan CLI yang mengambil nonce dari node melalui HTTP).
func NewTransactionWithNonce(w *wallet.Wallet, to string, amount int, nonce int) Transaction {
	data := txSignData(w.AddressEd, to, amount, nonce)
	sig := w.SignEd([]byte(data))

	tx := Transaction{
		From:      w.AddressEd,
		To:        to,
		Amount:    amount,
		Nonce:     nonce,
		Signature: hex.EncodeToString(sig),
		PubKey:    hex.EncodeToString(w.PubEd),
	}
	tx.Fee = CalculateFee(tx)
	return tx
}

// ===================== Mempool Ingest =====================

func ValidateAndAddToMempool(tx Transaction) error {
	// Semua cek dan append dilakukan di bawah MempoolMu.Lock yang sama
	// agar cek pending nonce dan append bersifat atomic (tidak ada race).
	MempoolMu.Lock()
	defer MempoolMu.Unlock()

	// Cek nonce pending: From + Nonce yang sudah ada di mempool ditolak.
	for _, pending := range Mempool {
		if pending.From == tx.From && pending.Nonce == tx.Nonce {
			return fmt.Errorf("❌ nonce %d untuk %s sudah pending di mempool", tx.Nonce, tx.From)
		}
	}

	// Cek saldo (BalanceMu sebelum NonceTableMu, sama urutan dengan ApplyBlock).
	BalanceMu.RLock()
	balance := Balances[tx.From]
	BalanceMu.RUnlock()

	if balance < tx.Amount+tx.Fee {
		return fmt.Errorf("❌ insufficient balance")
	}

	// Cek nonce berurutan terhadap NonceTable.
	NonceTableMu.RLock()
	expected := NonceTable[tx.From] + 1
	NonceTableMu.RUnlock()

	if tx.Nonce != expected {
		return fmt.Errorf("❌ invalid nonce (expected %d, got %d)", expected, tx.Nonce)
	}

	if !VerifyTransaction(tx) {
		return fmt.Errorf("❌ invalid signature")
	}

	Mempool = append(Mempool, tx)
	return nil
}

// PruneMempool membuang tx duplikat, nonce basi/loncat, saldo kurang,
// atau signature salah dari mempool. Tidak mengubah Balances/NonceTable.
// Maksimal satu tx per From+Nonce tetap bertahan; penandaan "sudah ada"
// hanya dilakukan setelah tx lolos semua validasi.
func PruneMempool() {
	MempoolMu.Lock()
	defer MempoolMu.Unlock()

	if len(Mempool) == 0 {
		return
	}

	seenHash := make(map[string]struct{}, len(Mempool))
	seenNonce := make(map[string]struct{}, len(Mempool)) // key: "from|nonce"
	filtered := Mempool[:0]

	for _, tx := range Mempool {
		h := HashTransaction(tx)

		// Duplikat berdasarkan hash transaksi
		if _, ok := seenHash[h]; ok {
			continue
		}
		seenHash[h] = struct{}{}

		// Maksimal satu tx per From+Nonce (cek sebelum validasi lebih lanjut)
		nonceKey := tx.From + "|" + fmt.Sprintf("%d", tx.Nonce)
		if _, ok := seenNonce[nonceKey]; ok {
			continue
		}

		// Saldo kurang (BalanceMu sebelum NonceTableMu, sama urutan dengan ApplyBlock)
		BalanceMu.RLock()
		balance := Balances[tx.From]
		BalanceMu.RUnlock()
		if balance < tx.Amount+tx.Fee {
			continue
		}

		// Nonce basi/loncat terhadap NonceTable
		NonceTableMu.RLock()
		expected := NonceTable[tx.From] + 1
		NonceTableMu.RUnlock()
		if tx.Nonce != expected {
			continue
		}

		// Signature salah
		if !VerifyTransaction(tx) {
			continue
		}

		// Tandai "sudah ada" hanya setelah tx lolos semua validasi
		seenNonce[nonceKey] = struct{}{}

		filtered = append(filtered, tx)
	}

	Mempool = filtered
}

// ===================== Mempool Helpers =====================

func MempoolSnapshot() []Transaction {
	MempoolMu.RLock()
	defer MempoolMu.RUnlock()
	out := make([]Transaction, len(Mempool))
	copy(out, Mempool)
	return out
}

func RemoveCommittedFromMempool(committed []Transaction) {
	if len(committed) == 0 {
		return
	}
	toDelete := make(map[string]struct{}, len(committed))
	for _, tx := range committed {
		toDelete[HashTransaction(tx)] = struct{}{}
	}

	MempoolMu.Lock()
	defer MempoolMu.Unlock()

	if len(Mempool) == 0 {
		return
	}
	filtered := Mempool[:0]
	for _, tx := range Mempool {
		if _, ok := toDelete[HashTransaction(tx)]; !ok {
			filtered = append(filtered, tx)
		}
	}
	Mempool = filtered
}

func ClearMempool() {
	MempoolMu.Lock()
	Mempool = []Transaction{}
	MempoolMu.Unlock()
}

// ===================== Batch Processing =====================

func ProcessTxListParallel(txs []Transaction) []Transaction {
	if len(txs) == 0 {
		return []Transaction{}
	}

	// Partition by sender → minimize nonce conflicts
	partitions := map[string][]Transaction{}
	for _, tx := range txs {
		partitions[tx.From] = append(partitions[tx.From], tx)
	}
	for sender := range partitions {
		sort.Slice(partitions[sender], func(i, j int) bool {
			return partitions[sender][i].Nonce < partitions[sender][j].Nonce
		})
	}

	// snapshot nonces & balances
	nonceSnap := make(map[string]int, len(partitions))
	balSnap := make(map[string]int, len(partitions))

	NonceTableMu.RLock()
	for sender := range partitions {
		nonceSnap[sender] = NonceTable[sender]
	}
	NonceTableMu.RUnlock()

	BalanceMu.RLock()
	for sender := range partitions {
		balSnap[sender] = Balances[sender]
	}
	BalanceMu.RUnlock()

	numWorkers := runtime.NumCPU()
	if numWorkers > len(partitions) {
		numWorkers = len(partitions)
	}
	if numWorkers < 1 {
		numWorkers = 1
	}

	type job struct {
		sender string
		txs    []Transaction
	}
	jobs := make(chan job, len(partitions))
	out := make(chan []Transaction, len(partitions))

	for sender, list := range partitions {
		jobs <- job{sender: sender, txs: list}
	}
	close(jobs)

	worker := func() {
		for j := range jobs {
			accepted := make([]Transaction, 0, len(j.txs))
			localNonce := nonceSnap[j.sender]
			localBal := balSnap[j.sender]

			for _, tx := range j.txs {
				if tx.Nonce != localNonce+1 {
					break
				}
				if !VerifyTransaction(tx) {
					break
				}
				cost := tx.Amount + tx.Fee
				if localBal < cost {
					break
				}
				localBal -= cost
				localNonce = tx.Nonce
				accepted = append(accepted, tx)
			}
			out <- accepted
		}
	}

	for i := 0; i < numWorkers; i++ {
		go worker()
	}

	final := make([]Transaction, 0, len(txs))
	for i := 0; i < len(partitions); i++ {
		accepted := <-out
		if len(accepted) > 0 {
			final = append(final, accepted...)
		}
	}
	close(out)

	// single commit
	if len(final) > 0 {
		BalanceMu.Lock()
		NonceTableMu.Lock()
		for _, tx := range final {
			Balances[tx.From] -= tx.Amount + tx.Fee
			Balances[tx.To] += tx.Amount
			NonceTable[tx.From] = tx.Nonce
		}
		NonceTableMu.Unlock()
		BalanceMu.Unlock()
	}

	return final
}

func ProcessMempoolParallel() []Transaction {
	snap := MempoolSnapshot()
	return ProcessTxListParallel(snap)
}

// ===================== Utils =====================

func CalculateFee(tx Transaction) int {
	b, _ := json.Marshal(tx)
	size := len(b)
	feePerByte := 1 // super murah (bisa dituning)
	return size * feePerByte
}

func VerifyTransaction(tx Transaction) bool {
	if tx.Amount <= 0 {
		return false
	}

	feeCopy := tx
	feeCopy.Fee = 0
	if tx.Fee != CalculateFee(feeCopy) {
		return false
	}

	if tx.Amount > math.MaxInt-tx.Fee {
		return false
	}

	pubBytes, err1 := hex.DecodeString(tx.PubKey)
	sigBytes, err2 := hex.DecodeString(tx.Signature)
	if err1 != nil || err2 != nil {
		return false
	}
	if len(pubBytes) != ed25519.PublicKeySize {
		return false
	}

	if tx.From != wallet.AddressFromPubEd(ed25519.PublicKey(pubBytes)) {
		return false
	}

	return ed25519.Verify(ed25519.PublicKey(pubBytes), []byte(txSignData(tx.From, tx.To, tx.Amount, tx.Nonce)), sigBytes)
}

func EncodeTransaction(tx Transaction) []byte {
	b, _ := json.Marshal(tx)
	return b
}

func DecodeTransaction(data []byte) (Transaction, error) {
	var tx Transaction
	err := json.Unmarshal(data, &tx)
	return tx, err
}

func HashTransaction(tx Transaction) string {
	data := fmt.Sprintf("%s|%s|%d|%d|%s",
		tx.From, tx.To, tx.Amount, tx.Nonce, tx.Signature)
	h := sha256.Sum256([]byte(data))
	return hex.EncodeToString(h[:])
}
