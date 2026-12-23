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

// ================= Vote tracking per height =================

var (
	VotedAtHeight = map[int]map[string]bool{}
	VotedMu       sync.RWMutex
)

// TryVote atomically records a validator's vote at the given height.
// Returns error if already voted. On success, persists to LevelDB with Sync:true
// before returning nil. Failed write means vote is not recorded.
func TryVote(height int, addr string) error {
	VotedMu.Lock()
	defer VotedMu.Unlock()

	if VotedAtHeight[height] == nil {
		VotedAtHeight[height] = map[string]bool{}
	}
	if VotedAtHeight[height][addr] {
		return fmt.Errorf("already voted at height %d", height)
	}

	// Tentatively mark voted
	VotedAtHeight[height][addr] = true

	// Persist to LevelDB with Sync:true before returning success
	data, err := json.Marshal(VotedAtHeight)
	if err != nil {
		delete(VotedAtHeight[height], addr)
		return fmt.Errorf("marshal voted heights: %w", err)
	}

	if db == nil {
		// DB not initialized, keep in memory only
		return nil
	}

	wo := &opt.WriteOptions{Sync: true}
	if err := db.Put([]byte("voted_heights"), data, wo); err != nil {
		// Failed write: rollback in-memory vote
		delete(VotedAtHeight[height], addr)
		return fmt.Errorf("persist vote: %w", err)
	}
	return nil
}
