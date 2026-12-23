package ledger

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/soden46/hyperlux-chain/wallet"
)

// ================== Block Types & Chain ==================

type Block struct {
	Index        int           `json:"index"`
	Timestamp    int64         `json:"timestamp"` // unix seconds
	PrevHash     string        `json:"prev_hash"`
	Hash         string        `json:"hash"`
	MerkleRoot   string        `json:"merkle_root"`
	Proposer     string        `json:"proposer"` // validator address
	Signature    string        `json:"signature"` // proposer signature of block hash
	Transactions []Transaction `json:"transactions"`
}

var Blockchain []Block

// ================== Helpers ==================

func ComputeMerkleRoot(txs []Transaction) string {
	if len(txs) == 0 {
		return ""
	}
	// start from tx hashes
	hashes := make([][]byte, 0, len(txs))
	for _, tx := range txs {
		th := HashTransaction(tx)
		b, _ := hex.DecodeString(th)
		hashes = append(hashes, b)
	}
	// pairwise hash until one
	for len(hashes) > 1 {
		var next [][]byte
		for i := 0; i < len(hashes); i += 2 {
			if i+1 < len(hashes) {
				h := sha256.Sum256(append(hashes[i], hashes[i+1]...))
				next = append(next, h[:])
			} else {
				// odd → hash(x||x)
				h := sha256.Sum256(append(hashes[i], hashes[i]...))
				next = append(next, h[:])
			}
		}
		hashes = next
	}
	return hex.EncodeToString(hashes[0])
}

func hashBlockHeader(idx int, ts int64, prev, merkle, proposer string) string {
	header := fmt.Sprintf("%d|%d|%s|%s|%s", idx, ts, prev, merkle, proposer)
	sum := sha256.Sum256([]byte(header))
	return hex.EncodeToString(sum[:])
}

// GenesisBlock returns the deterministic genesis block (Timestamp 0),
// so every node computes the same genesis hash.
func GenesisBlock() Block {
	h := hashBlockHeader(0, 0, "0", "", "")
	return Block{
		Index:        0,
		Timestamp:    0,
		PrevHash:     "0",
		Hash:         h,
		MerkleRoot:   "",
		Proposer:     "",
		Transactions: []Transaction{},
	}
}

func NewBlock(index int, txs []Transaction, prevHash string, proposerWallet *wallet.Wallet) Block {
	ts := time.Now().Unix()
	proposer := ""
	if proposerWallet != nil {
		proposer = proposerWallet.AddressEd
	}
	mr := ComputeMerkleRoot(txs)
	h := hashBlockHeader(index, ts, prevHash, mr, proposer)
	return Block{
		Index:        index,
		Timestamp:    ts,
		PrevHash:     prevHash,
		Hash:         h,
		MerkleRoot:   mr,
		Proposer:     proposer,
		Transactions: txs,
	}
}

// ================== Checkpoint (stub) ==================

func AddCheckpoint(b Block) {
	// diimpl sederhana; bisa disambung ke snapshot/fast sync nantinya
	// no-op selain memastikan API tersedia
}

// ================== Committing blocks ==================

// AddBlock (legacy/dev): ambil TX dari mempool tanpa validasi batch state.
func AddBlock(val *ValidatorDef, valWallet *wallet.Wallet) Block {
	if len(Blockchain) == 0 {
		Blockchain = append(Blockchain, GenesisBlock())
	}

	last := Blockchain[len(Blockchain)-1]

	// snapshot mempool
	MempoolMu.RLock()
	txs := make([]Transaction, len(Mempool))
	copy(txs, Mempool)
	MempoolMu.RUnlock()

	newBlock := NewBlock(len(Blockchain), txs, last.Hash, valWallet)
	Blockchain = append(Blockchain, newBlock)

	// reset mempool
	ClearMempool()

	SaveAllData()

	fmt.Printf("✅ Block %d committed by %s with %d txs\n",
		newBlock.Index, val.Address, len(newBlock.Transactions))
	fmt.Printf("   MerkleRoot: %s | Timestamp: %d\n",
		newBlock.MerkleRoot, newBlock.Timestamp)

	return newBlock
}

// AddBlockWithTxs: commit block menggunakan TX valid & bagi fee + reward.
func AddBlockWithTxs(val *ValidatorDef, proposerWallet *wallet.Wallet, txs []Transaction) Block {
	if len(Blockchain) == 0 {
		Blockchain = append(Blockchain, GenesisBlock())
	}

	last := Blockchain[len(Blockchain)-1]
	newBlock := NewBlock(len(Blockchain), txs, last.Hash, proposerWallet)

	// tanda tangan hash blok oleh proposer
	if proposerWallet != nil {
		sig := proposerWallet.SignEd([]byte(newBlock.Hash))
		newBlock.Signature = hex.EncodeToString(sig)
	}

	Blockchain = append(Blockchain, newBlock)

	// fee & reward tetap
	totalFees := 0
	for _, tx := range txs {
		totalFees += tx.Fee
	}
	BalanceMu.Lock()
	Balances[val.Address] += totalFees + 5 // contoh reward tetap
	BalanceMu.Unlock()

	SaveAllData()

	fmt.Printf("✅ Block %d committed by %s with %d txs\n",
		newBlock.Index, val.Address, len(newBlock.Transactions))
	fmt.Printf("   MerkleRoot: %s | Timestamp: %d\n",
		newBlock.MerkleRoot, newBlock.Timestamp)

	return newBlock
}

// ValidateBlock memverifikasi blok tanpa mengubah state.
func ValidateBlock(b Block) bool {
	if len(Blockchain) == 0 {
		return false
	}

	// 1. Index harus menantu puncak rantai
	if b.Index != len(Blockchain) {
		return false
	}

	// 2. PrevHash harus sama dengan hash blok terakhir
	last := Blockchain[len(Blockchain)-1]
	if b.PrevHash != last.Hash {
		return false
	}

	// 3. MerkleRoot harus cocok dengan transaksi
	if b.MerkleRoot != ComputeMerkleRoot(b.Transactions) {
		return false
	}

	// 4. Hash harus cocok dengan header
	if b.Hash != hashBlockHeader(b.Index, b.Timestamp, b.PrevHash, b.MerkleRoot, b.Proposer) {
		return false
	}

	// 5. Proposer harus terdaftar di registry
	pubKeyHex := ""
	for _, v := range Validators {
		if v.Address == b.Proposer {
			pubKeyHex = v.PubKey
			break
		}
	}
	if pubKeyHex == "" {
		return false
	}

	// 6. Signature blok diverifikasi dengan PubKey dari registry (bukan dari blok)
	pubBytes, err1 := hex.DecodeString(pubKeyHex)
	sigBytes, err2 := hex.DecodeString(b.Signature)
	if err1 != nil || err2 != nil {
		return false
	}
	if len(pubBytes) != ed25519.PublicKeySize {
		return false
	}
	if !ed25519.Verify(ed25519.PublicKey(pubBytes), []byte(b.Hash), sigBytes) {
		return false
	}

	// 7. Setiap transaksi valid, nonce berurutan per pengirim, saldo cukup
	nonceSnap := make(map[string]int)
	balSnap := make(map[string]int)
	for _, tx := range b.Transactions {
		if !VerifyTransaction(tx) {
			return false
		}
		exp := NonceTable[tx.From]
		if v, ok := nonceSnap[tx.From]; ok {
			exp = v
		}
		if tx.Nonce != exp+1 {
			return false
		}
		nonceSnap[tx.From] = tx.Nonce

		cost := tx.Amount + tx.Fee
		avail := Balances[tx.From]
		if v, ok := balSnap[tx.From]; ok {
			avail = v
		}
		if avail < cost {
			return false
		}
		balSnap[tx.From] = avail - cost
	}

	return true
}
