# ARCHITECTURE.md — Hyperlux Chain (IoT Cloud & Hybrid Decentralized AI L1)

> **Status:** Draft v1.0 (Technical Architecture Specification)  
> **Tanggal:** 23 Desember 2026  
> **Basis Repositori:** [hyperlux-chain](https://github.com/soden46/hyperlux-chain) (Go 100%, L1 Core) & [ViNixSync](https://github.com/soden46/ViNixSync) (Cetak biru konseptual)  
> **Arah Skala:** Smart Home & IoT Cloud (v0.1) → Edge AI Inference (v0.2) → Federated Training & Sovereign Edge Network ala [Hyra Network](https://hyra.network/en) (v0.3)

---

## 1. Prinsip Desain Utama

1. **Pisahkan *Data Plane* dari *Control & Settlement Plane*:** Data sensor, stream CCTV, dan perintah kontrol rumah *real-time* berjalan *off-chain* (P2P/LAN terenkripsi). L1 hanya menyimpan identitas kriptografi, izin berbasis kapabilitas, *hash* bukti integritas/firmware, *escrow*, dan penyelesaian pembayaran mikro.
2. **Hibrida Go + Rust/Wasm:** Pertahankan struktur Go di `hyperlux-chain` untuk jaringan P2P, RPC, konsensus, dan orkestrasi node. Gunakan **Rust/Wasm** pada bagian yang menuntut *memory safety* ketat dan efisiensi ekstrem (*execution runtime* & *edge daemon* IoT).
3. **Evolusi Tanpa *Rewrite* (*Proof-Agnostic* & *Capability Node*):** Satu abstraksi *node* dan satu antarmuka verifikasi (`ProofVerifier`) melayani beban IoT, inferensi AI, dan *federated training* secara bertahap.
4. **Security by Design (Era AI):** *Immutability* saja tidak cukup terhadap eksploitasi otomatis AI. Protokol menerapkan *crypto-agility* (siap *post-quantum*), *signed OTA firmware*, *circuit breaker* per blok, dan *continuous fuzzing*/*AI red-teaming*.
5. **UX Tanpa Gesekan (*Reverse Gas*):** Pengguna *smart home* tidak perlu membeli token volatil setiap hari; biaya layanan diukur dengan *credits* stabil (mirip model *cycles* di ICP).

---

## 2. Arsitektur Tingkat Tinggi

```mermaid
flowchart TB
    subgraph Home["Rumah / Lingkungan Edge (Data Plane Off-Chain)"]
        S1["Sensor, Lampu & Smart Lock (Matter / MQTT)"]
        S2["CCTV / Kamera Lokal (RTSP / WebRTC E2EE)"]
        HUB["Edge Hub Agent (Rust Daemon: Lite / Pro Mode)"]
        SE["Hardware Root of Trust (Secure Element / TPM)"]
        S1 --> HUB
        S2 --> HUB
        SE -. "Device Key & Attestation" .-> HUB
    end

    subgraph Subnets["Execution Subnets (Modular Workloads)"]
        SUB_IOT["IoT Relay & Encrypted Storage Subnet"]
        SUB_AI["AI Inference Task Router Subnet"]
        SUB_FL["Federated Training Coordinator Subnet"]
    end

    subgraph Core["Hyperlux Chain Root L1 (Go Core + Wasm Runtime)"]
        NET["network & rpc (libp2p / gRPC / NAT Traversal)"]
        CON["consensus (PoH Ordering + Fast BFT/PoS)"]
        ID["identity (DID, Capabilities, Reputation)"]
        TR["taskrouter & escrow (Reverse Gas Credits)"]
        VER["verifier (HashCommit / Optimistic / TEE / ZKML)"]
        EXE["execution (Wasm/Rust Sandbox & EVM Opsional)"]
        SEC["crypto (Crypto-Agility) & OTA Firmware Registry"]
        DB["storage (Embedded KV: BadgerDB / Pebble)"]

        NET --> CON
        CON --> ID
        CON --> TR
        TR --> VER
        CON --> EXE
        ID --> DB
        TR --> DB
        EXE --> DB
        SEC --> CON
    end

    HUB <== "Control Plane & Proofs (gRPC / P2P)" ==> NET
    HUB <== "Encrypted Relay / P2P Data Plane" ==> SUB_IOT
    HUB -. "Opt-in Compute (Mode Pro)" .-> SUB_AI
    HUB -. "Idle Training (Mode Pro)" .-> SUB_FL
    SUB_IOT --> TR
    SUB_AI --> TR
    SUB_FL --> TR
```

---

## 3. Strategi Peleburan Repositori (`hyperlux-chain` + `ViNixSync`)

| Komponen | Sumber / Status Saat Ini | Peran di Arsitektur Hyperlux Chain |
| :--- | :--- | :--- |
| **`consensus`** | `hyperlux-chain` (Go, topik PoH) | Pengurutan cepat gaya PoH + finalitas deterministik BFT/PoS (target 1–2 detik). |
| **`crypto`** | `hyperlux-chain` (Go) | Refactor ke interface *crypto-agile* (`Signer`/`Verifier`) untuk transisi *hybrid post-quantum*. |
| **`storage`** | `hyperlux-chain` (JSON flat-file) | Migrasi `balances.json`, `nonces.json`, `economy.json` ke *embedded KV store* (BadgerDB/Pebble). |
| **`network`, `rpc`, `wallet`, `cli`** | `hyperlux-chain` (Go) | Komunikasi P2P, NAT traversal untuk *home hub*, gRPC ke Rust *daemon*, dan API *wallet*. |
| **Hybrid Consensus (PoW+PoH+PoS)** | Konsep `ViNixSync` | PoW klasik diganti **PoUW (Proof of Useful Work)** untuk beban IoT/AI agar hemat energi. |
| **AI Fraud Detection & Audit** | Konsep `ViNixSync` | *Continuous fuzzing*, *AI red-teaming* pre-deploy, dan *anomaly scoring* pemicu *Circuit Breaker*. |
| **Dual VM (Rust/WASM + EVM)** | Konsep `ViNixSync` | Rust/WASM jadi *runtime* utama (v0.1–v0.2); EVM/Solidity opsional sebagai *subnet* terpisah (v0.3+). |
| **Tier Node (Full/Validator/Light)** | Konsep `ViNixSync` | Dipetakan menjadi **Root Validator / Full Node**, **Edge Hub Pro**, dan **Edge Hub Lite / Mobile Light**. |

---

## 4. Struktur Direktori Target (`hyperlux-chain`)

```text
hyperlux-chain/
├── cmd/                        # Entrypoint binary node & tools
├── cli/                        # CLI admin, staking, wallet, & task inspection
├── config/                     # Konfigurasi node, genesis, subnet, & circuit breaker
├── consensus/                  # PoH ticker + BFT/PoS finality engine
├── crypto/                     # Interface Signer/Verifier (Ed25519, secp256k1, PQC-ready)
├── identity/                   # [BARU] Device DID, Capability Tags, Reputation, OTA Registry
├── taskrouter/                 # [BARU] Dispatcher tugas IoT, AI Inference, Federated Training
├── escrow/                     # [BARU] Reverse gas credits, escrow lock, rate limiter
├── verifier/                   # [BARU] ProofVerifier pluggable (Hash, TEE, Optimistic, ZKML)
├── execution/                  # Go host + bridge ke Wasm/Rust runtime (gRPC/FFI)
├── ledger/                     # State transition, block validation, & receipt log
├── network/                    # P2P messaging, peer discovery, & encrypted relay hooks
├── rpc/                        # JSON-RPC & gRPC API untuk Edge Agent & SDK
├── storage/                    # Migrasi dari flat-file JSON ke BadgerDB / Pebble KV store
├── wallet/                     # Key management (local, hardware element, MPC/TSS hooks)
├── test/                       # Unit, integration, & fuzzing test suite
└── edge-agent-rs/              # [BARU - Rust] Daemon ringan untuk Edge Hub (Lite & Pro Mode)
```

---

## 5. Spesifikasi Kontrak Antarmuka (Go Core & Rust Edge)

### 5.1 *Crypto-Agility* di Paket `crypto` (Go)

Membungkus skema tanda tangan agar bisa di-*upgrade* ke *post-quantum* (mis. *hybrid* Ed25519 + lattice/hash-based) tanpa mengubah `ledger` atau alamat akun.

```go
package crypto

type SchemeID uint8

const (
	SchemeEd25519 SchemeID = iota + 1
	SchemeSecp256k1
	SchemeHybridPQC // Placeholder untuk migrasi Post-Quantum (mis. Ed25519 + Dilithium)
)

type PublicKey struct {
	Scheme SchemeID
	Bytes  []byte
}

type Signature struct {
	Scheme SchemeID
	Bytes  []byte
}

type Verifier interface {
	Verify(pub PublicKey, msg []byte, sig Signature) error
}
```

### 5.2 *Capability Node* & *OTA Firmware Registry* di Paket `identity` (Go)

Satu skema identitas yang sama untuk perangkat IoT rumahan maupun *worker* GPU/AI.

```go
package identity

type Capability uint8

const (
	CapRelay          Capability = iota + 1 // Mode Lite: relay terenkripsi IoT
	CapStorage                              // Mode Lite/Pro: penyimpanan ciphertext
	CapAiInference                          // Mode Pro: inferensi model AI
	CapFederatedTrain                       // Mode Pro: update bobot model saat idle
)

type NodeRecord struct {
	DeviceID       string
	OwnerAddress   string
	PubKey         []byte
	Capabilities   []Capability
	StakeAmount    uint64
	Reputation     int32  // Dinamis berdasarkan uptime & akurasi proof
	ActiveFirmware string // Hash SHA-256 firmware resmi yang lolos verifikasi L1
	HardwareTEE    bool
}
```

### 5.3 *Pluggable Proof Verifier* di Paket `verifier` (Go)

Mencegah *rewrite* saat berkembang dari IoT (*lightweight*) ke AI (*heavy compute*).

```go
package verifier

type ProofType uint8

const (
	ProofHashCommit     ProofType = iota + 1 // v0.1: IoT relay, log hash, storage ack
	ProofOptimistic                          // v0.2: AI inference + challenge window
	ProofTEEAttestation                      // v0.2: Confidential GPU/CPU attestation
	ProofGradientAudit                       // v0.3: Validasi anti-poisoning federated learning
	ProofZKML                                // v0.3+: Verifikasi kriptografis model AI
)

type JobReceipt struct {
	JobID     string
	NodeID    string
	Type      ProofType
	Payload   []byte // Hash output / attestation quote / ZK proof
	Timestamp int64
}

type ProofVerifier interface {
	SupportedType() ProofType
	VerifyReceipt(receipt JobReceipt, jobSpec []byte) (valid bool, err error)
}
```

### 5.4 Sketsa Abstraksi *Edge Hub Daemon* (`edge-agent-rs`, Rust)

Satu *binary* ringan yang mengaktifkan *plugin* sesuai spesifikasi *hardware* dan izin pemilik rumah (*opt-in*).

```rust
pub enum NodeMode {
    /// Mini PC / Raspberry Pi (RAM <= 128 MB): fokus IoT & smart home
    Lite,
    /// Home Server / PC dengan GPU/NPU: IoT + opt-in AI workloads
    Pro { enable_inference: bool, train_on_idle: bool },
}

pub trait WorkloadPlugin: Send + Sync {
    fn capability_name(&self) -> &'static str;
    fn execute_job(&self, job_id: &str, payload: &[u8]) -> Result<Vec<u8>, String>;
}
```

---

## 6. Alur Data Kunci

### 6.1 Kontrol *Smart Home* & *Encrypted Relay* (v0.1)

```mermaid
sequenceDiagram
    actor User as Aplikasi Pemilik / Tamu
    participant Chain as Hyperlux L1 (Go)
    participant Relay as Edge Relay Node
    participant Hub as Home Edge Hub (Rust)
    participant Dev as Perangkat IoT (Matter/MQTT)

    User->>Chain: Verifikasi Capability Token (time-limited)
    Chain-->>User: Token valid & izin akses aktif
    User->>Relay: Kirim perintah terenkripsi E2EE
    Relay->>Hub: Forward ciphertext (tanpa bisa baca isi)
    Hub->>Hub: Cek tanda tangan & masa berlaku token
    Hub->>Dev: Eksekusi lokal (mis. nyalakan lampu / buka lock)
    Dev-->>Hub: Status ACK
    Hub-->>Relay: Signed HashCommit receipt
    Relay->>Chain: Submit receipt untuk pencairan credits mikro
```

### 6.2 *Hybrid AI Workload* (Inferensi & *Federated Training*, v0.2–v0.3)

```mermaid
sequenceDiagram
    actor Client as Developer / Aplikasi AI
    participant Chain as TaskRouter & Escrow (L1)
    participant Worker as Edge Hub Pro (GPU/NPU)
    participant Ver as ProofVerifier

    Client->>Chain: Submit job (AiInference / FederatedTrain) + kunci credits escrow
    Chain->>Worker: Dispatch tugas sesuai Capability & Reputation
    Worker->>Worker: Eksekusi inferensi / local gradient update (data lokal tidak keluar)
    Worker->>Chain: Submit JobReceipt (TEE / Optimistic / GradientAudit / ZKML)
    Chain->>Ver: VerifyReceipt(receipt, jobSpec)
    alt Proof Valid
        Ver-->>Chain: Valid
        Chain->>Worker: Cairkan reward / credits (tunduk pada Circuit Breaker)
        Chain-->>Client: Output terenkripsi / update model agregat
    else Proof Invalid / Challenge Berhasil
        Ver-->>Chain: Invalid
        Chain->>Worker: Slashing stake & turunkan skor reputasi
        Chain-->>Client: Refund escrow credits
    end
```

---

## 7. Arsitektur Keamanan Tahan Era AI

| Lapisan | Ancaman Utama | Mekanisme Pertahanan di Hyperlux Chain |
| :--- | :--- | :--- |
| **Kriptografi** | Terobosan riset AI/kuantum terhadap ECC (`secp256k1`) | `SchemeID` *crypto-agility* di paket `crypto`; jalur migrasi ke tanda tangan *hybrid post-quantum*. |
| **Smart Contract / VM** | Eksploitasi *logic bug* massal otomatis oleh AI | *Sandbox* Rust/Wasm ketat, *formal verification* untuk modul *escrow/ledger*, dan izin *least-privilege*. |
| **Firmware & IoT** | Pembajakan perangkat & *botnet* massal | *Hardware Root of Trust* (*Secure Element*) + `ActiveFirmware` hash *on-chain* yang ditandatangani *multisig* + *timelock* 24–72 jam. |
| **Runtime & Ekonomi** | Pengurasan dana cepat (*zero-day exploit*) | ***Circuit Breaker*** di paket `escrow` yang membatasi nilai pencairan maksimal per blok/jam + *pause* anomali. |
| **Off-Chain & Operasional** | *Phishing*, *malware* laptop *engineer*, kompromi kunci | **MPC / Threshold Signatures (TSS)** untuk kunci tata kelola, *continuous fuzzing*/*AI red-teaming* di CI/CD, dan *bug bounty* proporsional. |
| **Federated Learning** | *Data poisoning* & serangan *Sybil* | *Stake* minimum + *reputation scoring* + validasi *gradient audit* sebelum *reward* cair. |

---

## 8. Model *Metering* & Ekonomi Universal (*Reverse Gas*)

Satu satuan *credits* stabil (nilai terprediksi seperti *cycles* di ICP) digunakan sebagai mesin *billing* tunggal untuk semua fase:

- **Fase v0.1 (IoT & Smart Home):** `KB/MB` *relay* terenkripsi + `GB-bulan` penyimpanan *ciphertext*.
- **Fase v0.2 (AI Inference):** `ms` komputasi CPU/GPU/NPU + jumlah *token* inferensi.
- **Fase v0.3 (Federated Training):** Skor kontribusi *gradient* valid per putaran *training*.

> **Catatan Tokenomics (`VINX`):** Keputusan penyatuan atau pemisahan antara token komunitas `VINX` (pada README `ViNixSync`) dengan aset *staking*/*credits* di Hyperlux Chain ditetapkan pada **Sprint 0**.

---

## 9. Peta Jalan Teknis (Singkat)

1. **Sprint 0 (2 Minggu):** Audit internal `hyperlux-chain`; finalisasi pilihan KV store (BadgerDB vs Pebble), strategi konsensus (PoH+BFT), EVM opsional, dan keputusan token `VINX`.
2. **v0.1 — Smart Home & IoT MVP (Bulan 1–3):** Migrasi JSON → KV store; implementasi `identity`, `escrow`, `verifier (HashCommit)`, dan `edge-agent-rs` Mode Lite + simulasi Matter/Home Assistant.
3. **v0.2 — Edge AI Inference (Bulan 4–6):** Aktifkan `taskrouter` mode `AiInference`, verifikasi `Optimistic`/`TEE`, API inferensi standar, *fuzzing*, dan *AI red-teaming* otomatis.
4. **v0.3 — Federated Training & Multi-Subnet (Bulan 7–12):** Aktifkan `FederatedTrain` saat *idle*, `GradientAudit`/riset `ZKML`, pemisahan *subnet* regional, dan *guarded mainnet*.
