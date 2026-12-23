# PRD — Hyperlux Chain: Modular Layer 1 untuk Smart Home, IoT & Decentralized AI

| Atribut | Detail |
| :--- | :--- |
| **Status** | Draft v1.0 (Konsep & Arsitektur Awal) |
| **Tanggal** | 23 Desember 2026 |
| **Basis Repositori** | [`hyperlux-chain`](https://github.com/soden46/hyperlux-chain) (Go 100%, fondasi kode L1 modular) & [`ViNixSync`](https://github.com/soden46/ViNixSync) (cetak biru konseptual: konsensus hibrida, *AI-driven fraud detection/audit*, *dual VM* EVM + WASM/Rust, dan tier node Full/Validator/Light) |
| **Arah Strategis** | MVP Cloud Smart Home & IoT yang dirancang *scalable* menuju jaringan komputasi AI terdesentralisasi ala [Hyra Network](https://hyra.network/en) |
| **Pendekatan Teknologi** | Hibrida Go (Core L1, P2P, RPC, orkestrasi node) + Rust/Wasm (*Execution runtime* & *daemon edge* ringan) |

---

## 1. Ringkasan Eksekutif & Visi Produk

Hyperlux Chain adalah blockchain Layer 1 (L1) modular berkinerja tinggi yang menggabungkan tiga keunggulan teknologi mutakhir: latensi ultra-rendah dan *throughput* tinggi ala Solana, model abstraksi akun berbasis *reverse gas* serta segmentasi *execution subnet* ala Internet Computer (ICP), dan model pemanfaatan komputasi terdistribusi dari *node edge* ala [Hyra Network](https://hyra.network/en).

Visi produk Hyperlux Chain adalah menghadirkan *decentralized private cloud* untuk ekosistem *smart home* dan Internet of Things (IoT) sebagai titik masuk adopsi nyata di dunia nyata (v0.1). Di saat bersamaan, Hyperlux Chain membangun fondasi arsitektur modular yang memungkinkan jutaan perangkat *edge* rumah tangga yang terhubung bertransformasi secara bertahap menjadi jaringan inferensi AI dan *federated training* terdistribusi (v0.2–v0.3) tanpa memerlukan *hard fork* destruktif atau perombakan protokol inti.

---

## 2. Latar Belakang & Pernyataan Masalah

Pengembangan Hyperlux Chain didorong oleh tiga permasalahan mendasar dalam lanskap teknologi saat ini:

- **Ketergantungan Cloud IoT Terpusat:** Ekosistem rumah pintar kontemporer (kamera CCTV, sensor lingkungan, kunci pintu pintar) sangat bergantung pada infrastruktur komputasi awan terpusat milik vendor perangkat. Hal ini menimbulkan titik kegagalan tunggal (*single point of failure*), ketergantungan biaya langganan bulanan berulang, serta risiko pelanggaran privasi data spasial dan rekaman pribadi pengguna akibat kebocoran server pusat.
- **Jebakan *Scope Creep* Proyek AI-Blockchain:** Banyak inisiatif *decentralized AI* kontemporer (seperti visi ambisius [Hyra Network](https://hyra.network/en)) berupaya membangun seluruh tumpukan teknologi secara simultan—mulai dari L1 kustom, modul *Zero-Knowledge Machine Learning* (ZKML), aplikasi seluler, dompet digital, tata kelola DAO, hingga pasar komputasi (*marketplace*). Kompleksitas ini menyebabkan siklus pengembangan macet bertahun-tahun tanpa ada produk operasional di tahap *mainnet*.
- **Eskalasi Ancaman Keamanan Era AI:** Berdasarkan laporan intelijen [TRM Labs](https://www.trmlabs.com/resources/blog/a-record-year-for-crypto-hacks-with-nearly-usd-9-billion-stolen), kerugian akibat peretasan ekosistem kripto pada tahun 2026 menembus angka mendekati USD 9 miliar dengan volume insiden meningkat hampir tiga kali lipat dibanding 2025. Peningkatan ini dipicu oleh eksploitasi kerentanan kode otomatis berbasis AI dan serangan rekayasa sosial/*off-chain* canggih. Selain itu, temuan riset yang disorot oleh [Kompas.id](https://www.kompas.id/artikel/ai-diduga-mampu-bongkar-kriptografi-waspadai-dampaknya) menegaskan bahwa akselerasi komputasi dan AI berpotensi mengekspos kelemahan kriptografi kurva eliptik (ECC) standar. Oleh karena itu, L1 generasi baru wajib menerapkan prinsip *crypto-agility*, pertahanan otomatis, dan keamanan adaptif sejak fase perancangan awal.

---

## 3. Tujuan, Non-Tujuan (*Guardrails* MVP), & Metrik Keberhasilan

### 3.1 Tujuan Utama v0.1–v0.3

- Meluncurkan jaringan L1 ramping yang memfasilitasi registrasi identitas perangkat keras IoT, manajemen hak akses terdesentralisasi, serta *relay* data terenkripsi *peer-to-peer* (P2P) dengan mekanisme *reverse gas* agar ramah bagi pengguna awam.
- Memastikan struktur basis kode menyediakan antarmuka modular yang siap menampung *workload* inferensi AI terdistribusi dan *federated training* tanpa perlu mendesain ulang arsitektur konsensus dasar.
- Menerapkan standar keamanan komprehensif era AI, meliputi *crypto-agility* bertahap, verifikasi rilis *firmware* terikat blockchain (*Signed OTA*), mekanisme pemutus sirkuit (*circuit breaker*), dan *continuous fuzzing*.

### 3.2 Non-Tujuan MVP v0.1 (Sengaja Ditunda)

- **Tidak Membangun *Super-App* Finansial:** MVP tidak memfasilitasi fungsionalitas perbankan terdesentralisasi (DeFi) kompleks atau pasar *e-commerce* retail.
- **Tidak Merancang Algoritma Konsensus Baru dari Nol:** Menghindari perancangan primitif kriptografi konsensus mentah yang belum teruji secara akademis; memprioritaskan adaptasi pustaka PoS/BFT deterministik yang tangguh.
- **Tidak Menyimpan Data Mentah *On-Chain*:** Tidak menempatkan rekaman video CCTV, *telemetry payload*, atau data sensor berukuran besar ke dalam *ledger on-chain*.
- **Tidak Mengimplementasikan ZKML Penuh di v0.1:** Menghindari integrasi pembuktian komputasi AI berbasis *Zero-Knowledge* kompleks di fase perdana guna mencegah penundaan peluncuran jaringan.

### 3.3 Metrik Keberhasilan Awal

| Metrik | Target v0.1 (Testnet/MVP) | Target v0.2–v0.3 |
| :--- | :--- | :--- |
| **Finalitas Blok / Transaksi** | <= 2 detik | <= 1–2 detik per *subnet* |
| **Latensi Kontrol Perangkat (*Data Plane* P2P)** | < 200 ms lokal / < 800 ms *relay* | < 200 ms lokal |
| **Beban RAM Edge Agent (*Mode Lite*)** | <= 128 MB (Mini PC / Raspberry Pi) | Modular sesuai alokasi GPU/NPU |
| **Waktu Deteksi & Pengereman Anomali** | Otomatis dalam 1 blok jika batas terlampaui | Otomatis lintas *subnet* terisolasi |
| **Kesiapan Node Eksternal** | >= 20 node *testnet* independen | Skala ribuan–jutaan *edge capability node* |

---

## 4. Persona & Pengguna Sasaran

| Persona | Kebutuhan Utama | Pengalaman Kunci yang Diharapkan |
| :--- | :--- | :--- |
| **Pemilik Rumah / Pengguna IoT** | Kontrol otomasi rumah yang responsif, keamanan rekaman CCTV terjamin, tanpa hambatan transaksi kripto teknis. | Akses menggunakan *Passkey*/biometrik perangkat dan saldo *credits* stabil tanpa perlu mengelola *seed phrase* atau memikirkan fluktuasi *gas fee*. |
| **Operator Edge Hub / Node Provider** | Monetisasi perangkat keras komputasi yang menganggur (Mini PC, server rumahan, kartu grafis/GPU gaming). | Instalasi *headless* satu baris perintah via Docker/`systemd`, pengaturan alokasi beban *opt-in*, serta transparansi perolehan insentif. |
| **Developer IoT & AI** | Kemudahan mengintegrasikan perangkat pintar (standar Matter, MQTT, Home Assistant) dan memanggil model inferensi AI. | Ketersediaan SDK ringan (Go, Rust, TypeScript) serta antarmuka API yang kompatibel dengan standar industri (seperti *OpenAI-compatible REST API* pada v0.2). |

---

## 5. Arsitektur Teknis & Strategi Evolusi

### 5.1 Pemisahan Dua Jalur (*Data Plane* vs *Control Plane*)

Hyperlux Chain memisahkan arsitektur sistem menjadi dua bidang operasional independen untuk menjamin skalabilitas dan privasi:

- ***Data Plane* (*Off-Chain* / P2P Terenkripsi):** Bertanggung jawab menangani lalu lintas operasional instan, seperti pengiriman sinyal saklar, telemetri sensor, dan *streaming* video kamera IP. Komunikasi berjalan di tingkat lokal (LAN) atau memanfaatkan terowongan *end-to-end encrypted relay* melalui WebRTC/libp2p. Data tidak pernah dipublikasikan tanpa enkripsi ke node publik.
- ***Control & Settlement Plane* (*On-Chain* di Hyperlux Chain):** Berfungsi mencatat identitas unik perangkat (*Device ID* berbasis *Hardware Root of Trust*), mendelegasikan token kapabilitas izin akses (*capability tokens*), merekam bukti integritas (*hash commitments*), memvalidasi *hash firmware* OTA, serta mengeksekusi penyelesaian kliring *escrow* pembayaran mikro atas layanan komputasi dan *relay*.

### 5.2 Strategi Hibrida Go + Rust/Wasm

Keputusan arsitektur memanfaatkan pemisahan peran yang selaras dengan efisiensi dan keamanan:

- **Lapisan Go (Pondasi Repositori [`hyperlux-chain`](https://github.com/soden46/hyperlux-chain)):** Mempertahankan keunggulan Go dalam konkurensi jaringan, manajemen proses, dan kematangan ekosistem P2P. Seluruh orkestrasi node, lapisan konsensus, *networking* (libp2p), antarmuka RPC (gRPC/JSON-RPC), dan *mempool* tetap dioperasikan dalam Go.
- **Lapisan Rust/Wasm (Komponen Komputasi & Sandbox):** Digunakan secara bertahap untuk modul yang membutuhkan performa *bare-metal*, manajemen memori deterministik tanpa *garbage collector*, dan keamanan tinggi:
  - *Runtime* eksekusi kontrak pintar modular berbasis WebAssembly (Wasm).
  - *Daemon Edge Hub Agent* yang berjalan pada perangkat dengan sumber daya komputasi minimal.
  - Jembatan komunikasi antar-lapisan (Go–Rust) dihubungkan menggunakan FFI (*Foreign Function Interface*) berlatensi rendah atau soket lokal berbasis gRPC/IPC.
- **Peran [`ViNixSync`](https://github.com/soden46/ViNixSync) sebagai Cetak Biru Konseptual:** Ide-ide inti dari README ViNixSync (*AI-driven fraud detection & smart contract auditing*, dukungan *smart contract* Rust/WASM dengan opsi kompatibilitas EVM, serta pembagian tier Full/Validator/Light Node) dilebur langsung ke dalam roadmap implementasi Hyperlux Chain. Namun, untuk menjaga efisiensi energi dan kecepatan rilis, komponen *Proof of Work* (PoW) klasik pada konsep awal ViNixSync digantikan oleh *Proof of Useful Work* (PoUW) untuk beban kerja IoT/AI di atas konsensus PoH + PoS yang lebih ramping.

### 5.3 Pemetaan Paket Kode (*Existing* → *Target*)

| Paket / Modul | Status di `hyperlux-chain` | Peran & Perubahan Target |
| :--- | :--- | :--- |
| `consensus` | Ada (Go, arah PoH) | Refactor menuju mesin konsensus PoS/BFT deterministik dengan finalitas sub-2 detik; kesiapan partisi *subnet*. |
| `crypto` | Ada (Go) | Abstraksi antarmuka `Signer` dan `Verifier` untuk memfasilitasi skema hibrida *crypto-agility* dan tanda tangan tahan kuantum. |
| `storage` | Ada (JSON *flat-file*: `balances.json`, `nonces.json`, `economy.json`) | Migrasi penuh ke *embedded Key-Value engine* berperforma tinggi (Pebble DB atau BadgerDB) guna mencegah inkonsistensi transaksi dan konkurensi I/O. |
| `execution` | Ada (Go) | Penambahan modul eksekusi *sandboxed* Wasm/Rust untuk menjalankan logika otorisasi dan pemrosesan instruksi modular. |
| `network` & `rpc` | Ada (Go) | Peningkatan kapabilitas NAT Traversal (STUN/TURN/ICE), *relay routing*, serta antarmuka gRPC untuk komunikasi *daemon edge*. |
| `ledger`, `wallet`, `cli` | Ada (Go) | Integrasi struktur akun *reverse gas*, pencatatan *stable compute credits*, dan manajemen *capability token*. |
| `identity` | Belum ada (BARU) | Registri *Device ID* kriptografis, manajemen metadata kapabilitas node (`Relay`, `Storage`, `AiInference`, `FederatedTrain`), dan reputasi. |
| `taskrouter` & `escrow` | Belum ada (BARU) | Penjadwalan antrean tugas heterogen (IoT/AI), sistem penahanan saldo *escrow*, dan penyelesaian pembayaran mikro otomatis. |
| `verifier` | Belum ada (BARU) | Abstraksi modul verifikasi hasil komputasi modular: `HashCommit` (v0.1) → `OptimisticChallenge` / TEE (v0.2) → `GradientAudit` (v0.3). |

### 5.4 Abstraksi *Capability Node* (IoT → AI Edge)

Seluruh fungsionalitas node dikemas dalam satu instalasi biner/*daemon* terpadu dengan mode operasional adaptif:

- ***Mode Lite* (Mini PC / Single Board Computer seperti Raspberry Pi, RAM <= 128 MB):**
  - Mengaktifkan kapabilitas `Relay` data terenkripsi.
  - Menyediakan ruang penyimpanan lokal terisolasi (`Storage`).
  - Bertindak sebagai *Matter/MQTT Bridge* lokal.
  - Memverifikasi dan mengeksekusi *Signed OTA* untuk perangkat periferal rumah.
- ***Mode Pro* (Workstation, PC Desktop, atau Server Rumahan dengan akselerator GPU/NPU):**
  - Menjalankan seluruh fungsi *Mode Lite*.
  - Menyediakan komputasi `AiInference` (memprioritaskan pemrosesan lokal seperti analitik video CCTV sebelum menerima tugas komputasi publik berbayar).
  - Mengaktifkan modul `FederatedTrain` secara otomatis saat mendeteksi status sistem *idle*, tersambung catu daya listrik AC, dan memiliki koneksi internet stabil.

### 5.5 Pemetaan Konsep ViNixSync ke Implementasi Hyperlux Chain

| Konsep di ViNixSync | Realisasi di Hyperlux Chain | Target Fase |
| :--- | :--- | :--- |
| Hybrid Consensus (PoW + PoH + PoS) | PoH + PoS cepat sebagai inti; PoW klasik diganti PoUW (IoT *relay* & AI *compute*) agar hemat energi | v0.1 (PoH+PoS) → v0.2–v0.3 (PoUW) |
| *AI-Driven Fraud Detection & Smart Contract Auditing* | *Continuous fuzzing*, *AI red-teaming pre-deployment*, dan *anomaly monitoring* untuk memicu *Circuit Breaker* | v0.1 (*pre-deploy*) → v0.2 (*real-time*) |
| *Smart Contract Platform* (Rust/WASM + EVM) | Prioritaskan Rust/WASM untuk performa dan keamanan memori; kompatibilitas EVM/Solidity opsional di *subnet* terpisah | v0.1–v0.2 (WASM/Rust) → v0.3+ (EVM opsional) |
| Tier Node (Full, Validator, Light) | Dipetakan menjadi Root Validator/Full Node, Edge Hub Pro (AI + Relay), dan Edge Hub Lite / Mobile Light Node | v0.1 (Lite & Full) → v0.2 (Pro/Validator) |
| Ekosistem Token (VINX) | Perlu keputusan tata kelola tokenomic apakah VINX (Pump.fun) akan diintegrasikan/dimigrasikan atau dibuat utilitas terpisah untuk *staking* & *credits* | Sprint 0 (Keputusan Bisnis) |

---

## 6. Persyaratan Keamanan Tahan AI (*Security by Design*)

Mengantisipasi eskalasi serangan siber otomatis dan potensi degradasi kriptografi kurva eliptik di masa mendatang, Hyperlux Chain menetapkan lima pilar arsitektur keamanan:

- ***Crypto-Agility* & *Post-Quantum Readiness*:** Protokol tidak mengikat diri pada satu algoritma kriptografi tunggal. Konstruksi tanda tangan dibungkus dalam abstraksi multi-skema, memungkinkan migrasi bertahap menuju algoritma resisten kuantum (seperti skema berbasis *lattice* ML-DSA/Dilithium) menggunakan format kunci hibrida tanpa mengubah alamat identitas perangkat yang telah terdaftar.
- **Keamanan *Firmware* & Identitas IoT (*Signed OTA On-Chain*):** Pencegahan eksploitasi rantai pasok dilakukan dengan mewajibkan pencatatan *cryptographic hash* dari setiap pembaruan *firmware* ke dalam *smart contract* tata kelola *on-chain*. Setiap rilis membutuhkan persetujuan multi-tanda tangan (*multisig*) dengan parameter penundaan waktu (*timelock*) 24–72 jam. Agen IoT membaca *Secure Element*/TPM perangkat dan menolak instalasi paket apa pun yang tidak memiliki validasi *hash on-chain* yang sah.
- ***Access Control* Berbasis Kapabilitas & Pembatasan Masa Berlaku:** Menerapkan model otorisasi *Capability-Based Access Control* (CBAC). Perangkat tidak pernah mengekspos kata sandi atau izin tanpa batas. Akses interaksi (seperti membuka kunci atau melihat rekaman) diterbitkan dalam bentuk *capability token* dengan cakupan aksi spesifik, terikat secara kriptografis, dan memiliki masa kedaluwarsa otomatis dalam hitungan menit/jam.
- **Rem Darurat & Pembatasan Risiko (*Circuit Breaker* & *Rate Limiting*):** Protokol L1 menanamkan aturan ambang batas (*circuit breaker*) langsung di tingkat konsensus. Jika terjadi lonjakan anomali penarikan dana *escrow*, lonjakan pembatalan registrasi node, atau transaksi bernilai abnormal dalam kurun waktu satu blok/jam, modul secara otomatis membatasi volume transaksi dan menunda eksekusi hingga penyelidikan tata kelola selesai.
- **Pertahanan Aktif Era AI (*Pre-Deployment* & *Off-Chain Hardening*):** Sebelum penerapan kode ke jaringan produksi (*mainnet*), seluruh modul inti wajib melalui pengujian *continuous fuzzing* dan simulasi serangan otomatis (*AI red-teaming*). Manajemen kunci otoritas protokol menggunakan skema *Multi-Party Computation* (MPC) dan *Threshold Signatures* (TSS) untuk mencegah peretasan kunci tunggal. Selain itu, Hyperlux Chain menyediakan program *bug bounty* transparan untuk memotivasi pelaporan celah keamanan secara etis.

---

## 7. Model Ekonomi & *Metering* Universal (*Reverse Gas*)

Hyperlux Chain merancang model ekonomi yang berorientasi pada utilitas dunia nyata guna meminimalkan hambatan adopsi pengguna konvensional:

- ***Reverse Gas* / *Stable Compute Credits*:** Pengguna akhir ekosistem *smart home* tidak diwajibkan membeli token volatil di bursa kripto untuk menyalakan perangkat atau menyimpan rekaman. Protokol mengadopsi prinsip *reverse gas*: biaya komputasi, *relay*, dan transaksi *on-chain* disubsidi oleh penyedia perangkat, dApp developer, atau dibayar langsung oleh pemilik rumah melalui pembelian *credits* dengan nilai tukar stabil.
- **Satuan Ukur Universal (*Universal Metering Engine*):** Modul `taskrouter` dan `escrow` menghitung konsumsi sumber daya melalui rumus pembukuan terpadu lintas tahapan evolusi produk:
  - **Beban Layanan IoT:** Dihitung berdasarkan volume *bandwidth* terenkripsi yang diteruskan (`MB Relay`) ditambah alokasi kapasitas ruang penyimpanan aman per satuan waktu (`GB-Bulan Storage`).
  - **Beban Inferensi AI:** Dihitung berdasarkan durasi pemrosesan akselerator (`milidetik CPU/GPU/NPU`) dikalikan kompleksitas pemrosesan token inferensi.
  - **Beban Pelatihan Terfederasi (*Federated Training*):** Dihitung berdasarkan kontribusi iterasi pembaharuan gradien bobot model yang lolos audit verifikasi konsensus.
- **Anti-Sybil & Mekanisme Insentif Kualitas:** Setiap node penyedia sumber daya (`Relay`, `Storage`, `Compute`) wajib menyetor deposit jaminan (*stake*) dalam jumlah terukur untuk mencegah spam jaringan (*Sybil Attack*). Skor reputasi node ditentukan secara dinamis berdasarkan metrik ketersediaan (*uptime*), latensi respon, dan persentase kelulusan verifikasi bukti kerja. Pelanggaran protokol, manipulasi data, atau pemadaman node yang disengaja akan memicu pemotongan jaminan (*slashing*).

---

## 8. Roadmap Rilis Bertahap

| Fase | Perkiraan Durasi | Fokus Modul & Fitur Utama | Kriteria Kelulusan / *Exit Gate* |
| :--- | :--- | :--- | :--- |
| **Sprint 0 (Persiapan & Audit Repo)** | 2 Minggu | Audit kode detail `hyperlux-chain`; finalisasi keputusan integrasi EVM opsional & strategi token VINX vs *credits*; pemilihan KV store (BadgerDB/Pebble) dan BFT engine. | Dokumen arsitektur integrasi Go-Rust-ViNixSync disetujui, dan repositori *baseline* siap dikembangkan. |
| **Fase 1 — v0.1 (Smart Home & IoT MVP)** | Bulan 1–3 | Migrasi *storage* dari JSON ke KV Store; implementasi modul `identity`, `escrow-credits`, `verifier` (`HashCommit`); rilis *daemon Edge Agent Mode Lite* (dukungan simulasi Matter/MQTT); registri *Signed OTA*. | Devnet beroperasi stabil; kontrol perangkat P2P dan *encrypted relay* berfungsi tanpa ketergantungan server *cloud* vendor. |
| **Fase 2 — v0.2 (Hybrid Edge AI Inference)** | Bulan 4–6 | Pengembangan modul `taskrouter` untuk *workload* `AiInference`; integrasi verifikasi `OptimisticChallenge` dan opsi `TEE Attestation`; penyediaan REST API inferensi standar; implementasi *fuzzing* dan *AI red-teaming*. | *Incentivized Testnet* aktif dengan >= 20 node independen; inferensi model AI di *edge* lolos uji akurasi dan pengujian keamanan. |
| **Fase 3 — v0.3 (Federated Learning & Skala Jaringan)** | Bulan 7–12 | Implementasi modul `FederatedTrain` untuk perangkat *idle*; verifikasi `GradientAudit` dan riset implementasi ZKML; perancangan arsitektur multi-*subnet* regional; penerapan *circuit breaker* otomatis di Mainnet. | Peluncuran *Mainnet* terbatas dengan proteksi *circuit breaker*; bukti kerja pelatihan AI terverifikasi; mekanisme pembayaran mikro utilitas aktif. |

---

## 9. Risiko, Mitigasi & Pertanyaan Terbuka

### 9.1 Analisis Risiko & Mitigasi

| Risiko | Dampak | Mitigasi |
| :--- | :--- | :--- |
| ***Scope Creep* Proyek AI-Blockchain:** Keterlambatan pengiriman akibat upaya menyelesaikan seluruh fitur secara bersamaan. | Tinggi | Menerapkan disiplin batasan produk: kunci cakupan v0.1 hanya pada identitas IoT, *relay*, dan *credits*. Modul AI hanya dibuka setelah v0.1 terbukti stabil di lapangan. |
| **Penurunan Performa Penyimpanan & Konsensus:** Lonjakan volume transaksi identitas dan telemetri perangkat memperlambat node. | Tinggi | Memisahkan seluruh data mentah di *Data Plane off-chain*; beralih ke mesin KV Store (Pebble/BadgerDB); mempersiapkan struktur partisi *subnet* sejak awal. |
| **Kompromi Kunci Tata Kelola / Node:** Ancaman peretasan otomatis berbasis AI terhadap akun validator atau pengembang. | Tinggi | Menerapkan skema MPC/TSS multi-pihak, isolasi penandatanganan pada modul perangkat keras (HSM/TPM), *timelock* pada *upgrade*, serta *circuit breaker on-chain*. |
| **Serangan *Sybil* & Keracunan Data (*Data Poisoning*):** Upaya node jahat memanipulasi pembaruan gradien pada pelatihan AI terdistribusi. | Sedang–Tinggi | Mewajibkan setoran jaminan (*stake*), mengimplementasikan algoritma penilaian reputasi dinamis, dan menerapkan audit gradien sebelum insentif dicairkan. |
| **Ketidakseimbangan Pasokan & Permintaan Komputasi:** Node komputasi tersedia banyak namun minim pengguna yang membayar. | Sedang | Memulai monetisasi dari kasus nyata yang membutuhkan *private relay* dan *cloud backup smart home*; memperluas utilitas ke analitik kamera CCTV komersial dan UMKM. |

### 9.2 Pertanyaan Terbuka (*Open Issues* untuk Sprint 0)

1. Bagaimana strategi integrasi atau migrasi token komunitas ViNixSync (VINX) terhadap model *staking* dan *credits* (*reverse gas*) di Hyperlux Chain?
2. Antara Pebble DB dan BadgerDB, mesin *embedded KV Store* Go mana yang memberikan rasio efisiensi memori dan kestabilan konkurensi paling optimal untuk node L1?
3. Apakah repositori [`hyperlux-chain`](https://github.com/soden46/hyperlux-chain) akan mempertahankan dan menyempurnakan implementasi *Proof-of-History* (PoH) yang ada, atau beralih menggunakan pustaka konsensus PoS/BFT berbasis Go yang telah teruji (seperti CometBFT) guna mempercepat peluncuran *testnet*?
4. Perangkat keras referensi (*reference hardware*) spesifik apa yang akan ditetapkan sebagai standar verifikasi kinerja pada pengujian rilis perdana *Edge Hub Mode Lite* (misal: Raspberry Pi 5 4GB) dan *Mode Pro* (misal: Mini PC x86 N100 vs Workstation GPU Nvidia RTX)?
5. Apakah kompatibilitas EVM (Solidity) dibutuhkan sejak v0.2 atau cukup dijalankan sebagai *execution subnet* opsional setelah Rust/WASM stabil?
