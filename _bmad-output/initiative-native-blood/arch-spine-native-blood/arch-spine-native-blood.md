---
title: "Arsitektur Nalarupa Native Blood"
template: arch-spine
label: "Architecture Spine"
version: 1.0.0
status: final
created: "2026-12-28"
updated: "2026-12-28"
sources:
  - AGENTS.md
  - GLOSSARY.md
  - README.md
  - docs/release-signing.md
  - _bmad-output/initiative-native-blood/initiative-native-blood.md
  - _bmad-output/initiative-native-blood/prd-native-blood/ (lima dokumen, final)
  - _bmad-output/research-nalarupa-go-blood/ (di luar repository)
  - app/, core-go/, packaging/ (b9f0fcd)
  - anomalyco/blood v0.0.25 (sumber dan dokumentasi, dibaca)
companions:
  - decision-register.md
  - document-and-format.md
  - runtime-and-editor.md
  - graphics-and-type.md
  - script-agent-mcp.md
  - security-and-platform.md
  - quality-and-validation.md
  - traceability.md
  - open-decisions-and-handoff.md
---

# Arsitektur Nalarupa Native Blood

## Table of Contents

- [Context and inherited invariants](#context-and-inherited-invariants): kontrak PRD, keputusan maintainer, penggerak arsitektur
- [Coupling radar](#coupling-radar): sinyal lintas epic yang harus diputus sekarang
- [Design paradigm and boundaries](#design-paradigm-and-boundaries): proses, lapisan, pemilik state
- [AI and probabilistic boundaries](#ai-and-probabilistic-boundaries): apa yang boleh diputuskan model
- [Invariants and decisions](#invariants-and-decisions): AD-1 sampai AD-34
- [Consistency conventions](#consistency-conventions): aturan bersama semua epic
- [Stack](#stack): versi yang dipatok dan kandidat
- [Structural seed and operations](#structural-seed-and-operations): folder, lingkungan, operasi
- [Contract index](#contract-index): kontrak lintas epic
- [Capability map](#capability-map): epic ke modul dan AD
- [Explicitly deferred decisions](#explicitly-deferred-decisions): yang sengaja ditunda
- [Open questions](#open-questions): yang belum terjawab

## Context and inherited invariants

**Status: disetujui maintainer pada 28 Desember 2026.** Belum ada kode Blood, belum ada validasi teknis yang dijalankan, dan belum ada pengujian Windows. Dokumen ini menetapkan apa yang harus sama di semua epic. Rincian satu epic menunggu Epic Technical Design.

Sumber kebenaran produk: [initiative](../initiative-native-blood.md), [PRD](../prd-native-blood/prd-native-blood.md) dan empat lampirannya. Arsitektur ini tidak mengubah satu ID, scope atau keputusan pun di sana.

| Dokumen pendamping | Baca bila Anda mengerjakan |
|---|---|
| [Dokumen dan format](document-and-format.md) | Model native, `.nala`, simpan, pemulihan, adapter |
| [Runtime dan editor](runtime-and-editor.md) | Proses, thread, transaksi, undo, pratinjau, pembatalan, 12 skenario |
| [Grafis dan teks](graphics-and-type.md) | Scene, raster, shader, GPU, tipografi, ekspor |
| [Skrip, agen dan MCP](script-agent-mcp.md) | VM JavaScript, agen, MCP, browser, audit |
| [Keamanan dan platform](security-and-platform.md) | Rahasia, izin, UI native, FFI, build, paket |
| [Mutu dan validasi](quality-and-validation.md) | Performa, pengujian, TV-1 sampai TV-20 |
| [Traceability](traceability.md) | Pemetaan requirement, invariant, OKR, risiko |
| [Register keputusan](decision-register.md) | Alasan, alternatif dan risiko lengkap tiap AD |
| [Keputusan terbuka dan handoff](open-decisions-and-handoff.md) | Pertanyaan untuk maintainer, serah terima per peran |

### Istilah yang dipakai di seluruh dokumen

| Istilah | Arti |
|---|---|
| **Kelas P, B, T** | Dari PRD: parity, baru dan wajib, bertahap setelah cutover |
| **Band** | Tingkat pencapaian OKR: Passable, Good, Excellent |
| **Trap** | Penghentian mendadak oleh Blood saat aturan runtime dilanggar, misalnya indeks di luar batas |
| **Lease** | Izin tunggal bagi satu skrip untuk mengusulkan perubahan. Selama berlaku, edit lain menunggu |
| **Epoch** | Nomor dokumen yang sedang terbuka. Naik setiap kali dokumen diganti |
| **Ledger** | Catatan siapa menulis apa, dipakai untuk mengembalikan satu giliran agen |
| **WARP, lavapipe** | GPU tiruan yang berjalan di CPU, milik Windows dan Mesa |
| **Golden** | Hasil acuan tersimpan yang dibandingkan oleh tes |

### Penggerak arsitektur

Lima hal ini paling banyak menentukan bentuk sistem. Sisanya mengikuti.

| Penggerak | Asal | Akibat |
|---|---|---|
| Dokumen lama harus kembali persis, dokumen baru harus bisa lebih kaya | OKR-1, INV-6, DOC-8, DOC-15 sampai DOC-18 | Model native yang lossless (AD-4) |
| **Trap Blood menghentikan seluruh proses.** Tidak ada pemulihan per thread di executable | `std/sys/thread.blood` di Blood v0.0.25; APP-13, INV-15 | Pekerjaan berbahaya di proses lain (AD-1, AD-2) |
| Pengguna dan agen mengedit bersamaan, edit pengguna menang | INV-9, INV-16, EDT-6, EDT-8, AGT-39 | Satu penulis, transaksi berisi operasi (AD-5 sampai AD-7) |
| Piksel kanvas sama dengan ekspor dan dengan golden | OKR-3, GFX-25, QLT-15 | Satu scene, raster CPU deterministik (AD-17, AD-18) |
| Rahasia tidak boleh lewat TLS Blood | INV-11, `AGENTS.md` | Klien HTTP milik OS (AD-26) |

### Batas angka yang diwarisi

| OKR | Passable, lantai cutover | Good | AD yang menanggung |
|---|---|---|---|
| Integritas dokumen (OKR-1) | 100% korpus repository | Ditambah korpus maintainer | AD-4, AD-12, AD-14 |
| Cakupan parity (OKR-2) | 100% dengan ≤ 5 pengecualian | 100% | AD-32 |
| Kesetaraan visual (OKR-3) | 100% golden | Ditambah 99% frame korpus | AD-17, AD-18, AD-21 |
| Mutu agen (OKR-4) | 8 dari 8 selesai | 6 dari 8 setara atau lebih baik | AD-22 sampai AD-24 |
| Latensi interaksi (OKR-5) | ≤ 1,10× Go | ≤ 1,00× | AD-5, AD-18, AD-19 |
| Dokumen besar (OKR-6) | ≤ 1,10× Go | ≤ 1,00× | AD-4, AD-6, AD-19 |
| Pekerjaan hilang saat crash (OKR-7) | ≤ 60 detik | ≤ 10 detik | AD-14 |
| Kemandirian (OKR-8) | 0 komponen Go, sisanya tercatat | 0 komponen asing untuk logika produk | AD-3, AD-18, AD-20 sampai AD-22, AD-30 |
| Impor `.fig` (OKR-9) | ≥ 80%, 100% perbedaan dilaporkan | ≥ 95% | AD-16 |

Tidak ada angka Go yang sudah diukur. OKR-5 dan OKR-6 tetap berstatus target sementara sampai TV-16.

### Keputusan maintainer yang mengikat

Sudah disetujui di PRD dan tidak dibuka lagi: cutover butuh parity dan kelas B (OQ-1); host jendela C atau Objective-C diterima sebagai batas OS yang tercatat (OQ-2); band OKR sementara (OQ-3); Windows menahan cutover dan macOS minimum 15 (OQ-4); `.fig` bertahap, ekspornya di luar scope (OQ-5); simpan pertama 2.19 bertanya sekali (OQ-6); ekstensi `.fig` boleh disebut (OQ-7); pratinjau berdampingan dengan folder data terpisah (OQ-8); satu rilis stabil aplikasi Go sebagai target rollback (OQ-18).

### Invariant

Sembilan belas invariant PRD (INV-1 sampai INV-19) berlaku untuk semua epic. AD yang menegakkan masing-masing ada di [traceability](traceability.md#invariant-ke-keputusan).

## Coupling radar

Catatan "Saved for this epic" di PRD disapu untuk pola yang menyentuh lebih dari satu epic.

| Sinyal | Epic yang tersentuh | Diputus di |
|---|---|---|
| Model yang menampung halaman, varian, rich text dan field asing sejak E01 | E01, E02, E06, E07, E10, E14, E15 | AD-4, AD-8, AD-9 |
| Urutan edit pengguna, skrip, Stop dan hasil terlambat | E01, E02, E03, E07, E08 | AD-5, AD-6, AD-7, AD-10, AD-11 |
| "Perubahan dokumen melalui agent harus mempunyai mekanisme rollback yang aman" (E08) dan rollback penjaga mutu (E09) | E08, E09 | AD-24, dengan data yang dicatat sejak E02 |
| "Atomic save", "Crash recovery" (E03) dan bentuk container (E14) | E03, E14, E16 | AD-12, AD-14: codec container dibangun di E03 |
| "Font embedding" (E04) dan ekspor (E12) | E04, E12, E14 | AD-21 |
| "Device loss", "Tiled rendering" (E05) dan kanvas (E01) | E01, E05, E12 | AD-18 sampai AD-20 |
| Mode non-strict (E07) | E07, E08, E10 | AD-22 |
| Rahasia (E18), yang juga dipakai penilaian layar (E09) | E08, E09, E18 | AD-26 |
| Unduhan tanpa rahasia: gambar, font, ikon, placeholder | E01, E04, E05, E07 | AD-26: port yang sama, dibangun mulai E01 |
| Claude Code CLI menjangkau kanvas lewat MCP | E08, E10 | AD-25: inti server di E08 |
| "Importer harus memperlakukan file eksternal sebagai input tidak tepercaya" (E17) | E03, E15, E17 | AD-2, AD-16 |

**Ketergantungan yang belum terlihat di peta epic.** E01 harus menampilkan fixture repository, tetapi teks, gradient, ikon, komponen dan variabel dimiliki E04 sampai E06. Selain itu, empat komponen lain dibutuhkan lebih awal dari epic pemiliknya. Pemindahan keenamnya dan kriteria E01 yang dibatasi disetujui maintainer di [OQ-28](open-decisions-and-handoff.md#oq-28--kriteria-selesai-e01-dan-urutan-antar-epic).

## Design paradigm and boundaries

**Paradigma: modular monolith dengan satu penulis dokumen, ditambah satu peran proses pekerja untuk pekerjaan yang boleh mati.**

Modular monolith dipilih karena UI, editor, layout dan agen berbagi satu dokumen dengan batas latensi per frame. Pemisahan proses hanya dipakai di tempat Blood memaksanya: sebuah trap, misalnya indeks di luar batas di parser, mematikan seluruh proses. Aplikasi Go memulihkan panic per goroutine, jadi menyalin susunannya akan membuat versi Blood lebih rapuh.

### Prinsip dan wujudnya

| Prinsip yang diminta | Wujud di arsitektur ini |
|---|---|
| Native-first, Blood-first | FFI hanya di `platform.*`; komponen asing harus terdaftar (AD-3, AD-30) |
| Kepemilikan, umur sumber daya dan pembatalan yang eksplisit | Satu pemilik per state, pesan memindahkan nilai, pohon scope (AD-5, AD-11) |
| Transisi state deterministik | Editor dan hub memproses satu kejadian pada satu waktu (AD-5, AD-23) |
| Model bebas format, arah dependensi jelas, coupling minimal | Lapisan yang diperiksa mesin; adapter murni (AD-3, AD-16) |
| Integritas data, pemulihan aman, kompatibel mundur | Model lossless, satu jalur simpan, salinan pemulihan (AD-4, AD-13, AD-14) |
| Aman sejak rancangan, hak minimum | `worker` tanpa rahasia, larangan TLS Blood dari graf dependensi (AD-1, AD-26) |
| Implementasi dapat diganti, batas dapat diuji | Port untuk VM, GPU, jaringan dan kredensial, dengan pengganti di tes (AD-20, AD-22, AD-26) |
| Kegagalan terlihat, menurun dengan wajar | Laporan kehilangan, pesan bersebab, kanvas tetap tampil tanpa GPU (AD-16, AD-18, AD-33) |
| Performa dapat diperkirakan | Biaya edit sebanding perubahan; titik ukur di produk (AD-6, AD-33) |
| Penyuntingan offline | Tidak ada langkah inti yang memerlukan jaringan (QLT-23) |

### Konteks sistem dan proses

```mermaid
flowchart LR
    subgraph APP["Proses app: memegang dokumen"]
        UI["UI thread<br/>input, proyeksi, tampilan"]
        ED["Editor<br/>satu-satunya penulis dokumen"]
        RD["Renderer<br/>scene, ubin, cache"]
        AH["Agent hub"]
        MS["MCP server"]
        ST["Penulis berkas"]
    end
    subgraph WK["Proses worker: boleh dihentikan paksa"]
        JS["VM JavaScript"]
        IM["Parser impor dan decode"]
        SH["Shader dan GPU"]
        RS["Raster, mulai E03"]
    end
    UI -- perintah --> ED
    ED -- proyeksi --> UI
    ED -- perubahan scene --> RD
    RD -- frame bercap revisi --> UI
    UI -- kamera --> RD
    AH -- transaksi --> ED
    MS -- alat --> ED
    ED -- salinan dokumen --> JS
    JS -- daftar operasi --> ED
    ED -- byte berkas --> IM
    IM -- draf dan laporan kehilangan --> ED
    RD <--> SH
    RD <--> RS
    ED -- snapshot --> ST
    ST --- FS[(Berkas pengguna dan folder data)]
    AH --- OSH["Klien HTTP dan kredensial OS"]
    OSH --- PV["Provider model, TypeSafe"]
    AH --- CC["Claude Code CLI"]
    AH --- BR["Browser terpasang"]
    KL["Klien MCP"] --- MS
    UI --- HOST["Host jendela, IME, aksesibilitas"]
```

*Hanya Editor yang menulis dokumen. Semua yang lain menerima salinan, proyeksi atau pesan.*

### Lapisan dan arah dependensi

```mermaid
flowchart TD
    L6["6 Aplikasi: app, cli, tools"] --> L5["5 Batas OS: platform.*"]
    L6 --> L4["4 Layanan: runtime, agent, mcp, browser, quality"]
    L4 --> L3["3 Engine: editor, raster, shade, codec, script, formats.*, export.*"]
    L3 --> L2["2 Turunan: resolve, type, layout, scene"]
    L2 --> L1["1 Model: doc"]
    L1 --> L0["0 Dasar: base, ports"]
    L5 -- "mengisi antarmuka di ports" --> L0
```

*Panah berarti "boleh bergantung pada". Lapisan 4 tidak mengenal lapisan 5; keduanya bertemu di `ports` dan dirangkai di lapisan 6.*

**Sisi yang diizinkan.** Sebuah package boleh bergantung pada lapisan mana pun di bawahnya, kecuali lapisan 5, yang hanya dikenal lapisan 6. Di dalam lapisan yang sama hanya sisi ini yang boleh:

| Dari | Ke |
|---|---|
| `layout` | `resolve`, `type` |
| `scene` | `resolve`, `layout`, `type` |
| `editor` | `formats.clipboard` |
| `formats.pen`, `formats.nala`, `formats.clipboard` | `formats.legacy` |
| `export.*` | `raster`, `codec` |
| `agent` | `runtime`, `quality` |
| `mcp` | `runtime`, `agent`, `browser` |
| `quality`, `browser` | `runtime` |

Menambah sisi berarti mengubah tabel ini dalam PR yang sama.

| Package | Tanggung jawab | Tidak boleh |
|---|---|---|
| `base` | Geometri, warna, matematika deterministik, codec JSON, tipe error, laporan kehilangan | Mengenal dokumen |
| `ports` | Deklarasi `service` untuk OS: HTTP aman, kredensial, GPU, font sistem, layanan desktop, proses | Memuat implementasi |
| `doc` | Model native, operasi, transaksi, validasi, snapshot | Mengenal format berkas, UI, waktu, disk |
| `resolve`, `layout` | Komponen, variabel, override; kotak hasil layout | Menulis dokumen |
| `type` | Font, shaping, bidi, baris, outline, sesi edit teks | Memakai mesin teks UI |
| `scene`, `raster` | Daftar gambar bertipe; piksel | Membaca dokumen |
| `shade` | Terjemahan shader, uniform, kunci cache | Memanggil GPU langsung |
| `editor` | Perintah, gestur, snap, riwayat, seleksi | Menggambar UI |
| `script` | Host functions, VM di balik port, perbaikan skrip | Akses berkas, jaringan, proses |
| `formats.*`, `export.*` | Codec 2.19, `.pen`, `.nala`; impor; ekspor | Dirujuk oleh `doc` |
| `runtime` | Editor, Renderer, pekerja, simpan, pemulihan, pengaturan | Memuat aturan desain |
| `agent`, `mcp`, `browser`, `quality` | Agen, protokol, web, audit | Mengubah dokumen di luar Editor |
| `platform.*` | Satu-satunya tempat FFI | Memuat logika produk |
| `app`, `cli`, `tools.*` | Perakitan, UI, perintah | Memegang state dokumen |

### Pemilik state

Setiap state punya satu pemilik. Tabel lengkapnya ada di [dokumen dan format](document-and-format.md#pemilik-state).

| State | Pemilik | Ikut berkas dokumen |
|---|---|---|
| Dokumen, riwayat, halaman aktif, seleksi, pratinjau, draf teks di kanvas, indeks geometri | Editor | Hanya dokumen |
| Kamera, fokus, panel terbuka | UI | Tidak |
| Scene, ubin, cache piksel | Renderer | Tidak |
| Percakapan, giliran, izin, antrean | Agent hub | Tidak |
| Pengaturan dan dokumen terbaru | Layanan pengaturan | Tidak |
| Salinan pemulihan | Penulis berkas | Tidak |
| Rahasia | Penyimpanan OS | Tidak pernah |

## AI and probabilistic boundaries

Model AI mengusulkan. Kode deterministik yang memutuskan dan menerapkan.

| Langkah | Sifat | Pengaman |
|---|---|---|
| Isi balasan, skrip, pilihan tool | Probabilistik | Tidak ada efek sampai diterapkan Editor sebagai transaksi |
| Panggilan terpotong atau JSON rusak | Probabilistik | Dikembalikan ke model sebagai error, tidak dijalankan (AGT-11) |
| Edit dokumen, ID, layout, undo, simpan, ekspor | Deterministik | Validasi model, transaksi utuh (AD-6) |
| Izin tool, batas container agen anak, folder berkas | Deterministik | Diperiksa di kode, tidak pernah hanya di teks prompt (AGT-14, AGT-30, EXP-15) |
| Teks web, isi dokumen, isi skill | Tidak tepercaya | Ditandai sebagai data dan dipisah dari instruksi pengguna (SEC-16, BRW-7) |
| Skor TypeSafe | Probabilistik | Hasil usang dibuang; penurunan skor memicu pengembalian layar, edit pengguna tetap (DQA-6, DQA-7) |

- **Model dipilih lewat konfigurasi.** ID model tidak ditulis di logika engine. Daftar bawaan adalah data yang dapat diganti.
- **Pemutus arus:** 80 giliran per run lewat API, enam desainer, lima agen anak, batas waktu skrip 30 detik, batas diam aliran 240 atau 420 detik, Stop di bawah 5 detik. PRD tidak meminta batas belanja harian; perkiraan biaya adalah kelas T (AGT-29).
- **Tanpa AI produk tetap berguna.** Membuka, mengedit, menyimpan dan mengekspor tidak memerlukan provider (QLT-23).
- **Gerbang mutu:** perubahan panduan agen diukur dengan `design-eval` sebelum dan sesudahnya (`AGENTS.md`). Kandidat cutover wajib memenuhi OKR-4.

Rincian ada di [skrip, agen dan MCP](script-agent-mcp.md).

## Invariants and decisions

**Arti status.** *Approved*: pilihannya disetujui maintainer pada 28 Desember 2026. Validasi yang disebut menguji pelaksanaannya, dan belum satu pun dijalankan. *Provisional*: arahnya disetujui, tetapi hasil ukur atau uji dapat mengubahnya. *Pending validation*: arahnya disetujui, tetapi belum boleh dikunci sebelum TV yang disebut lulus. Status naik menjadi *Approved* hanya dengan bukti TV dan persetujuan maintainer. Alternatif yang ditolak dan alasan lengkap ada di [register keputusan](decision-register.md).

### AD-1 — Satu aplikasi modular, dua peran proses

- **Status:** Provisional (TV-17)
- **Binds:** all
- **Prevents:** Satu epic membuat layanan terpisah sementara epic lain menaruh pekerjaan berbahaya di proses yang memegang dokumen.
- **Rule:** Produk berjalan sebagai proses `app` dan proses `worker` dari binary Blood yang sama. Proses `app` memegang dokumen. Proses `worker` tidak pernah memegang dokumen hidup, tidak memegang rahasia, dan boleh dihentikan paksa kapan saja. Peran proses ketiga memerlukan AD baru.
- **Why:** Trap menghentikan seluruh proses di executable Blood 0.0.25.

### AD-2 — Kelas isolasi pekerjaan

- **Status:** Provisional (TV-16, TV-17)
- **Binds:** E01, E03, E05, E07, E12, E15, E17
- **Prevents:** Dua epic memberi jaminan isolasi yang berbeda untuk pekerjaan yang sama berbahayanya.
- **Rule:** Skrip, impor data luar dan eksekusi shader berjalan di `worker` sejak epic pertamanya. Raster dan dekode gambar memakai kontrak pesan yang sama sejak E01, berjalan di `app` selama E01 dan E02, dan pindah ke `worker` sebelum E03 selesai. Codec dokumen milik sendiri, pembaca font dan layout tetap di `app`. Bila pengukuran menolak pemindahan raster, APP-13 memerlukan pengecualian tertulis dari maintainer.
- **Why:** APP-13 meminta kegagalan render, impor dan skrip tidak menutup dokumen. Sisa risiko di `app` ditanggung fuzzing dan salinan pemulihan (AD-14), dan diterima maintainer di OQ-21.

### AD-3 — Arah dependensi ditegakkan manifest

- **Status:** Approved
- **Binds:** all
- **Prevents:** Document engine mulai bergantung pada format atau UI tanpa terlihat, dan FFI menyebar.
- **Rule:** Setiap package menyatakan `caps`. Lapisan 0 sampai 3 memakai `caps: []` dan tanpa `ffi`. Hanya `platform.*` boleh memuat `ffi`. Dependensi hanya mengikuti [sisi yang diizinkan](#lapisan-dan-arah-dependensi). Pemeriksa dependensi milik repository menggagalkan build pada siklus, sisi di luar daftar itu, `caps` yang tidak ditulis, atau `doc` yang mencapai `formats.*`.
- **Why:** `caps` yang tidak ditulis berarti semua akses diizinkan, dan `blood check` tidak ditemukan memeriksa siklus.

### AD-4 — Model native: rekaman node lossless di arena

- **Status:** Approved; bentuk angka dan urutan kunci menunggu TV-18
- **Binds:** E01, E02, E06, E07, E10, E14, E15
- **Prevents:** E01 meniru pohon JSON lama lalu dibongkar di E14.
- **Rule:** Dokumen adalah satu nilai milik `doc`: halaman berurutan, arena node dengan kunci bergenerasi, dan indeks ID ke kunci. Setiap node menyimpan properti sebagai daftar berurutan `kunci → nilai` yang mempertahankan urutan, ejaan angka dan properti asing. Hubungan (induk, anak, komponen, override, rentang teks, style) disimpan sebagai data terstruktur, bukan sebagai teks JSON. Kunci arena tidak pernah keluar dari proses.
- **Why:** Bentuk ini lossless untuk 2.19, menampung fitur native, dan membuat biaya edit sebanding dengan perubahannya. Alternatif pohon immutable juga bisa, tetapi mahal ditulis dengan kepemilikan Blood.

### AD-5 — Satu penulis dokumen

- **Status:** Provisional (TV-17)
- **Binds:** all
- **Prevents:** Dua jalur mengubah dokumen dengan urutan kunci berbeda.
- **Rule:** Hanya Editor yang mengubah dokumen, riwayat, halaman aktif, seleksi, draf teks dan pratinjau. Pemanggil mengirim pesan. Pengiriman oleh UI, Editor, Renderer dan hub tidak pernah memblokir. Setiap perintah membawa ID sasaran dan epoch-nya. Stop dan hasil pekerjaan memiliki jalur tersendiri. State dokumen tidak pernah dibagikan lewat `Mutex`.
- **Why:** Menghapus kelas kebuntuan yang dihindari kode Go dengan disiplin dua kunci.

### AD-6 — Perubahan adalah transaksi berisi operasi

- **Status:** Approved
- **Binds:** E02, E03, E06, E07, E08, E09, E13, E14, E17
- **Prevents:** Sebagian epic mencatat undo sebagai salinan dokumen, sebagian sebagai patch, sehingga atribusi dan pengembalian giliran tidak mungkin.
- **Rule:** Setiap perubahan adalah transaksi `{id, asal, giliran, label, operasi, kebalikan}`. Operasi yang gagal membatalkan seluruh transaksi lewat kebalikannya. Riwayat hanya disesuaikan oleh dua fungsi bersama: commit asing di tengah gestur dicatat seolah terjadi sebelum gestur itu, dan perubahan sistem berlaku seolah selalu ada sejak node-nya dibuat.
- **Why:** Go menyalin seluruh akar dokumen pada setiap edit (`engine/history.go (Edit)`), yang tumbuh dengan ukuran dokumen.

### AD-7 — Skrip dan impor bekerja pada salinan

- **Status:** Provisional (TV-3, TV-17)
- **Binds:** E07, E08, E10, E15, E17
- **Prevents:** Skrip yang gagal, macet atau dihentikan meninggalkan dokumen setengah berubah.
- **Rule:** Skrip menerima salinan dokumen beserta daftar font dan aset, lalu mengembalikan daftar operasi dan laporannya. Editor menerapkannya sebagai satu transaksi hanya bila lease skrip masih berlaku. Selama lease berlaku, mutasi dokumen lain menunggu dalam antrean terbatas, dan Save berurutan dengan edit yang mendahuluinya. Edit tertahan dihitung sebagai belum tersimpan dan ikut salinan pemulihan. Stop mencabut lease seketika.
- **Why:** Rollback menjadi "tidak menerapkan", bukan "memulihkan".

### AD-8 — Arti API lama pada dokumen berhalaman banyak

- **Status:** Approved; menyentuh kontrak skrip dan MCP
- **Binds:** E07, E08, E10, E13, E14
- **Prevents:** Skrip dan klien lama mengenai halaman yang salah.
- **Rule:** `document` berarti halaman kerja pemanggil. Halaman aktif dimiliki Editor. Halaman kerja diambil darinya dan dikunci saat giliran agen atau panggilan dimulai. ID node unik di seluruh dokumen, sehingga alamat dengan ID berlaku lintas halaman. Keluaran `get_editor_state` dan `Get` tidak berubah satu byte pun untuk dokumen berhalaman satu tanpa rich text. Kemampuan baru hanya menambah kunci atau argumen opsional.
- **Why:** INV-8 dan MCP-13.

### AD-9 — Rich text sebagai rentang di atas gaya dasar

- **Status:** Approved
- **Binds:** E04, E07, E12, E14, E15
- **Prevents:** Teks bergaya campuran punya dua bentuk, satu untuk skrip dan satu untuk editor.
- **Rule:** Node text memiliki gaya dasar pada propertinya dan daftar rentang yang hanya menyimpan perbedaan. `content` selalu berupa teks polos. Menulis properti gaya lewat API lama berlaku untuk seluruh node dan menghapus properti itu dari semua rentang. Mengganti `content` dengan teks berbeda menghapus rentang dan melaporkannya; `content` yang sama tidak mengubah apa pun. `runs` hasil `Get` diterima kembali oleh `Insert` dan `Replace`.
- **Why:** Dokumen tanpa rich text tetap identik dengan 2.19.

### AD-10 — Identitas dan generasi pada setiap pesan

- **Status:** Approved
- **Binds:** all
- **Prevents:** Hasil dari dokumen, giliran atau frame lama masuk ke state baru.
- **Rule:** Setiap pekerjaan latar membawa tiket `{epoch dokumen, revisi, giliran, generasi pembatalan}`. Penerima membuang hasil yang tiketnya tidak lagi berlaku. Setiap transaksi dan event membawa asal dan ID gilirannya sejak E02. Revisi isi dan generasi gambar adalah dua angka terpisah.
- **Why:** Riwayat dan event Go tidak mencatat giliran, sehingga AGT-39 tidak dapat dibangun di atasnya.

### AD-11 — Satu pohon pembatalan

- **Status:** Provisional (TV-8, TV-17)
- **Binds:** E07, E08, E11, E12, E15, E18
- **Prevents:** Stop menghentikan aliran tetapi meninggalkan unduhan, proses anak atau pena.
- **Rule:** Setiap pekerjaan berjalan di bawah scope giliran atau scope dokumen. Membatalkan scope menghentikan jaringan, `worker`, proses anak beserta turunannya, dan antrean di bawahnya. Setiap operasi yang memblokir memiliki batas waktu. Pekerjaan yang tidak berhenti dalam 5 detik dihentikan paksa.
- **Why:** Di Go, Stop tidak mencapai pengambilan web, penantian aset dan skrip klien luar.

### AD-12 — `.nala` native adalah paket ZIP berprofil ketat

- **Status:** Pending validation (TV-10)
- **Binds:** E03, E14, E15, E16
- **Prevents:** E03 menulis salinan pemulihan dalam bentuk yang dibuang E14.
- **Rule:** Berkas native adalah ZIP dengan entri `mimetype` pertama, satu manifest, satu berkas data per halaman dan aset bernama hash. Pembaca dan penulisnya milik Nalarupa, berbasis aliran, dan tidak memakai `pkg/zip`. Codec ini dibangun di E03 untuk salinan pemulihan. Schema pengguna dibekukan di E14.
- **Why:** `pkg/zip` menyalin seluruh isi ke memori, dengan batas bawaan 64 MiB per entri, sedangkan TV-10 meminta aset 500 MB.

### AD-13 — Tiga versi terpisah dan daftar fitur wajib

- **Status:** Approved
- **Binds:** E03, E14, E15
- **Prevents:** Perubahan kemasan dan perubahan schema tercampur, atau versi berkas diturunkan diam-diam.
- **Rule:** Manifest mencatat versi container, versi schema dan daftar fitur wajib. Schema lebih baru tanpa fitur wajib asing dibuka dan disimpan dengan versi serta field asingnya. Fitur wajib asing membuat berkas hanya-baca. Versi JSON di atas 2.19 selalu hanya-baca.
- **Why:** NLA-6 sampai NLA-8.

### AD-14 — Satu jalur simpan, salinan pemulihan maksimal 10 detik

- **Status:** Pending validation (TV-10)
- **Binds:** E03, E07, E08, E12, E14, E16
- **Prevents:** Beberapa epic menulis berkas dengan jaminan yang berbeda.
- **Rule:** Semua penulisan berkas pengguna, pengaturan, sesi dan ekspor melewati satu modul: berkas sementara di sebelah tujuan, sinkron ke disk, ganti nama, sinkron folder. Selama ada pekerjaan yang belum tersimpan, termasuk draf teks dan edit tertahan, salinan pemulihan ditulis 2 detik setelah perubahan terakhir dan paling lambat setiap 10 detik.
- **Why:** Beberapa fungsi tulis atomik di pustaka Blood berbeda jaminan; dua di antaranya bernama `write_atomic` tetapi hanya satu yang memanggil fsync. Jadwal ini menyasar band Good OKR-7.

### AD-15 — Rujukan aset lewat tabel, bukan menulis ulang riwayat

- **Status:** Approved
- **Binds:** E03, E07, E08, E12, E14, E17
- **Prevents:** Unduhan selesai atau Save As harus mengubah setiap langkah undo.
- **Rule:** Nilai aset di dokumen adalah rujukan. Isi, lokasi dan status unduhan berada di tabel aset. Aset yang selesai diunduh memperbarui tabel. Jalur relatif menyimpan folder asalnya dan ditulis ulang hanya saat serialisasi.
- **Why:** Go mengganti nilai di setiap patch (`ResolvePending`) atau membangun ulang tumpukan riwayat (`ApplyGenerated`, `relocateHistory`).

### AD-16 — Adapter format sebagai konverter murni

- **Status:** Approved
- **Binds:** E01, E03, E12, E14, E15, E17
- **Prevents:** Format baru mengubah document engine, atau kehilangan data tidak dilaporkan.
- **Rule:** Adapter menerima byte dan batas, lalu mengembalikan draf dokumen, aset dan laporan kehilangan. Adapter tidak menulis berkas dan tidak menyentuh dokumen terbuka. Pengenalan format memakai isi lebih dulu, lalu ekstensi. Daftar adapter dirakit saat kompilasi di `app` dan `cli`.
- **Why:** Blood 0.0.25 tidak memiliki dynamic dispatch, dan INV-4 melarang engine mengenal format.

### AD-17 — Satu scene untuk kanvas dan semua ekspor

- **Status:** Approved; kesetaraan dibuktikan TV-4
- **Binds:** E01, E02, E04, E05, E12, E13
- **Prevents:** Kanvas, PNG, PDF dan SVG menggambar dari penafsiran dokumen yang berbeda.
- **Rule:** Dokumen diubah menjadi pohon hasil resolusi, lalu layout, lalu scene bertipe. Raster, SVG, PDF dan pratinjau membaca scene yang sama. HTML membaca hasil layout yang sama. Teks SVG hanya dibuat untuk ekspor SVG dan hanya diurai untuk gambar SVG impor.
- **Why:** Go menulis SVG lalu mengurainya kembali pada setiap layer yang berubah.

### AD-18 — Raster dokumen di CPU dengan kode Blood

- **Status:** Provisional (TV-4, TV-16)
- **Binds:** E01, E02, E05, E12
- **Prevents:** Sebagian efek pindah ke GPU dan ekspor tidak lagi sama dengan kanvas.
- **Rule:** Vektor, teks, komposit, clip, blend dan filter dirasterisasi oleh `raster` di CPU. GPU hanya menjalankan shader dokumen dan menampilkan ubin. Hasil raster tidak bergantung pada cara gambar dipotong menjadi ubin. Pemindahan pekerjaan lain ke GPU memerlukan AD baru dengan bukti TV-16.
- **Why:** Golden mengunci perilaku raster CPU, dan jalur yang sama melayani CLI, mesin tanpa GPU dan perangkat yang hilang.

### AD-19 — Kanvas berubin dengan cap revisi

- **Status:** Pending validation (TV-1, TV-2, TV-16)
- **Binds:** E01, E02, E05, E08, E13
- **Prevents:** Frame dokumen lama tampil, atau seluruh kanvas diunggah ulang untuk satu perubahan.
- **Rule:** Renderer menghasilkan ubin pada grid tetap di ruang zoom dokumen. Setiap ubin membawa epoch, halaman, generasi gambar dan zoom. Generasi gambar naik saat apa pun yang terlihat berubah, bukan hanya isi. UI menggeser ubin saat pan tanpa raster ulang. Overlay dikirim bersama scene dan kembali bersama ubin generasi yang sama.
- **Why:** Host UI Windows membuat tekstur baru dan menunggu GPU dua kali pada setiap unggahan gambar.

### AD-20 — Shader diterjemahkan di Blood, dijalankan di worker

- **Status:** Pending validation (TV-5)
- **Binds:** E05, E12
- **Prevents:** Shader memblokir layout dan kunci dokumen, atau driver yang gagal menutup aplikasi.
- **Rule:** `shade` menulis ulang GLSL dokumen dan menghasilkan bahasa shader backend. `worker` mengompilasi, menggambar dan membaca balik piksel. Hasilnya adalah gambar ber-cache yang masuk ke scene secara asinkron. Perangkat hilang ditangani dengan memulai ulang `worker`.
- **Why:** Di Go, shader digambar di dalam kunci engine dengan batas tunggu 20 detik per operasi.

### AD-21 — Satu hasil tata teks untuk ukur, gambar, edit dan PDF

- **Status:** Pending validation (TV-6, TV-7)
- **Binds:** E01, E04, E08, E12, E14
- **Prevents:** Lebar ukur berbeda dari lebar gambar, dan rich text harus membongkar tiga jalur.
- **Rule:** `type` menghasilkan satu `TextLayout` per node text, berisi run, glyph, posisi, baris dan offset sumber. Layout, raster, PDF, edit di kanvas dan `Get` di skrip membaca objek itu. Mesin teks host UI tidak pernah dipakai untuk isi dokumen.
- **Why:** Go melakukan shaping dua kali dengan aturan berbeda, dan mesin teks host UI di Windows hanya menyusun teks kiri ke kanan.

### AD-22 — VM JavaScript di balik satu port, dipilih oleh bukti

- **Status:** Pending validation (TV-3)
- **Binds:** E07, E08, E10, E12
- **Prevents:** Host functions dan laporan skrip menyatu dengan satu VM yang mungkin diganti.
- **Rule:** `script` berbicara dengan VM hanya lewat port `JsEngine`: buat dengan batas, jalankan potongan bernama, selesaikan antrean Promise, laporkan rejection, batalkan, dan baca error dengan nomor baris. Prelude, global per agen, pemotong pernyataan, perbaikan skrip dan peringatan berada di luar VM. VM dipilih setelah TV-3 lulus dan lisensinya jelas.
- **Why:** Kedua kandidat Blood menghasilkan `ReferenceError` untuk global implisit yang diajarkan panduan agen Nalarupa.

### AD-23 — Agen sebagai state machine deterministik

- **Status:** Approved
- **Binds:** E08, E09, E11, E18
- **Prevents:** Urutan event, Stop dan antrean bergantung pada kebetulan thread.
- **Rule:** Agent hub memiliki seluruh state percakapan. Ia memproses event satu per satu dan menghasilkan efek yang dijalankan di luar. Setiap event membawa nomor urut. UI yang tertinggal meminta ulang dari nomor terakhir. Aliran provider dinormalkan ke satu bentuk sebelum masuk hub.
- **Why:** Antrean event Go membuang 1.000 event tertua ketika penuh, termasuk tanda selesai.

### AD-24 — Giliran agen adalah satuan atribusi dan pengembalian

- **Status:** Provisional (TV-17)
- **Binds:** E02, E07, E08, E09, E10
- **Prevents:** Pengembalian giliran menghapus edit pengguna atau agen lain.
- **Rule:** Editor menyimpan ledger semua transaksi yang sedang berlaku beserta giliran asalnya. Mengembalikan sebuah giliran membuat setiap nilai kembali ke tulisan terakhir yang bukan milik giliran itu. Undo mengeluarkan transaksi dari ledger, redo memasukkannya lagi. Node buatan giliran yang memuat pekerjaan pihak lain dipertahankan dan didaftar sebagai konflik sebelum diterapkan. Pengembalian adalah transaksi biasa yang dapat di-undo.
- **Why:** AGT-39, AGT-40, DQA-7 dan INV-9 memakai satu mekanisme.

### AD-25 — MCP server minimal milik sendiri

- **Status:** Approved
- **Binds:** E08, E10, E11
- **Prevents:** Kontrak klien berubah mengikuti pustaka.
- **Rule:** `mcp` memuat server HTTP loopback dan dispatcher JSON-RPC sendiri yang dikunci oleh golden kontrak aplikasi Go. Intinya dibangun di E08, karena Claude Code CLI memakainya; E10 melengkapi klien luar. `pkg/mcp`, `pkg/jsonrpc` dan `pkg/http` tidak dipakai. Panggilan `approve` punya jalur sendiri supaya penantian pengguna tidak menghabiskan slot tool lain.
- **Why:** `pkg/mcp` menolak batch, dan `pkg/jsonrpc` menolak pesan yang hari ini diterima.

### AD-26 — Rahasia hanya lewat klien HTTP dan penyimpanan OS

- **Status:** Pending validation (TV-8, TV-9)
- **Binds:** E01, E04, E05, E07, E08, E09, E16, E18
- **Prevents:** Satu jalur jaringan membawa kunci lewat TLS Blood.
- **Rule:** Semua HTTPS keluar melewati port `SecureHttp`: WinHTTP di Windows, URLSession di macOS, libcurl sistem di Linux. Redirect mati untuk permintaan yang membawa kunci. Graf dependensi rilis tidak memuat `tls`, `tls.io` atau `http`. Kunci tersimpan di Credential Manager, Keychain atau Secret Service. Bila penyimpanan tidak tersedia atau terkunci, kunci hanya di memori.
- **Why:** INV-11 menjadi dapat diperiksa dari graf dependensi, bukan dari disiplin pemanggil.

### AD-27 — Browser eksternal dengan satu kebijakan jaringan

- **Status:** Pending validation (TV-14)
- **Binds:** E11
- **Prevents:** Jendela anotasi memiliki aturan jaringan yang lebih longgar dari pengambilan headless.
- **Rule:** Kedua mode memakai satu pengendali dan satu fungsi keputusan alamat, yang diperiksa pada navigasi, redirect, sumber daya dan alamat IP saat koneksi. Proses browser berada di bawah scope pembatalan dan dihentikan bersama turunannya.
- **Why:** BRW-3 dan BRW-8.

### AD-28 — UI adalah proyeksi

- **Status:** Approved
- **Binds:** E01, E02, E03, E08, E13, E14, E17
- **Prevents:** UI menyimpan salinan dokumen sendiri yang menyimpang.
- **Rule:** UI menerima proyeksi baca-saja bercap revisi dan mengirim perintah. Gestur kanvas dijalankan oleh state machine di `editor`, bukan di kode tampilan. Setiap kontrol interaktif dibuat lewat pembungkus yang mewajibkan nama, dan satu tes menelusuri pohon aksesibilitas setiap tampilan.
- **Why:** INV-12, INV-13, dan gestur menjadi dapat diputar ulang tanpa jendela.

### AD-29 — Host UI standar, kekurangan diisi di hulu atau lewat OS

- **Status:** Pending validation (TV-1, TV-2, TV-19)
- **Binds:** E01, E02, E03, E04, E13, E16
- **Prevents:** Setiap epic menambal host dengan caranya sendiri.
- **Rule:** Aplikasi memakai `ui.app.Runner` dengan loop milik sendiri. Kemampuan yang hilang diisi dengan urutan: kontribusi ke hulu, modul Blood di `platform.*` lewat ABI OS, lalu pengecualian tercatat. Repository tidak menulis C baru.
- **Why:** OQ-2 menerima host standar, dan `AGENTS.md` mewajibkan kode baru dalam Blood.

### AD-30 — Inventaris komponen asing memutus build

- **Status:** Approved
- **Binds:** E01, E04, E05, E07, E12, E16
- **Prevents:** Dependensi asing masuk lewat pembungkus tanpa persetujuan.
- **Rule:** Satu berkas inventaris mendaftar setiap komponen non-Blood per target sejak E01. Mulai E16, build rilis membandingkannya dengan manifest, lockfile, manifest IR dan hasil pemeriksaan binary, dan komponen yang tidak terdaftar menggagalkan build. Pengecualian NAT-13 memiliki pemilik dan tanggal tinjau.
- **Why:** Perkakas Blood saja tidak dapat mendaftar semua objek yang ditautkan.

### AD-31 — Keluaran numerik sama di setiap OS

- **Status:** Approved; dibuktikan TV-4
- **Binds:** E01, E02, E04, E05, E07, E12
- **Prevents:** Layout atau piksel berbeda karena CPU, pustaka matematika atau penggabungan operasi.
- **Rule:** Geometri dokumen memakai `f64`. Raster memakai `f32` dengan titik konversi yang ditetapkan. Fungsi trigonometri memakai port milik `base`. Penggabungan kali-tambah tidak dipakai. Jalur SIMD dan skalar menghasilkan bit yang sama.
- **Why:** QLT-26 dan LAY-9. `std.math` hanya menjanjikan ketelitian 1 ulp.

### AD-32 — Bukti parity hidup di luar pohon Go

- **Status:** Approved
- **Binds:** all
- **Prevents:** Acuan perilaku hilang ketika `app/` dan `core-go/` dihapus.
- **Rule:** Fixture dan golden dipindah ke `blood/testdata/reference/` dengan asal, hash dan commit. Celah acuan (teks, shader, jalur kanvas editor, PDF, performa) direkam dari aplikasi Go sebelum epic yang membutuhkannya. Setiap klaim memiliki catatan bukti dengan commit, OS dan konfigurasi. Status memakai tujuh nilai yang sama di semua laporan.
- **Why:** INV-14 dan INV-17.

### AD-33 — Diagnostik lokal, tanpa telemetri

- **Status:** Approved
- **Binds:** all
- **Prevents:** Rahasia atau isi dokumen bocor lewat log, dan OKR tidak dapat diukur.
- **Rule:** Trace, log dan laporan crash hanya ditulis ke folder data. Field log berasal dari daftar yang diizinkan. Penyamar rahasia berada di satu tempat sebelum tulisan apa pun. Setiap angka OKR berasal dari titik ukur yang sama di build biasa dan build benchmark.
- **Why:** QLT-24, SEC-7, APP-9, APP-10.

### AD-34 — Toolchain, dependensi dan paket terpatok

- **Status:** Provisional (TV-1, TV-15); baseline CPU dipilih setelah TV-16 (OQ-23)
- **Binds:** E01, E16
- **Prevents:** Build yang tidak dapat diulang atau rilis yang gagal dibuka di CPU lama.
- **Rule:** Workspace mematok toolchain `0.0.25`. Dependensi pihak ketiga dipatok ke commit dan hash. Rilis berisi satu binary aplikasi dan satu binary CLI per OS, tanpa kode Go. Mulai E16, build rilis dijalankan dua kali dan hasilnya dibandingkan. Panduan, templat dan ikon ditanam sebagai konstanta hasil generator.
- **Why:** Blood tidak menyediakan penanaman berkas, dan target x86-64 bawaannya membutuhkan AVX2.

## Consistency conventions

| Hal | Aturan |
|---|---|
| **Nama** | Istilah [PRD](../prd-native-blood/prd-native-blood.md#shared-nouns-and-seams) dan `GLOSSARY.md` dipakai apa adanya. Kode memakai padanan Inggris yang sama di semua package |
| **ID node** | Lima karakter alfanumerik seperti hari ini, unik se-dokumen. `/` hanya pemisah jalur instance |
| **Error yang diharapkan** | Lewat `fails` dengan tipe domain. Pesan menyebut perintah dan penyebab (APP-8) |
| **Trap** | Hanya untuk bug. Kode yang membaca data eksternal memakai akses yang mengembalikan `Option` dan aritmetika terperiksa |
| **Kunci tak tepercaya** | `SecureMap` atau `BTreeMap`, bukan `Map` |
| **Waktu** | Durasi memakai jam monotonik. Waktu tersimpan memakai RFC 3339 UTC |
| **Koordinat** | `f64` dalam unit dokumen. Konversi ke piksel hanya di Renderer dan UI |
| **Warna** | sRGB terkode. Blend di ruang terkode kecuali filter SVG impor meminta linear |
| **Alpha** | Premultiplied di `raster`. Straight di batas: UI, PNG, WebP, impor |
| **Pesan antar thread** | Nilai yang dipindah, bukan pinjaman. Setiap kanal punya kapasitas dan perilaku saat penuh yang tertulis |
| **Batas masukan** | Setiap parser menerima objek batas (ukuran, node, kedalaman, piksel) dan memeriksanya sebelum alokasi (SEC-19) |
| **Laporan kehilangan** | Satu tipe untuk impor, ekspor, simpan dan tempel: node, fitur, tindakan |
| **Log** | Tanpa isi dokumen, prompt, kunci atau URL penuh |
| **FFI** | Satu fungsi OS, satu deklarasi, di satu modul `platform.*`, dengan pemilik dan aturan memori tertulis (SEC-14) |
| **Perubahan kontrak** | Lewat PR yang mengubah kontrak dan tesnya dalam commit yang sama |

## Stack

Diperiksa 28 Desember 2026 terhadap tag dan commit yang disebut. "Kandidat" berarti belum boleh menjadi dependensi sebelum TV-nya lulus.

| Nama | Versi | Peran | Status |
|---|---|---|---|
| Blood | 0.0.25, rilis 27 Desember 2026, terbaru saat diperiksa | Bahasa, compiler, `std` | Dipatok oleh `AGENTS.md` |
| `ui`, `ui.app`, `ui.desktop` | Tag v0.0.25 | Host jendela dan UI. Memuat C atau Objective-C | Diterima OQ-2, TV-1 dan TV-2 |
| `verify` | Tag v0.0.25 | Model checking dan property test | Dipakai untuk tes |
| `image` | Tag v0.0.25 | Codec PNG, JPEG, WebP, GIF. Murni Blood | Kandidat, TV-12 |
| `std.compress`, `std.json` | 0.0.25 | DEFLATE; lexer JSON di balik codec `base` | Kandidat, TV-10 dan TV-18 |
| BloodJS | commit `b2d0fed`, tanpa berkas lisensi sampai `b817a5d` | VM JavaScript | Kandidat pertama, TV-3 dan lisensi |
| PsychoScript Blood | commit `aebf7d6`, MIT | VM JavaScript | Kandidat kedua, TV-3 |
| bnaga | 0.1.3, commit `b8861d3`, MIT | Compiler shader. Murni Blood | Kandidat, TV-5 |
| bgpu | 0.1.4, commit `b8861d3`, MIT | Akses GPU. Memuat FFI ke driver | Kandidat, TV-5 |
| bloodbuzz | commit `bf21431`, MIT | Shaping. Tanpa kode C, tetapi manifestnya menyatakan `ffi` untuk ekspor | Kandidat lewat fork, TV-6 |
| WinHTTP, URLSession, libcurl | Milik OS | HTTPS dengan rahasia | TV-8 |
| Credential Manager, Keychain, Secret Service | Milik OS | Penyimpanan rahasia | TV-9 |

**Ditolak untuk peran inti:** `pkg/zip`, `pkg/mcp`, `pkg/jsonrpc`, `pkg/http`, `pkg/tls`, `pkg/svg`, `pkg/pdf` dan blood-font-raster. Alasannya ada di [register keputusan](decision-register.md#kandidat-yang-ditolak).

## Structural seed and operations

```text
blood/
  workspace.blood        toolchain 0.0.25, anggota, grants
  base/  ports/  doc/                        lapisan 0 dan 1
  resolve/  type/  layout/  scene/           lapisan 2
  raster/  shade/  codec/  editor/  script/  lapisan 3
  formats/{legacy,pen,nala,clipboard,...}/   satu package per format
  export/{raster,svg,pdf,html}/
  runtime/  agent/  mcp/  browser/  quality/ lapisan 4
  platform/{windows,macos,linux}/            satu-satunya FFI
  app/  cli/  tools/                         lapisan 6
  assets/                panduan, templat, ikon, sumber generator
  testdata/reference/    fixture dan golden dengan asalnya
  parity/                catatan bukti dan inventaris komponen
```

```mermaid
erDiagram
    DOKUMEN ||--|{ HALAMAN : berisi
    HALAMAN ||--o{ NODE : berisi
    NODE ||--o{ NODE : induk
    NODE ||--o| RENTANG_TEKS : memiliki
    NODE ||--o| INSTANCE : dapat_berupa
    INSTANCE }o--|| KOMPONEN : memakai
    INSTANCE ||--o{ OVERRIDE : menyimpan
    KOMPONEN }o--o| SET_VARIAN : anggota
    NODE }o--o{ STYLE_BERSAMA : merujuk
    NODE }o--o{ VARIABEL : terikat
    VARIABEL ||--|{ NILAI_MODE : memiliki
    NODE }o--o{ ASET : merujuk
    DOKUMEN }o--o{ LIBRARY : memakai
    DOKUMEN ||--o{ TRANSAKSI : diubah_oleh
    TRANSAKSI }o--o| GILIRAN_AGEN : berasal_dari
```

*Entitas inti dan hubungannya. Field menunggu Epic Technical Design.*

| Lingkungan | Yang berjalan | Data |
|---|---|---|
| Pengembangan | Binary dev dengan otomasi jendela (PLT-7) | `NALARUPA_DATA` sementara |
| Pratinjau | Build rilis bernama berbeda (PLT-23) | Folder data terpisah |
| Rilis | Installer, portable, DMG, tarball | Folder data pengguna |
| CI, dimiliki E01 | Tes headless Linux dan Windows, pemeriksa dependensi, inventaris | Tanpa rahasia |
| PC maintainer | Uji Windows nyata dan TV-16 | Dijadwalkan maintainer |

- **Tidak ada server Nalarupa.** Tidak ada infrastruktur, SLO layanan atau biaya operasi. Biaya terukur hanya pemakaian provider milik pengguna.
- **Cadangan:** salinan asal saat migrasi (NLA-5), salinan pemulihan (AD-14), folder data lama yang tidak diubah (MIG-2).
- **Rollback:** rilis stabil aplikasi Go (OQ-18). Pemicunya ada di [PRD](../prd-native-blood/validation-and-cutover.md#pemicu-rollback).
- **Gerbang sebelum rilis:** parity, OKR, inventaris, fuzzing importer, uji penghentian paksa dan `design-eval`. Lihat [mutu dan validasi](quality-and-validation.md).

## Contract index

Kontrak ditulis oleh epic pemiliknya di folder Epic Technical Design. "Draf" berarti bentuknya sudah ditetapkan di dokumen pendamping, tetapi skemanya belum.

| ID | Kontrak | Status | Pemilik | Pemakai | Bentuk |
|---|---|---|---|---|---|
| CT-1 | Operasi dokumen dan transaksi | Draf | E01, dilengkapi E02 | Semua | [Runtime](runtime-and-editor.md#transaksi) |
| CT-2 | Perintah, kueri dan proyeksi Editor | Draf | E02 | E03, E06, E08, E10, E13, E14 | [Runtime](runtime-and-editor.md#pesan-dan-antrean) |
| CT-3 | Tiket dan identitas | Draf | E01 | Semua | [Runtime](runtime-and-editor.md#identitas-dan-generasi) |
| CT-4 | Protokol `worker` | Draf | E01, dipakai penuh E07 | E03, E05, E07, E15, E17 | [Runtime](runtime-and-editor.md#protokol-worker) |
| CT-5 | Container `.nala` | Draf | E03 | E14, E15, E16 | [Dokumen](document-and-format.md#container-nala) |
| CT-6 | Schema `.nala` native | Belum ada | E14 | E15, E16 | Spesifikasi terbit (NLA-3) |
| CT-7 | Adapter format dan laporan kehilangan | Draf | E01, dilengkapi E14 | E12, E15, E17 | [Dokumen](document-and-format.md#adapter-format) |
| CT-8 | Scene dan daftar gambar | Draf | E01 | E04, E05, E12, E13 | [Grafis](graphics-and-type.md#tahap-dan-kontrak) |
| CT-9 | Ubin dan frame | Draf | E01 | E02, E05, E08, E13 | [Grafis](graphics-and-type.md#ubin-zoom-dan-presentasi) |
| CT-10 | `TextLayout` dan sesi edit teks | Draf | E04, jalur minimal di E01 | E02, E08, E12, E14 | [Grafis](graphics-and-type.md#tipografi) |
| CT-11 | Port `JsEngine` | Draf | E07 | E08, E10, E12 | [Skrip](script-agent-mcp.md#port-jsengine) |
| CT-12 | Host functions dan laporan `execute` | Terkunci oleh golden Go | E07 | E08, E10 | `core-go/testdata/exec` |
| CT-13 | Event agen dan sesi | Draf | E08 | E09, E10, E18 | [Agen](script-agent-mcp.md#mesin-agen) |
| CT-14 | Ledger giliran | Draf | E02 mencatat, E08 memakai | E09 | [Agen](script-agent-mcp.md#mengembalikan-satu-giliran) |
| CT-15 | Kontrak MCP | Terkunci oleh PRD | E08 inti, E10 lengkap | E09, E11, klien luar | [PRD](../prd-native-blood/parity-matrix.md#kontrak-tool-mcp) |
| CT-16 | `SecureHttp` dan `SecretStore` | Draf | E01 tanpa kunci, E18 berkunci dan kredensial | E04, E05, E07, E08, E09, E16 | [Keamanan](security-and-platform.md#rahasia-dan-transport) |
| CT-17 | Catatan bukti parity | Draf | E01 | Semua | [Mutu](quality-and-validation.md#catatan-bukti) |
| CT-18 | Inventaris komponen asing | Draf | E01, gerbang di E16 | Semua | [Keamanan](security-and-platform.md#inventaris-komponen-asing) |

## Capability map

Berlaku untuk semua epic: AD-1, AD-3, AD-5, AD-10, AD-32, AD-33. Kolom di bawah hanya memuat AD yang menyebut epic itu.

| Epic | Modul utama | AD khusus | Kemampuan |
|---|---|---|---|
| E01 | `doc`, `formats.legacy`, `formats.pen`, `resolve`, `layout`, `scene`, `raster`, `app`, `cli` | AD-2, AD-4, AD-16 sampai AD-19, AD-21, AD-26, AD-28 sampai AD-31, AD-34 | CAP-1, 2, 4, 6, 10, 13, 32, 33, 34, 36, 38 |
| E02 | `editor`, `doc`, `app` | AD-4, AD-6, AD-17 sampai AD-19, AD-24, AD-28, AD-29, AD-31 | CAP-1, 2, 7, 8, 9, 10, 13, 16, 32, 33, 34 |
| E03 | `runtime`, `formats.nala`, `formats.legacy` | AD-2, AD-6, AD-12 sampai AD-16, AD-28, AD-29 | CAP-1, 4, 5, 8, 31, 34, 35 |
| E04 | `type`, `platform.*` | AD-9, AD-17, AD-21, AD-26, AD-29 sampai AD-31 | CAP-10, 15, 33, 38 |
| E05 | `raster`, `shade`, `platform.*` | AD-2, AD-17 sampai AD-20, AD-26, AD-30, AD-31 | CAP-9, 13, 14, 38 |
| E06 | `resolve`, `doc`, `editor` | AD-4, AD-6 | CAP-11, 12, 31 |
| E07 | `script`, `runtime` | AD-2, AD-4, AD-6 sampai AD-9, AD-11, AD-14, AD-15, AD-22, AD-24, AD-26, AD-30, AD-31 | CAP-8, 18, 19, 24, 32, 38 |
| E08 | `agent`, `runtime`, `app` | AD-6 sampai AD-8, AD-11, AD-14, AD-15, AD-19, AD-21 sampai AD-26, AD-28 | CAP-8, 13, 18, 20 sampai 24, 34, 35 |
| E09 | `quality`, `agent` | AD-6, AD-23, AD-24, AD-26 | CAP-10, 27, 28 |
| E10 | `mcp` | AD-4, AD-7, AD-8, AD-22, AD-24, AD-25 | CAP-25, 32 |
| E11 | `browser` | AD-11, AD-23, AD-25, AD-27 | CAP-26 |
| E12 | `export.*`, `codec` | AD-2, AD-9, AD-11, AD-14 sampai AD-18, AD-20 sampai AD-22, AD-30, AD-31 | CAP-13, 15, 18, 29, 32, 38 |
| E13 | `app`, `export.pdf` | AD-6, AD-8, AD-17, AD-19, AD-28, AD-29 | CAP-17, 29 |
| E14 | `formats.nala`, `doc`, `app` | AD-4, AD-6, AD-8, AD-9, AD-12 sampai AD-16, AD-21, AD-28 | CAP-2, 3, 4, 10, 11, 12, 15, 30, 37 |
| E15 | `formats.*` | AD-2, AD-4, AD-7, AD-9, AD-11 sampai AD-13, AD-16 | CAP-3, 30 |
| E16 | `platform.*`, `tools`, paket | AD-12, AD-14, AD-26, AD-29, AD-30, AD-34 | CAP-1, 28, 32, 34, 36, 37, 38 |
| E17 | `formats.clipboard`, `editor` | AD-2, AD-6, AD-7, AD-15, AD-16, AD-28 | CAP-31 |
| E18 | `agent`, `platform.*` | AD-11, AD-23, AD-26 | CAP-20 sampai 24, 35 |

Pemetaan 471 requirement ada di [traceability](traceability.md).

## Explicitly deferred decisions

| Yang ditunda | Pemilik | Ditinjau ketika |
|---|---|---|
| Field, tipe dan nama kunci schema `.nala` native | E14 | Epic Inception E14; bentuk model sudah dikunci AD-4 |
| Struktur SIMD, ukuran ubin dan anggaran cache akhir | E01, E05 | Hasil TV-4 dan TV-16 |
| Pemindahan komposit ke GPU | E05 | OKR-5 di bawah Passable setelah TV-16 |
| Jurnal operasi untuk pemulihan ≤ 1 detik | E03 | Maintainer meminta band Excellent OKR-7 |
| Pengiriman delta dokumen ke `worker`, bukan salinan penuh | E07 | Waktu salin dokumen 5.000 node terlihat di latensi `execute` |
| Interpreter shader di CPU | E05 | TV-5 menunjukkan mesin tanpa WARP atau lavapipe |
| Sandbox OS untuk `worker` | E16 | Tinjauan keamanan CUT-10 menemukan kebutuhan |
| Host jendela tanpa C atau Objective-C | Setelah cutover | Band Excellent OKR-8 |
| Constraints, wrap, mask, boolean, stroke putus-putus | E14, E05 | Kelas T; model sudah punya tempatnya |
| Adapter `.fig`, SVG vektor, PDF, HTML | E15 | TV-11 dan TV-20 |
| Aksesibilitas, IME dan dialog Linux | OQ-16 | TV-19 |
| UI kelas T: panel variabel dan komponen (CMP-13 sampai CMP-17), distribute, kunci objek dan snap resize (EDT-23, EDT-37, EDT-43), picker visual, urut slide dan tema terang (UIX-17, UIX-20, UIX-31) | E02, E06, E13 | Setelah cutover, dengan rancangan UX Designer |

## Open questions

Maintainer menerima semua rekomendasi pada 28 Desember 2026. Opsi dan akibatnya ada di [keputusan maintainer](open-decisions-and-handoff.md#keputusan-maintainer).

| ID | Keputusan | Yang masih terbuka | Pemilik | Menahan |
|---|---|---|---|---|
| OQ-20 | Perintah lama bekerja pada halaman yang sedang dibuka; model dokumen AD-4, AD-8 dan AD-9 | – | – | – |
| OQ-21 | Proses `worker` dipakai, raster menyusul di E03, sisa risiko INV-15 diterima | – | – | – |
| OQ-28 | Kriteria E01 dibatasi, enam komponen dibangun lebih awal, KNF-23, KNF-27 dan KNF-28 diterima | – | – | – |
| OQ-27 | CI di GitHub dengan Linux dan Windows; compiler dipasang di sana dari arsip dengan hash | Belum dibuat | E01 | E01 |
| OQ-22 | Uji kedua VM, fork yang dipatok boleh dirawat bila lisensinya mengizinkan | Siapa yang menghubungi pemelihara BloodJS; daftar pesan internal | Maintainer | E07 |
| OQ-23 | Ukur dulu, lalu pilih baseline umum bila selisihnya kecil | Pilihan akhir setelah TV-16 | Maintainer | E16, sebaiknya E01 |
| OQ-24 | Perbaikan dikirim ke hulu; host bertambal yang dipatok menjadi jalan sementara | Konfirmasi dengan hasil TV-2 atau TV-16 sebelum tambalan C pertama | Maintainer | E01 bila TV-2 gagal |
| OQ-25 | `d3dcompiler_47.dll` dihitung sebagai batas OS dan dicatat di inventaris | – | – | – |
| OQ-26 | Aturan ukur Go menjadi acuan teks | Daftar perbedaan, setelah acuan direkam | Maintainer, UX Designer | E04 |

OQ-14, OQ-15, OQ-16 dan OQ-19 tetap milik peran yang ditulis PRD. Batas teknisnya ada di [keamanan dan platform](security-and-platform.md#batas-untuk-keputusan-ux).
