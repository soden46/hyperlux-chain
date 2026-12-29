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
)

// InitDB buka LevelDB satu kali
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
	LoadVotedVotes()
	LoadPendingProposal()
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
func SaveVotedVotes() {
	if db == nil {
		return
	}
	VotedVotesMu.RLock()
	defer VotedVotesMu.RUnlock()
	data, _ := json.Marshal(VotedVotes)
	wo := &opt.WriteOptions{Sync: true}
	_ = db.Put([]byte("voted_votes"), data, wo)
}

func LoadVotedVotes() {
	if db == nil {
		return
	}
	data, _ := db.Get([]byte("voted_votes"), nil)
	if len(data) > 0 {
		VotedVotesMu.Lock()
		defer VotedVotesMu.Unlock()
		_ = json.Unmarshal(data, &VotedVotes)
	}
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
