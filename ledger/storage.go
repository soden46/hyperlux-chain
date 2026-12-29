package ledger

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/opt"
)

var (
	db   *leveldb.DB
	dbMu sync.Mutex

	// PendingProposal holds the proposal loaded from disk at startup,
	// sehingga network package dapat memasangnya ke cache saat node nyalakan.
	PendingProposal *Proposal
)

// InitDB buka LevelDB dan muat state vote + pending proposal dari disk.
// Data rusak = node gagal start (log.Fatal), jangan diabaikan.
func InitDB() {
	dbMu.Lock()
	defer dbMu.Unlock()
	if db != nil {
		return
	}
	var err error
	db, err = leveldb.OpenFile("hyperlux_db", nil)
	if err != nil {
		log.Fatalf("❌ gagal buka DB: %v", err)
	}
	fmt.Println("✅ Storage engine initialized")
	if err := LoadVotedVotes(); err != nil {
		log.Fatalf("❌ gagal memuat voted votes dari DB (data rusak): %v", err)
	}
	prop, err := LoadPendingProposal()
	if err != nil {
		log.Fatalf("❌ gagal memuat pending proposal dari DB (data rusak): %v", err)
	}
	PendingProposal = prop
}

// ===== BALANCES =====
func SaveBalances() {
	InitDB()
	BalanceMu.RLock()
	defer BalanceMu.RUnlock()
	data, _ := json.Marshal(Balances)
	_ = db.Put([]byte("balances"), data, nil)
}

func LoadBalances() {
	InitDB()
	data, _ := db.Get([]byte("balances"), nil)
	if len(data) > 0 {
		_ = json.Unmarshal(data, &Balances)
	}
}

// ===== BLOCKCHAIN =====
func SaveBlockchain() {
	InitDB()
	data, _ := json.Marshal(Blockchain)
	_ = db.Put([]byte("blockchain"), data, nil)
}

func LoadBlockchain() {
	InitDB()
	data, _ := db.Get([]byte("blockchain"), nil)
	if len(data) > 0 {
		_ = json.Unmarshal(data, &Blockchain)
	}
}

// ===== MEMPOOL =====
func SaveMempool() {
	InitDB()
	MempoolMu.RLock()
	defer MempoolMu.RUnlock()
	data, _ := json.Marshal(Mempool)
	_ = db.Put([]byte("mempool"), data, nil)
}

func LoadMempool() {
	InitDB()
	data, _ := db.Get([]byte("mempool"), nil)
	if len(data) > 0 {
		_ = json.Unmarshal(data, &Mempool)
	}
}

// ===== NONCE TABLE =====
func SaveNonceTable() {
	InitDB()
	NonceTableMu.RLock()
	defer NonceTableMu.RUnlock()
	data, _ := json.Marshal(NonceTable)
	_ = db.Put([]byte("nonce_table"), data, nil)
}

func LoadNonceTable() {
	InitDB()
	data, _ := db.Get([]byte("nonce_table"), nil)
	if len(data) > 0 {
		_ = json.Unmarshal(data, &NonceTable)
	}
}

// ===== VOTED VOTES =====
func SaveVotedVotes() error {
	if db == nil {
		return fmt.Errorf("database not initialized")
	}
	VotedVotesMu.RLock()
	defer VotedVotesMu.RUnlock()
	data, err := json.Marshal(VotedVotes)
	if err != nil {
		return fmt.Errorf("marshal voted votes: %w", err)
	}
	wo := &opt.WriteOptions{Sync: true}
	if err := db.Put([]byte("voted_votes"), data, wo); err != nil {
		return fmt.Errorf("persist voted votes: %w", err)
	}
	return nil
}

func LoadVotedVotes() error {
	if db == nil {
		return fmt.Errorf("database not initialized")
	}
	data, err := db.Get([]byte("voted_votes"), nil)
	if err != nil {
		// Key tidak ditemukan = tidak ada data yang tersimpan, bukan error
		return nil
	}
	if len(data) == 0 {
		return nil
	}
	VotedVotesMu.Lock()
	defer VotedVotesMu.Unlock()
	if err := json.Unmarshal(data, &VotedVotes); err != nil {
		return fmt.Errorf("parse voted votes: %w", err)
	}
	return nil
}

// ===== PENDING PROPOSAL =====
func SavePendingProposal(prop Proposal) error {
	if db == nil {
		return fmt.Errorf("database not initialized")
	}
	data, err := json.Marshal(prop)
	if err != nil {
		return err
	}
	wo := &opt.WriteOptions{Sync: true}
	return db.Put([]byte("pending_proposal"), data, wo)
}

func LoadPendingProposal() (*Proposal, error) {
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	data, _ := db.Get([]byte("pending_proposal"), nil)
	if len(data) == 0 {
		return nil, nil
	}
	var prop Proposal
	if err := json.Unmarshal(data, &prop); err != nil {
		return nil, err
	}
	return &prop, nil
}

func ClearPendingProposal() error {
	if db == nil {
		return nil
	}
	return db.Delete([]byte("pending_proposal"), nil)
}

// CloseDBForTest menutup DB untuk pengujian simulasi restart node.
func CloseDBForTest() {
	dbMu.Lock()
	defer dbMu.Unlock()
	if db != nil {
		_ = db.Close()
		db = nil
	}
}
