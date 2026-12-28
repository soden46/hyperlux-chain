# Desain Konsensus (Tahap 4)

Dokumen ini merancang konsensus BFT berbasis height/round untuk Hyperlux Chain.
Bagian yang sudah ada di kode (HandleProposal, HandleVote, TryFinalize, Vote buffer,
quorum 2/3+1, ApplyBlock) dipakai ulang; bagian timeout, lock/unlock formal,
persistensi vote, dan catch-up ditambahkan.

## 1. State per height/round

Setiap validator menyimpan state untuk `(height, round)`:

- `Propose`: proposer mengirim proposal blok.
- `Prevote`: validator memvalidasi proposal dan mengirim prevote.
- `Precommit`: setelah quorum prevote, validator mengirim precommit.
- `Commit`: setelah quorum precommit, blok diterapkan dan height naik.

Aturan:
- Satu height hanya boleh memiliki satu blok yang di-commit.
- Round meningkat hanya jika height yang sama belum commit.
- Setelah commit, semua state round untuk height tersebut dibersihkan.

## 2. Timeout dan pergantian proposer

- `ProposeTimeout`: jika proposal tidak tiba, validator masuk round berikutnya.
- `PrevoteTimeout`: jika quorum prevote tidak tercapai, round naik.
- `PrecommitTimeout`: jika quorum precommit tidak tercapai, round naik.
- Proposer ditentukan round-robin dari validator terdaftar (lihat `ExpectedProposer`).
- Jika proposer mati, validator lain menunggu timeout lalu round naik dan
  proposer berikutnya mengambil alih.

## 3. Aturan lock/unlock

- `proposalMu` melindungi `proposals`, `votesRecv`, `votesBuffer`, `appliedHeights`.
- `ChainMu` melindungi `Blockchain` dan state ledger.
- Urutan lock wajib: `ChainMu` boleh diambil sebelum `proposalMu`, tetapi
  `proposalMu` tidak boleh diambil lalu menunggu `ChainMu` (hindari deadlock).
- `HandleVote` membaca `len(Blockchain)` di bawah `ChainMu` sebelum mengambil
  `proposalMu`.
- Apply blok dilakukan setelah `proposalMu` dilepas.
- `appliedHeights` hanya di-set true saat quorum tercapai dan di-reset jika
  `ApplyBlock` gagal.

## 4. Persistensi sebelum vote dan crash recovery

Sebelum mengirim vote, validator menyimpan:
- height, round, hash proposal,
- jenis vote (`prevote`/`precommit`),
- identitas validator dan signature.

Setelah crash/restart:
- muat voted heights dari disk (`VotedAtHeight`),
- jangan vote ulang untuk height yang sama,
- jika proposal untuk height tersebut sudah ada, lanjut ke fase berikutnya,
- jika belum, tunggu proposal atau sync blok.

## 5. Sync blok untuk node yang tertinggal

- Node yang tertinggal meminta blok dari height terakhir yang dimiliki.
- Setelah menerima blok, validasi hash, signature proposer, dan quorum cert.
- Terapkan blok berurutan (`ApplyBlock`), perbarui mempool dan nonce table.
- Setelah catch-up, ikut voting untuk height berikutnya.

## 6. Skenario test 4 node

1. Proposer mati: timeout, round naik, proposer berikutnya mengambil alih.
2. Satu node mati: quorum 3/4 tetap tercapai, blok commit.
3. Restart node: voted heights dimuat, node tidak double vote.
4. Partisi jaringan: kedua sisi tidak commit sampai partisi pulih.
5. Validator double vote: vote kedua ditolak (`already voted`).

## 7. Reuse vs ganti kode sekarang

Dipakai ulang:
- `HandleProposal`, `HandleVote`, `TryFinalize`
- `votesBuffer` untuk vote yang datang sebelum proposal
- `isValidatorAddr`, `ledger.VerifyVote`, `ledger.ApplyBlock`
- `ExpectedProposer` round-robin

Diganti/ditambah:
- state machine prevote/precommit eksplisit
- timeout per fase
- persistensi vote sebelum kirim
- catch-up/sync blok
- buffer vote yang lebih umum (bukan hanya height berikutnya)

## 8. Langkah implementasi kecil

1. Tambah state `(height, round)` dan timeout propose.
2. Pisahkan prevote dari proposal; simpan vote ke buffer.
3. Tambah quorum prevote -> precommit.
4. Tambah quorum precommit -> commit dan `ApplyBlock`.
5. Tambah persistensi vote sebelum kirim.
6. Tambah crash recovery dari `VotedAtHeight`.
7. Tambah catch-up blok.
8. Tambah tes 4 node sesuai skenario di atas.

Setiap langkah harus lulus `go vet`, `go test -race`, dan `go build -tags p2p`
sebelum merge.
EOF
echo written