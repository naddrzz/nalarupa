---
title: "Native Blood: katalog requirement"
parent_doc: prd-native-blood.md
status: final
created: "2026-12-28"
updated: "2026-12-28"
---

# Native Blood: katalog requirement

Lampiran [PRD Native Blood](prd-native-blood.md). Katalog ini adalah bahan mentah untuk PRD tiap epic: setiap epic menurunkan `E0X-REQ-xx` dari baris di sini dan boleh merincinya, tetapi tidak boleh melemahkannya.

## Table of Contents

- [Cara membaca](#cara-membaca)
- [Native Blood (NAT)](#native-blood-nat)
- [Application core (APP)](#application-core-app)
- [Document engine (DOC)](#document-engine-doc)
- [Format .nala native (NLA)](#format-nala-native-nla)
- [Interoperabilitas format (FMT)](#interoperabilitas-format-fmt)
- [Editor engine (EDT)](#editor-engine-edt)
- [Layout engine (LAY)](#layout-engine-lay)
- [Komponen, variabel dan library (CMP)](#komponen-variabel-dan-library-cmp)
- [Graphics engine (GFX)](#graphics-engine-gfx)
- [Typography engine (TXT)](#typography-engine-txt)
- [UX desktop (UIX)](#ux-desktop-uix)
- [Script engine (SCR)](#script-engine-scr)
- [Agent engine (AGT)](#agent-engine-agt)
- [MCP server (MCP)](#mcp-server-mcp)
- [Browser dan referensi web (BRW)](#browser-dan-referensi-web-brw)
- [Penjaga mutu desain (DQA)](#penjaga-mutu-desain-dqa)
- [Export engine (EXP)](#export-engine-exp)
- [Platform, distribusi dan tooling (PLT)](#platform-distribusi-dan-tooling-plt)
- [Keamanan dan privasi (SEC)](#keamanan-dan-privasi-sec)
- [Migrasi data dan pemulihan (MIG)](#migrasi-data-dan-pemulihan-mig)
- [Persyaratan mutu terukur (QLT)](#persyaratan-mutu-terukur-qlt)

## Cara membaca

Requirement ditulis dengan pola EARS (`WHEN`, `WHILE`, `IF … THEN`, `WHERE`, `shall`). `shall` berarti wajib.

| Kelas | Arti | Menahan cutover? |
|---|---|---|
| **P** | Kemampuan yang sudah ada di aplikasi Go dan wajib setara | Ya |
| **B** | Kemampuan baru yang wajib untuk visi produk atau keamanan data | Ya, menurut [OQ-1](prd-native-blood.md#keputusan-maintainer) |
| **T** | Kemampuan baru yang dikembangkan bertahap setelah cutover | Tidak |

Kolom **Bukti** menyebut cara verifikasi: `G` golden atau fixture lama, `D` perbandingan langsung dengan aplikasi Go, `U` tes unit atau UI headless, `W` uji di mesin nyata (Windows di PC maintainer), `A` audit build atau paket, `M` pengukuran. `TV-n` menandai requirement yang bergantung pada [validasi teknis](validation-and-cutover.md#validasi-teknis) yang belum lulus.

**Platform.** Windows menahan cutover. Requirement kelas P dan B untuk macOS dan Linux wajib lulus sebelum versi Blood dirilis di OS itu, dan tidak menahan cutover Windows. Aturan ini diputuskan di [OQ-4](prd-native-blood.md#keputusan-maintainer).

Baris yang memuat daftar, misalnya format atau host functions, diuji per isi daftar.

"Aplikasi Go" berarti pohon `app/` dan `core-go/` pada commit `b9f0fcd`. Angka batas di kelas P berasal dari kode atau tes tersebut.

## Native Blood (NAT)

NAT-1 dan NAT-8 sampai NAT-12 hanya dapat dikecualikan lewat NAT-13.

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| NAT-1 | **Logika produk Blood** | Release build shall mengompilasi seluruh logika produk dari sumber Blood di `blood/`, kecuali komponen dengan pengecualian NAT-13. | B | E01 | A |
| NAT-2 | **Build tanpa Go** | Release build shall selesai pada mesin bersih yang tidak memiliki toolchain Go. | B | E16 | A, W |
| NAT-3 | **Paket tanpa Go** | Paket rilis shall tidak memuat binary, library atau proses Go. | B | E16 | A |
| NAT-4 | **UI tanpa WebView** | Desktop app shall menggambar UI utamanya tanpa WebView dan tanpa Electron. | B | E01 | A |
| NAT-5 | **Inventaris komponen asing** | Release build shall menerbitkan daftar komponen non-Blood langsung dan transitif per target, berisi nama, versi, lisensi, alasan dan batasnya. | B | E16 | A |
| NAT-6 | **Komponen asing tak terdaftar** | IF release build menemukan komponen non-Blood di luar daftar yang disetujui, THEN release build shall gagal. | B | E16 | A |
| NAT-7 | **FFI hanya di batas** | Kode produk shall menempatkan setiap panggilan FFI di modul batas bernama untuk OS, driver GPU atau keamanan. | B | E01 | A |
| NAT-8 | **VM JavaScript Blood** | Script engine shall menjalankan skrip pada VM JavaScript yang ditulis dalam Blood. | B | E07 | A, TV-3 |
| NAT-9 | **Rasterizer Blood** | Graphics engine shall merasterisasi vektor, komposit dan filter dengan kode Blood. | B | E01, E05 | A, TV-4 |
| NAT-10 | **Shaping Blood** | Typography engine shall membentuk teks dokumen dengan kode Blood. | B | E04 | A, TV-6 |
| NAT-11 | **Shader compiler Blood** | Graphics engine shall menerjemahkan shader dokumen dengan compiler shader Blood. | B | E05 | A, TV-5 |
| NAT-12 | **Encoder Blood** | Export engine shall menulis PNG, JPEG, WebP, SVG, PDF dan HTML dengan kode Blood. | B | E01, E12 | A, TV-12, TV-13 |
| NAT-13 | **Pengecualian tercatat** | IF komponen Blood gagal memenuhi kriteria lulus validasi teknisnya, THEN penggantinya yang non-Blood shall memiliki catatan keputusan yang disetujui maintainer, berisi alasan, pemilik dan tanggal tinjau ulang, sebelum digabung. | B | E16 | A |
| NAT-14 | **Toolchain dipatok** | Workspace Blood shall mematok toolchain `0.0.25` sampai sebuah PR khusus menaikkannya. | B | E01 | A |

## Application core (APP)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| APP-1 | **Satu jalur perintah** | UI, CLI, skrip dan MCP server shall mengubah dokumen melalui satu Editor engine yang sama. | P | E02 | U |
| APP-2 | **Pembatalan pekerjaan** | WHEN pengguna membatalkan pekerjaan latar, Desktop app shall menghentikan pekerjaan itu dan melepas proses, koneksi serta berkas sementaranya. | P | E08 | U, TV-17 |
| APP-3 | **Hasil terlambat dibuang** | IF hasil pekerjaan latar berasal dari dokumen atau giliran agen yang sudah berakhir, THEN Desktop app shall membuang hasil itu. | P | E01 | U, TV-17 |
| APP-4 | **Penutupan rapi** | WHEN pengguna keluar, Desktop app shall menunggu agen berhenti paling lama 3 detik lalu menulis chat yang tertunda sebelum menutup. | P | E08 | U, W |
| APP-5 | **Pengaturan atomik** | WHEN pengaturan berubah, Desktop app shall mengganti berkas pengaturan secara atomik. | P | E03 | U |
| APP-6 | **Gagal simpan pengaturan** | IF penulisan pengaturan gagal, THEN Desktop app shall mempertahankan nilai lama di memori dan di disk. | P | E03 | U |
| APP-7 | **State selalu terbaru** | IF UI melewatkan perubahan dari engine, THEN Desktop app shall menampilkan state terbaru tanpa tindakan pengguna. | B | E02 | U |
| APP-8 | **Kegagalan terlihat** | IF perintah editor gagal, THEN Desktop app shall menampilkan pesan yang menyebut perintah dan penyebabnya. | B | E02 | U |
| APP-9 | **Log diagnostik lokal** | Desktop app shall menulis log diagnostik lokal yang bergilir dan bebas rahasia. | B | E16 | U |
| APP-10 | **Laporan crash lokal** | WHEN aplikasi dibuka setelah berhenti tidak normal, Desktop app shall menyediakan laporan crash lokal yang dapat disalin pengguna. | B | E16 | U, W |
| APP-11 | **Anggaran cache** | Desktop app shall membatasi cache font, aset, layer dan shader dengan anggaran yang terdokumentasi. | B | E01 | M |
| APP-12 | **Folder data terisolasi** | WHERE variabel `NALARUPA_DATA` diisi, Desktop app shall memakai folder itu untuk seluruh data aplikasi. | P | E16 | U |
| APP-13 | **Isolasi kegagalan engine** | IF satu operasi render, impor atau skrip gagal fatal, THEN Desktop app shall mempertahankan dokumen terbuka dan tetap menerima perintah simpan. | B | E03 | U, TV-17 |
| APP-14 | **Keluar saat ekspor** | IF ekspor masih berjalan saat pengguna keluar, THEN Desktop app shall menawarkan menunggu atau membatalkan ekspor. | B | E12 | U |

## Document engine (DOC)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| DOC-1 | **Tipe node** | Document engine shall mendukung node frame, group, rectangle, ellipse, polygon, line, path, text, note, prompt, context, icon, script, browser dan ref. | P | E01 | G |
| DOC-2 | **Urutan anak** | Document engine shall mempertahankan urutan anak sebagai urutan gambar. | P | E01 | G |
| DOC-3 | **ID stabil** | Document engine shall mempertahankan ID setiap objek sepanjang edit, simpan dan buka ulang. | P | E01 | G |
| DOC-4 | **Perbaikan ID deterministik** | WHEN dokumen berisi ID hilang, ganda atau tidak sah, Document engine shall memperbaikinya dengan hasil yang sama pada setiap pembukaan. | P | E01 | G |
| DOC-5 | **ID baru untuk input** | WHEN skrip atau agen menyisipkan node, Document engine shall memberi ID baru dan mengabaikan ID yang dikirim. | P | E07 | G |
| DOC-6 | **Validasi mutasi** | IF sebuah mutasi melanggar schema, THEN Document engine shall menolaknya tanpa mengubah dokumen. | P | E02 | G |
| DOC-7 | **Batas kedalaman** | IF sebuah mutasi membuat dokumen lebih dalam dari 122 tingkat JSON, THEN Document engine shall menolak mutasi itu. | P | E02 | G |
| DOC-8 | **Properti tak dikenal** | Document engine shall mempertahankan properti tak dikenal saat buka, edit, undo dan simpan. | P | E01 | G, TV-18 |
| DOC-9 | **Tipe node tak dikenal** | Document engine shall mempertahankan node bertipe tak dikenal saat buka dan simpan. | P | E01 | G |
| DOC-10 | **Atribut struktural** | WHEN pembaruan properti memuat `id`, `ref`, `children` atau `type`, Document engine shall mengabaikan kunci itu dan menerapkan sisanya. | P | E02 | G |
| DOC-11 | **Status kotor** | WHEN dokumen berubah, Document engine shall menandainya kotor sampai disimpan atau sampai undo maupun redo kembali ke simpanan terakhir. | P | E03 | G |
| DOC-12 | **Bersih setelah undo** | WHEN undo mengembalikan dokumen ke isi simpanan terakhir, Document engine shall menandai dokumen bersih. | P | E02 | G |
| DOC-13 | **Aset tiba belakangan** | WHEN gambar, font atau hasil generasi selesai diunduh, Document engine shall memperbarui dokumen tanpa menambah langkah undo. | P | E03 | G |
| DOC-14 | **Sisa status dibersihkan** | WHEN dokumen dibuka, Document engine shall menghapus penanda proses yang tertinggal dari sesi sebelumnya. | P | E03 | G |
| DOC-15 | **Halaman** | Document engine shall menyimpan satu dokumen dengan satu atau lebih halaman bernama dan berurutan. | B | E14 | U |
| DOC-16 | **Operasi halaman** | Editor engine shall menambah, mengganti nama, mengurutkan, menduplikasi dan menghapus halaman sebagai langkah yang dapat di-undo. | B | E14 | U |
| DOC-17 | **Pindah lintas halaman** | WHEN objek dipindah ke halaman lain, Document engine shall mempertahankan ID, komponen, variabel dan asetnya. | B | E14 | U |
| DOC-18 | **Rich text** | Document engine shall menyimpan lebih dari satu gaya teks dalam satu node text. | B | E14 | U |
| DOC-19 | **Engine tanpa UI** | Document engine shall berjalan tanpa jendela untuk CLI, MCP dan tes. | P | E01 | U |
| DOC-20 | **Perubahan dari luar** | IF berkas berubah di disk sejak dibuka, THEN Desktop app shall meminta keputusan pengguna sebelum menimpanya. | B | E03 | U |

## Format .nala native (NLA)

Requirement di sini menetapkan hasil. Struktur container, encoding dan schema rinci diputuskan pada tahap arsitektur.

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| NLA-1 | **Identitas format** | Berkas `.nala` native shall membawa identitas yang membedakannya dari `.nala` JSON 2.19 dan dari format lain. | B | E14 | U |
| NLA-2 | **Versi terpisah** | Berkas `.nala` native shall mencatat versi yang membedakan perubahan kemasan dari perubahan schema. | B | E14 | U |
| NLA-3 | **Schema terbit** | Repository shall memuat spesifikasi `.nala` yang menjelaskan setiap field, nilai yang sah dan aturan versinya. | B | E14 | A |
| NLA-4 | **Migrasi dari 2.19** | WHEN pengguna membuka `.nala` JSON 2.19, adapter legacy shall memuatnya ke model native tanpa mengubah berkas asal. | B | E01 | G, D |
| NLA-5 | **Salinan asal** | WHEN pengguna pertama kali menyimpan dokumen lama ke format native, Desktop app shall mempertahankan salinan utuh berkas asal. | B | E14 | U |
| NLA-26 | **Pilih format simpan** | WHEN pengguna pertama kali menyimpan sebuah `.nala` 2.19, Desktop app shall menanyakan sekali apakah dokumen disimpan sebagai format native atau tetap 2.19. | B | E14 | U |
| NLA-6 | **Schema lebih baru, aman** | WHEN berkas memakai schema lebih baru tanpa fitur wajib yang asing, Document engine shall membuka berkas itu serta mempertahankan versi dan field asingnya saat menyimpan. | B | E14 | U |
| NLA-7 | **Schema lebih baru, wajib** | IF berkas memuat fitur wajib yang tidak dikenal, THEN Desktop app shall membukanya hanya-baca dan menyebut fitur itu. | B | E14 | U |
| NLA-8 | **Versi tidak diturunkan** | IF berkas `.pen` atau `.nala` JSON memiliki versi lebih baru dari 2.19, THEN Desktop app shall membukanya hanya-baca dan menawarkan Save As. | B | E03 | U |
| NLA-9 | **Aset tertanam** | Berkas `.nala` native shall dapat memuat gambar, skrip dan shader yang dipakai dokumen. | B | E14 | U, TV-10 |
| NLA-10 | **Aset tertaut** | Berkas `.nala` native shall dapat menaut aset luar dengan lokasi relatif dan status ketersediaan. | B | E14 | U |
| NLA-11 | **Aset hilang terlihat** | IF aset tertaut tidak ditemukan, THEN Desktop app shall menampilkan nama aset dan node yang memakainya. | B | E14 | U |
| NLA-12 | **Aset tidak digandakan** | Berkas `.nala` native shall menyimpan satu salinan untuk aset yang identik. | B | E14 | U |
| NLA-13 | **Berpindah mesin** | WHEN dokumen dengan semua aset tertanam dibuka di mesin lain, Document engine shall memuat seluruh gambar, skrip dan shadernya. | B | E14 | U, W |
| NLA-14 | **Kebutuhan font tercatat** | Berkas `.nala` native shall mencatat keluarga dan bobot font yang dipakai dokumen. | B | E14 | U |
| NLA-15 | **Pratinjau** | Berkas `.nala` native shall memuat gambar pratinjau yang dapat dibaca tanpa memuat dokumen. | B | E14 | U |
| NLA-16 | **Data ekstensi** | Berkas `.nala` native shall menyediakan ruang data ekstensi bernama yang dipertahankan oleh versi yang tidak mengenalnya. | B | E14 | U |
| NLA-17 | **Asal impor** | WHEN dokumen berasal dari impor, Document engine shall mencatat format, versi dan waktu asalnya di dalam dokumen. | T | E15 | U |
| NLA-18 | **Simpan atomik** | WHEN pengguna menyimpan, Document engine shall mengganti berkas tujuan hanya setelah isi baru tertulis lengkap. | P | E03 | U, TV-10 |
| NLA-19 | **Deteksi kerusakan** | WHEN berkas `.nala` native dibuka, Document engine shall mendeteksi isi yang rusak atau terpotong. | B | E14 | U |
| NLA-20 | **Pemulihan sebagian** | IF sebagian isi berkas rusak, THEN Desktop app shall membuka isi yang masih terbaca sebagai salinan dan mendaftar isi yang hilang. | B | E14 | U |
| NLA-21 | **Penulisan deterministik** | Document engine shall menghasilkan byte yang sama untuk isi dokumen yang sama. | B | E14 | U |
| NLA-22 | **Relasi komponen** | Berkas `.nala` native shall menyimpan definisi, instance, varian dan override komponen sebagai relasi. | B | E14 | U |
| NLA-23 | **Gaya bersama** | Berkas `.nala` native shall menyimpan shared style untuk warna, teks dan efek sebagai definisi yang dirujuk node. | B | E14 | U |
| NLA-24 | **Mode variabel** | Berkas `.nala` native shall menyimpan variabel dengan nilai untuk setiap mode. | B | E14 | U |
| NLA-25 | **Turun ke format lama** | WHEN pengguna mengekspor ke JSON 2.19, Export engine shall menulis berkas yang dapat dibuka aplikasi Go dan mendaftar data yang tidak terwakili. | B | E14 | D |

## Interoperabilitas format (FMT)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| FMT-1 | **Kontrak adapter** | Setiap adapter format shall menyatakan dukungannya untuk open, import, edit, save, export, visual fidelity, semantic fidelity, round-trip dan laporan fitur. | B | E14 | A |
| FMT-2 | **Laporan kehilangan** | WHEN impor atau ekspor selesai, adapter shall mendaftar setiap fitur yang hilang atau diubah beserta node-nya. | B | E14 | U |
| FMT-3 | **Sumber impor terlindungi** | WHEN dokumen berasal dari impor, Desktop app shall mengarahkan Save ke berkas `.nala` baru. | T | E15 | U |
| FMT-4 | **Klaim sesuai bukti** | Desktop app shall menampilkan tingkat dukungan format yang sama dengan hasil tes terakhir untuk format itu. | T | E15 | A |
| FMT-5 | **Buka .pen** | Adapter `.pen` shall membuka dokumen `.pen` versi 2.6 sampai 2.19. | P | E01 | G |
| FMT-6 | **Simpan .pen** | WHEN pengguna menyimpan dokumen yang dibuka dari `.pen`, adapter `.pen` shall menulis kembali `.pen` dengan urutan kunci dan ejaan angka yang dipertahankan. | P | E03 | G, TV-18 |
| FMT-27 | **Simpan 2.19** | WHEN pengguna menyimpan `.nala` 2.19 tanpa memilih format native, adapter legacy shall menulis `.nala` 2.19 yang dapat dibuka aplikasi Go. | P | E03 | G, D |
| FMT-7 | **Batas format lama** | IF dokumen memuat fitur yang tidak terwakili di `.pen` atau `.nala` 2.19, THEN Desktop app shall menampilkan daftar fitur itu dan menawarkan `.nala` native sebelum menulis. | B | E14 | U |
| FMT-8 | **Berkas .fig utuh** | WHEN pengguna membuka berkas `.fig` lokal, Import adapter shall membacanya tanpa jaringan dan tanpa akun. | T | E15 | U, TV-11 |
| FMT-9 | **Halaman .fig** | Import adapter `.fig` shall membawa seluruh halaman beserta urutannya. | T | E15 | U, TV-11 |
| FMT-10 | **Aset .fig** | Import adapter `.fig` shall menanam gambar yang tersimpan di dalam berkas ke dokumen `.nala`. | T | E15 | U, TV-11 |
| FMT-11 | **Komponen .fig** | Import adapter `.fig` shall mempertahankan hubungan komponen, varian, instance dan override. | T | E15 | U, TV-11 |
| FMT-12 | **Variabel .fig** | Import adapter `.fig` shall mempertahankan variabel, mode dan ikatannya ke node. | T | E15 | U, TV-11 |
| FMT-13 | **Teks .fig** | Import adapter `.fig` shall membawa teks sebagai teks yang dapat diedit beserta gaya campurannya. | T | E15 | U, TV-11 |
| FMT-14 | **Clipboard eksternal** | WHEN clipboard berisi data HTML dari editor eksternal yang didukung aplikasi Go, Editor engine shall menempelkan layer yang sama dengan golden. | P | E17 | G |
| FMT-15 | **Clipboard bukan berkas** | Desktop app shall menyebut dukungan clipboard dan dukungan berkas `.fig` sebagai dua kemampuan terpisah. | T | E15 | U |
| FMT-16 | **SVG sebagai gambar** | WHEN pengguna menempel teks SVG, Editor engine shall menyisipkannya sebagai isian gambar. | P | E17 | G |
| FMT-26 | **Teks biasa** | WHEN pengguna menempel teks biasa di kanvas, Editor engine shall membuat node text berisi teks itu. | P | E17 | G |
| FMT-17 | **SVG yang dapat diedit** | WHEN pengguna mengimpor berkas SVG sebagai vektor, Import adapter shall membuat node path, group, gradient dan text yang dapat diedit. | T | E15 | U, TV-20 |
| FMT-18 | **Gambar ke kanvas** | WHEN pengguna menjatuhkan atau menempel PNG, JPEG, WebP atau GIF di kanvas, Editor engine shall membuat node dengan isian gambar itu. | B | E17 | U |
| FMT-19 | **Impor PDF** | WHEN pengguna mengimpor PDF, Import adapter shall membuat satu halaman per halaman PDF. | T | E15 | U, TV-20 |
| FMT-20 | **Impor HTML** | WHEN pengguna mengimpor HTML, Import adapter shall membuat frame, teks dan gambar yang dapat diedit. | T | E15 | U, TV-20 |
| FMT-21 | **Batas tempel** | IF data tempel melampaui 256 MiB per bagian terdekompresi, THEN Editor engine shall membatalkan tempel dengan pesan batas. | P | E17 | G |
| FMT-25 | **Batas node terlihat** | IF data tempel melampaui 100.000 node atau 64 tingkat layer, THEN Editor engine shall menyebut jumlah node yang tidak dibawa. | B | E17 | U |
| FMT-22 | **Impor dapat dibatalkan** | WHILE impor berjalan, Desktop app shall menampilkan kemajuan dan menerima pembatalan. | T | E15 | U |
| FMT-23 | **Ekstensi asing** | IF `open_document` atau CLI menerima jalur berekstensi asing yang belum ada, THEN Document engine shall menolak membuat berkas itu. | B | E10 | U |
| FMT-24 | **Tambah format** | WHERE adapter baru dipasang, Desktop app shall memuatnya tanpa perubahan pada Document engine. | B | E14 | A |

### Matriks kemampuan format

Isi sel: **Go** = sudah ada di aplikasi Go; **B** = wajib saat cutover; **T** = bertahap; **TV** = menunggu bukti teknis; **–** = tidak direncanakan. Tidak ada format eksternal yang dijanjikan lossless.

| Format | Open/read | Import | Edit | Save | Export | Visual fidelity | Semantic fidelity | Round-trip | Laporan fitur |
|---|---|---|---|---|---|---|---|---|---|
| `.nala` native | B | – | B | B | B | B | B | B | B |
| `.nala` 2.19 | Go | B | Go | Go, atau native menurut OQ-6 | B | Go | Go | Go, tanpa fitur native | B |
| `.pen` | Go | Go | Go | Go | Go | Go | Go | Go, tanpa fitur native | B |
| `.fig` | T, TV-11 | T, TV-11 | T, lewat `.nala` | – | – ([OQ-5](prd-native-blood.md#keputusan-maintainer)) | T, TV-11 | T, TV-11 | – | T |
| Clipboard eksternal | – | Go, sebagian | Go, lewat dokumen | – | – | Go | Go, sebagian | – | B |
| `.svg` | – | Go sebagai gambar; T sebagai vektor | T | – | Go | Go | T | – | T |
| `.pdf` | – | T, TV-20 | T | – | Go | Go | – | – | T |
| `.png`, `.jpg`, `.webp` | – | Go sebagai isian; B lewat kanvas | – | – | Go | Go | – | – | B |
| `.html` | – | T, TV-20 | T | – | Go | Go | – | – | T |

## Editor engine (EDT)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| EDT-1 | **Undo dan redo** | Editor engine shall menyimpan sedikitnya 100 langkah undo per dokumen. | P | E02 | G |
| EDT-2 | **Undo persis** | WHEN pengguna melakukan undo, Editor engine shall memulihkan isi dokumen sebelum langkah itu, termasuk urutan properti. | P | E02 | G |
| EDT-3 | **Penggabungan edit** | WHEN pengguna mengubah properti yang sama berturut-turut, Editor engine shall menggabungnya menjadi satu langkah undo. | P | E02 | G |
| EDT-4 | **Batas penggabungan** | WHEN dokumen disimpan, Editor engine shall memulai langkah undo baru untuk edit berikutnya. | P | E03 | G |
| EDT-5 | **Drag satu langkah** | WHEN pengguna menyelesaikan drag, Editor engine shall mencatat seluruh drag sebagai satu langkah undo. | P | E02 | G |
| EDT-6 | **Edit agen saat drag** | WHEN agen mengubah dokumen di tengah drag pengguna, Editor engine shall mempertahankan kedua perubahan sebagai langkah undo terpisah. | P | E08 | G, TV-17 |
| EDT-7 | **Batch utuh** | IF satu operasi dalam batch gagal, THEN Editor engine shall membatalkan seluruh batch. | P | E02 | G |
| EDT-8 | **Edit pengguna saat skrip** | WHILE skrip agen berjalan, Editor engine shall menahan edit pengguna lalu menerapkannya setelah skrip selesai atau dibatalkan. | P | E07 | G, TV-17 |
| EDT-9 | **Konflik dilaporkan** | IF edit yang tertahan tidak lagi dapat diterapkan, THEN Editor engine shall memberi tahu pengguna edit mana yang gagal. | B | E08 | U |
| EDT-10 | **Klik** | WHEN pengguna mengklik di dalam frame teratas, Editor engine shall memilih anak langsung frame itu, atau mempertahankan tingkat yang sudah dimasuki pengguna. | P | E02 | D, U |
| EDT-38 | **Klik ganda** | WHEN pengguna mengklik ganda, Editor engine shall memilih objek satu tingkat lebih dalam dari seleksi. | P | E02 | D, U |
| EDT-39 | **Klik terdalam** | WHEN pengguna melakukan Ctrl/Cmd+klik, Editor engine shall memilih objek terdalam di bawah pointer. | P | E02 | D, U |
| EDT-40 | **Area kosong artboard** | WHEN pengguna menarik dari area kosong frame teratas yang berisi, belum terpilih dan tanpa auto layout, Editor engine shall memulai marquee tanpa memilih frame itu. | P | E02 | D, U |
| EDT-11 | **Multi-seleksi** | WHEN pengguna menekan Shift sambil mengklik, Editor engine shall menambah atau melepas objek dari seleksi. | P | E02 | U |
| EDT-12 | **Marquee** | WHEN pengguna menarik kotak seleksi, Editor engine shall memilih objek yang menyentuh kotak itu, termasuk objek yang diputar. | P | E02 | G |
| EDT-13 | **Hit test sesuai gambar** | Editor engine shall menentukan objek di bawah pointer dari bentuk tergambar, stroke, urutan dan clipping. | P | E02 | G |
| EDT-14 | **Pindah** | WHEN pointer bergerak melebihi 4 px layar, Editor engine shall memindahkan seleksi mengikuti pointer. | P | E02 | U |
| EDT-41 | **Kunci sumbu** | WHILE Shift ditekan saat memindah, Editor engine shall membatasi gerakan ke satu sumbu. | P | E02 | U |
| EDT-42 | **Duplikasi saat pindah** | WHILE Alt ditekan saat memindah, Editor engine shall memindahkan salinan dan membiarkan objek asal. | P | E02 | U |
| EDT-15 | **Snapping** | WHILE pengguna memindah objek tanpa menekan Ctrl/Cmd, Editor engine shall menempelkan tepi dan pusat ke target dalam 5 px layar dan menampilkan garis bantunya. | P | E02 | U |
| EDT-43 | **Snapping saat resize** | WHILE pengguna mengubah ukuran, Editor engine shall menempelkan tepi yang ditarik ke target dalam 5 px layar. | T | E02 | U |
| EDT-16 | **Ukur jarak** | WHILE Alt ditekan di atas objek lain, Desktop app shall menampilkan jarak antara seleksi dan objek itu. | P | E02 | U |
| EDT-17 | **Resize** | Editor engine shall mengubah ukuran lewat delapan handle dengan Shift untuk rasio dan Alt untuk pusat. | P | E02 | U |
| EDT-18 | **Resize multi-seleksi** | WHEN pengguna mengubah ukuran beberapa objek, Editor engine shall menskalakan ukuran dan posisi secara proporsional. | P | E02 | U |
| EDT-19 | **Rotasi** | Editor engine shall memutar satu objek dengan sudut bebas, atau dalam kelipatan 15° saat Shift ditekan. | P | E02 | U |
| EDT-20 | **Radius di kanvas** | Editor engine shall mengubah radius satu sudut atau semua sudut dari handle di kanvas. | P | E02 | U |
| EDT-21 | **Flip** | Editor engine shall membalik objek secara horizontal dan vertikal. | P | E02 | G |
| EDT-22 | **Align** | Editor engine shall meratakan objek ke enam arah terhadap induk, gabungan seleksi atau anaknya. | P | E02 | G |
| EDT-23 | **Distribute** | Editor engine shall membagi jarak objek terpilih secara merata menurut sumbu. | T | E02 | U |
| EDT-24 | **Group dan wrap** | Editor engine shall membungkus seleksi menjadi group atau frame dan membongkarnya kembali tanpa menggeser gambar. | P | E02 | G |
| EDT-25 | **Reparent** | WHEN objek berpindah induk, Editor engine shall mempertahankan posisi tergambarnya dalam toleransi 0,05 unit. | P | E02 | G |
| EDT-26 | **Urutan lapisan** | Editor engine shall memindahkan objek naik, turun, ke depan dan ke belakang di dalam induknya. | P | E02 | G |
| EDT-27 | **Auto layout otomatis** | WHEN pengguna menambah auto layout, Editor engine shall menyimpulkan arah, gap, padding dan alignment dari posisi yang ada. | P | E02 | G |
| EDT-28 | **Nudge** | WHEN pengguna menekan tombol panah, Editor engine shall menggeser seleksi 1 unit, 10 unit dengan Shift, atau mengurutkan anak di dalam auto layout. | P | E02 | U |
| EDT-29 | **Gambar bentuk** | Editor engine shall membuat frame, rectangle, ellipse dan text dengan drag atau klik di dalam frame di bawah pointer. | P | E02 | U |
| EDT-30 | **Pen tool** | Editor engine shall membuat path dengan titik sudut, handle lengkung, kontur ganda dan penutupan kontur. | P | E02 | G |
| EDT-31 | **Edit titik path** | Editor engine shall memilih, memindah, menambah, menghapus dan mengubah jenis titik pada path yang ada. | P | E02 | G |
| EDT-32 | **Salin antar dokumen** | WHEN pengguna menempel objek dari dokumen lain, Editor engine shall membawa variabel, tema dan komponen yang dipakainya dalam satu langkah undo. | P | E06 | G |
| EDT-33 | **Bentrok nama saat tempel** | IF dokumen tujuan sudah memiliki variabel bernama sama, THEN Editor engine shall memakai nilai dokumen tujuan. | P | E06 | G |
| EDT-34 | **Kompatibel clipboard .pen** | Editor engine shall membaca data clipboard dengan atribut `data-pen-node-clipboard`. | P | E17 | G |
| EDT-35 | **Batalkan gestur** | WHEN pengguna menekan Esc saat memindah, mengubah ukuran atau memutar, Editor engine shall mengembalikan objek ke keadaan sebelum gestur. | B | E02 | U |
| EDT-36 | **Operasi boolean** | Editor engine shall menggabung, mengurangi, mengiris dan mengecualikan bentuk secara non-destruktif. | T | E05 | U |
| EDT-37 | **Kunci objek** | Editor engine shall mengunci objek dari seleksi dan edit di kanvas. | T | E02 | U |

## Layout engine (LAY)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| LAY-1 | **Layout bebas** | Layout engine shall menempatkan anak frame dengan `layout: "none"` pada koordinatnya sendiri. | P | E01 | G |
| LAY-14 | **Nilai bawaan frame** | WHEN frame tidak menyebut layout atau ukuran, Layout engine shall memakai layout horizontal dan ukuran fit content. | P | E01 | G |
| LAY-2 | **Layout baris dan kolom** | Layout engine shall menyusun anak secara horizontal atau vertikal dengan gap dan padding satu, dua atau empat nilai. | P | E01 | G |
| LAY-3 | **Fit content** | Layout engine shall mengukur frame `fit_content` dari anak dalam alur, tanpa anak absolut dan tanpa anak fill. | P | E01 | G |
| LAY-4 | **Fill container** | Layout engine shall membagi sisa ruang rata ke anak `fill_container` dengan minimum 1 px. | P | E01 | G |
| LAY-5 | **Posisi absolut** | Layout engine shall mengeluarkan anak `absolute` dari alur layout. | P | E01 | G |
| LAY-6 | **Justify dan align** | Layout engine shall mendukung start, center, end, space_between dan space_around, dengan gap diabaikan untuk dua yang terakhir. | P | E01 | G |
| LAY-7 | **Objek berputar** | Layout engine shall menempatkan anak yang diputar atau dibalik menurut kotak pembatasnya. | P | E01 | G |
| LAY-8 | **Ukuran teks** | Layout engine shall mengukur teks auto, fixed-width dan fixed-width-height dari hasil Typography engine. | P | E04 | G, TV-6 |
| LAY-9 | **Akurasi** | Layout engine shall menghasilkan kotak yang berbeda paling banyak `1e-6 × max(1, nilai)` dari golden Go untuk fixture tanpa teks. | P | E01 | G |
| LAY-10 | **Invalidasi benar** | WHEN sebagian dokumen berubah, Layout engine shall menghasilkan kotak yang sama dengan penghitungan ulang penuh. | P | E02 | U |
| LAY-11 | **Status terpotong** | Layout engine shall menandai objek yang terpotong sebagian atau seluruhnya oleh induknya. | P | E09 | G |
| LAY-12 | **Constraints** | Layout engine shall menyesuaikan posisi dan ukuran anak menurut constraint saat induk dengan `layout: "none"` berubah ukuran. | T | E14 | U |
| LAY-13 | **Wrap** | Layout engine shall memindahkan anak ke baris berikutnya saat ruang sumbu utama habis. | T | E14 | U |

## Komponen, variabel dan library (CMP)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| CMP-1 | **Instance mengikuti definisi** | WHEN definisi komponen berubah, Document engine shall memperbarui setiap instance kecuali nilai yang di-override. | P | E06 | G |
| CMP-2 | **Override bersarang** | WHEN pengguna mengubah anak instance, Document engine shall menyimpan override pada instance dengan jalur ID anak itu. | P | E06 | G |
| CMP-3 | **Batas edit instance** | IF pengguna menghapus, memindah atau menyisipkan node di dalam instance, THEN Editor engine shall menolak dan menawarkan Hide. | P | E06 | U |
| CMP-4 | **Komponen hilang** | IF instance merujuk komponen yang tidak ada, THEN Document engine shall mempertahankan rujukannya dan melaporkannya sebagai node penanda di kanvas. | P | E06 | G |
| CMP-5 | **Rujukan melingkar** | IF rujukan komponen melingkar, THEN Document engine shall menghentikan ekspansi tanpa menggagalkan pembukaan dokumen. | P | E06 | G |
| CMP-18 | **Slot** | WHEN frame slot kosong, Graphics engine shall menggambar penanda slot, dengan warna berbeda di dalam instance. | P | E06 | G |
| CMP-19 | **Variabel hilang terlihat** | IF nama variabel tidak ditemukan, THEN Desktop app shall menampilkan nama variabel dan node yang memakainya. | B | E06 | U |
| CMP-6 | **Detach** | WHEN pengguna melepas instance, Editor engine shall menggantinya dengan node biasa yang tampil sama. | B | E06 | U |
| CMP-7 | **Peringatan hapus definisi** | WHEN pengguna menghapus komponen yang masih dipakai, Desktop app shall menampilkan jumlah instance yang terdampak sebelum menghapus. | B | E06 | U |
| CMP-8 | **Variabel** | Document engine shall mendukung variabel color, number, string dan boolean yang dapat diikat ke properti dengan `$nama`. | P | E06 | G |
| CMP-9 | **Tema** | Document engine shall memilih nilai variabel menurut tema subtree dengan aturan kecocokan aplikasi Go. | P | E06 | G |
| CMP-10 | **Variabel hilang** | IF nama variabel tidak ditemukan, THEN Document engine shall mempertahankan teks `$nama` apa adanya. | P | E06 | G |
| CMP-11 | **Library** | Document engine shall memuat komponen dan variabel library ber-alias dalam lingkup library itu. | P | E06 | G |
| CMP-12 | **Library gagal dimuat** | IF library tidak dapat dimuat, THEN Desktop app shall menampilkan alias dan penyebabnya. | B | E06 | U |
| CMP-13 | **Panel variabel** | Desktop app shall menyediakan panel untuk membuat, mengubah, mengganti nama dan menghapus variabel serta mode. | T | E06 | U |
| CMP-14 | **Panel komponen** | Desktop app shall menyediakan daftar komponen yang dapat dicari dan disisipkan sebagai instance. | T | E06 | U |
| CMP-15 | **Varian di UI** | Desktop app shall membuat komponen bervarian dan mengganti varian instance. | T | E06 | U |
| CMP-16 | **Shared style di UI** | Desktop app shall membuat, menerapkan dan melepas shared style. | T | E06 | U |
| CMP-17 | **Reset override** | Desktop app shall mengembalikan satu atau semua override instance ke nilai definisinya. | T | E06 | U |

## Graphics engine (GFX)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| GFX-1 | **Bentuk** | Graphics engine shall menggambar semua bentuk pada DOC-1, termasuk busur, cincin, fill rule dan radius per sudut. | P | E01 | G, TV-4 |
| GFX-2 | **Fill bertumpuk** | Graphics engine shall menggambar beberapa fill per node menurut urutan, opacity dan blend mode masing-masing. | P | E01 | G |
| GFX-3 | **Gradient** | Graphics engine shall menggambar gradient linear, radial dan angular dengan pusat, ukuran dan rotasi. | P | E05 | G |
| GFX-4 | **Mesh gradient** | Graphics engine shall menggambar mesh gradient bicubic dengan handle. | P | E05 | G |
| GFX-5 | **Isian gambar** | Graphics engine shall menggambar PNG, JPEG, GIF, WebP dan SVG dengan mode stretch, fill dan fit. | P | E01 | G, TV-12 |
| GFX-6 | **Gambar hilang** | IF gambar tidak dapat dimuat, THEN Graphics engine shall menggambar pola penanda, dan tidak menggambar apa pun selama gambar masih diunduh. | P | E01 | G |
| GFX-7 | **Stroke** | Graphics engine shall menggambar stroke inner, center dan outer dengan cap, join dan lebar per sisi. | P | E01 | G |
| GFX-8 | **Stroke putus-putus** | Graphics engine shall menggambar stroke dokumen dengan pola putus-putus. | T | E05 | U |
| GFX-9 | **Efek** | Graphics engine shall menggambar drop shadow, inner shadow, layer blur dan background blur. | P | E05 | G |
| GFX-10 | **Blend mode** | Graphics engine shall mendukung 17 blend mode per paint yang dikenal aplikasi Go. | P | E05 | G |
| GFX-11 | **Clip** | Graphics engine shall memotong isi frame menurut bentuk dan radiusnya. | P | E01 | G |
| GFX-12 | **Mask** | Graphics engine shall menerapkan node mask alpha dan luminance dalam dokumen `.nala`. | T | E05 | U |
| GFX-13 | **SVG impor** | Graphics engine shall menggambar mask, clip, pattern, filter dan teks di dalam gambar SVG yang didukung aplikasi Go. | P | E05 | G |
| GFX-14 | **Ikon** | Graphics engine shall menggambar ikon Lucide, Feather, Phosphor dan Material Symbols dengan fill apa pun. | P | E05 | G |
| GFX-15 | **Shader** | Graphics engine shall menjalankan shader fragment WebGL 1 dan 2 beserta anotasi input yang didukung aplikasi Go. | P | E05 | G, TV-5 |
| GFX-16 | **Shader gagal** | IF shader gagal dikompilasi atau digambar, THEN Graphics engine shall menggambar arsir merah dan menulis baris kesalahannya ke log. | P | E05 | G |
| GFX-17 | **Tanpa GPU** | IF tidak ada adapter GPU yang dapat dipakai, THEN Graphics engine shall menggambar dokumen lewat jalur perangkat lunak. | P | E05 | U, W, TV-5 |
| GFX-18 | **Perangkat GPU hilang** | IF perangkat GPU hilang, THEN Graphics engine shall membuat ulang perangkat tanpa menutup aplikasi. | B | E05 | U, W, TV-5 |
| GFX-19 | **Repaint sebagian** | WHEN sebagian dokumen berubah, Graphics engine shall menghasilkan frame yang berbeda paling banyak 1 level per kanal dari render penuh. | P | E02 | G |
| GFX-20 | **Zoom tajam** | WHILE zoom berlangsung, Graphics engine shall menampilkan isi dokumen pada setiap frame dan berakhir dengan frame tajam. | P | E01 | U, W |
| GFX-21 | **Frame dokumen lama** | IF frame berasal dari dokumen yang sudah diganti, THEN Graphics engine shall tidak menampilkannya. | P | E01 | U |
| GFX-22 | **Culling** | Graphics engine shall melewati node di luar viewport tanpa mengubah piksel di dalam viewport. | P | E01 | G |
| GFX-23 | **High-DPI** | Graphics engine shall menggambar pada kerapatan piksel layar tempat jendela berada. | P | E01 | W, TV-1 |
| GFX-24 | **Animasi sisip** | WHEN agen menyisipkan layer, Graphics engine shall menampilkan gerak masuk kecuali reduced motion aktif. | P | E08 | U |
| GFX-25 | **Warna konsisten** | Graphics engine shall menghasilkan warna yang sama untuk kanvas dan ekspor raster dari node yang sama. | P | E12 | G |

## Typography engine (TXT)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| TXT-1 | **Font sistem** | Typography engine shall menemukan font TTF, OTF, TTC dan OTC yang terpasang di Windows, macOS dan Linux. | P | E04 | U, W |
| TXT-2 | **Font unduhan** | WHEN dokumen memakai font yang tidak terpasang, Typography engine shall mengunduhnya dari sumber font terbuka yang dipakai aplikasi Go dan menyimpannya di cache. | P | E04 | U |
| TXT-3 | **Font tiba** | WHEN font selesai diunduh, Typography engine shall mengukur ulang teks terkait tanpa menandai dokumen kotor. | P | E04 | G |
| TXT-4 | **Variable font** | Typography engine shall menerapkan sumbu bobot variable font. | P | E04 | G, TV-7 |
| TXT-5 | **Sumbu lain** | Typography engine shall menerapkan sumbu variable font selain bobot. | T | E04 | U |
| TXT-6 | **Shaping** | Typography engine shall menerapkan kerning, ligature, tanda gabung dan aksara kompleks sesuai fitur font. | P | E04 | G, TV-6 |
| TXT-7 | **Bidi** | Typography engine shall menyusun teks kanan-ke-kiri dan campuran sesuai golden. | P | E04 | G, TV-6 |
| TXT-8 | **Fallback** | IF font tidak memiliki sebuah karakter, THEN Typography engine shall memakai font pengganti menurut aksaranya. | P | E04 | G |
| TXT-9 | **Fallback aksara luas** | Typography engine shall menyediakan font pengganti untuk Devanagari, Bengali, Tamil, Telugu, Khmer, Lao, Myanmar dan Ethiopic. | T | E04 | U |
| TXT-10 | **Emoji** | Typography engine shall menggambar emoji monokrom dalam warna teks. | P | E04 | G |
| TXT-11 | **Emoji berwarna** | Typography engine shall menggambar emoji berwarna di kanvas dan ekspor. | T | E04 | U |
| TXT-12 | **Pemenggalan baris** | Typography engine shall memenggal baris menurut UAX #14 dan memecah kata yang lebih panjang dari baris di antara cluster. | P | E04 | G |
| TXT-13 | **Gaya teks** | Typography engine shall menerapkan ukuran, bobot, italic, line height, letter spacing, underline, strikethrough, perataan horizontal dan vertikal. | P | E04 | G |
| TXT-14 | **Isian teks** | Typography engine shall menggambar teks dengan beberapa fill dan stroke. | P | E04 | G |
| TXT-19 | **Gaya campuran** | Typography engine shall mengukur, menggambar dan mengekspor node text yang memuat beberapa gaya. | B | E14 | U |
| TXT-20 | **Edit teks di tempat** | WHILE pengguna mengedit teks, Desktop app shall menampilkan bungkus baris dan gaya pada posisi akhirnya di kanvas. | B | E04 | U, W |
| TXT-21 | **Ukur sama dengan gambar** | Typography engine shall menghasilkan lebar ukur yang sama dengan lebar gambar untuk teks campuran arah. | B | E04 | U, TV-6 |
| TXT-15 | **Edit teks di kanvas** | WHEN pengguna mengedit teks di kanvas, Desktop app shall menampilkan editor teks di atas node itu dengan kursor dan seleksi. | P | E04 | U, W |
| TXT-16 | **IME** | WHILE pengguna mengetik dengan IME, Desktop app shall menampilkan teks komposisi di posisi kursor. | P | E04 | W, TV-2 |
| TXT-17 | **Font hilang terlihat** | IF font dokumen tidak tersedia dan tidak dapat diunduh, THEN Desktop app shall menampilkan nama font dan penggantinya. | B | E04 | U |
| TXT-18 | **Lisensi font** | IF izin penyematan sebuah font melarang ekspor tertanam, THEN Export engine shall memperingatkan pengguna sebelum menulis PDF. | B | E12 | U |

## UX desktop (UIX)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| UIX-1 | **Home** | WHEN aplikasi dibuka tanpa dokumen, Desktop app shall menampilkan Home dengan templat Design, Slide deck, Mobile dan Empty. | P | E03 | U |
| UIX-2 | **Dokumen terbaru** | Desktop app shall menampilkan sampai delapan dokumen terbaru yang masih ada. | P | E03 | U |
| UIX-3 | **Jaga perubahan saat ganti** | IF pengguna membuka atau membuat dokumen saat ada perubahan belum tersimpan, THEN Desktop app shall menawarkan Cancel, Don't save dan Save. | P | E03 | U |
| UIX-4 | **Jaga perubahan saat keluar** | IF pengguna menutup jendela atau keluar saat ada perubahan belum tersimpan, THEN Desktop app shall menawarkan Cancel, Don't save dan Save. | B | E03 | U, W |
| UIX-5 | **Ganti dokumen saat sibuk** | WHILE agen, skrip, AI Pen atau ekspor berjalan, Desktop app shall menolak pergantian dokumen dan menyebut alasannya. | P | E03 | U |
| UIX-6 | **Jendela native** | Desktop app shall memakai bingkai jendela OS dan memulihkan ukuran serta posisi terakhir di dalam area kerja. | P | E01 | W, TV-1 |
| UIX-7 | **Pindah monitor** | WHEN jendela berpindah ke monitor dengan DPI berbeda, Desktop app shall menyesuaikan skala UI dan kanvas. | P | E01 | W, TV-1 |
| UIX-8 | **Kanvas tak terbatas** | Desktop app shall menggeser kanvas lewat Space, tombol tengah, alat Hand, roda dan gestur trackpad. | P | E01 | U, W |
| UIX-9 | **Zoom** | WHEN pengguna melakukan zoom, Desktop app shall mempertahankan titik di bawah pointer dalam rentang 0,02× sampai 64×. | P | E01 | U |
| UIX-10 | **Alat** | Desktop app shall menyediakan alat Move, Frame, Rectangle, Ellipse, Text, Pen dan Hand. | P | E02 | U |
| UIX-11 | **Pintasan keyboard** | Desktop app shall mendukung setiap pintasan pada [daftar pintasan parity](parity-matrix.md#daftar-pintasan). | P | E02 | U |
| UIX-12 | **Fokus teks** | WHILE bidang teks memegang fokus, Desktop app shall meneruskan tombol ke bidang itu dan menahan pintasan editor selain Ctrl+S, Ctrl+Shift+S, Ctrl+Enter dan Ctrl+L. | P | E02 | U |
| UIX-13 | **Panel Layers** | Desktop app shall menampilkan pohon layer dengan expand, reveal, rename, hide, urut ulang, reparent dan navigasi keyboard. | P | E02 | U |
| UIX-14 | **Inspector** | Desktop app shall mengedit posisi, ukuran, layout, teks, ikon, fill, stroke, radius, efek, komponen dan ekspor dari Inspector. | P | E02 | U |
| UIX-15 | **Nilai campuran** | WHEN seleksi memiliki posisi, rotasi, opacity, ukuran atau fill yang berbeda, Inspector shall menampilkan status Mixed dan menerapkan nilai baru ke semua objek terpilih. | P | E02 | U |
| UIX-16 | **Bidang angka** | Inspector shall mengubah angka lewat ketik, panah, Shift+panah dan tarik label. | P | E02 | U |
| UIX-17 | **Picker visual** | Inspector shall menyediakan picker visual untuk warna, gradient, gambar, font dan ikon. | T | E02 | U |
| UIX-18 | **Tab Slides** | Desktop app shall menampilkan thumbnail slide menurut urutan dan status tampil yang sama dengan mode presentasi. | B | E13 | U |
| UIX-19 | **Presentasi** | WHEN pengguna memulai presentasi, Desktop app shall menampilkan slide memenuhi jendela dari slide terpilih dengan navigasi keyboard dan mouse. | P | E13 | U, W |
| UIX-35 | **Layar penuh OS** | WHEN pengguna memilih layar penuh saat presentasi, Desktop app shall memakai seluruh layar monitor. | B | E13 | W |
| UIX-20 | **Urut slide** | Desktop app shall menambah, menghapus dan mengurutkan slide dari tab Slides. | T | E13 | U |
| UIX-21 | **Menu konteks** | WHEN pengguna klik kanan, Desktop app shall menampilkan aksi untuk objek di bawah pointer, termasuk melampirkan ke chat agen. | P | E08 | U |
| UIX-22 | **Notifikasi** | Desktop app shall menampilkan pesan sukses sementara dan menahan setiap pesan kesalahan sampai pengguna menutupnya. | B | E03 | U |
| UIX-23 | **Status lengkap** | Desktop app shall menyediakan tampilan loading, kosong, gagal dan pulih untuk Home, kanvas, panel agen, browser dan ekspor. | B | E03 | U |
| UIX-24 | **Nama kontrol** | Desktop app shall memberi setiap kontrol interaktif nama dan peran aksesibilitas. | P | E01 | U |
| UIX-25 | **Keyboard penuh** | Desktop app shall membuat setiap kontrol dapat dicapai dengan Tab dan dijalankan dengan Enter atau Space, dengan indikator fokus. | P | E02 | U |
| UIX-26 | **Kontras** | Desktop app shall memenuhi kontras teks WCAG AA pada seluruh UI. | P | E02 | U |
| UIX-27 | **Pembaca layar** | Desktop app shall mengekspos kontrolnya ke UI Automation di Windows, VoiceOver di macOS dan AT-SPI di Linux. | P | E02 | W, TV-2, TV-19 |
| UIX-28 | **Reduced motion** | WHILE OS meminta reduced motion, Desktop app shall menghentikan animasi UI dan kanvas. | P | E02 | U |
| UIX-29 | **Jendela kecil** | WHILE jendela berukuran 1024×640 atau lebih, Desktop app shall menjaga composer, ekspor dan kontrol panel dapat dicapai. | P | E02 | U |
| UIX-30 | **Tema gelap** | Desktop app shall mempertahankan tema gelap dengan kanvas terang. | P | E01 | U |
| UIX-31 | **Tema terang** | Desktop app shall menyediakan tema terang. | T | E02 | U |
| UIX-32 | **Buka dari OS** | WHEN pengguna membuka berkas `.nala` dari pengelola berkas atau command line, Desktop app shall membuka dokumen itu. | B | E16 | W |
| UIX-33 | **Mode tangkap layar** | WHERE flag kompatibilitas perekaman dipakai, Desktop app shall terekam oleh perekam layar tanpa area hitam atau kosong. | P | E16 | W |
| UIX-34 | **Dialog berkas native** | WHEN pengguna memilih Open, Desktop app shall memakai dialog berkas OS dengan filter `.nala` dan `.pen`. | P | E03 | W, TV-2 |
| UIX-36 | **Save As lengkap** | WHEN pengguna memilih Save As, Desktop app shall membiarkan pengguna memilih folder, nama dan format berkas di dialog OS. | B | E03 | W, TV-2 |
| UIX-37 | **Daftar halaman** | Desktop app shall menampilkan daftar halaman untuk berpindah, menambah, mengganti nama, mengurutkan dan menghapus halaman. | B | E14 | U |
| UIX-38 | **Gaya pada rentang teks** | WHEN pengguna memilih sebagian teks, Inspector shall menerapkan gaya hanya pada rentang itu. | B | E14 | U |

## Script engine (SCR)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| SCR-1 | **Host functions** | Script engine shall menyediakan Insert, Copy, Update, Replace, Move, Delete, SetVariables, GetVariables, Print, FindEmptySpace, Generate, Get dan `document`. | P | E07 | G |
| SCR-25 | **Screenshot dari skrip** | WHEN skrip memanggil TakeScreenshot, Script engine shall melampirkan PNG pada jawaban `execute`. | P | E07 | G |
| SCR-26 | **Export dari skrip** | Script engine shall menyediakan Export dengan argumen aplikasi Go. | P | E12 | G |
| SCR-2 | **Mode non-strict** | WHEN skrip memberi nilai pada nama yang belum dideklarasikan, Script engine shall membuat variabel global seperti mode non-strict ECMAScript. | P | E07 | G, TV-3 |
| SCR-3 | **Global per agen** | Script engine shall membawa nilai global yang dapat diserialisasi ke panggilan berikutnya dari agen yang sama. | P | E07 | G |
| SCR-4 | **Yang tidak terbawa** | Script engine shall tidak membawa fungsi, `let`, `const`, `class` dan `undefined` ke panggilan berikutnya. | P | E07 | G |
| SCR-5 | **Isolasi agen** | Script engine shall memisahkan global setiap agen. | P | E07 | G |
| SCR-6 | **Promise** | Script engine shall menunggu seluruh pekerjaan Promise sebelum menyatakan panggilan selesai. | P | E07 | G, TV-3 |
| SCR-7 | **Rejection** | IF Promise ditolak tanpa penanganan, THEN Script engine shall menggagalkan panggilan. | P | E07 | G |
| SCR-8 | **Batas waktu** | IF panggilan `execute` melewati 30 detik, THEN Script engine shall menghentikannya. | P | E07 | G |
| SCR-9 | **Batas memori** | IF heap panggilan `execute` melewati 64 MiB, THEN Script engine shall menggagalkan panggilan tanpa menghentikan aplikasi. | P | E07 | G, TV-3 |
| SCR-10 | **Batas stack** | IF rekursi skrip melewati batas stack, THEN Script engine shall mengembalikan error yang dapat ditangkap. | P | E07 | G, TV-3 |
| SCR-11 | **Stop** | WHEN pengguna menekan Stop saat skrip berjalan atau menunggu host, Script engine shall menghentikan panggilan dalam 5 detik. | P | E07 | U, TV-3 |
| SCR-12 | **Rollback** | IF panggilan `execute` gagal atau dibatalkan, THEN Script engine shall memulihkan dokumen dan status bersihnya. | P | E07 | G |
| SCR-13 | **Satu langkah undo** | WHEN panggilan `execute` berhasil, Editor engine shall mencatat semua perubahannya sebagai satu langkah undo. | P | E07 | G |
| SCR-14 | **Perbaikan skrip** | WHEN panggilan gagal, Script engine shall memberi `editId` yang menerima perbaikan `find`/`replace`. | P | E07 | G |
| SCR-15 | **Kecocokan unik** | IF teks `find` cocok lebih dari sekali tanpa `all`, THEN Script engine shall menolak perbaikan itu. | P | E07 | G |
| SCR-16 | **Pratinjau langsung** | WHILE model menulis skrip, Script engine shall menampilkan hasil pernyataan yang sudah lengkap tanpa mengubah dokumen. | P | E08 | G |
| SCR-17 | **ID pratinjau sama** | WHEN pratinjau menjadi panggilan akhir, Script engine shall memakai ID node yang sama. | P | E08 | G |
| SCR-18 | **Deterministik** | WHERE seed diberikan, Script engine shall menghasilkan dokumen dan laporan yang sama pada setiap OS. | P | E07 | G |
| SCR-19 | **Peringatan hasil** | WHEN `execute` selesai, Script engine shall melaporkan teks tanpa fill, overflow, ukuran nol, ikon atau font hilang, kontras rendah dan nyaris sejajar. | P | E07 | G |
| SCR-20 | **Script node** | Script engine shall menjalankan node script dengan header `@schema` dan `@input` serta menghasilkan anak yang tidak disimpan. | P | E07 | G |
| SCR-21 | **Batas script node** | IF script node melewati 2 detik, 16 MiB heap atau 1.000 node, THEN Script engine shall menghentikannya dan menampilkan kartu kesalahan di kanvas. | P | E07 | G |
| SCR-22 | **Alias lama** | Script engine shall menyediakan global `nalarupa` dan `pencil` untuk script node. | P | E07 | G |
| SCR-23 | **Tanpa akses lain** | Script engine shall tidak memberi skrip akses ke berkas, jaringan atau proses di luar host functions. | P | E07 | U |
| SCR-24 | **Teks laporan** | Script engine shall mengembalikan teks laporan dan kesalahan yang sama dengan golden `exec`, kecuali pesan internal VM yang terdaftar. | P | E07 | G, TV-3 |

## Agent engine (AGT)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| AGT-1 | **Tiga backend** | Agent engine shall menjalankan agen lewat Claude API, Claude Code CLI dan provider milik pengguna. | P | E08, E18 | U, TV-8 |
| AGT-2 | **Tiga format provider** | Agent engine shall berbicara dalam format Anthropic Messages, OpenAI Chat Completions dan OpenAI Responses. | P | E18 | G, TV-8 |
| AGT-3 | **Provider tanpa kunci** | WHERE provider lokal tidak memerlukan kunci, Agent engine shall mengirim permintaan tanpa header kunci. | P | E18 | U |
| AGT-4 | **Daftar model** | Agent engine shall mengambil daftar model provider dan menerima ID model yang diketik pengguna. | P | E18 | U |
| AGT-5 | **Effort dan Fast mode** | WHERE model mendukungnya, Agent engine shall menerapkan tingkat effort dan Fast mode. | P | E08 | U |
| AGT-6 | **Login CLI** | Agent engine shall menampilkan status login CLI serta memulai, membatalkan dan mengakhirinya tanpa membaca kredensialnya. | P | E08 | U |
| AGT-7 | **Streaming utuh** | Agent engine shall membaca event SSE dengan benar untuk setiap pemotongan byte, termasuk di tengah UTF-8 dan JSON. | P | E18 | G |
| AGT-8 | **Aliran macet** | IF aliran provider diam selama 240 detik, atau 420 detik untuk effort tinggi dan gambar, THEN Agent engine shall menghentikan permintaan dan menyebut penyebabnya. | P | E18 | U |
| AGT-9 | **Coba ulang aman** | IF koneksi gagal sebelum keluaran pertama, THEN Agent engine shall mencoba ulang tanpa menggandakan perubahan dokumen. | P | E18 | U |
| AGT-10 | **Batas laju** | IF provider membalas 429 atau 5xx sebelum keluaran pertama, THEN Agent engine shall menunggu sesuai jeda yang diminta dan menampilkan status menunggu. | B | E18 | U |
| AGT-11 | **Panggilan terpotong** | IF panggilan tool terpotong batas token atau JSON-nya rusak, THEN Agent engine shall mengembalikan error ke model tanpa menjalankannya. | P | E18 | G |
| AGT-12 | **Batas giliran** | IF satu run lewat API mencapai 80 giliran, THEN Agent engine shall mengakhirinya. | P | E18 | U |
| AGT-13 | **Agen paralel** | Agent engine shall menjalankan satu sampai enam desainer sekaligus dalam mode Split atau Side by side. | P | E08 | G |
| AGT-14 | **Agen anak** | WHEN agen utama membuat agen anak, Agent engine shall membatasi tiap anak pada container-nya yang tidak bertumpuk. | P | E08 | G |
| AGT-15 | **Variabel agen anak** | IF agen anak memberi nilai pada variabel yang sudah ada, THEN Agent engine shall mengabaikan nilai itu dan menerapkan sisa perubahannya. | P | E08 | G |
| AGT-16 | **Layar lama terjaga** | WHEN satu giliran mendefinisikan ulang variabel, Agent engine shall mempertahankan tampilan layar dari giliran sebelumnya. | P | E08 | G |
| AGT-17 | **Let it cook** | WHERE pengguna mengaktifkannya, Agent engine shall membuat variasi layout atau style berturut-turut sampai jumlah yang dipilih. | P | E08 | G |
| AGT-18 | **Antrean pesan** | WHILE agen berjalan, Agent engine shall mengantre pesan baru lalu menggabungnya menjadi satu giliran. | P | E08 | G |
| AGT-19 | **Ubah antrean** | WHILE pesan mengantre, Desktop app shall mengizinkan pengguna mengubah atau menghapusnya. | T | E08 | U |
| AGT-20 | **Hentikan agen** | WHEN pengguna menekan Stop, Agent engine shall menghentikan aliran, skrip, agen anak, AI Pen dan antrean dalam 5 detik. | P | E08 | U |
| AGT-21 | **Skills** | Agent engine shall menemukan skill di folder yang dikenal aplikasi Go dan mengaktifkannya lewat `/nama`. | P | E08 | G |
| AGT-22 | **Lampiran gambar** | Agent engine shall menerima sampai sepuluh gambar PNG, JPEG, WebP atau GIF per pesan. | P | E08 | G |
| AGT-23 | **Konteks kanvas** | WHEN pengguna melampirkan node atau viewport, Agent engine shall mengirim metadata, JSON terbatas dan gambarnya. | P | E08 | G |
| AGT-24 | **Model tanpa penglihatan** | IF model tidak dapat membaca gambar, THEN Agent engine shall mengganti gambar dengan catatan teks. | P | E18 | G |
| AGT-25 | **Pemadatan konteks** | WHEN konteks melampaui jendela model, Agent engine shall memangkasnya secara deterministik tanpa memisahkan pasangan panggilan dan hasil tool. | P | E18 | G |
| AGT-26 | **Meter konteks** | Desktop app shall menampilkan pemakaian konteks dan jendela konteks yang dapat diatur pengguna. | P | E08 | U |
| AGT-27 | **Pemakaian token** | WHEN run selesai, Desktop app shall menampilkan durasi, token, cache dan jumlah giliran. | P | E08 | U |
| AGT-28 | **Biaya dari CLI** | WHERE backend melaporkan biaya, Desktop app shall menampilkan biaya itu. | P | E08 | U |
| AGT-29 | **Perkiraan biaya** | WHERE pengguna mengisi harga per token, Desktop app shall menampilkan perkiraan biaya untuk backend yang tidak melaporkannya. | T | E18 | U |
| AGT-30 | **Izin tool** | WHEN agen meminta tool di luar kumpulan yang sudah diizinkan, Desktop app shall meminta jawaban Allow, Deny atau Auto sebelum menjalankannya. Kumpulan itu: tool kanvas, WebSearch, WebFetch, Skill, berkas di folder dokumen selain dokumen terbuka, dan baca folder skill. | P | E08 | U |
| AGT-31 | **Sesi tersimpan** | Agent engine shall menyimpan percakapan, event dan pemakaian ke sesi lokal secara atomik. | P | E08 | G |
| AGT-32 | **Pulih dari sesi** | WHEN sesi dimuat setelah aplikasi berhenti mendadak, Desktop app shall menandai aktivitas yang belum selesai sebagai terhenti. | P | E08 | U |
| AGT-33 | **Masa simpan chat** | Desktop app shall menampilkan masa simpan 20 hari dan mengizinkan pengguna mengubahnya. | B | E08 | U |
| AGT-34 | **Transkrip** | Desktop app shall menampilkan markdown, thinking, kartu tool, screenshot, rencana kerja dan kesalahan dalam chat. | P | E08 | U |
| AGT-35 | **Kursor agen** | WHILE agen bekerja, Desktop app shall menampilkan kursor bernama dan sorotan pada node yang disentuh. | P | E08 | U |
| AGT-36 | **AI Pen** | WHEN AI Pen menggambar, Agent engine shall mengubah SVG yang mengalir menjadi path tanpa menambah langkah undo dan tanpa menyisakan gambar setengah jadi di riwayat. | P | E08 | G |
| AGT-37 | **Isian placeholder** | WHEN skrip memanggil Generate, Agent engine shall mengisi foto placeholder yang ditentukan oleh prompt. | P | E07 | U |
| AGT-38 | **Generasi gambar nyata** | WHERE provider gambar dikonfigurasi, Agent engine shall mengisi gambar hasil generasi. | T | E18 | U |
| AGT-39 | **Kembalikan giliran** | WHEN pengguna mengembalikan satu giliran agen, Agent engine shall membatalkan perubahan giliran itu dan mempertahankan edit pengguna. | B | E08 | U, TV-17 |
| AGT-40 | **Konflik pengembalian** | IF edit pengguna bergantung pada perubahan agen yang dikembalikan, THEN Agent engine shall mendaftar konfliknya sebelum menerapkan. | B | E08 | U |
| AGT-41 | **Panduan agen** | Agent engine shall menyediakan panduan dan enam gaya yang menjelaskan model dokumen Nalarupa yang berlaku. | P | E08 | G |
| AGT-42 | **Draf aman** | IF pengiriman pesan gagal, THEN Desktop app shall mempertahankan teks dan lampirannya. | P | E08 | U |
| AGT-43 | **Alasan berhenti** | WHEN run berakhir karena batas giliran, Desktop app shall menampilkan alasan itu dan menawarkan melanjutkan. | B | E18 | U |

## MCP server (MCP)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| MCP-1 | **Dua belas tool** | MCP server shall mendaftarkan 12 tool publik aplikasi Go dengan nama, argumen dan tipe yang sama. | P | E10 | G |
| MCP-2 | **Tool agen paralel** | WHERE agen utama berjalan paralel, MCP server shall menyediakan `spawn_agents` hanya untuk agen utama itu. | P | E10 | G |
| MCP-16 | **Tool persetujuan** | MCP server shall menyediakan `approve` hanya pada jalur ber-ID agen. | P | E10 | G |
| MCP-17 | **State dokumen untuk anak** | WHEN agen anak meminta daftar tool, MCP server shall menghilangkan `get_editor_state` dari daftar itu. | P | E10 | G |
| MCP-3 | **Kontrak HTTP** | MCP server shall mempertahankan rute, port 47700 sampai 47719 dan kode status HTTP aplikasi Go. | P | E10 | G |
| MCP-4 | **Batch** | WHEN klien mengirim batch JSON-RPC, MCP server shall membalas setiap permintaan dan melewati notifikasi. | P | E10 | G |
| MCP-5 | **Negosiasi versi** | WHEN klien mengirim `initialize`, MCP server shall mengembalikan versi protokol yang dikirim klien, atau `2025-06-18` bila klien tidak mengirimnya. | P | E10 | G |
| MCP-6 | **Kode error** | MCP server shall mengembalikan kode `-32700`, `-32601` dan `-32602` untuk kasus yang sama dengan aplikasi Go. | P | E10 | G |
| MCP-7 | **Bentuk hasil** | MCP server shall mengembalikan teks, gambar PNG dan `isError` dalam bentuk yang sama dengan aplikasi Go. | P | E10 | G |
| MCP-8 | **Atribusi** | MCP server shall mengaitkan setiap perubahan dengan agen yang memanggilnya. | P | E10 | U |
| MCP-9 | **Dokumen kotor** | IF dokumen terbuka kotor atau sibuk, THEN `open_document` shall menolak dan menyebut alasannya. | P | E10 | G |
| MCP-10 | **Pasang klien** | WHEN pengguna menekan Connect, Desktop app shall menulis konfigurasi untuk Claude Code, Cursor atau Codex tanpa menghapus entri lain. | P | E10 | U, W |
| MCP-11 | **Origin** | IF permintaan membawa `Origin` non-loopback, THEN MCP server shall menolaknya. | P | E10 | U |
| MCP-12 | **Host** | IF permintaan membawa `Host` non-loopback, THEN MCP server shall menolaknya. | B | E10 | U |
| MCP-13 | **Penambahan saja** | WHERE kemampuan baru memerlukan argumen baru, MCP server shall menambahkannya sebagai argumen opsional. | B | E10 | G |
| MCP-14 | **Token tipografi** | WHEN klien memanggil `get_reference_tokens`, MCP server shall mengembalikan token tipografi halaman referensi. | B | E11 | U |
| MCP-15 | **Token akses** | WHERE pengguna mengaktifkan perlindungan token, MCP server shall menolak klien tanpa token. | T | E10 | U |

## Browser dan referensi web (BRW)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| BRW-1 | **Ambil referensi** | WHEN agen mengambil halaman web, Browser integration shall memakai profil sementara dan mengembalikan token, layout dan screenshot. | P | E11 | U, TV-14 |
| BRW-2 | **Viewport** | Browser integration shall mendukung viewport desktop, tablet, mobile dan mode gelap. | P | E11 | U |
| BRW-3 | **Alamat terlarang** | IF halaman atau sumber dayanya menuju alamat privat, loopback, link-local atau metadata, THEN Browser integration shall memblokirnya saat koneksi dibuat. | P | E11 | U |
| BRW-4 | **Batas ambil** | IF pengambilan melewati batas waktu (30 detik, dapat diatur 3 sampai 60), 5 MiB per sumber, 20 MiB per sesi atau sepuluh redirect, THEN Browser integration shall menghentikannya. | P | E11 | U |
| BRW-5 | **Halaman terkunci** | IF halaman meminta login, CAPTCHA atau menolak bot, THEN Browser integration shall melaporkan status blocked tanpa mencoba melewatinya. | P | E11 | U |
| BRW-6 | **Anotasi** | WHEN pengguna menandai elemen di jendela browser, Browser integration shall melampirkan gambar, selector dan catatannya ke draf chat. | P | E11 | W, TV-14 |
| BRW-7 | **Isi tak tepercaya** | Browser integration shall menandai teks web sebagai konten tak tepercaya sebelum mengirimnya ke model. | P | E11 | U |
| BRW-8 | **Jaringan jendela anotasi** | Browser integration shall menerapkan BRW-3 pada setiap navigasi dan redirect di jendela anotasi. | B | E11 | U, W |
| BRW-9 | **Hapus profil** | Desktop app shall menghapus profil browser anotasi saat pengguna memintanya. | B | E11 | W |
| BRW-10 | **Proses bersih** | WHEN sesi browser berakhir atau aplikasi berhenti, Browser integration shall menghentikan seluruh proses browsernya. | P | E11 | W, TV-14 |
| BRW-11 | **Browser tidak ada** | IF browser yang didukung tidak terpasang, THEN Browser integration shall menyebut browser yang dibutuhkan. | P | E11 | U |

## Penjaga mutu desain (DQA)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| DQA-1 | **Audit aksesibilitas** | WHEN `execute` berhasil, Agent engine shall memeriksa kontras teks, headroom gelap, teks di atas gambar, kontras non-teks, ukuran target, ukuran huruf dan anatomi input. | P | E09 | G |
| DQA-2 | **Saran perbaikan** | WHEN kontras teks gagal, Agent engine shall menyarankan warna yang memenuhi ambang. | P | E09 | G |
| DQA-3 | **Audit desain** | WHEN `execute` berhasil, Agent engine shall memeriksa overflow, warna yang menyimpang dari variabel, elemen bersama yang hilang dan pergeseran permukaan. | P | E09 | G |
| DQA-4 | **Penilaian TypeSafe** | WHERE pengguna mengaktifkannya dengan kunci sendiri, Agent engine shall menilai layar yang berubah pada akhir giliran. | P | E09 | U |
| DQA-5 | **Yang dikirim ke TypeSafe** | Agent engine shall mengirim hanya gambar layar ke TypeSafe dan menyebutkan pengiriman itu di pengaturan. | P | E09 | U |
| DQA-6 | **Hasil usang** | IF layar berubah sebelum nilai tiba, THEN Agent engine shall membuang nilai itu. | P | E09 | G |
| DQA-7 | **Revisi dan rollback** | IF revisi otomatis menurunkan skor atau memperburuk aksesibilitas, THEN Agent engine shall mengembalikan layar itu dan mempertahankan edit pengguna. | P | E09 | G |
| DQA-8 | **Eval agen** | Tool design-eval shall menjalankan delapan brief tetap dan membandingkan dua eval run termasuk tanda sameness. | P | E09 | D |

## Export engine (EXP)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| EXP-1 | **Format** | Export engine shall mengekspor PNG, JPEG, WebP, SVG, PDF, HTML dengan CSS dan format `html-tailwind`. | P | E12 | G |
| EXP-2 | **Skala dan ukuran** | Export engine shall menerima skala 0,05 sampai 8 dan sisi 1 sampai 8.192 px. | P | E12 | G |
| EXP-3 | **Rasio terjaga** | IF satu sisi melampaui 8.192 px, THEN Export engine shall mengecilkan kedua sisi dengan rasio yang sama dan melaporkannya. | B | E12 | U |
| EXP-4 | **Transparansi** | Export engine shall mempertahankan transparansi pada PNG dan WebP serta meratakan JPEG ke putih. | P | E12 | G |
| EXP-5 | **PDF vektor** | Export engine shall menulis PDF dengan vektor, teks yang dapat diseleksi dan font subset, dan meraster hanya grup berfilter. | P | E12 | G, TV-13 |
| EXP-6 | **Deck PDF** | WHEN pengguna mengekspor deck, Export engine shall menulis satu PDF dengan satu halaman per slide. | P | E13 | G |
| EXP-7 | **SVG mandiri** | Export engine shall menanam gambar yang dirujuk ke dalam SVG dan menghilangkan jalur lokal. | P | E12 | G |
| EXP-8 | **HTML bersih** | Export engine shall menulis HTML dengan CSS dan flexbox tanpa skrip aktif dari ikon atau SVG. | P | E12 | G |
| EXP-9 | **HTML Tailwind** | WHEN pengguna memilih HTML+Tailwind, Export engine shall menulis class Tailwind. | T | E12 | U |
| EXP-10 | **Tunggu aset** | WHEN aset atau script node target belum siap, Export engine shall menunggu sampai 12 detik sebelum menulis. | P | E12 | G |
| EXP-11 | **Latar belakang** | WHILE ekspor berjalan, Desktop app shall tetap menerima edit pada dokumen. | P | E12 | U |
| EXP-12 | **Kemajuan dan batal** | WHILE ekspor berjalan, Desktop app shall menampilkan kemajuan dan menerima pembatalan. | B | E12 | U |
| EXP-13 | **Gagal sebagian** | IF sebagian berkas gagal, THEN Export engine shall mendaftar berkas yang berhasil dan yang gagal beserta penyebabnya. | B | E12 | U |
| EXP-14 | **Berkas utuh** | Export engine shall menaruh berkas di nama akhirnya hanya setelah berkas itu tertulis lengkap. | B | E12 | U |
| EXP-15 | **Ekspor dari skrip** | IF skrip mengekspor ke luar folder dokumen atau menimpa berkas yang tidak dibuatnya, THEN Export engine shall menolaknya. | P | E12 | G |
| EXP-16 | **Pilihan ekspor** | Desktop app shall mengatur skala, kualitas, lokasi dan nama berkas sebelum mengekspor. | T | E12 | U |
| EXP-17 | **Layer tersembunyi** | IF node yang diminta tersembunyi atau tidak ada, THEN Export engine shall melaporkannya tanpa menulis berkas kosong. | P | E12 | G |
| EXP-18 | **Hasil terverifikasi** | Test suite ekspor shall membuka kembali setiap format keluaran dengan pembaca independen dan memeriksa ukuran, halaman, teks dan font. | B | E12 | U |

## Platform, distribusi dan tooling (PLT)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| PLT-1 | **Windows** | Desktop app shall berjalan sebagai aplikasi native di Windows 10 dan 11 x64. | P | E01 | W, TV-1 |
| PLT-2 | **macOS** | Desktop app shall berjalan sebagai aplikasi native di macOS 15 atau lebih baru dengan Apple Silicon. | P | E16 | W, TV-15 |
| PLT-3 | **Linux** | Desktop app shall berjalan sebagai aplikasi native di Linux x64 pada X11 dan Wayland. | P | E16 | W, TV-19 |
| PLT-23 | **Pratinjau berdampingan** | WHERE build pratinjau dipakai, Desktop app shall memakai nama aplikasi dan folder data yang terpisah dari aplikasi Go. | B | E01 | U, W |
| PLT-4 | **CLI exec** | CLI shall menyediakan `exec` dengan argumen aplikasi Go. | P | E07 | D |
| PLT-19 | **CLI ekspor** | CLI shall menyediakan `render`, `svg` dan `html` dengan argumen aplikasi Go. | P | E12 | D |
| PLT-20 | **CLI mcp** | CLI shall menyediakan `mcp` yang menjalankan MCP server tanpa jendela. | P | E10 | D |
| PLT-21 | **CLI icon** | CLI shall menyediakan `icon` dengan argumen aplikasi Go. | P | E16 | D |
| PLT-5 | **CLI offline** | WHERE flag `--offline` dipakai, CLI shall tidak mengunduh font, ikon atau gambar yang dirujuk dokumen. | P | E07 | U |
| PLT-22 | **Offline penuh** | WHERE flag `--offline` dipakai, CLI shall menolak Generate dengan pesan yang menyebut flag itu. | B | E07 | U |
| PLT-6 | **Benchmark** | CLI `bench` shall melaporkan buka, render awal, pan, zoom, edit teks dan memori puncak dalam format yang dapat dibandingkan mesin. | B | E01 | M |
| PLT-7 | **Otomasi jendela** | WHERE build pengembangan dipakai, Desktop app shall menerima kendali otomatis untuk uji jendela nyata. | P | E01 | U, W |
| PLT-8 | **Rilis tanpa otomasi** | Release build shall tidak memuat jalur kendali otomatis pengembang di setiap OS. | P | E16 | A |
| PLT-9 | **Screenshot README** | Tool shots shall membuat screenshot README dengan folder data baru yang bebas data pribadi. | P | E16 | U |
| PLT-10 | **Installer Windows** | Installer shall memasang aplikasi, pintasan dan uninstaller serta menyediakan paket portable. | P | E16 | W |
| PLT-11 | **Uninstall aman** | WHEN pengguna menghapus aplikasi, Installer shall menghapus hanya berkas yang dipasangnya dan mempertahankan dokumen serta data pengguna. | P | E16 | W |
| PLT-12 | **Upgrade** | WHEN pengguna memasang versi baru, Installer shall mengganti versi lama tanpa menyisakan berkas aplikasi lama. | B | E16 | W, TV-15 |
| PLT-13 | **Paket macOS** | Paket macOS shall ditandatangani dan dinotarisasi menurut `docs/release-signing.md`. | P | E16 | W |
| PLT-14 | **Paket Linux** | Installer Linux shall memasang dan menghapus aplikasi per pengguna tanpa menimpa berkas yang bukan miliknya. | P | E16 | U |
| PLT-15 | **Tanda tangan Windows** | WHERE sertifikat tersedia, Installer Windows shall ditandatangani. | T | E16 | W |
| PLT-16 | **Lisensi pihak ketiga** | Paket rilis shall memuat pemberitahuan lisensi yang cocok dengan inventaris komponen asing. | P | E16 | A |
| PLT-17 | **Versi terlihat** | Desktop app dan MCP server shall melaporkan versi rilis yang sama. | P | E16 | U |
| PLT-18 | **Periksa pembaruan** | WHERE pengguna mengizinkannya, Desktop app shall memberi tahu bila versi baru tersedia. | T | E16 | U |

## Keamanan dan privasi (SEC)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| SEC-1 | **Transport rahasia** | Agent engine shall mengirim rahasia hanya lewat TLS platform atau library teraudit. | B | E18 | A, TV-8 |
| SEC-2 | **Penyimpanan rahasia** | Desktop app shall menyimpan kunci API di penyimpanan kredensial OS. | B | E18 | W, TV-9 |
| SEC-3 | **Penyimpanan tidak tersedia** | IF penyimpanan kredensial OS tidak tersedia atau terkunci, THEN Desktop app shall menahan kunci hanya di memori dan memberi tahu pengguna. | B | E18 | U, TV-9 |
| SEC-4 | **Kunci tersamar** | Desktop app shall menampilkan kunci tersimpan hanya dalam bentuk tersamar. | P | E18 | U |
| SEC-5 | **Endpoint berubah** | IF pengguna mengubah URL provider, THEN Agent engine shall meminta kunci lagi sebelum mengirim permintaan apa pun ke URL baru. | B | E18 | U |
| SEC-6 | **Redirect lintas asal** | IF provider mengalihkan permintaan ke asal lain, THEN Agent engine shall menghentikan permintaan tanpa mengirim kunci. | B | E18 | U |
| SEC-7 | **Log bebas rahasia** | Desktop app shall menyamarkan kunci, token dan header otorisasi di log, laporan crash, transkrip dan fixture. | B | E08 | U |
| SEC-8 | **Batas dekompresi** | Parser data tempel shall membatasi ukuran hasil dekompresi, jumlah node dan kedalaman. | P | E17 | U |
| SEC-9 | **Fuzzing importer** | Setiap parser data eksternal shall lulus fuzzing pada setiap kandidat rilis tanpa crash dan tanpa hang. | B | E17 | U |
| SEC-10 | **Skrip dari dokumen** | IF script node atau shader merujuk berkas di luar folder dokumen, THEN Script engine shall menolak memuatnya. | B | E07 | U |
| SEC-11 | **Izin yang jelas** | Desktop app shall menampilkan tool dan folder yang sudah diizinkan serta mencabutnya saat diminta. | B | E08 | U |
| SEC-12 | **Data keluar terdaftar** | Desktop app shall menampilkan layanan luar yang menerima data dan jenis data yang dikirim ke masing-masing. | B | E18 | U |
| SEC-13 | **Hak akses berkas data** | Desktop app shall membuat berkas pengaturan dan sesi yang hanya dapat dibaca pengguna pemiliknya. | B | E03 | U, W |
| SEC-14 | **Audit FFI** | Repository shall memuat daftar fungsi FFI beserta tujuan, aturan kepemilikan memori dan pemilik tinjauannya. | B | E16 | A |
| SEC-15 | **Dependensi terpatok** | Release build shall memakai dependensi yang dipatok ke versi dan hash. | B | E16 | A |
| SEC-16 | **Isi web dan skill** | Agent engine shall menandai teks web, isi dokumen dan isi skill sebagai data yang terpisah dari instruksi pengguna saat menyusun prompt. | B | E08 | U |
| SEC-17 | **Kunci dari environment** | WHERE `ANTHROPIC_API_KEY` atau `TYPESAFE_API_KEY` diisi dan tidak ada kunci tersimpan, Agent engine shall memakai nilai itu tanpa menyimpannya. | P | E18 | U |
| SEC-18 | **Pindai dokumen** | Test suite shall gagal bila dokumen hasil simpan memuat kunci, token, izin atau isi chat. | B | E03 | U |
| SEC-19 | **Batas semua parser** | Setiap parser berkas dan data eksternal shall memeriksa batas ukuran, jumlah node, kedalaman dan ukuran gambar sebelum mengalokasikan memori. | B | E03, E17 | U |

## Migrasi data dan pemulihan (MIG)

| ID | Nama | Requirement | Kelas | Epic | Bukti |
|---|---|---|---|---|---|
| MIG-1 | **Impor pengaturan** | WHEN aplikasi Blood pertama kali dibuka, Desktop app shall membaca pengaturan, provider, chat, dokumen terbaru dan posisi jendela dari folder data lama. | B | E16 | U, W |
| MIG-2 | **Data lama utuh** | Desktop app shall mempertahankan folder data lama dalam keadaan yang masih dapat dibaca versi asalnya. | B | E16 | D |
| MIG-3 | **Pindah kunci** | WHEN kunci lama dipindah ke penyimpanan kredensial OS, Desktop app shall meminta persetujuan pengguna sebelum menghapus salinan teks biasa. | B | E16 | U, W |
| MIG-4 | **Migrasi berulang aman** | WHEN migrasi dijalankan ulang setelah terputus, Desktop app shall menghasilkan data yang sama tanpa duplikat. | B | E16 | U |
| MIG-5 | **Laporan migrasi** | WHEN migrasi selesai, Desktop app shall mendaftar data yang dipindah, dilewati dan gagal. | B | E16 | U |
| MIG-6 | **Rilis publik lama** | Desktop app shall memigrasikan folder data yang dibuat rilis publik `0.1.0` dan `0.2.0`. | B | E16 | U, TV-15 |
| MIG-7 | **Kembali ke versi rollback** | WHEN pengguna memasang kembali versi rollback, versi itu shall membuka salinan asal dokumen dan pengaturannya. | B | E16 | D, W |
| MIG-8 | **Autosave** | WHILE dokumen kotor, Desktop app shall menulis salinan pemulihan terpisah dari berkas pengguna. | B | E03 | U |
| MIG-9 | **Tawaran pemulihan** | WHEN aplikasi dibuka setelah berhenti tidak normal, Desktop app shall menawarkan salinan pemulihan beserta waktunya. | B | E03 | U, W |
| MIG-10 | **Pulih tanpa menimpa** | WHEN pengguna memulihkan salinan, Desktop app shall membukanya sebagai dokumen belum tersimpan. | B | E03 | U |
| MIG-11 | **Simpan ke jalur baru** | WHEN pengguna menyimpan ke jalur baru, termasuk simpan pertama, Document engine shall menyalin gambar dari folder data aplikasi ke `./images/` dan memperbarui rujukan relatif lain supaya tetap menunjuk berkas asalnya, termasuk di riwayat undo. | P | E03 | G |
| MIG-12 | **Save As gagal** | IF Save As gagal, THEN Document engine shall memulihkan rujukan dan menghapus berkas yang baru dibuatnya. | P | E03 | G |
| MIG-13 | **Migrasi massal** | CLI shall mengubah satu folder dokumen lama menjadi `.nala` native beserta laporannya. | T | E14 | U |

## Persyaratan mutu terukur (QLT)

Jenis angka dibedakan supaya target tidak terbaca sebagai hasil ukur:

- **Baseline terukur**: pernah diukur dan tercatat di repository. Semua catatan yang ada bersifat sekali ukur dan sebagian besar tanpa keterangan perangkat, jadi hanya konteks.
- **Ambang tes Go**: angka yang ditegakkan tes aplikasi Go hari ini.
- **Target wajib**: harus dipenuhi untuk cutover. **Target sementara**: disetujui maintainer dan ditinjau setelah pengukuran baseline [TV-16](validation-and-cutover.md#validasi-teknis).
- **Belum diketahui**: tidak ada angka; pengukuran harus dibuat dulu.

"PC acuan" adalah PC Windows maintainer. Perbandingan dengan Go selalu memakai dokumen, aksi, font, DPI, driver dan kondisi cache yang sama.

| ID | Nama | Requirement | Jenis dan nilai hari ini | Kelas | Epic | Bukti |
|---|---|---|---|---|---|---|
| QLT-1 | **Latensi interaksi** | Desktop app shall mencapai rasio p95 input-ke-frame Blood terhadap Go pada band Passable [OKR-5](prd-native-blood.md#okrs). | Target sementara. Go: belum diketahui | P | E02 | M, TV-16 |
| QLT-2 | **Kestabilan frame** | WHILE pengguna melakukan pan atau zoom, Desktop app shall melewatkan frame paling banyak 1,10× jumlah aplikasi Go pada dokumen acuan. | Target sementara. Go: belum diketahui | P | E01 | M, TV-16 |
| QLT-3 | **Waktu mulai** | WHEN aplikasi dibuka dari keadaan dingin, Desktop app shall menampilkan Home dalam paling lama 1,10× waktu aplikasi Go. | Target sementara. Go: belum diketahui | P | E01 | M, TV-16 |
| QLT-4 | **Buka dokumen** | Document engine shall membuka dokumen acuan pada band Passable [OKR-6](prd-native-blood.md#okrs). | Target sementara. Go: belum diketahui | P | E01 | M, TV-16 |
| QLT-5 | **Simpan dokumen** | Document engine shall menyimpan dokumen acuan tanpa menahan input lebih dari 100 ms. | Target sementara. Go: belum diketahui | B | E03 | M, TV-16 |
| QLT-6 | **UI saat ekspor** | WHILE ekspor berjalan, Desktop app shall merespons klik dalam 80 ms dan RPC jendela dalam 500 ms. | Ambang tes Go: 80 ms dan 500 ms | P | E12 | M |
| QLT-7 | **Zoom saat agen bekerja** | WHILE agen memegang engine, Graphics engine shall menghasilkan render tajam 135% dalam 400 ms. | Ambang tes Go: 400 ms | P | E08 | M |
| QLT-8 | **Hover hemat** | WHILE pointer bergerak tanpa menekan tombol, Desktop app shall tidak memuat ulang dokumen dan tidak menggambar ulang kanvas yang tidak berubah. | Ambang tes Go: 15 alokasi saat hover; angka alokasi khas Go dan tidak dibawa | P | E02 | M |
| QLT-32 | **Pan digabung** | WHILE pengguna melakukan pan, Desktop app shall membangun ulang UI paling banyak 2 kali per 40 gerakan pointer dalam satu frame. | Ambang tes Go: 2 per 40 gerakan | P | E01 | M |
| QLT-9 | **Teks panjang** | Typography engine shall menata satu baris 160.000 karakter dalam waktu yang tumbuh linear dan paling lama 1,10× waktu aplikasi Go di mesin yang sama. | Baseline terukur: 712 ms (commit `6e80753`) | P | E04 | M |
| QLT-10 | **Banyak layer** | Document engine shall menata 4.000 layer teratas untuk pertama kali dalam kurang dari 8 kali waktu 1.000 layer ditambah 0,2 detik. | Ambang tes Go: 8× + 0,2 s | P | E01 | M |
| QLT-11 | **Dokumen besar** | Desktop app shall tetap dapat diedit pada dokumen 5.000 node dan mencatat latensi, memori dan ukuran berkas pada 20.000 node. | Tes Go memakai 5.000 node untuk riwayat; 20.000 = target sementara | B | E02 | M, TV-16 |
| QLT-12 | **Memori proses** | Desktop app shall memakai memori puncak pada band Passable [OKR-6](prd-native-blood.md#okrs). | Belum diketahui | P | E01 | M, TV-16 |
| QLT-13 | **Memori GPU** | Graphics engine shall mencatat memori GPU puncak dan melepas tekstur dokumen setelah dokumen ditutup. | Belum diketahui | B | E05 | M, TV-16 |
| QLT-14 | **Riwayat hemat** | Editor engine shall menyimpan 100 langkah undo berisi satu perubahan properti pada dokumen 5.000 node dalam kurang dari 1/20 ukuran dokumen. | Ambang tes Go: 1/20 | P | E02 | M |
| QLT-15 | **Kesetaraan kanvas** | Graphics engine shall lulus setiap skenario kanvas dalam toleransi per skenario aplikasi Go atau tabel toleransi Blood yang disetujui maintainer. | Ambang tes Go: tepat; repaint sampai delta 64 pada ≤0,1% piksel | P | E05 | G |
| QLT-16 | **Kesetaraan ekspor** | Export engine shall lulus setiap golden PNG, WebP dan JPEG dalam toleransi per berkas aplikasi Go atau tabel toleransi Blood yang disetujui maintainer. | Ambang tes Go: tepat untuk PNG/WebP | P | E12 | G |
| QLT-17 | **Kesetaraan teks kanvas** | Graphics engine shall memiliki golden untuk skenario teks kanvas yang hari ini tidak dibandingkan. | Celah tes Go: `text.json`, `text-edits.json` | B | E04 | G |
| QLT-18 | **Kesetaraan visual PDF** | Export engine shall lulus pemeriksaan piksel PDF hasil raster dan posisi teksnya. | Celah tes Go: hanya jumlah, ukuran halaman dan gambar | B | E12 | G, TV-13 |
| QLT-19 | **Replay** | Editor engine shall lulus 25 replay dengan jawaban, frame, screenshot dan berkas yang setara. | Ambang tes Go: 25 berkas, delta 0–2 | P | E02 | G |
| QLT-20 | **Stop cepat** | Agent engine shall berhenti total dalam 5 detik setelah Stop. | Ambang tes Go: 5 detik | P | E08 | M |
| QLT-21 | **Kehilangan saat crash** | WHEN proses dimatikan paksa, Desktop app shall memulihkan pekerjaan pada band Passable [OKR-7](prd-native-blood.md#okrs). | Go: tanpa autosave, semua edit sejak simpan terakhir hilang | B | E03 | M, W |
| QLT-22 | **Simpan tahan gangguan** | WHEN proses dimatikan di titik mana pun saat menyimpan, berkas tujuan shall tetap terbuka sebagai versi lama atau versi baru yang utuh. | Target wajib. Go: rename atomik tanpa fsync | B | E03 | U, TV-10 |
| QLT-23 | **Offline** | WHILE jaringan tidak tersedia, Desktop app shall membuka, mengedit, menyimpan dan mengekspor dokumen yang aset serta fontnya sudah ada. | Target wajib | P | E03 | U |
| QLT-24 | **Tanpa telemetri** | Desktop app shall tidak mengirim data pemakaian ke layanan mana pun. | Target wajib. Go: tidak ada telemetri | P | E16 | A |
| QLT-25 | **Aksesibilitas diaudit** | Test suite shall gagal bila satu kontrol interaktif tidak bernama di tampilan mana pun. | Ambang tes Go: 0 kontrol tanpa nama | P | E02 | U |
| QLT-26 | **Hasil lintas platform** | Document engine dan Layout engine shall menghasilkan keluaran yang sama di Windows, macOS dan Linux untuk fixture tanpa teks. | Target wajib | P | E01 | G |
| QLT-27 | **Batas engine teruji** | Setiap engine shall dapat diuji tanpa engine UI dan tanpa jaringan. | Target wajib | B | E01 | A |
| QLT-28 | **Tambah tipe node** | WHEN sebuah tipe node baru ditambah, dokumen yang tidak memakainya shall tetap tersimpan tanpa perubahan isi. | Target sementara | B | E14 | A |
| QLT-29 | **Hemat saat diam** | WHILE aplikasi diam tanpa animasi, Desktop app shall tidak menggambar frame baru. | Target sementara. Go: belum diketahui | B | E01 | M, TV-16 |
| QLT-30 | **Ukuran paket** | Paket rilis Windows shall tidak lebih besar dari installer rilis `0.2.0`. | Baseline terukur: 47,7 MB (bukan versi Go) | B | E16 | M |
| QLT-31 | **Tes yang dilewati terlihat** | Laporan rilis shall mendaftar setiap tes yang dilewati beserta alasan GPU, font, jaringan atau platformnya. | Celah Go: tes GPU dilewati kecuali variabel `CI` diisi | B | E16 | A |
