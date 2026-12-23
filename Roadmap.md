# ROADMAP.md — Peta Jalan Teknis Hyperlux Chain (Revisi Pasca-Audit Kode)

> **Status Aktif:** `Sprint 0 — Hardening Core & Perbaikan Security Blockers`  
> **Prinsip Utama:** Stop menambah fitur baru (IoT/AI) sebelum fondasi validasi transaksi, blok, dan konsensus 3 node benar-benar aman dan teruji.  
> **Perubahan Arsitektur Utama:**  
> - **Buang PoH:** Solana sendiri sudah mengganti TowerBFT/PoH dengan **Alpenglow (`Votor`)** pada 21 Oktober 2026 → Hyperlux Chain langsung menggunakan **BFT/PoS murni** (evaluasi **CometBFT**).  
> - **Pisahkan 3 Peran Fisik:** **Validator** (server, konsensus & *state*), **Worker** (PC/GPU, *job* AI, tidak ikut konsensus), dan **Edge Device** (IoT RAM ≤ 128 MB, pegang kunci & verifikasi ringan).  
> - **Fokus Inspirasi Ramping:** Ambil *declared read/write accounts* (Solana), *reverse gas* (ICP), dan *idle worker AI berbayar* (Hyra Network / ex-Hyperas Chain).

---

## Ringkasan Fase

| Fase | Estimasi | Fokus Utama | Target Keluaran (*Exit Gate*) |
| :--- | :--- | :--- | :--- |
| **Sprint 0** | 2–3 Minggu | Tambal 5 *bug* kritis, tanda tangan blok, & 3 node sepakat | `test/all_test.go` hijau + 3 node lokal konsisten |
| **v0.1** | Bulan 1–3 | KV Store, Identitas, *Reverse Gas*, & PoC IoT / Audit Trail | *Devnet* stabil: jalur **Smart Home IoT** &/atau **PoC Rantai Pasok (SPPG/BGN)** |
| **v0.2** | Bulan 4–6 | *Edge AI Inference* + Verifikasi Redundansi 2–3 *Worker* | *Incentivized testnet* ≥ 20 node + *slashing* bukti palsu berjalan |
| **v0.3** | Bulan 7–12 | *Federated Training*, *Multi-Subnet*, & *Guarded Mainnet* | Audit eksternal selesai + *mainnet* terbatas / *sovereign private subnet* |

---

## Sprint 0 — Hardening Core & Security Blockers (Wajib Pertama)

Tujuan: mengubah `hyperlux-chain` dari sekadar simulator menjadi *core blockchain* yang valid secara kriptografi sebelum menyentuh IoT atau AI.

### 1. Tambal 5 *Bug* Kritis Transaksi
- [ ] **Verifikasi pemilik alamat:** Di `VerifyTransaction`, pastikan `tx.From == AddressFromPub(pubBytes)`.
- [ ] **Tolak nominal negatif/nol:** Tolak transaksi jika `tx.Amount <= 0`.
- [ ] **Tanda tangani `Fee` secara deterministik:** Ikutkan `tx.Fee` dalam *canonical sign bytes* dan validasi `tx.Fee == expectedFee(tx)` (cegah modifikasi & *fee* negatif).
- [ ] **Cegah *panic* `ed25519.Verify`:** Pastikan `len(pubBytes) == ed25519.PublicKeySize` (32 byte) sebelum memanggil `ed25519.Verify`.
- [ ] **Perpanjang panjang alamat:** Ubah alamat dari 4 byte menjadi minimal **20 byte** dari *hash* *public key* (anti-*brute-force collision*).

### 2. Pengamanan Blok, Konsensus, & Repo
- [ ] Tanda tangani setiap blok oleh *proposer* valid (hilangkan `proposer = nil`).
- [ ] Implementasikan `validateBlock` sungguhan (hapus *stub* yang selalu `return true`).
- [ ] **Hapus PoH & VRF *placeholder* (SHA-256 biasa):** Siapkan transisi ke **BFT/PoS murni** (evaluasi integrasi **CometBFT** untuk konsensus).
- [ ] Anggap seluruh kunci di `bulk-wallets/` yang pernah masuk *git history* sudah bocor; jangan dipakai lagi untuk nilai nyata (dan bersihkan dokumentasi/referensinya).
- [ ] Perbaiki seluruh tautan rusak di `README.md` (hapus tautan yang mengarah ke Google Search).
- [ ] Isi `test/all_test.go` dengan *unit test* untuk setiap skenario serangan di atas (*spoofed From*, *negative Amount*, *mutated/negative Fee*, *invalid PubKey length*, *invalid block*).

**Exit Gate Sprint 0:**
- [ ] Seluruh pengujian di `test/all_test.go` lolos dengan `go test -race ./...` dan `go vet ./...`.
- [ ] **3 node lokal** berjalan bersamaan dan sepakat pada *state* akhir yang sama (termasuk saat ada transaksi tidak valid yang disuntikkan).

---

## Fase 1 (v0.1) — Fondasi Modular: Identitas, *Reverse Gas*, & PoC Nyata (Bulan 1–3)

Tujuan: membangun lapisan kontrol yang ramping dan aman di atas *core* Sprint 0. Gunakan pemisahan **Data Plane (*off-chain*)** vs **Control Plane (*on-chain*)**.

### Modul Inti L1 (`hyperlux-chain`, Go)
- [ ] Migrasi `storage/` dari *flat-file* JSON (`balances.json`, `nonces.json`, `economy.json`) ke *embedded KV store* (**BadgerDB** atau **Pebble**).
- [ ] Refactor `crypto/` memakai *interface* `Signer`/`Verifier` + `SchemeId` (*crypto-agility*, siap migrasi *hybrid post-quantum*).
- [ ] Implementasi *declared read/write accounts* pada transaksi (inspirasi eksekusi paralel Solana tanpa PoH).
- [ ] Implementasi paket `identity/`:
  - [ ] *Device ID* kriptografis (*Hardware Root of Trust* hook).
  - [ ] *CapabilityToken* berbasis **Protobuf (`proto3`)** dengan `expires_at` wajib (fleksibel per *policy* perangkat).
  - [ ] Registri `OtaManifest` (*Signed OTA* dengan *multisig* + *timelock* default **48 jam**).
- [ ] Implementasi paket `escrow/` & `verifier/`:
  - [ ] Saldo *Compute Credits* stabil (*reverse gas*) + ***Circuit Breaker*** (batas pencairan per blok/jam).
  - [ ] *Interface* `ProofVerifier` pluggable dengan implementasi awal `ProofHashCommit`.

### Dua Jalur *Use Case* Modular (Pilih Salah Satu sebagai Prioritas Demo v0.1)
- [ ] **Jalur A — Cloud Smart Home & IoT:**
  - [ ] Inisialisasi `edge-agent-rs/` (Rust, *Edge Device* target RAM ≤ 128 MB).
  - [ ] *Encrypted relay* P2P (LAN / Matter / MQTT / Home Assistant) + verifikasi *Signed OTA*.
- [ ] **Jalur B — *Permissioned Integrity Ledger* (PoC Rantai Pasok SPPG & BGN):**
  - [ ] Jalankan sebagai *permissioned ledger* internal **tanpa token spekulatif**.
  - [ ] Catat *hash* dokumen/foto *off-chain* (data sensitif tetap di server internal/UU PDP), *timestamp*, ID *batch*, dan tanda tangan silang multi-pihak: **Supplier → SPPG → Sekolah/Penerima**.
  - [ ] Integrasi opsional sensor IoT ringan (suhu *cold storage* / timbangan digital).

**Exit Gate v0.1:**
- [ ] *Storage* KV stabil dan tidak korup saat *crash/restart*.
- [ ] Satu alur *end-to-end* (Jalur A atau Jalur B) berjalan mulus di minimal 3 node *devnet* dengan finalitas BFT ≤ 2 detik.
- [ ] *Fuzz test* (`testing.F`) aktif untuk *decoder* transaksi, `CapabilityToken`, dan `JobReceipt`.

---

## Fase 2 (v0.2) — Hybrid Edge AI Inference & Verifikasi Redundansi (Bulan 4–6)

Tujuan: mengaktifkan peran **Worker (PC/GPU)** secara *opt-in* untuk mengerjakan *job* AI deterministik (tanpa ikut konsensus Validator).

- [ ] Implementasi paket `taskrouter/` untuk alur MVP:
  `User kirim job inference → dana masuk escrow → 2–3 worker acak mengerjakan → output deterministik dicocokkan → reward cair`
- [ ] Terapkan **verifikasi redundansi & *slashing*** di `verifier/`: *worker* yang mengirim hasil berbeda dari konsensus *majority* kehilangan sebagian *stake* & reputasi turun.
- [ ] Perluas *metering* *Compute Credits* untuk beban AI (`ms` komputasi CPU/GPU/NPU + jumlah *token* inferensi).
- [ ] Evaluasi & tambahkan opsi `ProofTEEAttestation` (*confidential GPU/CPU*) untuk inferensi non-deterministik.
- [ ] Sediakan *API gateway* inferensi standar dan aktifkan *continuous fuzzing* + *AI red-teaming* di CI/CD.
- [ ] Finalisasi keputusan token *native* resmi **`$NATIVE`** (pengganti placeholder, terpisah dari `VINX`) sebelum *incentivized testnet*.

**Exit Gate v0.2:**
- [ ] Alur *escrow* → 2–3 *worker* → *match* → *payout/slashing* berjalan otomatis di *testnet*.
- [ ] Minimal **20 node independen** (campuran Validator & Worker) aktif.
- [ ] Tidak ada celah *Critical/High* terbuka dari *fuzzing* & pengujian keamanan internal.

---

## Fase 3 (v0.3) — Federated Learning, *Multi-Subnet*, & *Guarded Mainnet* (Bulan 7–12)

Tujuan: membuka skala penuh menuju jaringan *edge* terdesentralisasi dan *sovereign subnet*.

- [ ] Aktifkan *job* `FederatedTrain` (*opt-in*, hanya saat *worker* dalam kondisi *idle*, daya AC, dan Wi-Fi stabil).
- [ ] Implementasi `ProofGradientAudit` (anti-*data poisoning*) dan riset kelayakan `ProofZKML`.
- [ ] Pemisahan beban ke *execution subnets*:
  - [ ] *Public IoT & AI Subnets*
  - [ ] *Sovereign / Permissioned Private Subnet* (opsi *air-gapped* untuk instansi kritis / rantai pasok / pertahanan)
  - [ ] *EVM/Solidity Subnet* opsional (sesuai konsep awal `ViNixSync`)
- [ ] Audit keamanan eksternal penuh + peluncuran program *bug bounty* finansial (perbarui kontak di `SECURITY.md`).
- [ ] Peluncuran ***Guarded Mainnet*** dengan batas nilai *escrow* awal & *Circuit Breaker* aktif.

**Exit Gate v0.3:**
- [ ] Putaran *federated training* selesai tanpa data mentah meninggalkan perangkat pemilik.
- [ ] Audit keamanan eksternal selesai dan semua temuan *Critical/High* ditutup.
- [ ] Penggunaan *Compute Credits* berbayar berjalan aktif di *guarded mainnet*.

---

## Sengaja Ditunda (*Out of Scope* Saat Ini)
- *Proof of Work (PoW)* klasik yang boros energi dan *Proof of History (PoH)*.
- *Super-app* finansial, *marketplace* retail, atau *bridge* lintas-chain kompleks sebelum *mainnet* stabil.
- Penyimpanan data sensor mentah, foto lapangan, identitas penerima, atau video CCTV langsung *on-chain*.
- *Distributed training* dan *ZKML* penuh di v0.1–v0.2.
