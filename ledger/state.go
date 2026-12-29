package ledger

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/syndtr/goleveldb/leveldb/opt"
)

// ================= Global In-Memory State =================

// Account balances
var (
	Balances  = map[string]int{}
	BalanceMu sync.RWMutex
)

// Nonce per account
var (
	NonceTable   = map[string]int{}
	NonceTableMu sync.RWMutex
)

// Mempool
var (
	Mempool   []Transaction
	MempoolMu sync.RWMutex
)

// Monetary sinks
var (
	TreasuryBalance int
	BurnedSupply    int
)

// ================= Validator runtime status =================

type SuspensionScope int

const (
	ScopeNone    SuspensionScope = 0
	ScopePropose SuspensionScope = 1
	ScopeVote    SuspensionScope = 2
	ScopeAll     SuspensionScope = 3
)

type ValidatorRuntime struct {
	SuspendedUntil int64
	SuspendScope   SuspensionScope
}

var (
	ValidatorStatus   = map[string]*ValidatorRuntime{}
	ValidatorStatusMu sync.RWMutex
)

func nowUnix() int64 { return time.Now().Unix() }

func GetMempoolSize() int {
	MempoolMu.RLock()
	defer MempoolMu.RUnlock()
	return len(Mempool)
}

// ================= Vote tracking per (height, round, type) =================

// VoteRecord mencatat suara satu validator pada (height, round, type) dengan
// hash yang disetujui, untuk deteksi double vote dan pemulihan setelah crash.
type VoteRecord struct {
	Hash   string `json:"hash"`
	Round  int    `json:"round"`
	Type   string `json:"type"`
	Yes    bool   `json:"yes"`
}

var (
	VotedVotes    = map[string]map[string]VoteRecord{} // key "height|round|type" -> addr -> VoteRecord
	VotedVotesMu  sync.RWMutex
)

func voteKey(height, round int, voteType string) string {
	return fmt.Sprintf("%d|%d|%s", height, round, voteType)
}

// TryVote mencatat suara validator pada (height, round, type) dengan hash.
// - Suara pertama: dicatat + disinkronkan ke disk sebelum kembali sukses.
// - Kirim ulang hash yang sama: idempotensi, kembali nil.
// - Suara kedua dengan hash BEDA pada (height, round, type) sama: ditolak (double vote).
// Persistensi dilakukan dengan LevelDB Sync:true sebelum mengembalikan nil,
// sehingga suara tahan crash sebelum disiarkan ke jaringan.
func TryVote(height, round int, voteType, addr, hash string) error {
	VotedVotesMu.Lock()
	defer VotedVotesMu.Unlock()

	key := voteKey(height, round, voteType)
	if VotedVotes[key] == nil {
		VotedVotes[key] = map[string]VoteRecord{}
	}
	if rec, ok := VotedVotes[key][addr]; ok {
		if rec.Hash == hash {
			return nil // idempotent: kirim ulang suara yang sama
		}
		return fmt.Errorf("double vote at %s by %s: %s vs %s", key, addr, rec.Hash, hash)
	}

	VotedVotes[key][addr] = VoteRecord{Hash: hash, Round: round, Type: voteType, Yes: true}

	if db == nil {
		return fmt.Errorf("database not initialized")
	}
	data, err := json.Marshal(VotedVotes)
	if err != nil {
		delete(VotedVotes[key], addr)
		return fmt.Errorf("marshal voted votes: %w", err)
	}
	wo := &opt.WriteOptions{Sync: true}
	if err := db.Put([]byte("voted_votes"), data, wo); err != nil {
		delete(VotedVotes[key], addr)
		return fmt.Errorf("persist vote: %w", err)
	}
	return nil
}

// persistVotedVotesLocked assumes VotedVotesMu sudah di-tahan pemanggil.
func persistVotedVotesLocked() error {
	if db == nil {
		return nil
	}
	data, err := json.Marshal(VotedVotes)
	if err != nil {
		return err
	}
	wo := &opt.WriteOptions{Sync: true}
	return db.Put([]byte("voted_votes"), data, wo)
}
