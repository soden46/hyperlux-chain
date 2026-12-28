package ledger

import "fmt"

// InitLedger: init storage + load state + buat genesis jika kosong
func InitLedger() error {
	InitDB()
	LoadBalances()
	LoadBlockchain()
	LoadMempool()
	LoadNonceTable()
	if err := LoadValidators(); err != nil {
		return err
	}

	if len(Blockchain) == 0 {
		Blockchain = append(Blockchain, GenesisBlock())
		SaveBlockchain()
		fmt.Println("✅ Genesis block created")
	} else {
		fmt.Println("✅ Storage engine initialized")
	}
	return nil
}

// Utilities

func GetBalance(addr string) int {
	BalanceMu.RLock()
	defer BalanceMu.RUnlock()
	return Balances[addr]
}

func Airdrop(addr string, amount int) {
	BalanceMu.Lock()
	Balances[addr] += amount
	BalanceMu.Unlock()
	SaveBalances()
	fmt.Printf("💸 Airdropped %d HYLUX to %s\n", amount, addr)
}

// Load/Save everything

func LoadAllData() error {
	LoadBalances()
	LoadBlockchain()
	LoadMempool()
	LoadNonceTable()
	return LoadValidators()
}

func SaveAllData() {
	SaveBalances()
	SaveBlockchain()
	SaveMempool()
	SaveNonceTable()
	SaveValidators()
}
