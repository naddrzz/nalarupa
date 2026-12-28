---
title: "Nalarupa Native Blood"
template: prd
label: "Initiative PRD"
version: 1.5.0
status: final
created: "2026-12-28"
updated: "2026-12-28"
sources:
  - AGENTS.md
  - GLOSSARY.md
  - README.md
  - docs/release-signing.md
  - app/ (b9f0fcd)
  - core-go/ (b9f0fcd)
  - _bmad-output/initiative-go-rewrite/ (arsip, hanya dibaca)
  - _bmad-output/research-nalarupa-go-blood/ (di luar repository)
companions:
  - requirements.md
  - parity-matrix.md
  - validation-and-cutover.md
  - traceability-and-handoff.md
---

# Nalarupa Native Blood

## Table of Contents

- [Problem and users](#problem-and-users): ringkasan, visi, alasan migrasi, pengguna
- [OKRs](#okrs): ukuran keberhasilan dengan tiga band
- [Scope and non-goals](#scope-and-non-goals): parity, baru, bertahap, di luar scope
- [Invariants](#invariants): aturan yang tidak boleh dilanggar epic mana pun
- [Shared nouns and seams](#shared-nouns-and-seams): istilah bersama dan sistem luar
- [Journeys](#journeys): tujuh alur pengguna
- [Capabilities Matrix](#capabilities-matrix): 38 kemampuan, epic dan OKR
- [Epic map](#epic-map): 18 epic dan urutannya
- [Deferred decisions and risks](#deferred-decisions-and-risks): keputusan maintainer, keputusan peran lain, risiko

## Problem and users

Disetujui maintainer pada 28 Desember 2026. Dibaca oleh Architect, UX Designer, Product Owner dan coding agent yang menurunkan pekerjaannya. Rincian ada di empat lampiran:

| Lampiran | Isi |
|---|---|
| [Katalog requirement](requirements.md) | Requirement functional dan non-functional, matriks format |
| [Parity matrix](parity-matrix.md) | Perilaku Go, yang diharapkan di Blood, cara membuktikan, perbedaan yang disengaja |
| [Validasi dan cutover](validation-and-cutover.md) | Validasi teknis, batasan engineering, asumsi, dependensi, syarat cutover |
| [Traceability dan handoff](traceability-and-handoff.md) | Pemetaan requirement, konflik yang ditemukan, serah terima per peran |

### Ringkasan

Nalarupa akan ditulis ulang sepenuhnya dalam Blood sebagai aplikasi desktop native, dengan Windows sebagai platform utama. Aplikasi Go menjadi acuan perilaku sampai versi Blood terbukti setara, lalu dilepas dalam satu PR cutover. Tiga hal berubah untuk pengguna:

1. Dokumen berpindah ke format `.nala` milik Nalarupa sendiri, dan dokumen lama tetap terbuka.
2. Pekerjaan tidak hilang saat aplikasi ditutup, macet atau diperbarui.
3. Format lain masuk lewat adapter yang melaporkan apa yang tidak terbawa.

Hari ini belum ada kode Blood di repository, belum ada tes Blood yang dijalankan, dan belum ada perbandingan performa. Angka target di bawah disetujui sementara dan ditinjau setelah aplikasi Go diukur.

### Masalah

- **Dokumen belum mandiri.** `.nala` dan `.pen` memakai schema, pembaca dan penulis yang sama. Nalarupa tidak bisa menambah halaman, varian atau rich text tanpa terikat format itu.
- **Pekerjaan dapat hilang.** Aplikasi Go menutup jendela tanpa menanyakan perubahan yang belum tersimpan. Autosave dan crash recovery tidak ada. Berkas berversi lebih baru dicap mundur ke 2.19 saat disimpan.
- **Rahasia kurang terlindung.** Kunci API tersimpan sebagai teks biasa di folder data.
- **Fondasi campuran.** Produk bergantung pada runtime Go, MyGo, VM JavaScript C dan pustaka GPU native. Masalah di lapisan itu, misalnya perangkat GPU yang hilang dapat menghentikan aplikasi (tercatat di arsip rewrite Go, belum direproduksi), sulit diperbaiki dari kode Nalarupa.

### Mengapa menulis ulang, dan mengapa penuh

Maintainer memutuskan arah full native Blood setelah dua putaran riset. Alasan yang mendukungnya: satu bahasa untuk UI, engine, agen dan CLI; kendali atas dokumen dan rendering; dan rantai dependensi yang dapat diaudit. Harganya nyata: Blood 0.0.25 masih pre-1.0, dukungan Windows masih eksperimental, dan TLS bawaannya belum diaudit. Karena itu PRD ini mensyaratkan bukti per komponen sebelum aplikasi Go dilepas.

### Visi

Nalarupa menjadi design editor tempat orang dan agen AI bekerja di kanvas yang sama, dengan engine dan format dokumen yang sepenuhnya milik Nalarupa.

### Pengguna

| Pengguna | Yang ingin diselesaikan |
|---|---|
| **Perancang yang bekerja dengan agen** (utama) | Mengubah brief menjadi halaman, layar aplikasi atau slide, lalu menyempurnakannya sendiri |
| **Pengguna agen eksternal** | Mengendalikan dokumen terbuka dari Claude Code, Cursor atau Codex lewat MCP |
| **Pengguna otomasi** | Merender, mengekspor dan menjalankan skrip dari CLI tanpa jendela |
| **Maintainer dan kontributor** | Mengukur mutu agen, merilis, dan memperbaiki engine dengan satu toolchain |

Bukan pengguna sasaran saat ini: tim yang membutuhkan penyuntingan bersama secara real-time antar-manusia, dan pengguna web atau mobile.

## OKRs

Band ini disetujui sementara oleh maintainer dan ditinjau setelah TV-16 mengukur aplikasi Go ([OQ-3](#keputusan-maintainer)). Passable adalah lantai untuk cutover: di bawahnya, rilis ditahan.

**O1. Pengguna pindah ke versi Blood tanpa kehilangan pekerjaan atau kemampuan.**

| ID | Ukuran | Hari ini | Passable | Good | Excellent | Cara dan waktu ukur | Epic |
|---|---|---|---|---|---|---|---|
| OKR-1 | **Integritas dokumen**: dokumen yang lolos buka, simpan, buka ulang tanpa perbedaan isi | Blood: belum ada. Go: fixture tersimpan byte-identik | 100% korpus repository | Ditambah 100% korpus dokumen maintainer | Ditambah nol kehilangan pada 10.000 dokumen acak | Uji korpus otomatis di setiap kandidat rilis | E01, E03, E06, E14 |
| OKR-2 | **Cakupan parity**: requirement kelas P yang berlaku di Windows dan lulus uji di sana, dikelompokkan menurut [parity matrix](parity-matrix.md) | 0 lulus; katalog memuat 294 requirement kelas P | 100%, dengan paling banyak 5 pengecualian tertulis dari maintainer | 100% tanpa pengecualian | 100% di Windows, macOS dan Linux | Laporan parity per kandidat rilis | E01–E13, E16–E18 |
| OKR-3 | **Kesetaraan visual**: kasus golden kanvas dan ekspor yang lulus toleransi Go atau toleransi Blood yang disetujui | Belum ada | 100% golden | Ditambah 99% frame korpus maintainer | Ditambah nol laporan regresi visual dalam 30 hari setelah rilis | Golden per kandidat rilis; laporan issue untuk Excellent | E01, E04, E05, E12 |
| OKR-4 | **Mutu agen**: hasil delapan eval brief dibanding eval run Go dengan model dan panduan yang sama | Eval run Go ada sebagai tool; baseline cutover belum dijalankan | 8 dari 8 selesai, tanpa tanda sameness baru | Maintainer menilai hasil Blood setara atau lebih baik di 6 dari 8 brief secara buta | 8 dari 8 | `design-eval` sebelum cutover | E07, E08, E09, E18 |

**O2. Nalarupa Blood terasa setidaknya secepat versi Go dan tidak menghilangkan pekerjaan.**

| ID | Ukuran | Hari ini | Passable | Good | Excellent | Cara dan waktu ukur | Epic |
|---|---|---|---|---|---|---|---|
| OKR-5 | **Latensi interaksi**: rasio p95 input-ke-frame Blood terhadap Go untuk drag, pan, zoom dan edit teks | Belum pernah diukur | ≤ 1,10× | ≤ 1,00× | ≤ 0,70× | Harness TV-16 di PC Windows acuan, per kandidat rilis | E01, E02, E04, E05 |
| OKR-6 | **Dokumen besar**: rasio waktu sampai bisa diedit dan memori puncak terhadap Go | Belum pernah diukur | ≤ 1,10× untuk keduanya | ≤ 1,00× | ≤ 0,60× | Harness TV-16, dokumen acuan 5.000 node | E01, E03, E05 |
| OKR-7 | **Pekerjaan hilang saat crash**: umur edit terlama yang hilang setelah proses dimatikan paksa | Go: semua edit sejak simpan terakhir | ≤ 60 detik | ≤ 10 detik | ≤ 1 detik | Injeksi penghentian paksa, 100 percobaan per kandidat rilis | E03 |

**O3. Nalarupa berdiri di atas format dan engine miliknya sendiri.**

| ID | Ukuran | Hari ini | Passable | Good | Excellent | Cara dan waktu ukur | Epic |
|---|---|---|---|---|---|---|---|
| OKR-8 | **Kemandirian**: komponen non-Blood dalam paket rilis | Go, MyGo, VM JavaScript C, pustaka GPU native | 0 komponen Go; setiap komponen asing punya catatan persetujuan | 0 komponen asing untuk logika produk: VM JavaScript, rasterizer, shaping, shader compiler | Ditambah host jendela tanpa kode C atau Objective-C | Inventaris build per rilis | E01, E04, E05, E07, E12, E16 |
| OKR-9 | **Impor `.fig`**: node korpus berizin yang tiba benar dan dapat diedit | 0%; hanya clipboard | ≥ 80%, dan 100% perbedaan dilaporkan | ≥ 95% | ≥ 99% | Korpus berizin dengan jawaban acuan; dibaca saat E15 selesai, tidak menahan cutover | E15 |

**Counter-metrics:**

- Latensi dan dokumen besar (OKR-5, OKR-6) hanya sah bila uji visual (OKR-3) lulus pada run yang sama. Renderer yang melewatkan layer akan tampak cepat.
- Kemandirian (OKR-8) tidak boleh dicapai dengan menurunkan keamanan transport (INV-11) atau mutu agen (OKR-4).
- Cakupan parity (OKR-2) dibaca bersama jumlah pengecualian dan jumlah tes yang dilewati.
- Impor `.fig` (OKR-9) dibaca bersama waktu impor dan memori puncaknya.

## Scope and non-goals

**Wajib untuk cutover:**

- **Parity (kelas P):** semua kemampuan aplikasi Go di parity matrix, termasuk CLI, eval agen dan tool screenshot.
- **Baru untuk visi produk (kelas B):** format `.nala` native dengan halaman, relasi komponen, rich text dan aset tertanam; laporan kehilangan data; autosave dan pemulihan; penyimpanan kredensial OS; pengembalian satu giliran agen; migrasi data pengguna.
- **Membutuhkan bukti teknis:** VM JavaScript, rasterizer, shaping, shader, transport TLS, host jendela dan container. Semuanya terdaftar sebagai [20 validasi teknis](validation-and-cutover.md#validasi-teknis).

**Bertahap setelah cutover (kelas T), beserta pemicunya:**

| Kemampuan | Yang membawanya masuk |
|---|---|
| Impor `.fig` utuh | TV-11 lulus pada korpus berizin |
| Impor SVG sebagai vektor, PDF dan HTML | TV-20 lulus; kebutuhan pengguna tercatat di issue |
| UI varian, shared style, panel variabel dan panel komponen | Schema `.nala` native stabil; rancangan dari UX Designer |
| Constraints, wrap, mask, operasi boolean, stroke putus-putus | Schema `.nala` native stabil |
| Picker visual, distribute, kunci layer, tema terang | Rancangan dari UX Designer |
| Generasi gambar nyata, perkiraan biaya API, token akses MCP | Permintaan pengguna tercatat |

**Tidak dikerjakan dalam initiative ini:**

- Penyuntingan bersama real-time, akun cloud dan sinkronisasi.
- Versi web, mobile, Windows arm64 dan Linux arm64.
- Ekspor ke `.fig` ([OQ-5](#keputusan-maintainer)).
- Janji lossless untuk format eksternal mana pun.
- Perubahan nama atau argumen tool MCP yang ada.
- Fitur baru di `app/` dan `core-go/`.
- Marketplace plugin, video dan animasi timeline.

| Bagian produk | Tetap | Berubah | Ditambah | Tidak boleh berubah |
|---|---|---|---|---|
| Dokumen | Cara edit dan tampil | `.nala` memiliki schema sendiri | Halaman, rich text, aset tertanam | Dokumen lama tetap terbuka; `.pen` tetap bisa disimpan |
| Agen | Backend, panduan, alur chat | Kunci pindah ke penyimpanan OS | Kembalikan satu giliran | Hasil eval tidak turun |
| MCP | 12 tool | Pemeriksaan `Host` lebih ketat | Argumen opsional baru | Nama, argumen dan rute |
| Desktop | Panel, alat, pintasan | Menutup aplikasi menanyakan simpan | Autosave, status pulih | Produktivitas dan aksesibilitas |
| Rilis | Windows, macOS, Linux | Toolchain dan installer | Migrasi data, rollback | Data pengguna di folder lama |

**Penilaian ambisi.** Scope ini besar untuk satu maintainer: acuannya sekitar 165.000 baris Go termasuk tes. Karena itu versi Blood dirilis lebih dulu sebagai pratinjau kecil berdampingan dengan aplikasi Go, dan E15 (impor lintas format) dikerjakan setelah cutover. Lihat [OQ-1](#keputusan-maintainer) dan [OQ-8](#keputusan-maintainer).

## Invariants

- **INV-1 — Tanpa Go:** Produk rilis shall berjalan tanpa runtime, library atau proses Go dan MyGo.
- **INV-2 — Logika produk Blood:** Release build shall memuat logika produk hanya dari kode Blood di `blood/`, kecuali komponen dengan pengecualian NAT-13 yang disetujui maintainer.
- **INV-3 — Komponen asing terbuka:** IF paket rilis memuat komponen non-Blood, langsung atau transitif, THEN inventaris rilis shall mencantumkan nama, alasan dan persetujuannya.
- **INV-4 — Engine bebas format:** Document engine shall bekerja tanpa bergantung pada modul `.pen`, `.fig` atau format eksternal lain.
- **INV-5 — Sumber terlindungi:** IF pengguna belum memerintahkan simpan ke sebuah berkas sumber, THEN Desktop app shall membiarkan berkas itu tidak berubah.
- **INV-6 — Dokumen lama terbuka:** Desktop app shall membuka setiap `.nala` 2.19 dan `.pen` yang dapat dibuka aplikasi Go.
- **INV-7 — Tidak ada kehilangan diam-diam:** IF buka, impor, simpan atau ekspor menghilangkan data dokumen, THEN produk shall menyebut data itu kepada pemanggilnya, baik di UI, CLI maupun MCP.
- **INV-8 — Kontrak MCP:** MCP server shall mempertahankan nama, argumen dan tipe setiap tool yang ada.
- **INV-9 — Edit pengguna menang:** IF pekerjaan agen gagal, dibatalkan atau dikembalikan, THEN Editor engine shall mempertahankan edit pengguna.
- **INV-10 — Dokumen tanpa rahasia:** Document engine shall menulis berkas dokumen tanpa kunci, token, izin atau isi chat.
- **INV-11 — Transport teraudit:** IF sebuah permintaan membawa rahasia, THEN Agent engine shall mengirimnya hanya lewat TLS platform atau library teraudit, bukan `tls`, `tls.io`, `http.tls` atau `std.crypto`.
- **INV-12 — UI thread bebas:** Desktop app shall menjalankan render berat, ekspor dan jaringan di luar UI thread dan di luar kunci state bersama.
- **INV-13 — Kontrol bernama:** Desktop app shall memberi nama aksesibilitas pada setiap kontrol interaktif.
- **INV-14 — Bukti parity:** IF sebuah baris parity tidak memiliki hasil tes dengan commit dan OS, THEN laporan parity shall menandainya belum terbukti.
- **INV-15 — Masukan tak tepercaya:** IF berkas, halaman web atau skrip gagal diproses, THEN Desktop app shall tetap berjalan dengan dokumen terbuka yang tidak berubah.
- **INV-16 — Satu gerbang edit:** Editor engine shall menerapkan setiap perubahan dokumen secara utuh atau tidak sama sekali.
- **INV-17 — Acuan Go utuh:** Repository shall mempertahankan `app/` dan `core-go/` sampai PR cutover digabung.
- **INV-18 — Repository publik bersih:** Repository shall memuat hanya materi milik Nalarupa dan literal kompatibilitas yang diizinkan `AGENTS.md`.
- **INV-19 — Lantai cutover:** IF satu OKR penahan cutover (OKR-1 sampai OKR-8) berada di bawah band Passable, THEN maintainer shall menahan PR cutover.

## Shared nouns and seams

| Istilah | Arti | Status utama | Pemilik catatan |
|---|---|---|---|
| **Dokumen** | Desain yang diedit pengguna, di memori | bersih, kotor, hanya-baca | Document engine |
| **Berkas `.nala`** | Bentuk tersimpan sebuah dokumen native | native, legacy 2.19 | Document engine |
| **Halaman** | Kumpulan node teratas bernama di dalam dokumen | aktif, tidak aktif | Document engine |
| **Node** | Objek di pohon dokumen, dengan ID stabil | tampil, tersembunyi, asing | Document engine |
| **Komponen dan instance** | Definisi yang dipakai ulang dan pemakaiannya | terhubung, putus, dilepas | Document engine |
| **Aset** | Gambar, skrip atau shader yang dirujuk dokumen | tertanam, tertaut, hilang, diunduh | Document engine |
| **Library** | Dokumen lain yang komponennya dipakai lewat alias | dimuat, gagal | Document engine |
| **Transaksi** | Satu perubahan yang diterapkan utuh | berjalan, commit, batal | Editor engine |
| **Pratinjau** | Hasil sementara skrip yang belum menjadi edit | hidup, dibuang, menjadi commit | Editor engine |
| **Giliran agen** | Satu putaran kerja agen dari pesan sampai selesai | antre, berjalan, berhenti, dikembalikan | Agent engine |
| **Sesi chat** | Riwayat percakapan dan pemakaian token | aktif, tersimpan, kedaluwarsa | Agent engine |
| **Izin** | Jawaban pengguna atas permintaan tool | tertunda, allow, deny, auto | Agent engine |
| **Laporan kehilangan** | Daftar fitur yang tidak terbawa saat pindah format | kosong, ada temuan | Adapter format |
| **Salinan pemulihan** | Hasil autosave di luar berkas pengguna | baru, ditawarkan, dibuang | Desktop app |
| **Bukti parity** | Hasil tes untuk satu baris parity matrix | belum terbukti, terbukti, dikecualikan | Laporan parity |

```mermaid
erDiagram
    DOKUMEN ||--|{ HALAMAN : berisi
    HALAMAN ||--o{ NODE : berisi
    NODE ||--o{ NODE : induk
    KOMPONEN ||--o{ INSTANCE : didefinisikan
    NODE ||--o| INSTANCE : dapat_berupa
    DOKUMEN ||--o{ ASET : merujuk
    DOKUMEN }o--o{ LIBRARY : memakai
    DOKUMEN ||--o{ TRANSAKSI : diubah_oleh
    GILIRAN_AGEN ||--o{ TRANSAKSI : menghasilkan
    SESI_CHAT ||--|{ GILIRAN_AGEN : mencatat
    DOKUMEN ||--o{ SALINAN_PEMULIHAN : dilindungi
```

*Hubungan istilah yang dipakai lebih dari satu epic.*

| Sistem luar | Yang melintas | Pemilik sisi sana |
|---|---|---|
| Provider model AI | Prompt, gambar, hasil streaming, kunci API | Provider masing-masing |
| Claude Code CLI | Prompt, event, status login; kredensial tetap di CLI | Claude Code |
| Klien MCP | Panggilan tool dan hasilnya lewat loopback | Pengguna klien |
| Browser terpasang | Perintah kendali, isi halaman, screenshot | Browser pengguna |
| TypeSafe | Gambar layar, skor | Layanan TypeSafe |
| Sumber font dan ikon | Unduhan font dan ikon | Penerbit masing-masing |
| OS dan driver GPU | Jendela, input, clipboard, aksesibilitas, kredensial, TLS, GPU | Vendor OS dan GPU |
| Folder data aplikasi lama | Pengaturan, chat, font, posisi jendela | Aplikasi Go dan rilis 0.x |

```mermaid
flowchart LR
    subgraph Produk["Nalarupa, seluruhnya Blood"]
        UI[Desktop app] --> ED[Editor engine]
        CLI[CLI] --> ED
        MCP[MCP server] --> ED
        AG[Agent engine] --> SC[Script engine] --> ED
        ED --> DO[Document engine]
        DO --> LG[Layout, teks, grafis]
        LG --> EX[Export engine]
        AD[Adapter format] --> DO
    end
    KL[Klien MCP] --> MCP
    AG --> PR[Provider AI]
    AG --> BR[Browser]
    AG --> TS[TypeSafe]
    AD --- FL[(Berkas pengguna)]
    UI --- OS[API OS dan driver GPU]
    AG --- SEC[TLS dan kredensial OS]
```

*Batas produk dan sistem luar. Ini batas tanggung jawab, bukan rancangan modul.*

## Journeys

Tokoh di alur ini rekaan.

- **UJ-1 — Pindah tanpa kehilangan.** Raka memakai Nalarupa 0.2.0 dan punya 40 dokumen. Ia memasang versi Blood (E16), pengaturan dan chat lamanya terbaca, dan ia menyetujui pemindahan kunci API ke penyimpanan OS (E16, E08). Dokumen lama terbuka dengan tampilan yang sama (E01) dan disimpan sebagai `.nala` native dengan salinan asal tetap ada (E14). Bila ia kembali ke versi lama, dokumen dan pengaturan asalnya masih terbuka (E16).
- **UJ-2 — Dari brief ke desain.** Sari menulis brief di chat. Agen menyatakan arah desain lalu menggambar di kanvas selagi menulis (E08, E07). Sari mengubah judul di tengah proses dan perubahannya bertahan (E02). Audit menemukan kontras rendah dan agen memperbaikinya (E09). Sari mengembalikan satu giliran tanpa kehilangan judulnya (E08), lalu mengekspor PDF (E12).
- **UJ-3 — Menyunting sendiri.** Dewi menggambar kartu, menambah auto layout, menjadikannya komponen dan mengubah satu instance (E02, E06). Teks campuran Latin dan Arab tersusun benar (E04).
- **UJ-4 — Dari terminal.** Bagas menghubungkan klien MCP-nya lewat tombol Connect (E10). Agennya membaca dokumen, mengambil referensi web (E11), menjalankan skrip (E07) dan mengambil screenshot. Skrip otomatisnya mengekspor lewat CLI (E12).
- **UJ-5 — Aplikasi berhenti mendadak.** Lina kehilangan listrik saat menyunting. Saat membuka aplikasi, ia ditawari salinan pemulihan beserta waktunya dan membukanya sebagai dokumen baru (E03). Berkas aslinya tidak berubah.
- **UJ-6 — Membawa berkas dari tool lain.** Tomo membuka berkas `.fig` berisi tiga halaman (E15). Halaman, gambar, komponen dan teksnya dapat diedit. Laporan menyebut node yang berubah. Save menulis `.nala` baru dan berkas asal tetap utuh (E14).
- **UJ-7 — Presentasi.** Maya menyusun slide, memeriksa urutannya di tab Slides, mempresentasikannya dan mengirim satu PDF (E13, E12).

```mermaid
flowchart TD
    A[Sari menulis brief] --> B[Agen menulis skrip, pratinjau tampil]
    B --> C{Sari mengedit saat skrip berjalan?}
    C -- ya --> D[Edit menunggu lalu diterapkan]
    C -- tidak --> E[Skrip selesai: satu langkah undo]
    D --> E
    B -- Stop atau gagal --> F[Perubahan skrip dibatalkan, edit Sari tetap]
    E --> G[Audit desain dan aksesibilitas]
    G -- ada temuan --> B
    G -- lulus --> H{Sari puas?}
    H -- tidak --> I[Kembalikan satu giliran, edit Sari tetap]
    I --> A
    H -- ya --> J[Ekspor]
```

*UJ-2: edit pengguna bertahan pada setiap cabang.*

## Capabilities Matrix

Kelas: P = parity, B = baru wajib, T = bertahap. Huruf ganda berarti kemampuan itu memuat keduanya. Rincian requirement per kemampuan ada di [traceability](traceability-and-handoff.md#kemampuan-ke-requirement).

| ID | Capability | Kelas | Owning Epics | OKRs Moved |
|---|---|---|---|---|
| CAP-1 | Desktop shell native: jendela, Home, templat, notifikasi | P, B, T | E01, E02, E03, E16 | OKR-2, OKR-5 |
| CAP-2 | Document engine dan model native | P, B | E01, E02, E14 | OKR-1, OKR-6 |
| CAP-3 | Format `.nala` native | B, T | E14, E15 | OKR-1 |
| CAP-4 | Kompatibilitas `.nala` 2.19 dan `.pen` | P, B | E01, E03, E14 | OKR-1, OKR-2 |
| CAP-5 | Keamanan pekerjaan: simpan, autosave, pemulihan | P, B | E03 | OKR-1, OKR-7 |
| CAP-6 | Kanvas tak terbatas dan navigasi | P | E01 | OKR-2, OKR-5 |
| CAP-7 | Manipulasi langsung: seleksi, transformasi, struktur | P, B, T | E02 | OKR-2, OKR-5 |
| CAP-8 | Riwayat transaksional dan edit bersamaan | P, B | E02, E03, E07, E08 | OKR-1, OKR-2 |
| CAP-9 | Penyuntingan vektor | P, T | E02, E05 | OKR-2 |
| CAP-10 | Layout engine | P, T | E01, E02, E04, E09, E14 | OKR-2, OKR-3 |
| CAP-11 | Komponen, instance, varian dan library | P, B, T | E06, E14 | OKR-1, OKR-2 |
| CAP-12 | Variabel, tema dan shared style | P, B, T | E06, E14 | OKR-1, OKR-2 |
| CAP-13 | Rendering vektor, komposit dan filter | P, T | E01, E02, E05, E08, E12 | OKR-3, OKR-5, OKR-6, OKR-8 |
| CAP-14 | Shader dan GPU | P, B | E05 | OKR-3, OKR-8 |
| CAP-15 | Tipografi dan font | P, B, T | E04, E12, E14 | OKR-3, OKR-5, OKR-8 |
| CAP-16 | Layers dan Inspector | P, T | E02 | OKR-2 |
| CAP-17 | Slide dan presentasi | P, B, T | E13 | OKR-2 |
| CAP-18 | Eksekusi JavaScript | P | E07, E08, E12 | OKR-2, OKR-4, OKR-8 |
| CAP-19 | Script node | P, B | E07 | OKR-2 |
| CAP-20 | Orkestrasi agen desain | P, T | E08, E18 | OKR-2, OKR-4 |
| CAP-21 | Provider, model dan login | P, B | E08, E18 | OKR-2, OKR-4 |
| CAP-22 | Konteks, skill dan lampiran | P, B | E08, E18 | OKR-4 |
| CAP-23 | Sesi, izin dan pemakaian | P, B, T | E08, E18 | OKR-2 |
| CAP-24 | AI Pen dan isian generatif | P, T | E07, E08, E18 | OKR-2 |
| CAP-25 | MCP server | P, B, T | E10 | OKR-2 |
| CAP-26 | Referensi web dan anotasi browser | P, B | E11 | OKR-2 |
| CAP-27 | Audit desain, aksesibilitas dan TypeSafe | P | E09 | OKR-2, OKR-4 |
| CAP-28 | Eval agen dan tool screenshot | P | E09, E16 | OKR-4 |
| CAP-29 | Ekspor raster, SVG, PDF dan HTML | P, B, T | E12, E13 | OKR-2, OKR-3 |
| CAP-30 | Impor lintas format lewat adapter | B, T | E14, E15 | OKR-9 |
| CAP-31 | Clipboard antar dokumen dan aplikasi | P, B | E03, E06, E17 | OKR-2 |
| CAP-32 | CLI dan otomasi | P, B | E01, E02, E07, E10, E12, E16 | OKR-2 |
| CAP-33 | Aksesibilitas, input dan IME | P | E01, E02, E04 | OKR-2 |
| CAP-34 | Application core: tugas, pembatalan, konfigurasi, diagnostik | P, B | E01, E02, E03, E08, E16 | OKR-6, OKR-7 |
| CAP-35 | Kredensial, jaringan dan izin | P, B | E03, E08, E18 | OKR-2 |
| CAP-36 | Paket, installer dan penandatanganan | P, B, T | E01, E16 | OKR-2, OKR-8 |
| CAP-37 | Migrasi data pengguna dan rollback | B, T | E14, E16 | OKR-1 |
| CAP-38 | Tata kelola native Blood dan dependensi | B | E01, E04, E05, E07, E12, E16 | OKR-8 |

## Epic map

Delapan belas epic, masing-masing satu kemampuan yang dapat dicoba sendiri. Epic pertama adalah **E01**, karena ia menguji risiko terbesar sekaligus: build Windows, jendela, model dokumen, raster dan ukuran performa.

```mermaid
flowchart LR
    E01[E01 Lihat dokumen] --> E02[E02 Edit kanvas]
    E01 --> E03[E03 Siklus dokumen]
    E01 --> E04[E04 Teks]
    E01 --> E05[E05 Efek dan shader]
    E02 --> E06[E06 Komponen]
    E03 --> E14[E14 Format .nala]
    E06 --> E14
    E02 --> E07[E07 Skrip]
    E07 --> E08[E08 Agen]
    E08 --> E18[E18 Provider sendiri]
    E06 --> E17[E17 Tempel dari luar]
    E18 --> E09[E09 Penjaga mutu]
    E07 --> E10[E10 MCP]
    E10 --> E11[E11 Referensi web]
    E04 --> E12[E12 Ekspor]
    E05 --> E12
    E07 --> E12
    E12 --> E13[E13 Slide]
    E14 --> E15[E15 Impor]
    E18 --> E16[E16 Pasang dan pindah]
    E09 --> E16
    E11 --> E16
    E17 --> E16
    E13 --> E16
    E14 --> E16
```

*Panah berarti "membutuhkan hasil dari". E15 dikerjakan setelah cutover.*

### E01: Lihat dokumen lama di aplikasi native

CAP-1, CAP-2, CAP-4, CAP-6, CAP-10, CAP-13, CAP-32, CAP-33, CAP-34, CAP-36, CAP-38. Pengguna membuka `.nala` atau `.pen` lama di aplikasi Blood, lalu menggeser dan memperbesar kanvas.
**Selesai bila:** fixture repository tampil sama dengan aplikasi Go di Windows, dan `bench` melaporkan angka pembanding.
**Menggerakkan:** OKR-1, OKR-2, OKR-3, OKR-5, OKR-6, OKR-8. **Butuh:** keputusan Architect tentang model dokumen native supaya E14 tidak membongkar ulang E01; TV-1, TV-2, TV-4, TV-12, TV-16, TV-17, TV-18.

Saved for this epic:
- "Compiler target awal: Blood 0.0.25."
- "Windows merupakan platform utama."
- "Tidak menggunakan WebView sebagai fondasi utama desktop UI."

### E02: Edit langsung di kanvas

CAP-1, CAP-2, CAP-7, CAP-8, CAP-9, CAP-10, CAP-13, CAP-16, CAP-32, CAP-33, CAP-34. Pengguna memilih, memindah, mengubah ukuran, menggambar dan menata objek, dari kanvas, Layers dan Inspector.
**Selesai bila:** gestur dan replay rekaman menghasilkan dokumen yang sama dengan aplikasi Go, dan semua pintasan berfungsi.
**Menggerakkan:** OKR-2, OKR-5. **Butuh:** E01; TV-2, TV-16, TV-17, TV-19.

Saved for this epic:
- "Pertahankan kemampuan UI/UX yang sudah ada. Izinkan peningkatan UX selama tetap menjaga produktivitas, aksesibilitas, konsistensi dan pengalaman pengguna."

### E03: Siklus hidup dokumen yang aman

CAP-1, CAP-4, CAP-5, CAP-8, CAP-31, CAP-34, CAP-35. Pengguna memulai dari Home, menyimpan, memakai Save As, menutup dan memulihkan dokumen tanpa kehilangan pekerjaan.
**Selesai bila:** 100 penghentian paksa saat mengedit dan menyimpan tidak merusak berkas, dan pekerjaan kembali sesuai band OKR-7.
**Menggerakkan:** OKR-1, OKR-2, OKR-6, OKR-7. **Butuh:** E01; TV-2, TV-10, TV-16, TV-17, TV-18.

Saved for this epic:
- "Atomic save", "Crash recovery", "Recovery states", "Empty states", "Loading states", "Error states".

### E04: Teks dan font yang setia

CAP-10, CAP-15, CAP-33, CAP-38. Pengguna menulis dan menyunting teks dalam aksara apa pun yang didukung aplikasi Go, dengan font dan pemenggalan baris yang sama.
**Selesai bila:** golden shaping, bungkus baris dan skenario teks kanvas lulus, dan IME berfungsi di Windows.
**Menggerakkan:** OKR-2, OKR-3, OKR-5, OKR-8. **Butuh:** E01; TV-2, TV-6, TV-7.

Saved for this epic:
- "Font licensing awareness", "Font embedding dan subsetting untuk export", "RTL", "Complex scripts", "Emoji".

### E05: Efek visual dan shader

CAP-9, CAP-13, CAP-14, CAP-38. Pengguna melihat gradient, mesh, blur, blend mode dan shader yang sama, juga di mesin tanpa GPU yang layak.
**Selesai bila:** golden efek dan shader lulus di adapter Windows nyata dan di jalur perangkat lunak.
**Menggerakkan:** OKR-2, OKR-3, OKR-5, OKR-6, OKR-8. **Butuh:** E01; TV-4, TV-5, TV-16.

Saved for this epic:
- "Device loss dan recovery", "Software rendering fallback", "Dirty region rendering", "Tiled rendering".

### E06: Komponen, variabel dan library

CAP-11, CAP-12, CAP-31. Pengguna membuat komponen, mengubah instance, memakai tema dan library, serta menyalinnya antar dokumen.
**Selesai bila:** fixture komponen, variabel dan library memberi hasil resolusi yang sama, dan detach tidak mengubah tampilan.
**Menggerakkan:** OKR-1, OKR-2. **Butuh:** E02.

Saved for this epic:
- "Component resolution", "Variable resolution", "Override resolution", "Copy dan paste antar dokumen".

### E07: Skrip desain

CAP-8, CAP-18, CAP-19, CAP-24, CAP-32, CAP-38. Pengguna, agen dan CLI menjalankan skrip lama tanpa perubahan, termasuk script node.
**Selesai bila:** golden `exec` dan korpus skrip lama lulus di VM Blood, dan Stop menghentikan skrip dalam 5 detik.
**Menggerakkan:** OKR-2, OKR-4, OKR-8. **Butuh:** E02; TV-3, TV-17.

Saved for this epic:
- "Perhatikan perbedaan strict mode dan non-strict mode yang ditemukan dalam penelitian sebelumnya."

### E08: Agen desain di kanvas

CAP-8, CAP-13, CAP-18, CAP-20, CAP-21, CAP-22, CAP-23, CAP-24, CAP-34, CAP-35. Pengguna memberi brief dan agen membangun desain di kanvas, sendiri atau paralel, dengan izin dan riwayat yang jelas.
**Selesai bila:** delapan eval brief selesai di Windows lewat Claude Code, dan satu giliran dapat dikembalikan tanpa menghapus edit pengguna.
**Menggerakkan:** OKR-2, OKR-4. **Butuh:** E07; TV-8, TV-17.

Saved for this epic:
- "Perubahan dokumen melalui agent harus mempunyai mekanisme rollback yang aman."

### E09: Penjaga mutu desain

CAP-10, CAP-27, CAP-28. Pengguna mendapat hasil agen yang sudah diperiksa kontras, overflow dan konsistensinya; maintainer dapat membandingkan mutu agen antar versi.
**Selesai bila:** fixture audit memberi temuan yang sama, dan `design-eval compare` membandingkan run Go dengan Blood.
**Menggerakkan:** OKR-2, OKR-4. **Butuh:** E08, E18; TV-8.

Saved for this epic:
- "TypeSafe evaluation", "Automated revision", "Conflict-aware rollback", "Agent evaluation".

### E10: MCP untuk klien eksternal

CAP-25, CAP-32. Pengguna menghubungkan Claude Code, Cursor atau Codex dan mengendalikan dokumen terbuka.
**Selesai bila:** 12 skema tool identik dan ketiga klien nyata menyelesaikan satu tugas yang sama seperti pada aplikasi Go.
**Menggerakkan:** OKR-2. **Butuh:** E07.

Saved for this epic:
- "Seluruh nama tool MCP dan argumen yang sudah ada wajib dipertahankan sesuai kebijakan proyek."
- "Evaluasi seluruh 12 public tools dan tool tambahan berdasarkan konteks agen."

### E11: Referensi web

CAP-26. Pengguna dan agen mengambil warna, layout dan screenshot halaman web, atau menandai elemen langsung di browser.
**Selesai bila:** tes alamat terlarang lulus di jalur headless dan jendela anotasi, dan tidak ada proses browser tersisa.
**Menggerakkan:** OKR-2. **Butuh:** E10; TV-14.

Saved for this epic:
- "Browser integration harus mempertahankan pembatasan jaringan dan isolasi proses."

### E12: Ekspor

CAP-13, CAP-15, CAP-18, CAP-29, CAP-32, CAP-38. Pengguna mengekspor PNG, JPEG, WebP, SVG, PDF dan HTML tanpa menghentikan pekerjaan, dan tahu berkas mana yang gagal.
**Selesai bila:** golden ekspor lulus, dan PDF lulus pemeriksaan piksel, teks dan font oleh pembaca independen.
**Menggerakkan:** OKR-2, OKR-3, OKR-8. **Butuh:** E04, E05, E07; TV-12, TV-13.

Saved for this epic:
- "Partial failures", "Export progress dan cancellation", "Output validation", "Background export".

### E13: Slide dan presentasi

CAP-17, CAP-29. Pengguna menyusun deck, mempresentasikannya dan mengirim satu PDF.
**Selesai bila:** urutan dan isi slide sama di tab Slides, presentasi dan PDF.
**Menggerakkan:** OKR-2. **Butuh:** E12.

Saved for this epic:
- "Presentation mode", "Multi-page export".

### E14: Format .nala native

CAP-2, CAP-3, CAP-4, CAP-10, CAP-11, CAP-12, CAP-15, CAP-30, CAP-37. Pengguna menyimpan dokumen dengan halaman, rich text dan aset dalam format Nalarupa sendiri yang dapat berpindah mesin.
**Selesai bila:** seluruh korpus lama termigrasi tanpa kehilangan, dan versi lama atau lebih baru dari schema dibuka sesuai aturan versinya.
**Menggerakkan:** OKR-1. **Butuh:** E03, E06; TV-10. Keputusan model datanya dibutuhkan sejak E01.

Saved for this epic:
- "Detail schema, struktur container dan pilihan encoding akan diputuskan dalam tahap arsitektur teknis."
- "Pengguna tidak boleh kehilangan dokumen lama maupun asetnya akibat migrasi."

### E15: Impor lintas format

CAP-3, CAP-30. Pengguna membuka `.fig`, SVG, PDF dan HTML sebagai dokumen `.nala` yang dapat diedit, dan melihat apa yang tidak terbawa. Seluruh epic ini kelas T.
**Selesai bila:** korpus `.fig` berizin mencapai band Passable OKR-9 dan setiap perbedaan dilaporkan.
**Menggerakkan:** OKR-9. **Butuh:** E14; TV-11, TV-20.

Saved for this epic:
- "Clipboard import tidak boleh dianggap setara dengan full-file import."
- "Prioritaskan perlindungan file sumber ketika melakukan konversi atau penyimpanan."

### E16: Pasang dan pindah

CAP-1, CAP-28, CAP-32, CAP-34, CAP-36, CAP-37, CAP-38. Pengguna memasang versi Blood, membawa datanya, dan dapat kembali ke versi lama.
**Selesai bila:** seluruh [syarat cutover](validation-and-cutover.md#syarat-cutover) terpenuhi di mesin bersih tanpa Go.
**Menggerakkan:** OKR-2, OKR-8. **Butuh:** semua epic lain kecuali E15; TV-15, TV-19.

Saved for this epic:
- "Jangan menghapus implementasi lama sebelum cutover."
- "Pengujian Windows akan dilakukan nanti di PC saya. Jangan mengklaim pengujian Windows telah berhasil."

### E17: Tempel dan jatuhkan dari aplikasi lain

CAP-31. Pengguna menempel layer dari editor lain, SVG, teks dan gambar langsung ke kanvas.
**Selesai bila:** golden clipboard lulus, gambar yang dijatuhkan menjadi node, dan data rusak tidak mengubah dokumen.
**Menggerakkan:** OKR-2. **Butuh:** E06.

Saved for this epic:
- "Clipboard integration", "Drag and drop".
- "Importer harus memperlakukan file eksternal sebagai input tidak tepercaya."

### E18: Provider dan kunci milik pengguna

CAP-20, CAP-21, CAP-22, CAP-23, CAP-24, CAP-35. Pengguna memakai Claude API atau provider sendiri, dengan kunci yang tersimpan aman di OS.
**Selesai bila:** delapan eval brief selesai lewat Claude API dan satu provider sendiri, dan pemeriksaan jaringan membuktikan kunci tidak melewati TLS Blood.
**Menggerakkan:** OKR-2, OKR-4. **Butuh:** E08; TV-8, TV-9.

Saved for this epic:
- "Tidak mengirim API key, token atau credential melalui TLS dan crypto Blood yang belum diaudit."
- "Credential storage harus aman."

### Pembagian rilis

| Rilis | Epic | Yang bisa dilakukan pengguna |
|---|---|---|
| Pratinjau 1 | E01 | Membuka dan melihat dokumen lama; angka performa pertama |
| Pratinjau 2 | E02, E03, E04, E05, E06, E14 | Mengedit dan menyimpan pekerjaan nyata |
| Pratinjau 3 | E07, E08, E09, E10, E11, E18 | Bekerja dengan agen |
| Cutover | E12, E13, E17, E16 | Mengganti aplikasi Go |
| Setelah cutover | E15 dan baris kelas T dari epic lain | Impor `.fig` dan UI lanjutan |

## Deferred decisions and risks

### Keputusan maintainer

Semua baris disetujui maintainer pada 28 Desember 2026.

| ID | Masalah | Opsi yang dipertimbangkan | Keputusan | Berlaku untuk |
|---|---|---|---|---|
| OQ-1 | **Batas cutover.** Kemampuan baru mana yang harus jadi sebelum aplikasi Go dilepas? | (a) Parity saja: paling cepat, tetapi format lama dan risiko kehilangan data ikut terbawa. (b) Parity ditambah kelas B: format, pemulihan dan keamanan siap sejak awal. (c) Semua termasuk `.fig`: cutover menunggu format yang spesifikasinya tertutup. | (b). Kelas B menahan cutover, `.fig` tidak | Epic Inception E01 |
| OQ-2 | **Batas Pure Blood.** UI standar Blood memakai host jendela C dan Objective-C. Apakah boleh? | (a) Boleh sebagai batas OS yang tercatat, ditinjau tiap rilis: jalur tercepat ke jendela Windows. (b) Tidak boleh: tim menulis host sendiri lewat ABI OS, termasuk input, IME dan aksesibilitas. (c) Nol FFI: tidak dapat dipenuhi, karena runtime Windows Blood dan jalur rahasia tetap memanggil OS. | (a) untuk cutover, (b) sebagai band Excellent. VM JavaScript, rasterizer, shaping dan shader compiler tetap wajib Blood; pengecualian hanya lewat NAT-13 dengan persetujuan maintainer | Arsitektur |
| OQ-3 | **Band OKR.** Apakah angka usulan, terutama 1,10× untuk performa dan 60 detik untuk pemulihan, sesuai harapan? | Lebih ketat berarti cutover lebih lama; lebih longgar berarti pengguna dapat merasakan kemunduran | Band usulan dipakai sementara, ditinjau setelah TV-16 mengukur aplikasi Go | Arsitektur |
| OQ-4 | **macOS dan Linux.** Apakah keduanya menahan cutover, dan berapa versi macOS minimum? Aplikasi Go mendukung macOS 13; target standar Blood 15, dan nilai terendah yang terdokumentasi 14.4. | Penahan: (a) hanya Windows, lalu macOS dan Linux menyusul saat parity-nya lulus; penggunanya tetap di versi lama sementara itu. (b) Ketiganya: cutover menunggu yang paling lambat. Versi: 15 sederhana tetapi meninggalkan pengguna 13 dan 14; 14.4 perlu bukti build. | (a), dan macOS 15 dengan pemberitahuan di catatan rilis | Arsitektur |
| OQ-5 | **Ekspor `.fig`.** Format itu tertutup dan dapat berubah; berkas yang terbaca oleh penulisnya sendiri belum tentu diterima aplikasi asal. | (a) Di luar scope. (b) Riset terpisah setelah impor stabil. | (a) sekarang, (b) bila ada permintaan | E15 |
| OQ-6 | **Save untuk dokumen lama.** Ke mana Save menulis setelah `.nala` 2.19 dibuka? | (a) Tanya sekali, simpan native, pertahankan salinan asal. (b) Tetap 2.19 sampai pengguna meminta. (c) Native tanpa bertanya. `.pen` tetap ditulis sebagai `.pen` di semua opsi. | (a), menurut NLA-5 dan NLA-26. Sebelum E14 selesai, Save menulis 2.19 seperti aplikasi Go (FMT-27) | E14 |
| OQ-7 | **Penyebutan `.fig`.** `AGENTS.md` melarang menyebut design tool lain di repository publik. Dokumen ini hanya memakai ekstensi `.fig`. | (a) Izinkan ekstensi `.fig` lewat perubahan `AGENTS.md`. (b) Ganti dengan istilah umum di semua dokumen dan kode. | (a), karena adapter dan UI harus menyebut ekstensi berkasnya. `AGENTS.md` sudah disesuaikan | Semua epic |
| OQ-8 | **Rilis pratinjau.** Apakah versi Blood boleh dirilis sebagai pratinjau berdampingan dengan aplikasi Go? | (a) Ya, dengan nama dan folder data terpisah: umpan balik lebih awal. (b) Tidak: satu rilis besar, risiko menumpuk di akhir. | (a), menurut PLT-23 | E16, idealnya E01 |
| OQ-18 | **Target rollback.** Rilis publik hanya 0.1.0 dan 0.2.0, keduanya sebelum versi Go. Ke versi mana pengguna kembali bila versi Blood bermasalah? | (a) Rilis aplikasi Go sekali sebelum cutover dan jadikan target rollback. (b) Kembali ke 0.2.0: tanpa kerja tambahan, tetapi fitur setelah Oktober hilang. | (a). Aplikasi Go dirilis stabil sekali sebelum cutover | E16 |

### Keputusan untuk peran lain

| ID | Keputusan | Pemilik | Dibutuhkan sebelum |
|---|---|---|---|
| OQ-9 | Bentuk container `.nala`: satu paket atau data dengan aset terpisah, encoding dan batas ukuran | Architect | E03 |
| OQ-10 | Model dokumen native di memori yang menampung halaman, varian, rich text dan field asing sejak E01. Termasuk arti `document`, `Get` dan `get_editor_state` bagi skrip dan klien MCP lama ketika dokumen memiliki beberapa halaman atau teks bergaya campuran | Architect | E01 |
| OQ-11 | VM JavaScript dan cara mempertahankan mode non-strict | Architect | E07 |
| OQ-12 | Jalur GPU: apakah kanvas tetap diraster di CPU atau pindah ke GPU | Architect | E05 |
| OQ-13 | Transport TLS dan penyimpanan kredensial di Linux, karena tidak ada layanan yang dijamin tersedia | Architect | E18 |
| OQ-14 | Dokumen lama yang merujuk skrip di luar foldernya: izin per berkas atau salin ke dalam dokumen | Architect, UX Designer | E07 |
| OQ-15 | Alur migrasi, pemulihan, laporan kehilangan dan pengembalian giliran agen | UX Designer | E03, E08, E14 |
| OQ-16 | Dukungan pembaca layar dan IME di Linux bila UI standar belum menyediakannya | Architect, maintainer | E16 |
| OQ-19 | Hubungan halaman dan slide: frame mana yang menjadi slide di tab Slides, presentasi dan PDF deck ketika dokumen memiliki beberapa halaman. Usulan PM: deck = frame teratas pada halaman aktif, seperti perilaku hari ini | UX Designer, maintainer | E13, E14 |
| OQ-17 | Nasib issue terbuka yang ditulis untuk aplikasi Go (#614, #623, #635, #641) | Product Owner, maintainer | Pemecahan ticket |

### Risiko

| ID | Risiko | Dampak | Yang dilakukan |
|---|---|---|---|
| RSK-1 | Blood pre-1.0 berubah dan merusak build | Pekerjaan berhenti di tengah epic | Toolchain dipatok; naik versi hanya lewat PR khusus |
| RSK-2 | Windows eksperimental di Blood, sedangkan Windows platform utama | Masalah ditemukan paling akhir | E01 berakhir dengan uji di PC Windows; TV-1 mendahului pekerjaan lain |
| RSK-3 | Kandidat komponen Blood masih muda dan umumnya dikelola satu pihak | Engine terikat pada proyek yang berhenti | Validasi sebelum memilih; pengecualian tercatat dengan tanggal tinjau |
| RSK-4 | Tidak ada baseline performa aplikasi Go | Target performa tidak dapat dinilai | TV-16 mengukur Go sebelum E01 ditutup |
| RSK-5 | Scope terlalu besar untuk satu maintainer | Cutover tidak pernah tercapai | Pratinjau bertahap; kelas T di luar cutover (OQ-1) |
| RSK-6 | Model dokumen E01 meniru format lama | E14 membongkar semua epic | OQ-10 diputuskan sebelum E01; INV-4 diuji di build |
| RSK-7 | Pengguna rilis publik 0.2.0 tidak pernah melewati versi Go | Data mereka tidak termigrasi | MIG-6 menguji folder data 0.1.0 dan 0.2.0 |
| RSK-8 | Migrasi kunci atau dokumen gagal di tengah jalan | Kunci atau dokumen hilang | Data lama tetap utuh; migrasi dapat diulang (MIG-2, MIG-4) |
| RSK-9 | Skrip lama bergantung pada mode non-strict | Skrip agen dan pengguna rusak | TV-3 menguji korpus skrip; opsi pengecualian tercatat |
| RSK-10 | Tes dilewati tanpa GPU, font atau jaringan sehingga hasil tampak hijau | Parity palsu | QLT-31 mendaftar tes yang dilewati; OKR-2 membacanya |
| RSK-11 | Berkas `.fig` berubah format atau korpus tidak berizin | Impor rusak atau melanggar hak | Korpus milik sendiri atau berizin; impor tidak menahan cutover |
