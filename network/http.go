package network

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/soden46/hyperlux-chain/ledger"
)

const (
	// maxBodySize membatasi body request HTTP API (64 KB).
	maxBodySize = 64 * 1024
	// apiHost adalah alamat binding eksklusif untuk HTTP API node (hanya loopback).
	apiHost = "127.0.0.1"
	// defaultAPIPort port default HTTP API node.
	defaultAPIPort = "18080"
)

var (
	apiStarted  bool
	apiStartMu  sync.Mutex
)

// nonceResponse adalah respons GET /nonce.
type nonceResponse struct {
	Nonce int `json:"nonce"`
}

// mempoolResponse adalah respons GET /mempool.
type mempoolResponse struct {
	Size int `json:"size"`
}

// txAcceptedResponse adalah respons POST /tx sukses.
type txAcceptedResponse struct {
	Hash string `json:"hash"`
}

// ApiAddrFromEnv mengembalikan alamat HTTP API node (host:port) dari env.
func ApiAddrFromEnv() string {
	if a := strings.TrimSpace(os.Getenv("HYPERLUX_API_ADDR")); a != "" {
		return a
	}
	return net.JoinHostPort(apiHost, defaultAPIPort)
}

// apiBindAddr mengembalikan alamat binding HTTP API node (hanya 127.0.0.1).
func apiBindAddr() string {
	port := strings.TrimSpace(os.Getenv("HYPERLUX_API_PORT"))
	if port == "" {
		port = defaultAPIPort
	}
	return net.JoinHostPort(apiHost, port)
}

// StartAPI menyalakan HTTP API node yang binding HANYA ke 127.0.0.1.
// Endpoint:
//   GET  /nonce?addr=<address>  -> nonce berikutnya untuk address
//   POST /tx                    -> terima tx sudah dit-sign, validasi + siarkan
//   GET  /mempool               -> ukuran mempool (observabilitas)
func StartAPI() error {
	apiStartMu.Lock()
	defer apiStartMu.Unlock()
	if apiStarted {
		return nil
	}
	addr := apiBindAddr()

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("port %s sudah dipakai: %w", addr, err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/nonce", handleNonce)
	mux.HandleFunc("/tx", handleTx)
	mux.HandleFunc("/mempool", handleMempool)
	mux.HandleFunc("/height", handleHeight)

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			fmt.Printf("⚠️ HTTP API berhenti: %v\n", err)
		}
	}()
	apiStarted = true
	fmt.Printf("🌐 HTTP API listening on %s\n", addr)
	return nil
}

// StopAPI menghentikan HTTP API (digunakan tes).
func StopAPI() {
	apiStartMu.Lock()
	defer apiStartMu.Unlock()
	apiStarted = false
}

// handleNonce mengembalikan nonce berikutnya untuk address.
func handleNonce(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	addr := r.URL.Query().Get("addr")
	if addr == "" {
		http.Error(w, "missing addr", http.StatusBadRequest)
		return
	}
	ledger.NonceTableMu.RLock()
	nonce := ledger.NonceTable[addr] + 1
	ledger.NonceTableMu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(nonceResponse{Nonce: nonce})
}

// handleTx menerima transaksi sudah dit-sign, memvalidasi melalui GatewayAcceptTx
// lalu menyiarakan sekali melalui BroadcastTx.
func handleTx(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ct := r.Header.Get("Content-Type")
	if !strings.Contains(ct, "application/json") {
		http.Error(w, "content-type must be application/json", http.StatusUnsupportedMediaType)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	defer r.Body.Close()

	var tx ledger.Transaction
	if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validasi sinkron: rate limit (jika public node) lalu ValidateAndAddToMempool.
	if currentRole == RolePublic {
		b, wgt := laneFor(tx)
		if !b.allow(wgt) {
			http.Error(w, "reject: rate limited", http.StatusTooManyRequests)
			return
		}
	}
	if err := ledger.ValidateAndAddToMempool(tx); err != nil {
		http.Error(w, "reject: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Siarkan sekali ke jaringan. Tx yang masuk melalui gossip diproses oleh
	// loop gossip (GatewayAcceptTx saja, tanpa siarkan ulang manual).
	if err := BroadcastTx(tx); err != nil {
		fmt.Printf("⚠️ broadcast tx gagal (tx sudah diterima): %v\n", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(txAcceptedResponse{Hash: ledger.HashTransaction(tx)})
}

// heightResponse adalah respons GET /height.
type heightResponse struct {
	Height int    `json:"height"`
	LastHash string `json:"last_hash"`
}

// mux.HandleFunc("/height", handleHeight)
// handleHeight mengembalikan tinggi chain dan hash blok terakhir.
func handleHeight(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ledger.ChainMu.Lock()
	height := len(ledger.Blockchain)
	lastHash := ""
	if height > 0 {
		lastHash = ledger.Blockchain[height-1].Hash
	}
	ledger.ChainMu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(heightResponse{Height: height, LastHash: lastHash})
}

// handleMempool mengembalikan ukuran mempool saat ini.
func handleMempool(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(mempoolResponse{Size: ledger.GetMempoolSize()})
}

// ===================== HTTP client helpers (digunakan CLI) =====================

// ApiGetNonce meminta nonce berikutnya untuk address dari node via HTTP.
func ApiGetNonce(apiAddr, addr string) (int, error) {
	url := "http://" + apiAddr + "/nonce?addr=" + addr
	resp, err := http.Get(url)
	if err != nil {
		return 0, fmt.Errorf("gagal mengambil nonce dari node %s: %w", apiAddr, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("node menolak nonce (HTTP %d): %s", resp.StatusCode, string(body))
	}
	var nr nonceResponse
	if err := json.NewDecoder(resp.Body).Decode(&nr); err != nil {
		return 0, fmt.Errorf("decode nonce response: %w", err)
	}
	return nr.Nonce, nil
}

// ApiPostTx mengirim transaksi sudah dit-sign ke node via HTTP.
func ApiPostTx(apiAddr string, tx ledger.Transaction) (string, error) {
	body, err := json.Marshal(tx)
	if err != nil {
		return "", err
	}
	url := "http://" + apiAddr + "/tx"
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(string(body)))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("gagal mengirim tx ke node %s: %w", apiAddr, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("node menolak tx (HTTP %d): %s", resp.StatusCode, string(body))
	}
	var tar txAcceptedResponse
	if err := json.NewDecoder(resp.Body).Decode(&tar); err != nil {
		return "", fmt.Errorf("decode tx response: %w", err)
	}
	return tar.Hash, nil
}

// ApiMempoolSize mengembalikan ukuran mempool node.
func ApiMempoolSize(apiAddr string) (int, error) {
	resp, err := http.Get("http://" + apiAddr + "/mempool")
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var mr mempoolResponse
	if err := json.NewDecoder(resp.Body).Decode(&mr); err != nil {
		return 0, err
	}
	return mr.Size, nil
}

// WaitForCommit menunggu hingga nonce address di node melebihi lastNonce
// (artinya tx sudah dikomit dan diterapkan), atau timeout.
func WaitForCommit(apiAddr, addr string, lastNonce int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		nonce, err := ApiGetNonce(apiAddr, addr)
		if err == nil && nonce > lastNonce {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("timeout menunggu commit tx untuk %s (lastNonce=%d)", addr, lastNonce)
}

// CommitTimeoutFromEnv mengembalikan timeout commit dari env (default 30 detik).
func CommitTimeoutFromEnv() time.Duration {
	if v := os.Getenv("HYPERLUX_TX_TIMEOUT"); v != "" {
		if d, err := strconv.Atoi(v); err == nil && d > 0 {
			return time.Duration(d) * time.Second
		}
	}
	return 30 * time.Second
}
