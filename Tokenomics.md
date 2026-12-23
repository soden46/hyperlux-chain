# TOKENOMICS.md — Desain Ekonomi & Utilitas Token Hyperlux Chain

> **Status:** `Draft v1.0 (Pre-Sprint 0)`  
> **Token Native Resmi:** *(Nama & ticker final masih ditentukan — sementara ditulis sebagai **`$NATIVE`** / placeholder di dokumen ini)*  
> **Referensi Terkait:** [ARCHITECTURE.md](./Architecture.md), ROADMAP.md (belum dibuat), [SECURITY.md](./Security.md)

---

## 1. Filosofi Ekonomi

Hyperlux Chain mengadopsi model **native L1 coin** (seperti peran `$SOL` pada Solana) yang dipasangkan dengan unit **Compute Credits stabil** (seperti peran *cycles* pada ICP):

1. **Nilai Berbasis Permintaan Nyata (*Real Demand*):** Pendapatan utama *node* berasal dari layanan nyata (*smart home relay*, penyimpanan terenkripsi, inferensi AI, dan *federated training*), bukan sekadar mencetak token tanpa guna (*inflationary farming*).
2. **UX Bebas Volatilitas (*Reverse Gas*):** Pemilik rumah dan developer membayar layanan harian dalam **Credits** berharga stabil, sehingga tidak terganggu naik-turunnya harga `$NATIVE`.
3. **Pemisahan dari Token Eksperimen Awal:** Token **`$NATIVE`** adalah koin resmi *mainnet* Hyperlux Chain. Token komunitas `VINX` (pada repositori konseptual `ViNixSync` di Pump.fun) diperlakukan sebagai entitas terpisah dan tidak menjadi *native gas coin* protokol ini.

---

## 2. Arsitektur Dual-Unit

| Unit | Sifat | Fungsi Utama | Pengguna Utama |
| :--- | :--- | :--- | :--- |
| **`$NATIVE`** *(nama & ticker menyusul)* | Native L1 coin (mirip `$SOL`, berbasis pasar) | *Staking* validator, jaminan *collateral* *Edge Hub*, *slashing*, tata kelola protokol (DAO), dan aset pembentuk *Credits*. | Validator, Operator *Edge Hub Pro/Lite*, Komunitas, Investor/Developer. |
| **Compute Credits** | Unit akuntansi stabil (dipatok ke referensi USD) | Membayar biaya *relay* IoT, *storage* terenkripsi, `AiInference`, dan `FederatedTrain` (*reverse gas*). | Pemilik rumah (*smart home*), *vendor* IoT, Developer AI. |

### Mekanisme Konversi (*Burn-to-Credit*)
- Pengguna atau *vendor* perangkat IoT menukar `$NATIVE` (atau *stablecoin* melalui *gateway*/DEX) untuk **mencetak *Compute Credits***.
- `$NATIVE` yang dipakai untuk mencetak *Credits* akan **dibakar (*burn*)** atau dikunci sesuai parameter protokol—menciptakan keseimbangan suplai yang terkait langsung dengan pemakaian jaringan (*Burn-and-Mint Equilibrium*).
- **Credits tidak bersifat spekulatif** (tidak diperdagangkan bebas di bursa) agar biaya layanan rumah pintar tetap terprediksi.

---

## 3. Satuan Ukur (*Metering*) Universal

Satu mesin *billing* dan *escrow* di paket `escrow/` & `taskrouter/` melayani ketiga fase tanpa ganti arsitektur:

| Fase | Jenis Beban Kerja | Satuan *Metering* | Tipe Verifikasi (`verifier/`) |
| :--- | :--- | :--- | :--- |
| **v0.1** | IoT *Encrypted Relay* | per `MB` paket diteruskan | `ProofHashCommit` |
| **v0.1** | IoT *Encrypted Storage* | per `GB-bulan` *ciphertext* | `ProofHashCommit` |
| **v0.2** | Edge AI *Inference* | per `ms` CPU/GPU/NPU + jumlah *token* | `ProofOptimistic` / `ProofTEEAttestation` |
| **v0.3** | *Federated Training* | Skor kontribusi *gradient* valid per putaran | `ProofGradientAudit` / `ProofZKML` |

*(Angka tarif pasti per satuan akan dikalibrasi melalui pengujian beban nyata pada fase v0.1–v0.2.)*

---

## 4. Distribusi Pembayaran & *Fee*

Setiap kali satu *job* (IoT atau AI) lolos verifikasi bukti kerja di `verifier/`, dana *escrow* dalam *Credits*/ekuivalen `$NATIVE` didistribusikan secara otomatis:

- **Operator *Worker / Edge Node* (Mayoritas):** Mengkompensasi *bandwidth*, *storage*, listrik, dan perangkat keras (*Proof of Useful Work* / PoUW).
- **Root Validator Network:** Mengamankan konsensus (`PoH + BFT/PoS`), pengurutan transaksi, dan penyelesaian *escrow*.
- **Security & Bug Bounty Treasury:** Mendanai *continuous fuzzing*, audit eksternal, dan program *bug bounty* saat *guarded mainnet* (selaras dengan [SECURITY.md](./Security.md)).
- **Protokol Burn (Opsional/Dinamis):** Sebagian kecil *fee* dasar dibakar untuk menjaga kelangkaan sehat `$NATIVE` saat adopsi tinggi.

*(Rasio persentase final — misalnya 75% Worker / 15% Validator / 5% Security Treasury / 5% Burn — akan dikunci sebelum *incentivized testnet* v0.2.)*

---

## 5. *Staking*, Reputasi, & *Slashing*

Untuk melindungi jaringan dari serangan *Sybil* dan *data poisoning* tanpa memakai PoW yang boros energi:

1. **Stake Jaminan (*Collateral*):**
   - **Root Validator:** Wajib mengunci `$NATIVE` dalam jumlah signifikan untuk ikut konsensus.
   - **Edge Hub Lite (v0.1):** *Stake* ringan (atau sistem *bond* kecil yang dapat disubsidi *vendor* perangkat) agar pemilik rumah mudah bergabung.
   - **Edge Hub Pro (v0.2–v0.3):** *Stake* lebih tinggi proporsional dengan kapasitas *job* AI yang diterima.
2. **Skor Reputasi Dinamis (`identity.NodeRecord.Reputation`):**
   - Naik seiring *uptime* tinggi, latensi rendah, dan bukti kerja valid.
   - Memengaruhi prioritas alokasi *job* di `taskrouter/`.
3. **Slashing (Penalti Otomatis):**
   - Bukti *relay* palsu, kegagalan *challenge window* (`ProofOptimistic`), atau *gradient* manipulatif (`ProofGradientAudit`) mengakibatkan pemotongan sebagian *stake* dan penurunan reputasi.

---

## 6. Guardrails Ekonomi & Anti-Exploit

- **Tidak Ada *Infinite Mint*:** Emisi *block reward* (jika ada untuk masa *bootstrapping* awal) memiliki jadwal penurunan bertahap (*disinflationary*) menuju model *fee-driven*.
- **Circuit Breaker:** Pencairan *escrow* dan *reward* tunduk pada batas maksimal per blok/jam (diatur di `config/` & `escrow/`) untuk mencegah pengurasan likuiditas akibat *zero-day exploit*.
- **Vesting & Lockup:** Alokasi untuk tim inti dan kontributor awal wajib memakai jadwal *vesting* transparan *on-chain* (dengan jeda *cliff*).

---

## 7. Daftar Keputusan Terbuka (Sebelum *Mainnet*)

- [ ] **Nama & Ticker Resmi `$NATIVE`** (pastikan tidak bentrok dengan token L1 besar lain).
- [ ] **Total Suplai & Skema Emisi Awal** (*fixed cap* vs *disinflationary* ala Solana).
- [ ] **Rasio Distribusi *Fee*** (*Worker* vs *Validator* vs *Security Treasury* vs *Burn*).
- [ ] **Persentase Alokasi *Genesis*** (Komunitas & *Edge Node Incentives*, Ekosistem/Grants, *Core Contributors* dengan *vesting*, *Security Reserve*).
- [ ] **Tarif Referensi *Compute Credits*** per `MB`, `GB-bulan`, `ms`/`token`, dan putaran *training*.
---

## 8. Desain Fee (RENCANA, belum diimplementasi)

> **Status:** Rencana - belum diimplementasi dalam kode.

### 8.1 Prinsip

Semurah mungkin tanpa merugi. Biaya operasional jaringan harus ditutupi oleh fee yang dibayarkan pengguna, tetapi tarif harus serendah mungkin agar layanan terjangkau.

### 8.2 Rumus Fee Minimum

```
fee minimum = (biaya bulanan - subsidi) / transaksi per bulan
```

### 8.3 Contoh dengan Asumsi

Asumsi: 4 validator x $300 = $1.200/bulan, 1 bulan = 30 hari, tanpa gaji, monitoring, audit, margin.

| TPS | Transaksi/bulan | Fee minimum |
| :-- | :-- | :-- |
| 1 TPS | 2,6 juta tx | $0,00046 |
| 10 TPS | 26 juta tx | $0,000046 |
| 100 TPS | 260 juta tx | $0,0000046 |
| 1.000 TPS | 2,6 miliar tx | $0,00000046 |

### 8.4 Tarif Tetap per Jenis Transaksi dalam Compute Credits

Tarif ditetapkan tetap per jenis transaksi, dinyatakan dalam Compute Credits. Nilai tarif pasti per satuan akan dikalibrasi melalui pengujian beban nyata (selaras dengan bagian 3).

### 8.5 Lantai Minimum Anti-Spam

Lantai minimum (floor) fee diterapkan untuk mencegah spam. Nilai lantai minimum: TBD.

### 8.6 Penyesuaian Dinamis

- Naik saat blok penuh.
- Turun saat blok longgar.
- User menetapkan max_fee (field tambahan 8 byte) untuk membatasi biaya maksimum yang bersedia dibayar.

### 8.7 Reverse Gas

- Developer deposit credits.
- User tidak bayar langsung.
- Selaras dengan prinsip Reverse Gas pada bagian 1.

### 8.8 Subsidi Awal

- Subsidi awal dari treasury/reward.
- Jadwal berkurang secara bertahap (disinflationary).
- Selaras dengan guardrail ekonomi pada bagian 6.

### 8.9 Kondisi Kode Saat Ini

- Fee = 1 token per byte JSON (di CalculateFee pada ledger/transaction.go).
- Reward tetap = 5 token per blok (di AddBlockWithTxs pada ledger/block.go).
- Keduanya belum dikaitkan ke biaya operasional riil.
- Angka tarif pasti, lantai minimum, jadwal subsidi, dan batas max_fee: TBD.
