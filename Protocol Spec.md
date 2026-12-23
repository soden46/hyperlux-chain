# PROTOCOL_SPEC.md — Spesifikasi Protokol & Skema Pesan Hyperlux Chain

> **Status:** `Draft v1.0 (Pre-v0.1 Implementation)`  
> **Serialisasi Jaringan (P2P / gRPC):** **Protocol Buffers (`proto3`)** — dipilih agar ringkas untuk *edge device* IoT dan konsisten lintas bahasa (**Go** di `hyperlux-chain` & **Rust** di `edge-agent-rs`).  
> **Referensi Terkait:** [ARCHITECTURE.md](https://www.google.com/search?q=.%2FARCHITECTURE.md), [AGENTS.md](https://www.google.com/search?q=.%2FAGENTS.md), [SECURITY.md](https://www.google.com/search?q=.%2FSECURITY.md)

---

## 1. Aturan Umum Serialisasi & *Canonical Signing*

1. **Wire Format:** Semua pesan RPC internal, gRPC (Go ↔ Rust), dan P2P antar *node* memakai **Protobuf v3 (`proto3`)**.
2. **Canonical Sign Bytes:** Sebelum menandatangani pesan (transaksi, `CapabilityToken`, `JobReceipt`, atau `OtaManifest`), field `signature` wajib dikosongkan (`[]byte{}`) dan pesan di-*serialize* secara deterministik (gunakan opsi *deterministic marshaling* pada `protoc-gen-go` dan `prost` di Rust).
3. **Domain Separation:** Setiap tipe pesan ditandatangani dengan *prefix* domain tetap agar tanda tangan satu pesan tidak bisa dipakai ulang di konteks lain (*cross-protocol replay protection*):
   - `HYPELUX_TX_V1:`
   - `HYPELUX_CAP_V1:`
   - `HYPELUX_OTA_V1:`
   - `HYPELUX_JOB_V1:`
4. **Fail-Closed:** Setiap pesan yang memiliki *field* wajib kosong, *enum* tidak dikenal (`UNSPECIFIED`), atau ukuran melebihi batas maksimum **wajib ditolak**.

---

## 2. Header & Transaksi Dasar (`tx.proto`)

```protobuf
syntax = "proto3";
package hyperlux.v1;

enum SchemeId {
  SCHEME_UNSPECIFIED = 0;
  SCHEME_ED25519 = 1;
  SCHEME_SECP256K1 = 2;
  SCHEME_HYBRID_PQC = 3; // Placeholder transisi Post-Quantum
}

message CryptoPublicKey {
  SchemeId scheme = 1;
  bytes bytes = 2;
}

message CryptoSignature {
  SchemeId scheme = 1;
  bytes bytes = 2;
}

enum TxType {
  TX_TYPE_UNSPECIFIED = 0;
  TX_TYPE_REGISTER_NODE = 1;     // v0.1
  TX_TYPE_UPDATE_OTA = 2;        // v0.1
  TX_TYPE_MINT_CREDITS = 3;      // v0.1 (reverse gas)
  TX_TYPE_SUBMIT_JOB = 4;        // v0.1 - v0.3
  TX_TYPE_SUBMIT_RECEIPT = 5;    // v0.1 - v0.3
  TX_TYPE_STAKE_ACTION = 6;      // v0.1 - v0.3
}

message Transaction {
  uint32 protocol_version = 1;   // Saat ini: 1
  string chain_id = 2;           // Contoh: "hyperlux-devnet-1"
  TxType type = 3;
  CryptoPublicKey sender = 4;
  uint64 nonce = 5;              // Harus strict sequential (last_nonce + 1)
  uint64 max_credits = 6;        // Batas atas biaya credits (reverse gas)
  int64 timestamp_unix = 7;      // Waktu pembuatan transaksi (detik UTC)
  bytes payload = 8;             // Sub-pesan Protobuf sesuai TxType
  CryptoSignature signature = 9; // Kosong saat menghitung canonical sign bytes
}
```

**Batas Ukuran Awal (Anti-DoS):**
- Ukuran maksimum `Transaction`: `64 KB` (data sensor/video mentah **dilarang** masuk transaksi).
- Toleransi *clock skew* `timestamp_unix`: `±120 detik` terhadap waktu blok.

---

## 3. Skema `CapabilityToken` — Kontrol *Smart Home* & IoT (`identity.proto`)

`CapabilityToken` memungkinkan akses sementara ke perangkat rumah pintar (misalnya untuk teknisi, tamu, atau layanan terotorisasi) tanpa membagikan *private key* pemilik.

- **Kebijakan Masa Berlaku:** Durasi dibiarkan **fleksibel sesuai *policy* masing-masing perangkat**, tetapi **`expires_at` WAJIB diisi** (`expires_at > issued_at`). Token tanpa masa berlaku atau bernilai `0` **ditolak**.

```protobuf
syntax = "proto3";
package hyperlux.v1;

import "tx.proto";

enum Capability {
  CAP_UNSPECIFIED = 0;
  CAP_RELAY = 1;           // Mode Lite: relay terenkripsi IoT
  CAP_STORAGE = 2;         // Mode Lite/Pro: penyimpanan ciphertext
  CAP_AI_INFERENCE = 3;    // Mode Pro: inferensi AI (v0.2)
  CAP_FEDERATED_TRAIN = 4; // Mode Pro: federated learning saat idle (v0.3)
}

message CapabilityToken {
  string token_id = 1;            // UUID unik (untuk pencabutan/audit)
  string device_id = 2;           // Target ID perangkat / Edge Hub
  CryptoPublicKey owner = 3;      // Pemilik sah perangkat
  CryptoPublicKey grantee = 4;    // Penerima izin sementara
  repeated string scopes = 5;     // Contoh: ["light:toggle", "camera:view_e2ee"]
  int64 issued_at = 6;            // Unix timestamp (detik UTC)
  int64 expires_at = 7;           // WAJIB diisi (> issued_at), fleksibel per policy perangkat
  uint64 max_uses = 8;            // 0 = tidak dibatasi jumlah pakai selama belum expired
  CryptoSignature signature = 9;  // Tanda tangan pemilik
}
```

---

## 4. Skema *Signed OTA Firmware* (`ota.proto`)

Mencegah pembajakan *firmware* (*OTA hijack*) pada *Edge Hub* dan perangkat IoT.

```protobuf
syntax = "proto3";
package hyperlux.v1;

import "tx.proto";

message OtaManifest {
  string model_id = 1;                     // Contoh: "edge-hub-lite-rpi5"
  string version = 2;                      // SemVer, contoh: "0.1.2"
  bytes sha256_hash = 3;                   // Tepat 32 byte
  string download_uri = 4;                 // Opsional: mirror distribusi artefak
  int64 proposed_at = 5;                   // Unix timestamp pengajuan
  int64 effective_at = 6;                  // Minimal proposed_at + timelock (default 48 jam)
  repeated CryptoSignature approvals = 7;  // Tanda tangan multisig / TSS maintainer
}
```

**Aturan Verifikasi di `edge-agent-rs`:**
1. Perangkat hanya memasang *firmware* jika `current_time >= effective_at`.
2. Jumlah `approvals` valid harus memenuhi ambang batas *multisig* di konfigurasi perangkat.
3. `SHA-256` file biner yang diunduh wajib identik byte-per-byte dengan `sha256_hash`.

---

## 5. Skema Universal PoUW (`job.proto`)

Satu kontrak pesan untuk ketiga fase (**IoT v0.1**, **AI Inference v0.2**, **Federated Training v0.3**).

```protobuf
syntax = "proto3";
package hyperlux.v1;

import "identity.proto";
import "tx.proto";

enum ProofType {
  PROOF_UNSPECIFIED = 0;
  PROOF_HASH_COMMIT = 1;       // v0.1: IoT relay & encrypted storage ack
  PROOF_OPTIMISTIC = 2;        // v0.2: AI inference + challenge window
  PROOF_TEE_ATTESTATION = 3;   // v0.2: Confidential CPU/GPU quote
  PROOF_GRADIENT_AUDIT = 4;    // v0.3: Anti-poisoning federated learning
  PROOF_ZKML = 5;              // v0.3+: Verifikasi kriptografis model AI
}

message JobRequest {
  string job_id = 1;
  Capability required_cap = 2;
  ProofType expected_proof = 3;
  uint64 escrow_credits = 4;     // Dikunci di escrow sebelum job dikirim
  uint64 metered_units = 5;      // Estimasi MB / GB-bulan / ms / token
  int64 deadline_unix = 6;       // Batas waktu pengerjaan
  bytes job_spec_hash = 7;       // Hash spesifikasi tugas (payload besar off-chain)
}

message JobReceipt {
  string job_id = 1;
  string worker_node_id = 2;
  ProofType proof_type = 3;
  uint64 actual_units = 4;       // Jumlah unit aktual yang dikerjakan
  bytes proof_payload = 5;       // Hash output / TEE quote / ZK proof / gradient commit
  int64 completed_at = 6;
  CryptoSignature signature = 7; // Tanda tangan Edge Node pekerja
}
```

---

## 6. Aturan Validasi & Kode *Error* Standar

Semua implementasi node (Go) dan *edge agent* (Rust) mengembalikan kode *error* deterministik berikut:

| Kode *Error* | Kondisi Pemicu | Aksi Node |
| :--- | :--- | :--- |
| `ERR_INVALID_PROTO` | Gagal *decode* Protobuf, *enum* `UNSPECIFIED`, atau ukuran melebihi batas. | Tolak segera. |
| `ERR_INVALID_SIG` | `SchemeId` tidak didukung atau verifikasi tanda tangan gagal. | Tolak segera. |
| `ERR_REPLAY_NONCE` | `nonce` bukan `last_nonce + 1` atau sudah pernah dipakai. | Tolak segera. |
| `ERR_EXPIRED_TOKEN` | `expires_at == 0`, `expires_at <= issued_at`, atau token sudah kedaluwarsa. | Tolak akses IoT. |
| `ERR_SCOPE_DENIED` | Perintah di luar daftar `scopes` pada `CapabilityToken`. | Tolak akses IoT. |
| `ERR_INSUFFICIENT_CREDITS` | Saldo *credits* tidak cukup untuk `max_credits` / `escrow_credits`. | Tolak transaksi. |
| `ERR_CIRCUIT_BREAKER_TRIPPED` | Pencairan *escrow*/*reward* melebihi batas per blok/jam. | Tahan/tunda & catat anomali. |
| `ERR_FIRMWARE_HASH_MISMATCH` | Hash biner OTA tidak cocok dengan `OtaManifest.sha256_hash`. | Batalkan *update* & lapor. |
| `ERR_TIMELOCK_ACTIVE` | `current_time < OtaManifest.effective_at`. | Tunda instalasi OTA. |
| `ERR_INVALID_PROOF` | `ProofVerifier` menyatakan bukti `JobReceipt` tidak sah. | Picu *slashing* / *refund escrow*. |

---

## 7. Versi & Kompatibilitas

- Setiap perubahan *field* di `.proto` **dilarang** mengubah nomor tag *field* lama (`1, 2, 3, ...`).
- *Field* yang sudah tidak dipakai wajib ditandai `reserved` agar tidak dipakai ulang oleh versi protokol berikutnya.
- Perubahan *breaking* wajib menaikkan nilai `protocol_version`.
