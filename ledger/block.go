package ledger

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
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
	QuorumCert   string        `json:"quorum_cert"`
	Transactions []Transaction `json:"transactions"`
}

var Blockchain []Block
var ChainMu sync.Mutex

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
	header := fmt.Sprintf("%s|%d|%d|%s|%s|%s", ChainID, idx, ts, prev, merkle, proposer)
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

// ================== Vote & Quorum Certificate ==================

type Vote struct {
	Height        int    `json:"height"`
	Round         int    `json:"round"`
	Type          string `json:"type"`
	Hash          string `json:"hash"`
	Yes           bool   `json:"yes"`
	ValidatorAddr string `json:"validator_addr"`
	Signature     string `json:"signature"`
}

type Proposal struct {
	Height     int    `json:"height"`
	Round      int    `json:"round"`
	ValidRound int    `json:"valid_round"`
	Block      Block  `json:"block"`
	Signature  string `json:"signature"`
}

type QuorumCert struct {
	Votes []Vote `json:"votes"`
}

// voteSignData builds the signed payload for a vote: prefix "vote", chain ID,
// height, round, type, hash, yes/no.
func voteSignData(height, round int, voteType, hash string, yes bool) string {
	yesNo := "no"
	if yes {
		yesNo = "yes"
	}
	return fmt.Sprintf("vote|%s|%d|%d|%s|%s|%s", ChainID, height, round, voteType, hash, yesNo)
}

// SignVote creates an ed25519 signature over the vote payload.
func SignVote(w *wallet.Wallet, height, round int, voteType, hash string, yes bool) (string, error) {
	data := []byte(voteSignData(height, round, voteType, hash, yes))
	sig := w.SignEd(data)
	return hex.EncodeToString(sig), nil
}

// VerifyVote checks a vote's signature using the validator's PubKey from the registry.
func VerifyVote(v Vote) bool {
	pubKeyHex := ""
	for _, val := range Validators {
		if val.Address == v.ValidatorAddr {
			pubKeyHex = val.PubKey
			break
		}
	}
	if pubKeyHex == "" {
		return false
	}

	pubBytes, err1 := hex.DecodeString(pubKeyHex)
	sigBytes, err2 := hex.DecodeString(v.Signature)
	if err1 != nil || err2 != nil {
		return false
	}
	if len(pubBytes) != ed25519.PublicKeySize {
		return false
	}

	data := []byte(voteSignData(v.Height, v.Round, v.Type, v.Hash, v.Yes))
	return ed25519.Verify(ed25519.PublicKey(pubBytes), data, sigBytes)
}

// proposalSignData builds the signed payload for a proposal.
func proposalSignData(p Proposal) string {
	return fmt.Sprintf("proposal|%s|%d|%d|%d|%s", ChainID, p.Height, p.Round, p.ValidRound, p.Block.Hash)
}

// SignProposal creates an ed25519 signature over the proposal payload.
func SignProposal(w *wallet.Wallet, p Proposal) (string, error) {
	data := []byte(proposalSignData(p))
	sig := w.SignEd(data)
	return hex.EncodeToString(sig), nil
}

// VerifyProposal checks a proposal's signature using the proposer's PubKey.
func VerifyProposal(p Proposal) bool {
	pubKeyHex := ""
	for _, val := range Validators {
		if val.Address == p.Block.Proposer {
			pubKeyHex = val.PubKey
			break
		}
	}
	if pubKeyHex == "" {
		return false
	}
	pubBytes, err1 := hex.DecodeString(pubKeyHex)
	sigBytes, err2 := hex.DecodeString(p.Signature)
	if err1 != nil || err2 != nil {
		return false
	}
	if len(pubBytes) != ed25519.PublicKeySize {
		return false
	}
	data := []byte(proposalSignData(p))
	return ed25519.Verify(ed25519.PublicKey(pubBytes), data, sigBytes)
}

// EncodeQuorumCert serializes a QuorumCert to JSON string.
func EncodeQuorumCert(qc *QuorumCert) string {
	b, _ := json.Marshal(qc)
	return string(b)
}

// DecodeQuorumCert deserializes a QuorumCert from JSON string.
func DecodeQuorumCert(s string) (*QuorumCert, error) {
	var qc QuorumCert
	err := json.Unmarshal([]byte(s), &qc)
	return &qc, err
}

// VerifyQuorumCert validates that YES votes with unique, valid signatures reach quorum (2n/3 + 1).
// Each vote must have the given height and hash; otherwise the cert is rejected.
func VerifyQuorumCert(qc *QuorumCert, height int, hash string) bool {
	if qc == nil || len(qc.Votes) == 0 {
		return false
	}
	n := len(Validators)
	if n == 0 {
		return false
	}
	threshold := 2*n/3 + 1

	seen := make(map[string]bool)
	yesCount := 0
	for _, v := range qc.Votes {
		if !v.Yes {
			continue
		}
		if seen[v.ValidatorAddr] {
			continue // duplicate vote from same validator
		}
		// reject if vote has different height or hash
		if v.Height != height || v.Hash != hash {
			return false
		}
		if !VerifyVote(v) {
			return false
		}
		seen[v.ValidatorAddr] = true
		yesCount++
	}
	return yesCount >= threshold
}

// ApplyBlock applies a validated block to state: balances, nonces, fee, reward.
// Rule 4: rejects block without valid QuorumCert. Only called after quorum is reached.
// Single mutex (ChainMu) protects entire ApplyBlock: validation to save.
func ApplyBlock(b Block) error {
	ChainMu.Lock()
	defer ChainMu.Unlock()

	// Rule 4: reject without valid QuorumCert
	qc, err := DecodeQuorumCert(b.QuorumCert)
	if err != nil {
		return fmt.Errorf("decode quorum cert: %w", err)
	}
	if !VerifyQuorumCert(qc, b.Index, b.Hash) {
		return fmt.Errorf("invalid quorum cert")
	}

	// Validate block structure (reads global state, no mutation)
	if !ValidateBlock(b) {
		return fmt.Errorf("invalid block")
	}

	// Check chain tip
	if len(Blockchain) == 0 {
		return fmt.Errorf("genesis missing")
	}
	last := Blockchain[len(Blockchain)-1]
	if b.Index != last.Index+1 {
		return fmt.Errorf("index mismatch: got %d want %d", b.Index, last.Index+1)
	}
	if b.PrevHash != last.Hash {
		return fmt.Errorf("prev hash mismatch")
	}

	// Apply state changes
	BalanceMu.Lock()
	NonceTableMu.Lock()

	totalFees := 0
	for _, tx := range b.Transactions {
		cost := tx.Amount + tx.Fee
		Balances[tx.From] -= cost
		Balances[tx.To] += tx.Amount
		NonceTable[tx.From] = tx.Nonce
		totalFees += tx.Fee
	}

	// Reward proposer (fee + fixed reward)
	Balances[b.Proposer] += totalFees + 5

	NonceTableMu.Unlock()
	BalanceMu.Unlock()

	// Append to chain
	Blockchain = append(Blockchain, b)

	SaveAllData()
	if err := SaveVotedVotes(); err != nil {
		fmt.Printf("⚠️ SaveVotedVotes: %v\n", err)
	}
	return nil
}
