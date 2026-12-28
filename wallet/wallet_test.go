package wallet

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadWallet_RejectsBadPrivLen(t *testing.T) {
	dir := t.TempDir()
	w := GenerateWallet()
	w.PrivEd = w.PrivEd[:10]
	path := filepath.Join(dir, "w.json")
	if err := w.SaveToFile(path); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWallet(path); err == nil {
		t.Fatal("expected error for bad priv_ed length")
	}
}

func TestLoadWallet_RejectsPubMismatch(t *testing.T) {
	dir := t.TempDir()
	w := GenerateWallet()
	path := filepath.Join(dir, "w.json")
	if err := w.SaveToFile(path); err != nil {
		t.Fatal(err)
	}
	// tamper pub_ed
	data, _ := os.ReadFile(path)
	var m map[string]string
	_ = json.Unmarshal(data, &m)
	other := GenerateWallet()
	m["pub_ed"] = hex.EncodeToString(other.PubEd)
	b, _ := json.Marshal(m)
	_ = os.WriteFile(path, b, 0644)
	if _, err := LoadWallet(path); err == nil {
		t.Fatal("expected error for pub_ed mismatch")
	}
}

func TestLoadWallet_RejectsAddressMismatch(t *testing.T) {
	dir := t.TempDir()
	w := GenerateWallet()
	path := filepath.Join(dir, "w.json")
	if err := w.SaveToFile(path); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	var m map[string]string
	_ = json.Unmarshal(data, &m)
	m["address_ed"] = "hlcEd0000000000000000000000000000000000"
	b, _ := json.Marshal(m)
	_ = os.WriteFile(path, b, 0644)
	if _, err := LoadWallet(path); err == nil {
		t.Fatal("expected error for address_ed mismatch")
	}
}
