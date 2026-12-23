# SECURITY.md — Kebijakan Keamanan & Threat Model Hyperlux Chain

> **Status Proyek:** `Prototype / v0.1 Development`  
> **Berlaku untuk:** Seluruh komponen di [`hyperlux-chain`](https://github.com/soden46/hyperlux-chain) (Go L1 Core) dan `edge-agent-rs/` (Rust/Wasm Edge Daemon).  
> **Referensi Arsitektur:** [ARCHITECTURE.md](https://www.google.com/search?q=.%2FARCHITECTURE.md) & [AGENTS.md](https://www.google.com/search?q=.%2FAGENTS.md).

---

## 1. Pelaporan Celah Keamanan (*Responsible Disclosure*)

**Jangan** melaporkan kerentanan keamanan melalui GitHub *Issues*, *Pull Request*, atau kanal diskusi publik.

- **Kontak Keamanan Resmi:** *(menyusul — akan diisi sebelum peluncuran testnet publik)*
- **Kunci PGP (Opsional):** *(menyusul)*
- **Jalur Alternatif:** Gunakan fitur **GitHub Private Vulnerability Reporting** pada repositori ini apabila sudah diaktifkan.

### Informasi yang Perlu Disertakan
1. Komponen/paket yang terdampak (mis. `consensus`, `crypto`, `identity`, `escrow`, `verifier`, atau `edge-agent-rs`).
2. Deskripsi singkat celah dan potensi dampaknya.
3. Langkah reproduksi atau *Proof of Concept (PoC)* minimal di lingkungan lokal.
4. Saran mitigasi atau *patch* (jika ada).

### Target Waktu Respons (SLA Awal)
- **Konfirmasi penerimaan laporan:** ≤ 48 jam
- **Triase & klasifikasi *severity*:** ≤ 5 hari kerja
- **Pembaruan status perbaikan:** Berkala hingga *patch* dirilis dan terverifikasi

---

## 2. *Threat Model* Era AI

Hyperlux Chain dirancang dengan asumsi bahwa **AI mempercepat penemuan *bug* kode, otomasi eksploitasi, serta serangan *social engineering* / *off-chain***.

| Kategori Ancaman | Deskripsi Risiko | Dampak Potensial | Mitigasi Utama di Protokol |
| :--- | :--- | :--- | :--- |
| **Eksploitasi *Logic Bug* Otomatis** | AI agen memindai kontrak/modul untuk mencari celah validasi, *replay nonce*, atau *overflow*. | Pengurasan *escrow* / *credits* secara cepat. | Validasi *fail-closed*, *formal verification* di `escrow`/`ledger`, *continuous fuzzing*, dan *Circuit Breaker*. |
| **Kelemahan Kriptografi (ECC / Kuantum)** | Potensi terobosan matematika/AI atau komputer kuantum terhadap `secp256k1` / ECDSA. | Pemalsuan tanda tangan & pengambilalihan akun. | *Crypto-agility* (`SchemeID` di paket `crypto`) untuk migrasi ke skema *hybrid post-quantum*. |
| **Pembajakan *Firmware* IoT (*OTA Hijack*)** | Injeksi *firmware* palsu ke *Edge Hub* untuk membentuk *botnet* atau memantau rumah. | Hilangnya privasi penghuni & serangan terkoordinasi. | *Hardware Root of Trust* + verifikasi *hash* `ActiveFirmware` *on-chain* (*multisig* + *timelock*). |
| **Serangan *Sybil* & *Data Poisoning*** | Ribuan *node* palsu mengirim bukti kerja/gradien AI palsu di jaringan *edge*. | Kerusakan model AI & pengurasan *reward* *worker*. | *Stake* minimum, skor reputasi dinamis, *slashing*, dan `GradientAudit` / `ZKML` (v0.3). |
| **Kompromi *Off-Chain* & *Signer*** | *Phishing*, *deepfake*, atau *malware* pada laptop *engineer* / operator *node*. | Penyalahgunaan kunci *upgrade* atau tata kelola. | **MPC / Threshold Signatures (TSS)**, *hardware-isolated signing*, dan jeda *timelock*. |
| **Kebocoran Privasi *Smart Home*** | *Relay node* mencoba membaca isi perintah kontrol atau *stream* CCTV. | Pelanggaran privasi fisik pemilik rumah. | Pemisahan *data plane* (*off-chain*, E2EE); L1 hanya menyimpan ID, izin, dan *hash* bukti. |

---

## 3. Standar Pertahanan Inti

1. **Crypto-Agility:** Semua operasi tanda tangan wajib melalui *interface* `Signer`/`Verifier` dengan penanda `SchemeID` agar dapat ditingkatkan tanpa memutus identitas lama.
2. **Least Privilege & Masa Berlaku Token:** Setiap *Capability Token* untuk kontrol perangkat IoT wajib memiliki ruang lingkup spesifik dan `expires_at` (tidak boleh ada izin permanen tanpa batas).
3. **Circuit Breaker & Rate Limiting:** Paket `escrow` dan `ledger` memberlakukan batas maksimal pencairan dana per blok/jam yang dapat dikonfigurasi untuk meredam *zero-day exploit*.
4. **Timelock & Multisig untuk Perubahan Sensitif:** Pembaruan *hash firmware* resmi di `identity` dan perubahan parameter keamanan inti dilindungi oleh *multisig*/*TSS* dengan jeda ***timelock* default 48 jam** (dapat disesuaikan 24–72 jam pada konfigurasi *mainnet*) agar komunitas dan sistem *monitoring* sempat memverifikasi.
5. **Memory & Concurrency Safety:**
   - Kode Go wajib lolos `go vet ./...` dan `go test -race ./...`.
   - Kode Rust di `edge-agent-rs` menghindari `unsafe` (kecuali wajib dengan komentar `// SAFETY:`) dan tidak memakai `.unwrap()` di jalur produksi.
6. **Pre-Deployment Automated Testing:** *Continuous fuzzing* (`testing.F` di Go) dan *AI red-teaming* internal dijalankan sebelum setiap rilis *testnet*/*mainnet*.

---

## 4. Ruang Lingkup *Bug Bounty* & Klasifikasi *Severity*

> **Status Program:** Pada fase **v0.1 (Prototype / Devnet)**, apresiasi kontributor keamanan diberikan dalam bentuk **pengakuan publik (*Hall of Fame*), poin reputasi, dan prioritas *credits***. Skema *pool reward* finansial proporsional akan diumumkan saat memasuki fase *guarded mainnet* (v0.3).

### *In-Scope*
- Paket inti Go: `consensus/`, `crypto/`, `identity/`, `taskrouter/`, `escrow/`, `verifier/`, `execution/`, `ledger/`, `network/`, `rpc/`, `storage/`, `wallet/`.
- *Daemon* perangkat: `edge-agent-rs/` (saat aktif).
- Celah *OTA firmware verification*, *capability token bypass*, *replay attack*, dan *race condition*.

### *Out-of-Scope*
- Serangan *DDoS* terhadap infrastruktur *testnet* atau situs dokumentasi.
- *Social engineering*, *phishing*, atau serangan fisik terhadap perangkat pengguna akhir tanpa celah di kode Hyperlux Chain.
- *Bug* pada *dependency* pihak ketiga yang sudah diketahui publik tanpa dampak eksploitasi nyata di proyek ini.
- Eksperimen destruktif yang menguras/merusak layanan publik di luar lingkungan pengujian lokal.

### Tingkat Keparahan (*Severity*)
| Level | Contoh Dampak |
| :--- | :--- |
| **Critical** | Pencurian dana/saldo *escrow*, pemalsuan tanda tangan kriptografi, *consensus halt* permanen, atau bypass verifikasi *signed OTA*. |
| **High** | *Double spending* terbatas, *bypass* masa berlaku *capability token*, eskalasi izin perangkat, atau *crash* massal node jarak jauh. |
| **Medium** | *DoS* parsial pada RPC/P2P, kesalahan perhitungan *metering credits* minor, atau kebocoran metadata non-sensitif. |
| **Low** | *Bug* validasi input minor tanpa dampak keamanan langsung, peringatan *static analysis*, atau kesalahan dokumentasi keamanan. |

---

## 5. Prosedur Respons Insiden (*Incident Response*)

Apabila ditemukan celah **Critical / High** yang aktif dieksploitasi:
1. **Deteksi & Aktivasi Rem Darurat:** Aktifkan *pause* sementara / *Circuit Breaker* pada `escrow` atau *subnet* yang terdampak.
2. **Isolasi & Triase:** Batasi dampak hanya ke modul atau *subnet* bermasalah; *data plane* lokal (kontrol rumah *offline*/LAN) tetap dapat berjalan tanpa terputus.
3. **Pengembangan & Verifikasi *Patch*:** Terapkan perbaikan minimal, uji dengan *unit test* + *regression/fuzz test*, lalu rilis melalui mekanisme *multisig* (dengan jalur darurat jika *exploit* sedang aktif).
4. **Pemulihan Bertahap:** Buka kembali layanan setelah *monitoring* memastikan anomali berhenti.
5. **Laporan *Post-Mortem*:** Publikasikan kronologi, akar masalah, dampak, dan langkah pencegahan permanen secara transparan kepada komunitas.

---

## 6. Versi yang Didukung

| Versi / Fase | Status Dukungan Keamanan |
| :--- | :--- |
| **v0.1 (`main` — Prototype / Devnet)** | Aktif diperbarui (prioritas keamanan *design-level* & *unit/fuzz test*). |
| **v0.2+ (Rencana)** | Akan mencakup audit eksternal & *incentivized testnet bug bounty*. |
