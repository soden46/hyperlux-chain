# Visi dan Arsitektur Hyperlux Chain

Dokumen ini menjabarkan visi multi-chain Hyperlux Chain dalam bahasa Indonesia.
Semua klaim tentang proyek lain disertai link resmi; klaim tanpa sumber
ditandai **ASUMSI**. Keamanan dan determinisme didahulukan dari kecepatan
dan fitur.

## 1. Kompatibel vs Meniru Fitur

| Sumber | Kompatibel (wallet/API/kontrak/bridge) | Meniru fitur |
|---|---|---|
| Ethereum | secp256k1 + Keccak-256, EVM, RPC MetaMask, tx bertipe, chain ID angka | smart contract, tooling, ERC standar |
| Solana | Ed25519, model akun, format tx, wallet chain custom | SVM, program Solana, eksekusi paralel |
| XRP | wallet/API XRPL, alamat dan signature | payment/escrow/DEX native |
| ICP | canister Wasm, HTTPS outcalls, threshold signature | reverse gas, serve web, kontrak Wasm |
| Hyra AI | job market off-chain, bukti hasil | verifikasi dan pembayaran hasil AI |

Rekomendasi:
- Prioritas 1: kompatibilitas Ethereum (EVM + RPC MetaMask) karena ekosistem
  dan tooling terbesar.
- Prioritas 2: dukungan Ed25519 untuk wallet yang sudah ada di kode.
- Prioritas 3: fitur native (payment, escrow) bergaya XRP.
- Prioritas 4: Wasm canister dan HTTPS outcalls bergaya ICP.
- AI diperlakukan sebagai pasar kerja off-chain yang diverifikasi chain.

## 2. Ethereum

Sumber resmi:
- EVM: https://ethereum.org/en/developers/docs/evm/
- EIP-155 chain ID: https://eips.ethereum.org/EIPS/eip-155
- EIP-1559 typed tx: https://eips.ethereum.org/EIPS/eip-1559
- MetaMask RPC: https://docs.metamask.io/wallet/reference/json-rpc-methods/

Keputusan:
- Tambah secp256k1 + Keccak-256 sebagai skema akun tambahan (crypto-agility
  via `Signer`/`Verifier` + `SchemeID`).
- Dukung EVM untuk smart contract Solidity.
- Dukung tx bertipe (legacy, EIP-1559) dan chain ID angka untuk MetaMask.
- RPC minimum MetaMask: `eth_chainId`, `eth_blockNumber`, `eth_getBalance`,
  `eth_sendRawTransaction`, `eth_call`, `eth_estimateGas`, `eth_getTransactionReceipt`.

## 3. Solana

Sumber resmi:
- Akun: https://solana.com/docs/core/accounts
- Transaksi: https://solana.com/docs/core/transactions

Keputusan:
- Ed25519 sudah ada di kode; pertahankan sebagai skema utama.
- Model akun Solana (account dengan owner/program, rent) dipertimbangkan
  untuk kontrak Wasm, tetapi tidak wajib di awal.
- Format tx Solana tidak perlu ditiru; cukup dukungan wallet chain custom.
- SVM (Sealevel) hanya jika tim siap; untuk tim kecil, lihat bagian 8.

## 4. XRP

Sumber resmi:
- Konsep XRPL: https://xrpl.org/docs/concepts/

Keputusan:
- Fitur native (payment, escrow, DEX) dibuat terpisah dari kompatibilitas
  wallet/API XRPL.
- Kompatibilitas wallet/API XRPL **ASUMSI**: tidak wajib di awal; fokus pada
  fitur native dengan fee kecil.
- Escrow native sudah sejalan dengan visi Hyperlux (reverse gas, capability token).

## 5. ICP

Sumber resmi:
- Smart contract overview: https://internetcomputer.org/docs/current/developer-docs/smart-contracts/overview
- HTTPS outcalls: https://internetcomputer.org/docs/current/developer-docs/smart-contracts/advanced-features/https-outcalls
- Threshold ECDSA: https://internetcomputer.org/docs/current/developer-docs/smart-contracts/advanced-features/threshold-ecdsa
- Cycles: https://internetcomputer.org/docs/current/developer-docs/getting-started/tokens-and-cycles

Keputusan:
- Reverse gas: user tidak harus bayar gas; kontrak kehabisan saldo ditolak.
  Anti-spam tetap wajib (rate limit, capability token, circuit breaker).
- Canister Wasm: kontrak Wasm dijalankan di node validator.
- Serve web: kontrak dapat menyajikan aset statis; **ASUMSI** latency dan
  ukuran aset dibatasi.
- HTTPS outcalls: validator melakukan request, lalu menyepakati respons.
  Jika respons beda, gunakan quorum/median atau tolak tx (fail-closed).
- Threshold signature: realistis hanya dengan implementasi kriptografi yang
  matang; di awal gunakan multisig sederhana.

## 6. AI (Hyra)

**ASUMSI**: Hyra AI belum memiliki spesifikasi publik; diperlakukan sebagai
pasar kerja off-chain.

Alur:
1. User membuat job AI dan mendanai escrow.
2. Worker off-chain mengerjakan job.
3. Worker mengirim bukti hasil (hash, metadata, signature).
4. Validator memverifikasi bukti sesuai aturan deterministik.
5. Jika valid, escrow dicairkan; jika tidak, slashing reputasi.

On-chain:
- ID job, escrow, hash hasil, reputasi, pembayaran.

Off-chain:
- Eksekusi model AI, data mentah, inferensi.

## 7. State Akun Terpadu

Satu state untuk semua jenis akun:

- `address`
- `nonce`
- `balance`
- proteksi replay (nonce + chain ID)
- metadata minimal (opsional)

Semua tx, termasuk yang digratiskan, harus melewati validasi nonce dan replay.

## 8. VM

Bandingkan:
- EVM: ekosistem besar, Solidity, tooling matang.
- SVM: eksekusi paralel, throughput tinggi, kompleks.
- Wasm: portable, aman, cocok untuk kontrak baru.

Rekomendasi untuk tim kecil:
- Gunakan **EVM + Wasm**, bukan tiga VM.
- EVM untuk kompatibilitas Ethereum.
- Wasm untuk kontrak baru dan HTTPS outcalls.
- SVM ditunda sampai ada kebutuhan dan sumber daya.

Eksekusi wajib deterministik: tidak ada waktu wall-clock, random, atau I/O
langsung di VM.

## 9. Fee/Gas

- Fee konsisten di semua jalur, termasuk tx yang digratiskan user (biaya
  ditanggung kontrak/sponsor).
- Reverse gas tetap memerlukan anti-spam (rate limit, capability token).
- Gas metering wajib untuk kontrak.

## 10. Performa

TARGET (belum terukur):
- finality < 1 detik (4 validator, server terpisah)
- finality < 2 detik (lintas negara)
- 1.000 TPS transfer
- ingin mengungguli finality ICP

Cara ukur:
- p50/p95 latensi dari submit tx sampai commit
- hardware dan jaringan yang digunakan
- beban (TPS) dan ukuran blok

Hambatan di kode sekarang:
- interval blok 350ms
- satu tx pending per pengirim
- penulisan state ke DB
- quorum dan gossip

Keputusan awal:
- optimasi setelah baseline terukur
- jangan klaim lebih cepat dari chain lain tanpa benchmark

## 11. Library, Lisensi, Risiko

- libp2p, goleveldb, ed25519: cek lisensi dan maintenance.
- Risiko: dependency berat, breaking change, lisensi inkompatibel.
- Mitigasi: crypto-agility, interface generik, audit dependency.

## 12. Dampak ke Kode dan Roadmap

Dampak:
- tambah skema secp256k1 + Keccak-256
- tambah EVM adapter
- tambah Wasm runtime
- RPC minimum MetaMask
- fee/gas metering

Roadmap:
1. EVM adapter + RPC MetaMask.
2. Wasm canister + HTTPS outcalls.
3. Fee/gas metering.
4. Native payment/escrow.
5. Threshold signature.
6. AI job market.

Kriteria lulus per tahap: unit test, -race, build -tags p2p, dan benchmark.

Ditunda sengaja:
- SVM
- XRPL wallet compatibility
- serve web penuh
- tiga VM sekaligus

## Keputusan yang Harus Diambil

Opsi:
1. Ethereum-first (EVM + MetaMask) -> ekosistem besar, biaya kompleksitas.
2. Ed25519-first (Solana-style) -> sederhana, ekosistem lebih kecil.
3. Hybrid (EVM + Wasm) -> fleksibel, butuh dua runtime.

Trade-off:
- Kompatibilitas vs kesederhanaan.
- Fitur vs risiko.
- Kecepatan vs keamanan.

Rekomendasi: Hybrid (EVM + Wasm) dengan Ed25519 sebagai skema utama, secp256k1
sebagai skema kompatibilitas, dan fee/gas konsisten.

## Produk Pertama: Bayar Job AI dengan Token Native

Target produk pertama adalah pembayaran job AI memakai token native Hyperlux.
Fokusnya kegunaan, bukan klaim TPS atau airdrop.

Alur:
1. `CreateJob`: dana masuk escrow.
2. `ClaimJob`: worker menaruh jaminan.
3. `SubmitResult`: hash hasil on-chain, file off-chain.
4. `Release` atau `Dispute`.
5. `Refund`.

Modul native Go, tanpa EVM.

### State machine job AI

- `Open` -> `Claimed` -> `Submitted` -> `Released` / `Disputed` / `Refunded`
- `Open`: dana masuk escrow, siapa pun boleh `ClaimJob`.
- `Claimed`: worker menaruh jaminan, hanya worker boleh `SubmitResult`.
- `Submitted`: hasil masuk, requester boleh `Release` atau `Dispute`.
- `Released`: escrow ke worker + jaminan kembali.
- `Disputed`: arbiter memutuskan.
- `Refunded`: dana kembali ke requester jika deadline lewat.

Deadline memakai tinggi blok, bukan jam. Tiap state, termasuk `Dispute`,
punya batas waktu dan hasil default supaya dana tidak nyangkut.

### Versi awal

- Worker tepercaya dan arbiter untuk sengketa.
- Risiko: kepercayaan terpusat, potensi kolusi.
- Verifikasi otomatis ditulis sebagai rencana lanjutan.

### Perubahan format tx

- Tipe tx baru: `CreateJob`, `ClaimJob`, `SubmitResult`, `Release`,
  `Dispute`, `Refund`.
- Field baru ikut di-sign (height, round, type, hash, chain ID).
- Penyimpanan state: escrow, jaminan, deadline (dalam height), status job.
- Sync: node tertinggal memuat state job dari blok.

### Token

- Suplai awal di genesis, tanpa airdrop bebas.
- Testnet saja, tanpa nilai uang.
- Perlu tinjauan hukum (BI/OJK) sebelum dipakai nyata.

### Roadmap

0. Konsensus 4 node + sync.
1. Token di genesis.
2. Escrow job AI.
3. Worker dan arbiter.
4. EVM, Wasm, dan fitur lain.