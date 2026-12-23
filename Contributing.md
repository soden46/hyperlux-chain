# CONTRIBUTING.md — Panduan Kontribusi Hyperlux Chain

Terima kasih sudah ikut membangun **Hyperlux Chain**! Baik kontributor manusia maupun *AI coding agent* wajib mengikuti panduan ini serta membaca [ARCHITECTURE.md](https://www.google.com/search?q=.%2FARCHITECTURE.md) dan [AGENTS.md](https://www.google.com/search?q=.%2FAGENTS.md) sebelum mengirim perubahan.

> **Isu Keamanan?** Jangan buat GitHub *Issue* atau *Pull Request* publik untuk kerentanan keamanan. Ikuti prosedur *responsible disclosure* di [SECURITY.md](https://www.google.com/search?q=.%2FSECURITY.md).

---

## 1. Prasyarat & Setup Lokal

- **Go** (sesuai versi di `go.mod`)
- **Protocol Buffers (`protoc`)** beserta plugin Go (`protoc-gen-go`, `protoc-gen-go-grpc`) untuk perubahan skema di [docs/PROTOCOL\_SPEC.md](https://www.google.com/search?q=.%2Fdocs%2FPROTOCOL_SPEC.md)
- **Rust (`cargo`, `rustfmt`, `clippy`)** — hanya diperlukan saat bekerja pada `edge-agent-rs/`

```sh
# Clone repositori
git clone https://github.com/soden46/hyperlux-chain.git
cd hyperlux-chain

# Sinkronisasi modul Go
go mod tidy

# Verifikasi baseline
go vet ./...
go test -race ./...
```

---

## 2. Alur Kerja & Konvensi *Branch*

1. Selalu buat *branch* baru dari `main` dengan format:
   - `feat/<nama-singkat>` — fitur baru sesuai fase aktif di [ROADMAP.md](https://www.google.com/search?q=.%2FROADMAP.md)
   - `fix/<nama-singkat>` — perbaikan *bug*
   - `sec/<nama-singkat>` — penguatan keamanan / *patch* non-publik
   - `docs/<nama-singkat>` — pembaruan dokumentasi
   - `refactor/<nama-singkat>` — perbaikan struktur kode tanpa mengubah perilaku
2. Pastikan setiap *branch* fokus pada **satu topik perubahan** (*minimal diff*). Hindari mencampur *refactor* besar yang tidak terkait dengan fitur utama.

---

## 3. Konvensi *Commit* (*Conventional Commits*)

Gunakan format:

```text
<type>(<scope>): <ringkasan singkat dalam huruf kecil>
```

**Contoh:**
- `feat(identity): add CapabilityToken expires_at validation`
- `fix(escrow): enforce per-block circuit breaker limit`
- `sec(crypto): reject unspecified SchemeId in verifier`
- `docs(protocol): update JobReceipt protobuf tags`

---

## 4. Checklist Wajib Sebelum *Pull Request*

- [ ] Perubahan sesuai dengan **fase aktif** di [ROADMAP.md](https://www.google.com/search?q=.%2FROADMAP.md) (hindari *scope creep*).
- [ ] **Go:** kode sudah terformat (`gofmt`), lolos `go vet ./...`, dan lolos `go test -race ./...`.
- [ ] **Rust (`edge-agent-rs/`):** lolos `cargo fmt --check`, `cargo clippy -- -D warnings`, dan `cargo test` (tanpa `.unwrap()` di jalur produksi).
- [ ] **Protobuf:** tidak mengubah atau memakai ulang nomor tag *field* lama (tandai `reserved` jika dihapus).
- [ ] **Keamanan:** tidak ada *hardcoded secret*, validasi input bersifat *fail-closed*, dan ada *unit test* untuk *edge case* (`nonce` *replay*, token kedaluwarsa, *overflow*).
- [ ] **Dokumentasi sinkron:** jika mengubah *interface*, kontrak Protobuf, atau parameter keamanan, perbarui `ARCHITECTURE.md` / `docs/PROTOCOL_SPEC.md` pada PR yang sama.

---

## 5. Deskripsi *Pull Request*

Sertakan ringkasan singkat berikut di setiap PR:
1. **Tujuan & Perubahan Utama:** Apa yang diubah dan file/paket mana yang terdampak.
2. **Dampak Keamanan & Kompatibilitas:** Apakah menyentuh kriptografi, *escrow*, *OTA firmware*, *state storage*, atau skema `.proto`.
3. **Bukti Verifikasi:** Output perintah *test*/*build* yang sudah dijalankan.

---

## 6. Penggunaan *AI Coding Agent*

Kontribusi yang dibantu AI (Codex, Cursor, Claude Code, Gemini, Copilot, dll.) sangat diterima selama:
- Agent diberi konteks file [AGENTS.md](https://www.google.com/search?q=.%2FAGENTS.md) sebelum mulai bekerja.
- Kontributor manusia tetap meninjau seluruh *diff*, memahami dampaknya, dan menjalankan pengujian lokal sebelum membuka PR.

---

## 7. Lisensi

Dengan mengirim *Pull Request*, Anda menyetujui bahwa kontribusi Anda dilisensikan di bawah **MIT License** selaras dengan lisensi proyek ini.
