# AGENTS.md — Pedoman Pengembangan AI Agent untuk Hyperlux Chain

> **Berlaku untuk:** Semua AI coding agent (Codex, Cursor, Claude Code, Gemini, Copilot, dll.)  
> **Sumber Kebenaran Utama:** Baca [ARCHITECTURE.md](https://www.google.com/search?q=.%2FARCHITECTURE.md) sebelum melakukan perubahan struktural.  
> **Basis Repo:** [`hyperlux-chain`](https://github.com/soden46/hyperlux-chain) (Go 100%, Root L1 Core) & [edge-agent-rs/](https://www.google.com/search?q=.%2Fedge-agent-rs%2F) (Rust/Wasm, *edge daemon* & *sandbox runtime*).

---

## 1. Perintah Inti & Filosofi Proyek

Hyperlux Chain adalah **Layer 1 modular** dengan visi bertahap:
- **v0.1 (Aktif/Prioritas):** Cloud Smart Home & IoT (*identity*, *capability tokens*, *encrypted relay*, *reverse gas credits*, `HashCommit`, *signed OTA firmware*).
- **v0.2:** Hybrid Edge AI Inference (`AiInference`, verifikasi `Optimistic`/`TEE`).
- **v0.3:** Federated Training (`FederatedTrain`, `GradientAudit`/riset `ZKML`, multi-subnet, EVM opsional).

**Aturan anti-*scope creep*:**  
AI agent **DILARANG** menambahkan fitur di luar fase aktif (mis. *marketplace*, *super app*, *bridge* lintas-chain kompleks, *ZKML* penuh, atau konsensus PoW klasik) kecuali diminta secara eksplisit oleh pengguna.

---

## 2. Alur Kerja Wajib AI Agent

Setiap kali menerima tugas coding, ikuti urutan ini:

1. **Pahami & Verifikasi Konteks:** Baca file terkait secara utuh terlebih dahulu. Jangan menebak nama *struct*, fungsi, *error type*, atau versi *dependency* yang belum dibaca.
2. **Rencana Singkat Sebelum Edit Besar:** Untuk perubahan lintas lebih dari 2 file atau perubahan arsitektur, tuliskan rencana singkat (file yang disentuh, alasan, dampak ke *interface* lain) sebelum mulai menulis kode.
3. **Perubahan Minimal & Terfokus (*Minimal Diff*):** Ubah hanya bagian yang diperlukan untuk menyelesaikan tugas. Jangan melakukan *refactor* massal, mengubah format file yang tidak terkait, atau mengganti arsitektur yang sudah berjalan tanpa izin.
4. **Verifikasi Otomatis:** Setelah mengubah kode, selalu jalankan *build* dan pengujian relevan (`go test ./...`, `go vet ./...`, atau `cargo test` untuk Rust). Laporkan hasil jujur—jangan mengklaim lulus jika belum dijalankan atau masih ada *error*.
5. **Dokumentasi Sinkron:** Jika menambah paket, *interface*, atau mengubah kontrak API/protokol, perbarui [ARCHITECTURE.md](https://www.google.com/search?q=.%2FARCHITECTURE.md) pada perubahan yang sama.

---

## 3. Batasan Arsitektur & Penempatan Kode

### 3.1 Go (`hyperlux-chain` Root L1 Core)
Gunakan Go untuk: `consensus`, `crypto`, `identity`, `taskrouter`, `escrow`, `verifier`, `ledger`, `network`, `rpc`, `storage`, `wallet`, `cli`, `cmd`, `config`.

- **Pisahkan *Data Plane* dari *Control Plane*:** Jangan pernah menulis logika yang menyimpan data sensor mentah, *stream* CCTV, atau *payload* sensitif penghuni rumah secara terbuka di *state* L1. L1 hanya menyimpan ID perangkat, *capability token*, *hash* bukti/firmware, *escrow*, dan *settlement*.
- **Gunakan *Interface* Generik:**
  - `crypto`: Semua verifikasi tanda tangan wajib melalui *interface* `Signer`/`Verifier` dengan `SchemeID` (*crypto-agility*). **Dilarang** mengunci logika baru secara permanen ke satu algoritma saja (mis. langsung memanggil `ecdsa` mentah di `ledger`).
  - `verifier`: Semua bukti kerja wajib melewati *interface* `ProofVerifier` dan `enum ProofType` agar *pluggable* (`HashCommit` → `Optimistic`/`TEE` → `GradientAudit`/`ZKML`).
- **Storage:** Hindari menambah *flat-file* JSON baru untuk *state* produksi. Target migrasi `storage` adalah *embedded KV store* (BadgerDB atau Pebble—tanyakan pengguna sebelum mengunci pilihan jika belum ditetapkan di `go.mod`).

### 3.2 Rust / Wasm (`edge-agent-rs/` & *Runtime*)
Gunakan Rust untuk: *daemon* perangkat *edge*/IoT (`Lite` & `Pro` mode) dan modul *sandbox execution* Wasm yang butuh *memory safety* ketat dan konsumsi RAM rendah.
- Target RAM *Edge Agent Mode Lite*: **<= 128 MB**. Hindari *dependency* berat tanpa alasan kuat.
- Fitur `AiInference` dan `FederatedTrain` di *Mode Pro* **wajib *opt-in*** melalui konfigurasi eksplisit pemilik perangkat.

### 3.3 Aturan Integrasi `ViNixSync`
- Perlakukan `ViNixSync` sebagai **cetak biru konseptual** (AI fraud detection/auditing, dual VM Rust/WASM + EVM opsional, tier Full/Validator/Light Node).
- **Dilarang** mengimplementasikan *Proof of Work (PoW)* klasik yang boros energi; gunakan konsensus **PoH + PoS** dan **PoUW** untuk beban kerja berguna (IoT/AI).

---

## 4. Aturan Keamanan Wajib (AI-Era Security Guardrails)

Setiap kode yang menyentuh kriptografi, *escrow*, *firmware*, izin akses, atau transaksi **wajib** memenuhi aturan ini:

1. **Zero Hardcoded Secrets:** Jangan pernah menaruh *private key*, *seed phrase*, token API, atau kredensial nyata di kode, *test fixture* produksi, atau file konfigurasi yang di-*commit*.
2. **Validasi Ketat & *Fail-Closed*:** Semua input eksternal (RPC, P2P, *JobReceipt*, *Capability Token*) wajib divalidasi ukuran, format, *nonce*, dan masa berlakunya. Jika validasi gagal atau *state* tidak pasti, **tolak transaksi** (*fail-closed*).
3. **Least Privilege & Masa Berlaku:** Semua *capability token* untuk kontrol *smart home* harus memiliki `expires_at` dan ruang lingkup fungsi spesifik. **Dilarang** membuat pola izin permanen tanpa batas (*unlimited approval*).
4. **Circuit Breaker & Rate Limiting:** Setiap logika pencairan *escrow*, *reward*, atau perpindahan saldo di paket `escrow`/`ledger` wajib menghormati batas maksimal per blok/jam yang dapat dikonfigurasi.
5. **Signed OTA & Timelock:** Perubahan *hash* firmware resmi di `identity` atau parameter konsensus sensitif tidak boleh langsung aktif dari satu kunci tunggal; harus dirancang mendukung *multisig*/*TSS* dan jeda *timelock*.
6. **Memory & Concurrency Safety:** Di Go, lindungi akses *shared state* dengan benar dan uji dengan `go test -race ./...` untuk paket `network`, `consensus`, `escrow`, dan `storage`. Di Rust, **hindari `unsafe`** kecuali benar-benar wajib (dan wajib disertai komentar `// SAFETY:` yang jelas).
7. **Anti-Poisoning / Validasi AI:** Pada logika `taskrouter` atau `verifier` terkait *worker* AI, selalu sertakan jalur *slashing*/penalti reputasi untuk bukti yang tidak valid.

---

## 5. Standar Kualitas Kode & Pengujian

- **Go:**
  - Format wajib: `gofmt` / standar idiomatik Go.
  - Penanganan *error* eksplisit: jangan menelan *error* dengan `_`. Bungkus konteks *error* dengan `fmt.Errorf("...: %w", err)`.
  - Tambahkan *unit test* untuk setiap fungsi *state transition*, validasi tanda tangan, *escrow*, dan *edge case* (input kosong, nilai *overflow*, *replay nonce*, token kedaluwarsa).
  - Tambahkan *fuzz test* (`testing.F`) untuk *parser* paket jaringan, *decoder* `JobReceipt`, dan validasi transaksi baru.
- **Rust:**
  - Lulus `cargo clippy` tanpa *warning* kritis dan terformat dengan `cargo fmt`.
  - Hindari `.unwrap()` atau `.expect()` di jalur eksekusi produksi; gunakan `Result<T, E>` dan propagasi `?`.

---

## 6. Perintah Verifikasi Standar

```sh
# Go core (hyperlux-chain)
go vet ./...
go test -race ./...

# Fuzzing terarah (contoh)
go test -fuzz=Fuzz -fuzztime=30s ./verifier/...

# Rust edge agent (saat folder edge-agent-rs sudah aktif)
cd edge-agent-rs && cargo fmt --check && cargo clippy -- -D warnings && cargo test
```

---

## 7. Hal yang Wajib Ditanyakan ke Pengguna (Stop & Ask)

Berhenti dan minta konfirmasi pengguna **sebelum** melakukan hal berikut:
- Mengunci keputusan tokenomics (mis. penyatuan atau pemisahan token `VINX` terhadap *credits*/*staking*).
- Mengganti atau menghapus *dependency* inti (pilihan KV store `BadgerDB` vs `Pebble`, atau *library* konsensus BFT).
- Mengubah skema *genesis*, format serialisasi *state*, atau migrasi *breaking change* pada `ledger`/`storage`.
- Menghapus file, melakukan *force push*, atau menambahkan *dependency* eksternal besar yang tidak diminta.
- Mengubah parameter keamanan (`Circuit Breaker`, batas *rate limiting*, *timelock*, atau skema kriptografi).

---

## 8. Format Laporan Akhir AI Agent

Setiap menyelesaikan tugas, berikan ringkasan singkat dan terukur:
1. **Perubahan utama:** Daftar file yang ditambah/diubah beserta tujuannya.
2. **Keamanan & kompatibilitas:** Catatan dampak ke *interface*, *state*, atau lapisan keamanan (jika ada).
3. **Hasil verifikasi:** Perintah *test/build* yang sudah dijalankan beserta hasilnya (sebutkan jelas jika ada pengujian yang belum bisa dijalankan).
4. **Langkah berikutnya (opsional):** Maksimal 1 rekomendasi teknis lanjutan yang relevan dengan fase aktif.
