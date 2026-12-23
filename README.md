# Hyperlux Chain

**Modular Layer 1 Blockchain untuk Cloud Smart Home, IoT & Hybrid Decentralized AI.**

Hyperlux Chain menggabungkan fondasi L1 cepat dan modular berbasis **Go** dengan lapisan eksekusi & *edge daemon* berbasis **Rust/Wasm**, dirancang untuk membebaskan perangkat **smart home & IoT** dari ketergantungan *cloud* terpusat sekaligus menyiapkan infrastruktur *edge* yang dapat berkembang (*scale*) menjadi jaringan **komputasi AI terdesentralisasi** (inferensi & *federated training*) ala Hyra Network—tanpa terjebak *scope creep* di tahap awal.

> **Status Proyek:** `Prototype / Sprint 0 → v0.1 Development` — Kode inti L1 berada di repositori Go [`hyperlux-chain`](https://github.com/soden46/hyperlux-chain) dan memadukan cetak biru konseptual dari [`ViNixSync`](https://github.com/soden46/ViNixSync).

---

## Mengapa Hyperlux Chain?

- **Data Plane *Off-Chain*, Kontrol *On-Chain*:** Lalu lintas *real-time* sensor rumah pintar, *smart lock*, dan kamera CCTV tetap berjalan lokal/P2P terenkripsi *end-to-end* (E2EE). L1 hanya menyimpan identitas kriptografi perangkat, izin berbasis kapabilitas, *hash* bukti/firmware, *escrow*, dan penyelesaian pembayaran mikro.
- **Kecepatan & UX Tanpa Gesekan (*Reverse Gas*):** Terinspirasi pengurutan cepat ala Solana (**PoH + PoS**) dan model *dual-unit* ala ICP: koin *native* L1 (**`$NATIVE`**, nama & ticker menyusul, terpisah dari `VINX`) untuk *staking*/*collateral*/tata kelola, serta **Compute Credits** stabil agar pemilik rumah dan developer bebas dari volatilitas *gas fee*.
- **Siap *Scale* ke Jaringan AI (*Capability Nodes*):** Satu perangkat *Edge Hub* yang terpasang di rumah (*Mode Lite*, target RAM ≤ 128 MB) dapat ditingkatkan secara *opt-in* menjadi *worker* inferensi AI dan *federated training* (*Mode Pro*) saat CPU/GPU/NPU sedang menganggur.
- **Keamanan Tahan Era AI (*Security by Design*):** Dibangun dengan asumsi eksploitasi *bug* otomatis dan serangan *off-chain* makin masif—mencakup *crypto-agility* (`SchemeId` siap *post-quantum*), *signed OTA firmware* (*multisig* + *timelock* default 48 jam), *circuit breaker* per blok, *continuous fuzzing*, dan perlindungan kunci MPC/TSS.
- **Kontrak Lintas Bahasa Berbasis Protobuf:** Seluruh komunikasi P2P/gRPC antara *core* Go dan *edge daemon* Rust menggunakan **Protocol Buffers (`proto3`)** dengan *domain separation* dan validasi *fail-closed*.

---

## Peta Dokumentasi

| Dokumen | Fungsi |
| :--- | :--- |
| [ARCHITECTURE.md](./Architecture.md) | Diagram arsitektur Mermaid, alur data IoT & AI, sketsa kontrak `interface` Go/Rust, dan pemetaan `ViNixSync`. |
| ROADMAP.md (belum dibuat) | Checklist teknis bertahap (**Sprint 0 → v0.1 → v0.2 → v0.3**), *Exit Gate*, dan daftar *Out of Scope*. |
| [SECURITY.md](./Security.md) | *Threat model* era AI, kebijakan *responsible disclosure*, *bug bounty* v0.1, dan prosedur respons insiden. |
| [TOKENOMICS.md](./Tokenomics.md) | Model dual-unit (`$NATIVE` + *Compute Credits*), *metering* universal PoUW, *staking*, reputasi, & *slashing*. |
| [docs/PROTOCOL_SPEC.md](./Protocol%20Spec.md) | Skema Protobuf (`tx`, `identity`, `ota`, `job`), aturan `CapabilityToken` (`expires_at` wajib), & kode *error*. |
| [AGENTS.md](./Agents.md) | Pedoman kerja, batasan keamanan, dan aturan anti-*scope creep* untuk semua *AI coding agent*. |
| [CONTRIBUTING.md](./Contributing.md) | Setup lokal (Go, `protoc`, Rust), konvensi *branch*/*commit*, dan *checklist* wajib sebelum *Pull Request*. |

---

## Arsitektur Singkat

1. **Root L1 Core (`Go`):** Mengurus konsensus (`PoH + BFT/PoS`), identitas perangkat & *reputation score* (`identity`), antrean tugas (`taskrouter`), *escrow* & *reverse gas credits* (`escrow`), verifikasi bukti pluggable (`verifier`), jaringan P2P/RPC (`network`, `rpc`), dan *storage* (`storage`, target migrasi dari JSON ke KV store BadgerDB/Pebble).
2. **Execution & Edge Daemon (`Rust/Wasm`):** Menyediakan *sandbox* eksekusi aman dan *edge agent* ringan (`edge-agent-rs`) dengan profil *Mode Lite* dan *Mode Pro* (*opt-in*).
3. **Peleburan Konsep `ViNixSync`:** Mengadopsi ide *AI-driven fraud detection & auditing* (*continuous fuzzing*, *AI red-teaming*, *circuit breaker*), *dual VM* (prioritas **Rust/Wasm**, **EVM/Solidity** opsional di *subnet* terpisah), dan pembagian *tier node* (**Root Validator / Full Node**, **Edge Hub Pro**, **Edge Hub Lite**). *Proof of Work* klasik pada konsep awal `ViNixSync` digantikan oleh **Proof of Useful Work (PoUW)** agar hemat energi.

---

## Struktur Repositori

```text
hyperlux-chain/
├── cmd/                    # Entrypoint binary node
├── cli/                    # Perintah CLI wallet, node, & inspeksi
├── config/                 # Konfigurasi jaringan & parameter protokol
├── consensus/              # Konsensus inti (arah PoH + BFT/PoS)
├── crypto/                 # Manajemen kunci & tanda tangan (target: crypto-agile)
├── execution/              # Eksekusi transaksi & rencana sandbox Wasm/Rust
├── ledger/                 # Transisi state & validasi blok
├── network/                # Komunikasi P2P antar node
├── rpc/                    # Antarmuka RPC / gRPC API node
├── storage/                # Penyimpanan state (transisi JSON -> KV store)
├── wallet/                 # Pengelolaan akun & signing
├── test/                   # Pengujian modul & integrasi
├── docs/
│   └── PROTOCOL_SPEC.md    # Skema Protobuf & kode error standar
├── balances.json           # State awal (prototype)
├── economy.json            # Konfigurasi ekonomi awal (prototype)
├── nonces.json             # Tracking nonce akun (prototype)
├── go.mod                  # Definisi modul Go
├── README.md               # Ringkasan & peta dokumentasi proyek
├── ARCHITECTURE.md         # Spesifikasi arsitektur teknis lengkap
├── AGENTS.md               # Pedoman wajib untuk AI coding agent
├── SECURITY.md             # Kebijakan keamanan & threat model era AI
├── ROADMAP.md              # Peta jalan & exit gate per fase
├── TOKENOMICS.md           # Desain dual-unit ($NATIVE + Credits)
└── CONTRIBUTING.md         # Panduan kontribusi & standar PR
```

> **Direktori target v0.1–v0.3:** `identity/`, `taskrouter/`, `escrow/`, `verifier/`, `docs/ADR/`, dan `edge-agent-rs/` (lihat rinciannya di [ARCHITECTURE.md](./Architecture.md) dan ROADMAP.md (belum dibuat)).

---

## Quick Start (Pengembangan Lokal)

Pastikan **Go** sudah terpasang di mesin kamu (tambahkan `protoc` saat bekerja dengan skema di `docs/PROTOCOL_SPEC.md`, serta **Rust** saat folder `edge-agent-rs/` mulai aktif).

```sh
# 1. Clone repositori
git clone https://github.com/soden46/hyperlux-chain.git
cd hyperlux-chain

# 2. Download dependency & cek modul
go mod tidy

# 3. Jalankan pengujian & static check
go vet ./...
go test -race ./...

# 4. Lihat entrypoint node / CLI
ls cmd/ cli/
```

---

## Roadmap Ringkas

| Fase | Estimasi | Fokus Utama |
| :--- | :--- | :--- |
| **Sprint 0** | 2 Minggu | Audit kode Go aktual, pilih KV store (*BadgerDB* vs *Pebble*), finalisasi konsensus & nama/ticker **`$NATIVE`**. |
| **v0.1** | Bulan 1–3 | Migrasi JSON → KV store, `identity`, `escrow`, `verifier` (`HashCommit`), *signed OTA*, & `edge-agent-rs` *Mode Lite* (Matter/MQTT/Home Assistant). |
| **v0.2** | Bulan 4–6 | `taskrouter` mode `AiInference`, verifikasi `Optimistic`/`TEE`, API inferensi standar, *fuzzing*, *AI red-teaming*, & *incentivized testnet*. |
| **v0.3** | Bulan 7–12 | `FederatedTrain` saat *idle*, `GradientAudit`/riset `ZKML`, multi-*subnet* regional, *EVM subnet* opsional, & *guarded mainnet*. |

Detail *checklist* dan *Exit Gate* tiap fase tersedia di ROADMAP.md (belum dibuat).

---

## Prinsip Keamanan & Kontribusi

- **Keamanan:** Semua celah keamanan wajib dilaporkan secara privat mengikuti [SECURITY.md](./Security.md) (bukan GitHub *Issue* publik). Sistem menerapkan *fail-closed*, *CapabilityToken* dengan `expires_at` wajib (fleksibel per *policy* perangkat), *signed OTA* dengan *timelock* 48 jam, dan *Circuit Breaker* per blok.
- **Kontribusi & AI Agent:** Baca [CONTRIBUTING.md](./Contributing.md) untuk konvensi *branch*/*commit*/*PR* dan [AGENTS.md](./Agents.md) sebelum menjalankan *AI coding agent* di repositori ini.

---

## Lisensi

Selaras dengan cetak biru terbuka pada ekosistem [`ViNixSync`](https://github.com/soden46/ViNixSync), proyek ini mengikuti **MIT License**.

```
MIT License

Copyright (c) 2026 Hyperlux Chain Contributors (soden46)

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
