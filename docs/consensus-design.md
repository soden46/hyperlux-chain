# Desain Konsensus (Tahap 4)

Dokumen ini merancang konsensus bergaya Tendermint untuk Hyperlux Chain.
Bagian yang sudah ada (`HandleProposal`, `HandleVote`, `TryFinalize`, vote buffer,
quorum 2/3+1, `ApplyBlock`) dipakai ulang; bagian format vote, persistensi,
multi-round, dan catch-up ditambahkan.

## 1. State per height/round

Untuk setiap `(height, round)` validator menyimpan:

- `Propose`: proposer mengirim proposal blok.
- `Prevote`: validator memvalidasi proposal dan mengirim prevote.
- `Precommit`: setelah quorum prevote, validator mengirim precommit.
- `Commit`: setelah quorum precommit, blok diterapkan dan height naik.

State lock:
- `lockedValue` / `lockedRound`: blok yang sedang dikunci.
- `validValue` / `validRound`: blok valid terakhir yang terlihat.

Aturan Tendermint:
- Lock terjadi saat validator melihat quorum prevote untuk sebuah blok.
- Validator yang terkunci hanya boleh prevote blok yang sama, kecuali ada
  proof-of-lock dari round yang lebih tinggi.
- Proof-of-lock yang lebih baru membolehkan pindah lock.
- Jika tidak ada proposal valid atau lock tidak relevan, validator mengirim
  prevote `nil`.
- Setelah commit, semua state round untuk height tersebut dibersihkan.

## 2. Format Vote dan Proposal

Proposal dan vote memuat dan ikut di-sign:

- `height`
- `round`
- `type` (`proposal`, `prevote`, `precommit`)
- `hash` (hash blok, atau `nil`)
- `chainID`

Signature mencakup seluruh field di atas. Hash `nil` adalah nilai sah untuk
prevote/precommit saat validator tidak mendukung proposal manapun.

## 3. Persistensi dan crash recovery

Sebelum vote dikirim, validator menulis ke disk dengan sinkronisasi:

- `(height, round, type)`
- hash yang divote
- `lockedValue`, `lockedRound`
- `validValue`, `validRound`

Pemulihan setelah crash:
- muat state lock dan voted heights dari disk,
- jangan vote ulang untuk `(height, round, type)` yang sama,
- jika height sudah commit, lanjut ke height berikutnya,
- jika belum commit, rekonstruksi fase dari proposal/vote yang tersimpan dan
  lanjut voting.

## 4. Timeout dan pergantian round

- `ProposeTimeout`, `PrevoteTimeout`, `PrecommitTimeout`.
- Timeout membesar setiap round.
- Jika validator menerima pesan valid dari lebih dari 1/3 validator pada round
  yang lebih tinggi, ia lompat ke round tersebut.
- Jika proposer mati, validator menunggu timeout lalu round naik dan proposer
  berikutnya mengambil alih.

## 5. Commit certificate dan sync

- Commit membutuhkan quorum precommit 2/3+.
- Commit certificate (kumpulan precommit 2/3+) disimpan bersama blok.
- Node yang tertinggal meminta blok beserta commit certificate, memvalidasi
  hash, signature proposer, dan quorum precommit, lalu menerapkan blok
  berurutan dengan `ApplyBlock`.

## 6. Double vote dan partisi

Double vote:
- validator yang mengirim dua vote berbeda pada `(height, round, type)` yang
  sama menghasilkan bukti (evidence),
- bukti disimpan dan dapat dipakai untuk slashing.

Partisi:
- `2 | 2`: tidak ada sisi mencapai quorum, kedua sisi berhenti sampai
  partisi pulih.
- `3 | 1`: sisi mayoritas mencapai quorum dan commit; sisi minoritas
  menyusul lewat sync blok.

Hasil yang diharapkan:
- sisi mayoritas commit blok dan lanjut ke height berikutnya,
- sisi minoritas tidak commit, lalu catch-up setelah partisi pulih,
- tidak ada dua blok berbeda yang commit pada height yang sama.

## 7. Urutan implementasi

1. Format vote dan proposal baru, termasuk `chainID` dan hash `nil`.
2. Persistensi `(height, round, type)` dan lock state sebelum kirim vote.
3. Crash recovery dari state yang tersimpan.
4. State machine prevote/precommit dengan `lockedValue`, `validValue`.
5. Timeout yang membesar dan lompat round.
6. Commit certificate disimpan bersama blok.
7. Sync/catch-up node tertinggal.
8. Double vote evidence dan slashing.
9. Tes skenario 4 node dengan hasil yang diharapkan.

## 8. Reuse dan ganti kode sekarang

Dipakai ulang:
- `HandleProposal`, `HandleVote`, `TryFinalize`
- `votesBuffer` untuk vote yang datang sebelum proposal
- `isValidatorAddr`, `ledger.VerifyVote`, `ledger.ApplyBlock`
- `ExpectedProposer` round-robin

Diganti/ditambah:
- state machine prevote/precommit eksplisit
- `lockedValue`/`lockedRound` dan `validValue`/`validRound`
- format vote dengan `chainID` dan hash `nil`
- persistensi vote sebelum kirim
- timeout yang membesar dan lompat round
- commit certificate untuk sync
- double vote evidence

Setiap langkah harus lulus `go vet`, `go test -race`, dan
`go build -tags p2p` sebelum merge.
EOF
echo written