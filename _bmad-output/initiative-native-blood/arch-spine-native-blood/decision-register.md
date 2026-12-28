---
title: "Native Blood: register keputusan arsitektur"
parent_doc: arch-spine-native-blood.md
status: final
created: "2026-12-28"
updated: "2026-12-28"
---

# Native Blood: register keputusan arsitektur

Pendamping [Architecture Spine](arch-spine-native-blood.md). Aturan yang mengikat ada di spine. Register ini memuat alasan, alternatif dan risikonya. Bila keduanya berbeda, spine yang berlaku.

## Table of Contents

- [Arti status](#arti-status)
- [Ringkasan](#ringkasan)
- [Pemeriksaan terhadap OKR dan invariant](#pemeriksaan-terhadap-okr-dan-invariant)
- [Kandidat yang ditolak](#kandidat-yang-ditolak)
- [Rincian AD-1 sampai AD-34](#rincian-ad-1-sampai-ad-34)

## Arti status

| Status | Arti | Jumlah |
|---|---|---|
| **Approved** | Pilihannya disetujui maintainer pada 28 Desember 2026. Validasi yang disebut menguji pelaksanaannya dan belum dijalankan | 17 |
| **Proposed** | Siap disetujui, belum diputuskan maintainer | 0 |
| **Provisional** | Arahnya disetujui. Hasil ukur atau uji dapat mengubahnya | 8 |
| **Pending validation** | Arahnya disetujui. Tidak boleh dikunci sebelum validasinya lulus | 9 |
| **Rejected** | Lihat baris alternatif dan [kandidat yang ditolak](#kandidat-yang-ditolak) | – |
| **Superseded** | Diganti AD lain | 0 |
| **Deferred** | Lihat [spine](arch-spine-native-blood.md#explicitly-deferred-decisions) | – |

## Ringkasan

| AD | Keputusan | Status | Validasi | Dapat dibalik |
|---|---|---|---|---|
| [AD-1](#ad-1--satu-aplikasi-modular-dua-peran-proses) | Satu aplikasi modular, dua peran proses | Provisional | TV-17, bagian `worker` | Ya |
| [AD-2](#ad-2--kelas-isolasi-pekerjaan) | Kelas isolasi pekerjaan | Provisional | TV-16, TV-17 | Ya |
| [AD-3](#ad-3--arah-dependensi-ditegakkan-manifest) | Arah dependensi ditegakkan manifest | Approved | Tes pelanggaran sengaja di CI | Ya |
| [AD-4](#ad-4--model-native-rekaman-node-lossless-di-arena) | Model native: rekaman node lossless di arena | Approved | TV-18, property test aturan model | Sulit |
| [AD-5](#ad-5--satu-penulis-dokumen) | Satu penulis dokumen | Provisional | TV-17 | Sulit setelah E02 |
| [AD-6](#ad-6--perubahan-adalah-transaksi-berisi-operasi) | Perubahan adalah transaksi berisi operasi | Approved | Property test, 25 replay, TV-17 | Sulit setelah E02 |
| [AD-7](#ad-7--skrip-dan-impor-bekerja-pada-salinan) | Skrip dan impor bekerja pada salinan | Provisional | TV-3, TV-17 | Ya |
| [AD-8](#ad-8--arti-api-lama-pada-dokumen-berhalaman-banyak) | Arti API lama pada dokumen berhalaman banyak | Approved | Golden MCP dan `exec`, tes dokumen dua halaman | Ya sebelum E14 dirilis |
| [AD-9](#ad-9--rich-text-sebagai-rentang-di-atas-gaya-dasar) | Rich text sebagai rentang di atas gaya dasar | Approved | Property test bentuk kanonik, golden satu gaya | Ya sampai schema dibekukan di E14 |
| [AD-10](#ad-10--identitas-dan-generasi-pada-setiap-pesan) | Identitas dan generasi pada setiap pesan | Approved | TV-17 | Ya |
| [AD-11](#ad-11--satu-pohon-pembatalan) | Satu pohon pembatalan | Provisional | TV-8, TV-17 | Ya |
| [AD-12](#ad-12--nala-native-adalah-paket-zip-berprofil-ketat) | `.nala` native adalah paket ZIP berprofil ketat | Pending validation | TV-10 | Ya sampai schema dibekukan |
| [AD-13](#ad-13--tiga-versi-terpisah-dan-daftar-fitur-wajib) | Tiga versi terpisah dan daftar fitur wajib | Approved | TV-18, korpus versi | Tidak setelah rilis pertama format |
| [AD-14](#ad-14--satu-jalur-simpan-salinan-pemulihan-maksimal-10-detik) | Satu jalur simpan, salinan pemulihan maksimal 10 detik | Pending validation | TV-10 | Ya |
| [AD-15](#ad-15--rujukan-aset-lewat-tabel-bukan-menulis-ulang-riwayat) | Rujukan aset lewat tabel, bukan menulis ulang riwayat | Approved | Golden Save As dan riwayat | Ya |
| [AD-16](#ad-16--adapter-format-sebagai-konverter-murni) | Adapter format sebagai konverter murni | Approved | TV-11, TV-20, tes pernyataan kemampuan | Ya |
| [AD-17](#ad-17--satu-scene-untuk-kanvas-dan-semua-ekspor) | Satu scene untuk kanvas dan semua ekspor | Approved | TV-4, golden SVG dan ekspor | Sulit setelah E12 |
| [AD-18](#ad-18--raster-dokumen-di-cpu-dengan-kode-blood) | Raster dokumen di CPU dengan kode Blood | Provisional | TV-4, TV-16 | Ya pada batas daftar gambar |
| [AD-19](#ad-19--kanvas-berubin-dengan-cap-revisi) | Kanvas berubin dengan cap revisi | Pending validation | TV-1, TV-2, TV-16 | Ya |
| [AD-20](#ad-20--shader-diterjemahkan-di-blood-dijalankan-di-worker) | Shader diterjemahkan di Blood, dijalankan di worker | Pending validation | TV-5 | Ya |
| [AD-21](#ad-21--satu-hasil-tata-teks-untuk-ukur-gambar-edit-dan-pdf) | Satu hasil tata teks untuk ukur, gambar, edit dan PDF | Pending validation | TV-6, TV-7 | Shaper dapat diganti |
| [AD-22](#ad-22--vm-javascript-di-balik-satu-port-dipilih-oleh-bukti) | VM JavaScript di balik satu port, dipilih oleh bukti | Pending validation | TV-3 | Ya |
| [AD-23](#ad-23--agen-sebagai-state-machine-deterministik) | Agen sebagai state machine deterministik | Approved | Replay SSE, model Stop di TV-17 | Ya |
| [AD-24](#ad-24--giliran-agen-adalah-satuan-atribusi-dan-pengembalian) | Giliran agen adalah satuan atribusi dan pengembalian | Provisional | TV-17, property test pengembalian | Ya |
| [AD-25](#ad-25--mcp-server-minimal-milik-sendiri) | MCP server minimal milik sendiri | Approved | Golden skema, tiga klien nyata | Ya |
| [AD-26](#ad-26--rahasia-hanya-lewat-klien-http-dan-penyimpanan-os) | Rahasia hanya lewat klien HTTP dan penyimpanan OS | Pending validation | TV-8, TV-9 | Ya |
| [AD-27](#ad-27--browser-eksternal-dengan-satu-kebijakan-jaringan) | Browser eksternal dengan satu kebijakan jaringan | Pending validation | TV-14 | Ya |
| [AD-28](#ad-28--ui-adalah-proyeksi) | UI adalah proyeksi | Approved | TV-2, audit aksesibilitas dengan tes tandingan | Sulit setelah E02 |
| [AD-29](#ad-29--host-ui-standar-kekurangan-diisi-di-hulu-atau-lewat-os) | Host UI standar, kekurangan diisi di hulu atau lewat OS | Pending validation | TV-1, TV-2, TV-19 | Ya |
| [AD-30](#ad-30--inventaris-komponen-asing-memutus-build) | Inventaris komponen asing memutus build | Approved | Uji komponen selundupan | Ya |
| [AD-31](#ad-31--keluaran-numerik-sama-di-setiap-os) | Keluaran numerik sama di setiap OS | Approved | TV-4, golden di Linux, Windows dan macOS | Ya |
| [AD-32](#ad-32--bukti-parity-hidup-di-luar-pohon-go) | Bukti parity hidup di luar pohon Go | Approved | Tinjauan daftar acuan per epic | Ya sampai cutover |
| [AD-33](#ad-33--diagnostik-lokal-tanpa-telemetri) | Diagnostik lokal, tanpa telemetri | Approved | Pemindaian log dan laporan dengan kunci umpan | Ya |
| [AD-34](#ad-34--toolchain-dependensi-dan-paket-terpatok) | Toolchain, dependensi dan paket terpatok | Provisional | TV-1, TV-15 | Ya |

## Pemeriksaan terhadap OKR dan invariant

Setiap AD diperiksa terhadap angka OKR dan invariant PRD. Tiga keputusan membawa ketegangan yang belum selesai:

| Ketegangan | AD | Mengapa tetap dipilih | Kapan dinilai ulang |
|---|---|---|---|
| Raster CPU dan unggah ubin dapat melanggar latensi interaksi (OKR-5) | AD-18, AD-19 | Alternatif GPU melanggar golden dan menggandakan rasterizer | TV-16 |
| Proses kedua dan salinan dokumen menambah memori puncak (OKR-6) | AD-1, AD-7 | Tanpa itu APP-13 dan INV-15 tidak terpenuhi | TV-16, TV-17 |
| Menulis ulang seluruh berkas pada setiap simpan memperlambat dokumen beraset besar | AD-12, AD-14 | NLA-18 dan NLA-21 mengharuskannya; QLT-5 hanya membatasi input | TV-10 |

**Satu invariant tidak terpenuhi seratus persen: masukan tak tepercaya (INV-15).** Codec dokumen, pembaca font dan layout berjalan di proses `app`, sehingga bug di sana dapat menutup aplikasi. Raster juga, sampai E03. Maintainer menerima sisa risiko ini di [OQ-21](open-decisions-and-handoff.md#oq-21--proses-kedua-untuk-pekerjaan-berisiko). Untuk 18 invariant lain tidak ditemukan pelanggaran.

## Kandidat yang ditolak

| Kandidat | Peran yang dinilai | Alasan |
|---|---|---|
| `pkg/zip` | Container `.nala` | Menyalin seluruh arsip ke memori, bawaan 64 MiB per entri, tanpa pembacaan aliran |
| `pkg/bsqlite`, `pkg/kv` | Container `.nala` | Mengedit di tempat atau berupa folder; tidak deterministik |
| `pkg/mcp`, `pkg/jsonrpc` | MCP server | Menolak pesan yang hari ini diterima |
| `pkg/http`, `pkg/tls` | HTTP keluar dan MCP | Membawa TLS Blood ke graf dependensi; klien yang TLS-nya dapat diganti hanya HTTP/1.1 dan IPv4 |
| `pkg/svg` | Gambar SVG impor | Tanpa gradient radial, clip, mask, filter dan teks |
| `pkg/pdf` | Penulis PDF | Sebagai penulis hanya memecah dan menggabung halaman |
| `pkg/shader` | Jalur shader tanpa GPU | Tanpa tekstur, matriks dan array |
| blood-font-raster | Raster glyph | Tanpa variasi dan CFF, tidak membuka outline |
| `ui.app.run` | Loop aplikasi | Tidak memberi akses ke jendela, unggah gambar dan pencegahan tutup |
| `v.editor` milik UI standar | Teks banyak baris | Kursor dan IME tidak digambar pada v0.0.25 |

Penolakan ini berlaku untuk v0.0.25 dan commit yang dibaca. Versi baru dapat mengubahnya.

## Rincian AD-1 sampai AD-34

### AD-1 — Satu aplikasi modular, dua peran proses

| Bidang | Isi |
|---|---|
| **Status** | Provisional (TV-17) |
| **Konteks** | Trap menghentikan seluruh proses di executable Blood. Go memulihkan panic per goroutine. |
| **Masalah** | Di mana batas proses diletakkan supaya satu kegagalan tidak menutup dokumen, tanpa membuat sistem terdistribusi? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-1--satu-aplikasi-modular-dua-peran-proses) |
| **Alternatif** | Satu proses saja (ditolak: APP-13 tidak terpenuhi). Engine terpisah dari UI (ditolak: setiap gerak pointer melintasi proses). Firewall trap lewat pustaka dinamis Blood (ditolak: tidak didokumentasikan untuk executable, membocorkan memori). |
| **Alasan** | Satu binary dengan dua peran memberi isolasi tanpa layanan tambahan, dan tidak menambah komponen asing. |
| **Trade-off** | Ada protokol pesan dan proses kedua yang terlihat di pengelola tugas. |
| **Akibat** | Semua pekerjaan berisiko harus punya bentuk pesan masuk dan keluar. |
| **Risiko** | Waktu mulai dan biaya kirim di Windows belum diketahui (RSK-14). |
| **Bergantung pada** | – |
| **Dapat dibalik** | Ya. Kontrak yang sama dapat dijalankan di dalam proses. |
| **Validasi** | TV-17, bagian `worker` |
| **Requirement** | APP-13, SCR-9, SCR-11, GFX-18, NAT-1 |
| **Capability** | CAP-18, CAP-34, CAP-38 |
| **Invariant** | INV-1, INV-2, INV-9, INV-15 |
| **OKR** | OKR-7, OKR-8; biaya memori dihitung ke OKR-6 |
| **Epic** | all |

### AD-2 — Kelas isolasi pekerjaan

| Bidang | Isi |
|---|---|
| **Status** | Provisional (TV-16, TV-17) |
| **Konteks** | APP-13 menyebut render, impor dan skrip. Memori bersama baca-tulis ditolak pustaka Blood di Windows. |
| **Masalah** | Pekerjaan mana yang diisolasi, dan kapan? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-2--kelas-isolasi-pekerjaan) |
| **Alternatif** | Semua di `worker` sejak E01 (ditolak: menambah risiko pada epic paling berisiko). Raster tetap di `app` selamanya (ditolak: melanggar APP-13 bila raster trap). |
| **Alasan** | Skrip, impor dan shader tidak peka per frame, jadi murah diisolasi. Raster peka, jadi menunggu angka. |
| **Trade-off** | Selama E01 dan E02, trap di raster menutup aplikasi pratinjau. |
| **Akibat** | Piksel lewat pipa dulu. Modul memori bersama di `platform.windows` hanya bila pipa terlalu lambat. |
| **Risiko** | Pemindahan raster melanggar OKR-5 (RSK-14). |
| **Bergantung pada** | AD-1, AD-17, AD-19 |
| **Dapat dibalik** | Ya, per jenis pekerjaan. |
| **Validasi** | TV-16, TV-17 |
| **Requirement** | APP-13, SEC-19, FMT-21, SCR-9, SCR-21, GFX-17, GFX-18 |
| **Capability** | CAP-13, CAP-14, CAP-18, CAP-19, CAP-30, CAP-31 |
| **Invariant** | INV-12, INV-15 |
| **OKR** | OKR-5, OKR-6, OKR-7 |
| **Epic** | E01, E03, E05, E07, E12, E15, E17 |

### AD-3 — Arah dependensi ditegakkan manifest

| Bidang | Isi |
|---|---|
| **Status** | Approved |
| **Konteks** | Blood menegakkan nama lewat dependensi manifest. `caps` yang tidak ditulis berarti semua diizinkan. |
| **Masalah** | Bagaimana INV-4 dan NAT-7 dijaga oleh mesin, bukan oleh peninjau? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-3--arah-dependensi-ditegakkan-manifest) |
| **Alternatif** | Konvensi tertulis saja (ditolak: tidak terlihat saat dilanggar). Satu package besar (ditolak: tidak ada batas yang dapat diperiksa). |
| **Alasan** | Batas package adalah satu-satunya batas yang diperiksa compiler. |
| **Trade-off** | Lebih banyak manifest untuk dirawat. |
| **Akibat** | E01 membuat pemeriksa siklus, arah dan `caps`. |
| **Risiko** | Package terlalu halus memperlambat satu maintainer. Mulai dari daftar di spine, gabung bila tidak berguna. |
| **Bergantung pada** | – |
| **Dapat dibalik** | Ya, murah pada awal, mahal setelah E06. |
| **Validasi** | Tes pelanggaran sengaja di CI |
| **Requirement** | NAT-1, NAT-7, FMT-24, QLT-27, SEC-14, SEC-15 |
| **Capability** | CAP-2, CAP-30, CAP-38 |
| **Invariant** | INV-2, INV-3, INV-4 |
| **OKR** | OKR-8 |
| **Epic** | all |

### AD-4 — Model native: rekaman node lossless di arena

| Bidang | Isi |
|---|---|
| **Status** | Approved; bentuk angka dan urutan kunci menunggu TV-18 |
| **Konteks** | Model Go adalah pohon JSON 2.19. PRD meminta halaman, varian, rich text dan field asing, dengan simpan byte-identik untuk format lama. |
| **Masalah** | Bentuk di memori apa yang bertahan dari E01 sampai setelah E14? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-4--model-native-rekaman-node-lossless-di-arena) |
| **Alternatif** | Pohon JSON, struct tertutup, graf ber-ID tanpa arena, pohon immutable. [Perbandingan lengkap](document-and-format.md#alternatif). |
| **Alasan** | Lossless, mutasi sebanding perubahan, dan satu pemilik sesuai aturan Blood. |
| **Trade-off** | Akses properti lewat tabel schema, bukan field bertipe. Snapshot menyalin seluruh dokumen. |
| **Akibat** | Codec, validasi, Inspector dan spesifikasi membaca satu tabel schema. |
| **Risiko** | Pencarian properti menjadi titik panas; resolver menyimpan hasil bertipe. |
| **Bergantung pada** | AD-3 |
| **Dapat dibalik** | Sulit. Ini keputusan paling mahal untuk dibalik. |
| **Validasi** | TV-18, property test aturan model |
| **Requirement** | DOC-1 sampai DOC-10, DOC-15 sampai DOC-19, NLA-22 sampai NLA-24, CMP-1 sampai CMP-11, QLT-28 |
| **Capability** | CAP-2, CAP-3, CAP-4, CAP-11, CAP-12 |
| **Invariant** | INV-4, INV-6, INV-7, INV-10 |
| **OKR** | OKR-1, OKR-6 |
| **Epic** | E01, E02, E06, E07, E10, E14, E15 |

### AD-5 — Satu penulis dokumen

| Bidang | Isi |
|---|---|
| **Status** | Provisional (TV-17) |
| **Konteks** | Go memakai gerbang edit dan mutex dengan urutan wajib, dan banyak jalur masuk. |
| **Masalah** | Bagaimana urutan edit dijamin tanpa disiplin kunci? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-5--satu-penulis-dokumen) |
| **Alternatif** | Kunci seperti Go, `Shared<Mutex>`, pohon immutable, CRDT, event sourcing. [Perbandingan](runtime-and-editor.md#alternatif-konkurensi). |
| **Alasan** | Satu urutan total. Mudah dimodelkan dan cocok dengan perpindahan kepemilikan. |
| **Trade-off** | Pembacaan memerlukan proyeksi atau salinan. Editor menjadi titik tunggal. |
| **Akibat** | Layout dan geometri dihitung di thread Editor dan harus bertahap. |
| **Risiko** | Layout besar menahan perintah berikutnya, walau UI tetap bebas. |
| **Bergantung pada** | AD-4 |
| **Dapat dibalik** | Sulit setelah E02. |
| **Validasi** | TV-17 |
| **Requirement** | APP-1, APP-7, EDT-6 sampai EDT-9, DOC-19, QLT-7 |
| **Capability** | CAP-7, CAP-8, CAP-32, CAP-34 |
| **Invariant** | INV-9, INV-12, INV-16 |
| **OKR** | OKR-5, OKR-6 |
| **Epic** | all |

### AD-6 — Perubahan adalah transaksi berisi operasi

| Bidang | Isi |
|---|---|
| **Status** | Approved |
| **Konteks** | Go menyalin akar dokumen sebelum setiap edit lalu menghitung selisih. |
| **Masalah** | Apa satuan perubahan untuk undo, atribusi, notifikasi dan pengembalian? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-6--perubahan-adalah-transaksi-berisi-operasi) |
| **Alternatif** | Salinan dan diff (ditolak: O(n) per edit). Patch JSON (ditolak: tidak mengenal pindah dan definisi). |
| **Alasan** | Operasi memuat maksud, kebalikan dan himpunan tersentuh sekaligus. |
| **Trade-off** | Setiap operasi baru harus menulis kebalikannya. |
| **Akibat** | Riwayat hemat (QLT-14). Renderer dan layout menerima daftar perubahan tanpa diff. |
| **Risiko** | Kebalikan atau penyesuaian riwayat yang salah merusak undo diam-diam. Dijaga property test dan model. |
| **Bergantung pada** | AD-4, AD-5 |
| **Dapat dibalik** | Sulit setelah E02. |
| **Validasi** | Property test, 25 replay, TV-17 |
| **Requirement** | EDT-1 sampai EDT-9, EDT-35, DOC-6, DOC-11 sampai DOC-13, DOC-16, QLT-14, QLT-19 |
| **Capability** | CAP-2, CAP-5, CAP-7, CAP-8 |
| **Invariant** | INV-9, INV-16 |
| **OKR** | OKR-1, OKR-5, OKR-6 |
| **Epic** | E02, E03, E06, E07, E08, E09, E13, E14, E17 |

### AD-7 — Skrip dan impor bekerja pada salinan

| Bidang | Isi |
|---|---|
| **Status** | Provisional (TV-3, TV-17) |
| **Konteks** | Di Go skrip mengubah dokumen hidup, lalu snapshot dipulihkan bila gagal. |
| **Masalah** | Bagaimana skrip gagal atau dihentikan tanpa risiko pada dokumen dan edit pengguna? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-7--skrip-dan-impor-bekerja-pada-salinan) |
| **Alternatif** | Rollback snapshot (ditolak: bergantung pada kode yang tetap berjalan setelah gagal). Panggilan host per operasi melintasi proses (ditolak: ribuan pesan bolak-balik). |
| **Alasan** | Tidak ada yang perlu dipulihkan. Stop menjadi seketika bagi pengguna. |
| **Trade-off** | Dokumen disalin ke `worker` pada setiap `execute`. |
| **Akibat** | `worker` menautkan `doc`, `resolve`, `layout` dan `type`. |
| **Risiko** | Biaya salin untuk dokumen besar. Pengiriman delta tersedia sebagai langkah berikutnya. |
| **Bergantung pada** | AD-1, AD-5, AD-6 |
| **Dapat dibalik** | Ya. Kontrak hasil tetap daftar operasi. |
| **Validasi** | TV-3, TV-17 |
| **Requirement** | SCR-11 sampai SCR-17, SCR-25, SCR-26, EDT-8, EDT-9, PLT-4 |
| **Capability** | CAP-8, CAP-18, CAP-24, CAP-31 |
| **Invariant** | INV-9, INV-15, INV-16 |
| **OKR** | OKR-4, OKR-7 |
| **Epic** | E07, E08, E10, E15, E17 |

### AD-8 — Arti API lama pada dokumen berhalaman banyak

| Bidang | Isi |
|---|---|
| **Status** | Approved; menyentuh kontrak skrip dan MCP |
| **Konteks** | Skrip, agen dan klien MCP lama mengenal satu daftar node teratas. |
| **Masalah** | Apa arti `document`, `Get` dan `get_editor_state` ketika ada banyak halaman? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-8--arti-api-lama-pada-dokumen-berhalaman-banyak) |
| **Alternatif** | Semua halaman sekaligus (ditolak: posisi kosong dan penelusuran mengenai halaman tak terlihat). Selalu halaman pertama (ditolak: bukan yang dilihat pengguna). Menolak dokumen berhalaman banyak (ditolak: melanggar maksud INV-8). |
| **Alasan** | Halaman kerja sama dengan yang dilihat pengguna, dan tetap selama satu giliran. |
| **Trade-off** | Agen lama tidak melihat halaman lain kecuali memakai opsi baru. |
| **Akibat** | Golden satu halaman tetap berlaku tanpa perubahan. |
| **Risiko** | Klien luar yang memanggil berkali-kali dapat berpindah halaman bila pengguna berpindah. `get_editor_state` menyebut halamannya. |
| **Bergantung pada** | AD-4 |
| **Dapat dibalik** | Ya sebelum E14 dirilis. Setelah itu kontrak publik. |
| **Validasi** | Golden MCP dan `exec`, tes dokumen dua halaman |
| **Requirement** | DOC-15 sampai DOC-17, MCP-1, MCP-7, MCP-13, MCP-17, SCR-1, UIX-37 |
| **Capability** | CAP-2, CAP-17, CAP-18, CAP-25 |
| **Invariant** | INV-7, INV-8 |
| **OKR** | OKR-2, OKR-4 |
| **Epic** | E07, E08, E10, E13, E14 |

### AD-9 — Rich text sebagai rentang di atas gaya dasar

| Bidang | Isi |
|---|---|
| **Status** | Approved |
| **Konteks** | Node text 2.19 memiliki satu gaya. DOC-18 meminta gaya campuran. |
| **Masalah** | Bagaimana menyimpan gaya campuran tanpa mengubah arti properti lama? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-9--rich-text-sebagai-rentang-di-atas-gaya-dasar) |
| **Alternatif** | Daftar potongan teks menggantikan `content` (ditolak: skrip lama rusak). Penanda di dalam teks (ditolak: mengubah isi). Node anak per potongan (ditolak: mengubah pohon). |
| **Alasan** | Dokumen tanpa rentang tidak berubah, dan skrip lama tetap mendapat teks polos. |
| **Trade-off** | Aturan khusus saat skrip lama menulis ke node bergaya campuran. |
| **Akibat** | `TextLayout`, edit teks, PDF, HTML dan adapter membaca rentang. |
| **Risiko** | Skrip lama menghapus gaya campuran. Selalu dilaporkan. |
| **Bergantung pada** | AD-4 |
| **Dapat dibalik** | Ya sampai schema dibekukan di E14. |
| **Validasi** | Property test bentuk kanonik, golden satu gaya |
| **Requirement** | DOC-18, TXT-19, TXT-20, UIX-38, FMT-7, FMT-13 |
| **Capability** | CAP-2, CAP-15 |
| **Invariant** | INV-6, INV-7, INV-8 |
| **OKR** | OKR-1, OKR-3 |
| **Epic** | E04, E07, E12, E14, E15 |

### AD-10 — Identitas dan generasi pada setiap pesan

| Bidang | Isi |
|---|---|
| **Status** | Approved |
| **Konteks** | Go membandingkan pointer dokumen dan memakai satu penghitung untuk isi dan tampilan. Riwayat dan event tanpa ID giliran. |
| **Masalah** | Bagaimana hasil terlambat dikenali di semua jalur? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-10--identitas-dan-generasi-pada-setiap-pesan) |
| **Alternatif** | Pembatalan saja (ditolak: callback tetap dapat tiba). Pemeriksaan per fitur (ditolak: mudah terlewat). |
| **Alasan** | Satu tiket dan satu aturan penerimaan untuk semua pekerjaan latar. |
| **Trade-off** | Setiap pesan membawa beberapa angka tambahan. |
| **Akibat** | Atribusi giliran tersedia sejak E02, sebelum agen ada. |
| **Risiko** | Lupa memeriksa tiket. Dicegah dengan satu fungsi penerima. |
| **Bergantung pada** | AD-5 |
| **Dapat dibalik** | Ya, tetapi menambahkannya belakangan mahal. |
| **Validasi** | TV-17 |
| **Requirement** | APP-3, GFX-21, DQA-6, MCP-8, AGT-31, AGT-39 |
| **Capability** | CAP-8, CAP-13, CAP-20, CAP-34 |
| **Invariant** | INV-9, INV-15 |
| **OKR** | OKR-4 |
| **Epic** | all |

### AD-11 — Satu pohon pembatalan

| Bidang | Isi |
|---|---|
| **Status** | Provisional (TV-8, TV-17) |
| **Konteks** | Di Go, Stop tidak mencapai pengambilan web, penantian aset dan skrip klien luar. |
| **Masalah** | Bagaimana Stop menjamin 5 detik di semua jenis pekerjaan? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-11--satu-pohon-pembatalan) |
| **Alternatif** | Bendera batal yang diperiksa tiap fitur (ditolak: itu keadaan sekarang). |
| **Alasan** | Pohon scope membuat pembatalan otomatis menurun. |
| **Trade-off** | Setiap operasi harus punya batas waktu. |
| **Akibat** | Proses anak selalu dimulai sebagai satu kelompok yang dapat dimatikan. |
| **Risiko** | Beberapa primitif Blood tidak dibangunkan pembatalan. Batas waktu menutupnya. |
| **Bergantung pada** | AD-10 |
| **Dapat dibalik** | Ya. |
| **Validasi** | TV-8, TV-17 |
| **Requirement** | APP-2, APP-4, AGT-20, SCR-11, EXP-12, BRW-10, FMT-22, QLT-20 |
| **Capability** | CAP-18, CAP-20, CAP-26, CAP-29, CAP-34 |
| **Invariant** | INV-9, INV-12 |
| **OKR** | OKR-4 |
| **Epic** | E07, E08, E11, E12, E15, E18 |

### AD-12 — `.nala` native adalah paket ZIP berprofil ketat

| Bidang | Isi |
|---|---|
| **Status** | Pending validation (TV-10) |
| **Konteks** | `.nala` harus membawa halaman dan aset, dapat dipindah, dan deterministik. |
| **Masalah** | Bentuk container apa yang memenuhi TV-10? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-12--nala-native-adalah-paket-zip-berprofil-ketat) |
| **Alternatif** | JSON dengan folder aset, JSON dengan base64, container biner sendiri, basis data satu berkas. [Perbandingan](document-and-format.md#container-nala). |
| **Alasan** | Memenuhi NLA-13, NLA-15, NLA-20 dan NLA-21 sekaligus, dan dapat diselamatkan dengan alat umum. |
| **Trade-off** | Codec sendiri, dan setiap simpan menulis ulang seluruh berkas. |
| **Akibat** | E03 membangun codec lebih awal dari E14. |
| **Risiko** | Simpan dokumen dengan aset besar lambat di disk lambat. Berjalan di latar belakang. |
| **Bergantung pada** | AD-13 |
| **Dapat dibalik** | Ya sampai schema dibekukan. Pemulihan memakai format yang sama tetapi bukan berkas pengguna. |
| **Validasi** | TV-10 |
| **Requirement** | NLA-1, NLA-3, NLA-9 sampai NLA-16, NLA-19 sampai NLA-21 |
| **Capability** | CAP-3 |
| **Invariant** | INV-5, INV-7, INV-10, INV-15 |
| **OKR** | OKR-1, OKR-6 |
| **Epic** | E03, E14, E15, E16 |

### AD-13 — Tiga versi terpisah dan daftar fitur wajib

| Bidang | Isi |
|---|---|
| **Status** | Approved |
| **Konteks** | Go membuka versi lebih baru tanpa peringatan dan mencapnya 2.19. |
| **Masalah** | Bagaimana versi lama menghadapi berkas baru tanpa merusaknya? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-13--tiga-versi-terpisah-dan-daftar-fitur-wajib) |
| **Alternatif** | Satu nomor versi (ditolak: tidak membedakan tambahan aman dan fitur wajib). Selalu menolak versi baru (ditolak: melanggar NLA-6). |
| **Alasan** | Pembaca lama tahu kapan aman mengabaikan. |
| **Trade-off** | Setiap fitur baru harus digolongkan: wajib atau tidak. |
| **Akibat** | Tes mundur menyimpan contoh berkas dari setiap versi schema. |
| **Risiko** | Fitur salah digolongkan sebagai boleh diabaikan. |
| **Bergantung pada** | AD-4 |
| **Dapat dibalik** | Tidak setelah rilis pertama format. |
| **Validasi** | TV-18, korpus versi |
| **Requirement** | NLA-2, NLA-6 sampai NLA-8 |
| **Capability** | CAP-3, CAP-4 |
| **Invariant** | INV-6, INV-7 |
| **OKR** | OKR-1 |
| **Epic** | E03, E14, E15 |

### AD-14 — Satu jalur simpan, salinan pemulihan maksimal 10 detik

| Bidang | Isi |
|---|---|
| **Status** | Pending validation (TV-10) |
| **Konteks** | Beberapa fungsi tulis atomik di pustaka Blood berbeda jaminan fsync dan mode berkasnya. Go hanya memanggil fsync untuk sesi chat, tidak untuk dokumen, pengaturan dan ekspor. |
| **Masalah** | Bagaimana semua tulisan memiliki jaminan yang sama, dan berapa pekerjaan boleh hilang? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-14--satu-jalur-simpan-salinan-pemulihan-maksimal-10-detik) |
| **Alternatif** | Jurnal operasi (ditunda: hanya perlu untuk band Excellent). Snapshot setiap 60 detik (ditolak: hanya Passable). |
| **Alasan** | Satu modul mudah diuji dengan listrik mati di tiap langkah. Jadwal 10 detik menyasar Good. |
| **Trade-off** | Menulis salinan penuh data dokumen setiap 10 detik saat aktif. |
| **Akibat** | Fungsi tulis lain dilarang lewat pemeriksa kode. |
| **Risiko** | Ganti nama di Windows belum teruji untuk tujuan yang terkunci. |
| **Bergantung pada** | AD-12 |
| **Dapat dibalik** | Ya. Jurnal dapat ditambahkan karena operasi dapat disimpan. |
| **Validasi** | TV-10 |
| **Requirement** | NLA-18, MIG-8 sampai MIG-12, APP-5, APP-6, EXP-14, DOC-20, QLT-5, QLT-21, QLT-22, SEC-13 |
| **Capability** | CAP-5, CAP-29, CAP-34, CAP-35 |
| **Invariant** | INV-5, INV-7, INV-10 |
| **OKR** | OKR-1, OKR-7 |
| **Epic** | E03, E07, E08, E12, E14, E16 |

### AD-15 — Rujukan aset lewat tabel, bukan menulis ulang riwayat

| Bidang | Isi |
|---|---|
| **Status** | Approved |
| **Konteks** | Go menulis ulang dokumen dan seluruh riwayat ketika aset selesai atau berkas pindah folder. |
| **Masalah** | Bagaimana aset berubah tanpa menyentuh riwayat? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-15--rujukan-aset-lewat-tabel-bukan-menulis-ulang-riwayat) |
| **Alternatif** | Menulis ulang riwayat (ditolak: tiga jalur rumit di Go). |
| **Alasan** | Satu tabel berubah, bukan ratusan nilai. |
| **Trade-off** | Pembaca nilai harus melewati tabel. |
| **Akibat** | Undo tidak pernah memunculkan unduhan tertunda. |
| **Risiko** | Nilai mentah terlihat oleh skrip. Host functions menyelesaikannya lebih dulu. |
| **Bergantung pada** | AD-4, AD-6 |
| **Dapat dibalik** | Ya. |
| **Validasi** | Golden Save As dan riwayat |
| **Requirement** | DOC-13, DOC-14, MIG-11, NLA-9 sampai NLA-12, AGT-37, FMT-18 |
| **Capability** | CAP-3, CAP-5, CAP-24, CAP-31 |
| **Invariant** | INV-5, INV-7 |
| **OKR** | OKR-1 |
| **Epic** | E03, E07, E08, E12, E14, E17 |

### AD-16 — Adapter format sebagai konverter murni

| Bidang | Isi |
|---|---|
| **Status** | Approved |
| **Konteks** | PRD merencanakan sepuluh format dan meminta engine bebas format. |
| **Masalah** | Bagaimana format ditambah tanpa menyentuh engine? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-16--adapter-format-sebagai-konverter-murni) |
| **Alternatif** | Plugin yang dimuat saat berjalan (ditolak: tidak didukung bahasa dan membuka permukaan serangan). Adapter yang langsung mengubah dokumen (ditolak: tidak atomik). |
| **Alasan** | Fungsi murni mudah diuji, di-fuzz dan diisolasi. |
| **Trade-off** | Menambah format berarti kompilasi ulang. |
| **Akibat** | Pernyataan kemampuan menjadi data yang diuji. |
| **Risiko** | Model native berubah demi satu format. INV-4 dan peninjauan menahannya. |
| **Bergantung pada** | AD-2, AD-4 |
| **Dapat dibalik** | Ya. |
| **Validasi** | TV-11, TV-20, tes pernyataan kemampuan |
| **Requirement** | FMT-1 sampai FMT-27, NLA-4, NLA-17, NLA-25, MIG-13 |
| **Capability** | CAP-4, CAP-30, CAP-31 |
| **Invariant** | INV-4 sampai INV-7, INV-15, INV-18 |
| **OKR** | OKR-1, OKR-9 |
| **Epic** | E01, E03, E12, E14, E15, E17 |

### AD-17 — Satu scene untuk kanvas dan semua ekspor

| Bidang | Isi |
|---|---|
| **Status** | Approved; kesetaraan dibuktikan TV-4 |
| **Konteks** | Go menulis SVG lalu mengurainya untuk setiap layer yang berubah. |
| **Masalah** | Dari bentuk apa semua keluaran digambar? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-17--satu-scene-untuk-kanvas-dan-semua-ekspor) |
| **Alternatif** | SVG sebagai bentuk antara (ditolak: biaya dan perilaku tersembunyi). Satu penggambar per format (ditolak: hasil menyimpang). |
| **Alasan** | Satu penafsiran dokumen, dan bentuk yang dapat diperiksa di tes. |
| **Trade-off** | Perilaku tersembunyi di jalur SVG harus ditulis ulang secara sadar. |
| **Akibat** | Pengurai SVG tetap ada untuk gambar impor. |
| **Risiko** | Selisih kecil karena jalur angka berbeda. Ditangkap TV-4. |
| **Bergantung pada** | AD-4, AD-21 |
| **Dapat dibalik** | Sulit setelah E12. |
| **Validasi** | TV-4, golden SVG dan ekspor |
| **Requirement** | GFX-1 sampai GFX-14, GFX-25, EXP-1, EXP-5 sampai EXP-9, EXP-17, FMT-16 |
| **Capability** | CAP-13, CAP-29 |
| **Invariant** | INV-4, INV-12 |
| **OKR** | OKR-3, OKR-5 |
| **Epic** | E01, E02, E04, E05, E12, E13 |

### AD-18 — Raster dokumen di CPU dengan kode Blood

| Bidang | Isi |
|---|---|
| **Status** | Provisional (TV-4, TV-16) |
| **Konteks** | NAT-9 meminta raster Blood. Golden mengunci perilaku raster CPU. GFX-17 meminta jalur tanpa GPU. |
| **Masalah** | Di mana dokumen dirasterisasi (OQ-12)? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-18--raster-dokumen-di-cpu-dengan-kode-blood) |
| **Alternatif** | GPU penuh, campuran per lapisan. [Perbandingan](graphics-and-type.md#cpu-gpu-atau-campuran). |
| **Alasan** | Satu rasterizer untuk kanvas, ekspor, CLI dan mesin tanpa GPU. |
| **Trade-off** | Zoom dan efek berat membebani CPU. |
| **Akibat** | Port sekitar 13.000 baris algoritme raster dan 3.500 baris komposit. |
| **Risiko** | Kecepatan Blood belum terbukti (ASM-5). |
| **Bergantung pada** | AD-17, AD-31 |
| **Dapat dibalik** | Ya pada batas daftar gambar. |
| **Validasi** | TV-4, TV-16 |
| **Requirement** | NAT-9, GFX-1 sampai GFX-13, GFX-17, GFX-19, GFX-22, GFX-25, QLT-15, QLT-16 |
| **Capability** | CAP-13, CAP-14, CAP-38 |
| **Invariant** | INV-2, INV-12 |
| **OKR** | OKR-3, OKR-5, OKR-6, OKR-8 |
| **Epic** | E01, E02, E05, E12 |

### AD-19 — Kanvas berubin dengan cap revisi

| Bidang | Isi |
|---|---|
| **Status** | Pending validation (TV-1, TV-2, TV-16) |
| **Konteks** | Host UI Windows membuat tekstur baru dan menunggu GPU dua kali per unggahan. |
| **Masalah** | Bagaimana piksel CPU sampai ke layar dengan latensi rendah? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-19--kanvas-berubin-dengan-cap-revisi) |
| **Alternatif** | Satu gambar sebesar jendela (ditolak: unggah penuh setiap perubahan). `v.canvas` (ditolak: 256 goresan). Permukaan sendiri sejak awal (ditunda: membuka pekerjaan host). |
| **Alasan** | Ubin membatasi unggahan ke area yang berubah, dan pan tidak mengunggah apa pun yang sudah ada. |
| **Trade-off** | Banyak objek gambar kecil di UI. |
| **Akibat** | Grid tetap membuat hasil ubin dapat dibandingkan dengan render penuh. |
| **Risiko** | Banyak ubin kotor sekaligus tetap menahan GPU (RSK-13). |
| **Bergantung pada** | AD-10, AD-18, AD-29 |
| **Dapat dibalik** | Ya. UI dan Renderer hanya berbagi kontrak ubin. |
| **Validasi** | TV-1, TV-2, TV-16 |
| **Requirement** | GFX-19 sampai GFX-24, UIX-7 sampai UIX-9, UIX-19, QLT-1, QLT-2, QLT-7, QLT-8, QLT-29, QLT-32 |
| **Capability** | CAP-6, CAP-13, CAP-17 |
| **Invariant** | INV-12 |
| **OKR** | OKR-5, OKR-6 |
| **Epic** | E01, E02, E05, E08, E13 |

### AD-20 — Shader diterjemahkan di Blood, dijalankan di worker

| Bidang | Isi |
|---|---|
| **Status** | Pending validation (TV-5) |
| **Konteks** | Shader dokumen adalah GLSL WebGL. Di Go digambar di dalam kunci engine. |
| **Masalah** | Bagaimana shader lama tetap tampil tanpa membawa pustaka GPU native? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-20--shader-diterjemahkan-di-blood-dijalankan-di-worker) |
| **Alternatif** | `wgpu-native` (ditolak: komponen asing untuk logika produk). Interpreter CPU (ditunda: `pkg/shader` tanpa tekstur). bnaga saja sebagai renderer (keliru: hanya compiler). |
| **Alasan** | Terjemahan murni Blood, dan eksekusi di proses yang boleh mati. |
| **Trade-off** | Shader pertama tampil sedikit terlambat. |
| **Akibat** | Scene menerima gambar yang datang belakangan. |
| **Risiko** | Kandidat dikelola satu orang (RSK-3). Bytecode Windows memakai DLL OS (OQ-25). |
| **Bergantung pada** | AD-2, AD-17 |
| **Dapat dibalik** | Ya. bnaga dan bgpu berada di balik `shade` dan `platform`. |
| **Validasi** | TV-5 |
| **Requirement** | NAT-11, GFX-15 sampai GFX-18, SEC-10, QLT-13 |
| **Capability** | CAP-14, CAP-38 |
| **Invariant** | INV-2, INV-3, INV-12, INV-15 |
| **OKR** | OKR-3, OKR-8 |
| **Epic** | E05, E12 |

### AD-21 — Satu hasil tata teks untuk ukur, gambar, edit dan PDF

| Bidang | Isi |
|---|---|
| **Status** | Pending validation (TV-6, TV-7) |
| **Konteks** | Go menata teks dua kali dengan aturan berbeda. Host UI Windows menyusun teks kiri ke kanan saja. |
| **Masalah** | Siapa yang menentukan bentuk teks dokumen? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-21--satu-hasil-tata-teks-untuk-ukur-gambar-edit-dan-pdf) |
| **Alternatif** | Mesin teks host (ditolak: tanpa glyph dan outline). Dua jalur seperti Go (ditolak: melanggar TXT-21). |
| **Alasan** | Satu hasil yang dipakai semua permukaan, siap untuk rich text. |
| **Trade-off** | Beberapa teks bergeser terhadap piksel Go. |
| **Akibat** | Font, bidi, pemenggalan dan outline di-port. Shaping dari kandidat. |
| **Risiko** | Golden teks tidak ada, jadi acuan harus direkam dulu. |
| **Bergantung pada** | AD-9, AD-31 |
| **Dapat dibalik** | Shaper dapat diganti. `TextLayout` sulit diganti setelah E12. |
| **Validasi** | TV-6, TV-7 |
| **Requirement** | NAT-10, TXT-1 sampai TXT-21, LAY-8, QLT-9, QLT-17, UIX-38 |
| **Capability** | CAP-15, CAP-33 |
| **Invariant** | INV-2, INV-7 |
| **OKR** | OKR-3, OKR-5, OKR-8 |
| **Epic** | E01, E04, E08, E12, E14 |

### AD-22 — VM JavaScript di balik satu port, dipilih oleh bukti

| Bidang | Isi |
|---|---|
| **Status** | Pending validation (TV-3) |
| **Konteks** | Panduan agen mengajarkan global implisit. Kedua VM Blood menolaknya. |
| **Masalah** | Bagaimana skrip lama berjalan tanpa mengunci VM (OQ-11)? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-22--vm-javascript-di-balik-satu-port-dipilih-oleh-bukti) |
| **Alternatif** | BloodJS, PsychoScript Blood, VM sendiri, QuickJS-ng di `worker`. [Perbandingan](script-agent-mcp.md#memilih-vm). Menyisipkan `var` (ditolak: mengubah semantik). |
| **Alasan** | Port kecil memungkinkan kandidat dibandingkan dengan tes yang sama. |
| **Trade-off** | Kemungkinan merawat fork. |
| **Akibat** | Perilaku khas Nalarupa tidak ikut hilang bila VM diganti. |
| **Risiko** | Lisensi BloodJS belum ada (RSK-15). Skrip pengguna memakai fitur yang tidak ada di korpus (RSK-9). |
| **Bergantung pada** | AD-7 |
| **Dapat dibalik** | Ya, itulah tujuannya. |
| **Validasi** | TV-3 |
| **Requirement** | NAT-8, NAT-13, SCR-1 sampai SCR-24 |
| **Capability** | CAP-18, CAP-19, CAP-38 |
| **Invariant** | INV-2, INV-8, INV-15 |
| **OKR** | OKR-2, OKR-4, OKR-8 |
| **Epic** | E07, E08, E10, E12 |

### AD-23 — Agen sebagai state machine deterministik

| Bidang | Isi |
|---|---|
| **Status** | Approved |
| **Konteks** | State agen Go tersebar di engine dan dijaga kunci yang sama. Event dapat dibuang. |
| **Masalah** | Bagaimana Stop, antrean, izin dan agen paralel tetap berurutan? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-23--agen-sebagai-state-machine-deterministik) |
| **Alternatif** | Satu tugas per agen dengan state bersama (ditolak: balapan). Kerangka agen pihak ketiga (ditolak: tidak ada yang cocok dan menambah dependensi). |
| **Alasan** | Fungsi murni dapat diuji dengan rekaman. |
| **Trade-off** | Semua perubahan state harus ditulis sebagai event. |
| **Akibat** | Transkrip UI dan sesi berasal dari log yang sama. |
| **Risiko** | Tabel keadaan tumbuh. Dibagi per giliran, run dan izin. |
| **Bergantung pada** | AD-10, AD-11 |
| **Dapat dibalik** | Ya. |
| **Validasi** | Replay SSE, model Stop di TV-17 |
| **Requirement** | AGT-1 sampai AGT-38, AGT-41 sampai AGT-43, SEC-11, SEC-16, DQA-8 |
| **Capability** | CAP-20 sampai CAP-24, CAP-27, CAP-28 |
| **Invariant** | INV-8, INV-9, INV-10 |
| **OKR** | OKR-2, OKR-4 |
| **Epic** | E08, E09, E11, E18 |

### AD-24 — Giliran agen adalah satuan atribusi dan pengembalian

| Bidang | Isi |
|---|---|
| **Status** | Provisional (TV-17) |
| **Konteks** | AGT-39 meminta satu giliran dikembalikan tanpa menghapus edit pengguna. |
| **Masalah** | Data apa yang harus dicatat, dan sejak kapan? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-24--giliran-agen-adalah-satuan-atribusi-dan-pengembalian) |
| **Alternatif** | Undo sampai titik itu (ditolak: menghapus edit pengguna). Snapshot per giliran dan gabung tiga arah (ditolak: konflik diam-diam dimenangkan satu pihak). |
| **Alasan** | Urutan tulisan per properti menunjukkan persis nilai mana yang akan ada tanpa giliran itu. |
| **Trade-off** | Memori tambahan per giliran. |
| **Akibat** | Rollback penjaga mutu memakai kode yang sama. |
| **Risiko** | Ledger besar pada giliran besar. Ada anggaran, dan UI mengatakan bila habis. |
| **Bergantung pada** | AD-6, AD-10 |
| **Dapat dibalik** | Ya. Tidak tersimpan di berkas. |
| **Validasi** | TV-17, property test pengembalian |
| **Requirement** | AGT-14 sampai AGT-16, AGT-39, AGT-40, DQA-7 |
| **Capability** | CAP-8, CAP-20, CAP-27 |
| **Invariant** | INV-9, INV-16 |
| **OKR** | OKR-4 |
| **Epic** | E02, E07, E08, E09, E10 |

### AD-25 — MCP server minimal milik sendiri

| Bidang | Isi |
|---|---|
| **Status** | Approved |
| **Konteks** | Kontrak MCP lebih longgar dari pustaka Blood. |
| **Masalah** | Pakai pustaka dengan adapter, atau tulis sendiri? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-25--mcp-server-minimal-milik-sendiri) |
| **Alternatif** | `pkg/mcp` (ditolak: menolak batch, menegosiasikan versi sendiri). `pkg/jsonrpc` (ditolak: lebih ketat dari klien yang ada). `pkg/http` (ditolak: membawa TLS Blood). |
| **Alasan** | Kontrak kecil, khas, dan dikunci golden. |
| **Trade-off** | Merawat pengurai HTTP kecil. |
| **Akibat** | Pengurai itu masuk daftar fuzzing. |
| **Risiko** | Perbedaan halus dengan server Go. Ditangkap rekaman klien nyata. |
| **Bergantung pada** | AD-8, AD-26 |
| **Dapat dibalik** | Ya. |
| **Validasi** | Golden skema, tiga klien nyata |
| **Requirement** | MCP-1 sampai MCP-17, FMT-23, PLT-20 |
| **Capability** | CAP-25, CAP-26, CAP-32 |
| **Invariant** | INV-8, INV-15 |
| **OKR** | OKR-2 |
| **Epic** | E08, E10, E11 |

### AD-26 — Rahasia hanya lewat klien HTTP dan penyimpanan OS

| Bidang | Isi |
|---|---|
| **Status** | Pending validation (TV-8, TV-9) |
| **Konteks** | Rahasia tidak boleh lewat TLS atau crypto Blood. Hanya `HttpStream` yang TLS-nya dapat diganti. |
| **Masalah** | Transport dan penyimpanan apa di tiap OS (OQ-13)? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-26--rahasia-hanya-lewat-klien-http-dan-penyimpanan-os) |
| **Alternatif** | TLS OS di bawah klien Blood, libcurl di semua OS. [Perbandingan](security-and-platform.md#rahasia-dan-transport). |
| **Alasan** | Proxy, sertifikat dan IPv6 mengikuti OS. Larangan dapat diperiksa dari graf dependensi. |
| **Trade-off** | Tiga implementasi FFI dengan callback asing. |
| **Akibat** | Unduhan tanpa rahasia ikut jalur yang sama. |
| **Risiko** | Callback terlambat, dan layanan rahasia yang tidak ada di Linux. |
| **Bergantung pada** | AD-3, AD-11 |
| **Dapat dibalik** | Ya, per OS. |
| **Validasi** | TV-8, TV-9 |
| **Requirement** | SEC-1 sampai SEC-7, SEC-12, SEC-17, SEC-18, MIG-3, AGT-3, TXT-2, DQA-4, DQA-5 |
| **Capability** | CAP-15, CAP-21, CAP-27, CAP-35 |
| **Invariant** | INV-3, INV-10, INV-11 |
| **OKR** | OKR-4, OKR-8 |
| **Epic** | E01, E04, E05, E07, E08, E09, E16, E18 |

### AD-27 — Browser eksternal dengan satu kebijakan jaringan

| Bidang | Isi |
|---|---|
| **Status** | Pending validation (TV-14) |
| **Konteks** | Go memeriksa alamat ketat di mode headless, tetapi hanya URL pertama di jendela anotasi. |
| **Masalah** | Bagaimana kedua mode memiliki batas jaringan yang sama? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-27--browser-eksternal-dengan-satu-kebijakan-jaringan) |
| **Alternatif** | WebView di aplikasi (ditolak: NAT-4 dan permukaan serangan). Dua kebijakan (ditolak: BRW-8). |
| **Alasan** | Satu fungsi keputusan dan satu pengendali proses. |
| **Trade-off** | Mengikat IP saat koneksi memerlukan proxy lokal atau intersepsi. |
| **Akibat** | Browser tidak dibundel. |
| **Risiko** | Perubahan protokol browser. Versi yang didukung dicatat. |
| **Bergantung pada** | AD-11 |
| **Dapat dibalik** | Ya. |
| **Validasi** | TV-14 |
| **Requirement** | BRW-1 sampai BRW-11, MCP-14 |
| **Capability** | CAP-26 |
| **Invariant** | INV-12, INV-15 |
| **OKR** | OKR-2 |
| **Epic** | E11 |

### AD-28 — UI adalah proyeksi

| Bidang | Isi |
|---|---|
| **Status** | Approved |
| **Konteks** | UI Go memanggil engine langsung dan kadang di bawah kunci. |
| **Masalah** | Bagaimana UI tetap responsif dan setiap kontrol bernama? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-28--ui-adalah-proyeksi) |
| **Alternatif** | UI membaca dokumen langsung (ditolak: mustahil tanpa kunci). UI menyimpan salinan (ditolak: menyimpang). |
| **Alasan** | UI dapat dites tanpa jendela, dan gestur dapat diputar ulang. |
| **Trade-off** | Satu lompatan pesan per interaksi. |
| **Akibat** | Aturan snap dan seleksi pindah ke `editor`. |
| **Risiko** | Overlay tertinggal dari pointer. Overlay memakai revisi ubin yang tampil. |
| **Bergantung pada** | AD-5, AD-19 |
| **Dapat dibalik** | Sulit setelah E02. |
| **Validasi** | TV-2, audit aksesibilitas dengan tes tandingan |
| **Requirement** | UIX-1 sampai UIX-5, UIX-10 sampai UIX-31, UIX-37, EDT-10 sampai EDT-31, EDT-35, EDT-38 sampai EDT-43, QLT-25 |
| **Capability** | CAP-1, CAP-6, CAP-7, CAP-9, CAP-16, CAP-17, CAP-33 |
| **Invariant** | INV-12, INV-13 |
| **OKR** | OKR-2, OKR-5 |
| **Epic** | E01, E02, E03, E08, E13, E14, E17 |

### AD-29 — Host UI standar, kekurangan diisi di hulu atau lewat OS

| Bidang | Isi |
|---|---|
| **Status** | Pending validation (TV-1, TV-2, TV-19) |
| **Konteks** | OQ-2 menerima host C atau Objective-C. Beberapa kemampuan tidak ada, terutama di Linux. |
| **Masalah** | Siapa mengisi kekurangan host, dan dengan cara apa? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-29--host-ui-standar-kekurangan-diisi-di-hulu-atau-lewat-os) |
| **Alternatif** | Menulis host sendiri sekarang (ditunda: band Excellent). Menambah C di repository (ditolak: kebijakan). |
| **Alasan** | Jalur tercepat ke jendela Windows dengan urutan perbaikan yang jelas. |
| **Trade-off** | Bergantung pada jadwal hulu. |
| **Akibat** | `platform.*` berisi panggilan OS datar dari Blood. |
| **Risiko** | Hulu lambat atau menolak (RSK-13). |
| **Bergantung pada** | AD-3, AD-30 |
| **Dapat dibalik** | Ya, walau besar. |
| **Validasi** | TV-1, TV-2, TV-19 |
| **Requirement** | NAT-4, PLT-1 sampai PLT-3, PLT-7, PLT-8, UIX-6, UIX-7, UIX-27, UIX-28, UIX-32 sampai UIX-36, TXT-16 |
| **Capability** | CAP-1, CAP-33, CAP-36 |
| **Invariant** | INV-2, INV-3, INV-13 |
| **OKR** | OKR-2, OKR-8 |
| **Epic** | E01, E02, E03, E04, E13, E16 |

### AD-30 — Inventaris komponen asing memutus build

| Bidang | Isi |
|---|---|
| **Status** | Approved |
| **Konteks** | Dependensi asing dapat masuk secara transitif, statis atau dimuat saat berjalan. |
| **Masalah** | Bagaimana rilis membuktikan isinya? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-30--inventaris-komponen-asing-memutus-build) |
| **Alternatif** | Daftar manual (ditolak: menyimpang). Hanya perkakas Blood (ditolak: tidak mendaftar semua objek). |
| **Alasan** | Lima sumber saling memeriksa. |
| **Trade-off** | Pemeriksaan binary berbeda per OS. |
| **Akibat** | Lisensi dan pemberitahuan dibuat dari daftar yang sama. |
| **Risiko** | Pustaka yang dimuat terlambat luput bila tesnya tidak menjalankan fitur. |
| **Bergantung pada** | AD-3 |
| **Dapat dibalik** | Ya. |
| **Validasi** | Uji komponen selundupan |
| **Requirement** | NAT-2, NAT-3, NAT-5, NAT-6, NAT-13, SEC-14, PLT-16 |
| **Capability** | CAP-36, CAP-38 |
| **Invariant** | INV-1, INV-2, INV-3 |
| **OKR** | OKR-8 |
| **Epic** | E01, E04, E05, E07, E12, E16 |

### AD-31 — Keluaran numerik sama di setiap OS

| Bidang | Isi |
|---|---|
| **Status** | Approved; dibuktikan TV-4 |
| **Konteks** | Go memiliki port `libm` sendiri dan mencegah penggabungan kali-tambah. |
| **Masalah** | Bagaimana hasil tetap sama di tiga OS dan dua arsitektur? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-31--keluaran-numerik-sama-di-setiap-os) |
| **Alternatif** | Memakai `std.math` (ditolak: 1 ulp). Menaikkan toleransi (ditolak: LAY-9). |
| **Alasan** | Golden yang sama berlaku di semua OS. |
| **Trade-off** | Port matematika dan disiplin titik konversi. |
| **Akibat** | Raster SIMD memiliki pasangan skalar yang diuji. |
| **Risiko** | Compiler mengubah urutan operasi di versi baru. Tes menangkapnya. |
| **Bergantung pada** | – |
| **Dapat dibalik** | Ya, tetapi mengubah golden. |
| **Validasi** | TV-4, golden di Linux, Windows dan macOS |
| **Requirement** | LAY-1 sampai LAY-11, LAY-14, QLT-26, SCR-18, GFX-19 |
| **Capability** | CAP-2, CAP-10, CAP-13 |
| **Invariant** | INV-14 |
| **OKR** | OKR-1, OKR-3 |
| **Epic** | E01, E02, E04, E05, E07, E12 |

### AD-32 — Bukti parity hidup di luar pohon Go

| Bidang | Isi |
|---|---|
| **Status** | Approved |
| **Konteks** | Pohon Go dihapus saat cutover, tetapi ia acuan semua klaim parity. |
| **Masalah** | Bagaimana acuan dan klaim bertahan? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-32--bukti-parity-hidup-di-luar-pohon-go) |
| **Alternatif** | Menyimpan pohon Go selamanya (ditolak: tujuan initiative). Membuat golden dari Blood (ditolak: menguji diri sendiri). |
| **Alasan** | Acuan dipindah dengan asalnya, dan celahnya direkam sebelum hilang. |
| **Trade-off** | Program perekam sementara dalam Go di folder tooling. |
| **Akibat** | Laporan parity dihasilkan, bukan ditulis. |
| **Risiko** | Acuan yang direkam di satu mesin membawa sifat mesin itu. |
| **Bergantung pada** | – |
| **Dapat dibalik** | Ya sampai cutover. Sesudahnya acuan yang hilang tidak dapat direkam. |
| **Validasi** | Tinjauan daftar acuan per epic |
| **Requirement** | QLT-15 sampai QLT-19, QLT-31, EXP-18 |
| **Capability** | CAP-28, CAP-32, CAP-36 |
| **Invariant** | INV-14, INV-17, INV-18, INV-19 |
| **OKR** | OKR-2, OKR-3 |
| **Epic** | all |

### AD-33 — Diagnostik lokal, tanpa telemetri

| Bidang | Isi |
|---|---|
| **Status** | Approved |
| **Konteks** | QLT-24 melarang telemetri, sedangkan OKR harus terukur dan crash harus dapat dilaporkan. |
| **Masalah** | Bagaimana mendiagnosis tanpa mengirim data? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-33--diagnostik-lokal-tanpa-telemetri) |
| **Alternatif** | Layanan crash pihak ketiga (ditolak: QLT-24). |
| **Alasan** | Semua data tetap di mesin pengguna. |
| **Trade-off** | Maintainer hanya melihat yang dikirim pengguna. |
| **Akibat** | Satu penyamar rahasia untuk semua tulisan. |
| **Risiko** | Pesan trap memuat nilai dokumen. Laporan ditampilkan sebelum disalin. |
| **Bergantung pada** | AD-10 |
| **Dapat dibalik** | Ya. |
| **Validasi** | Pemindaian log dan laporan dengan kunci umpan |
| **Requirement** | APP-8 sampai APP-11, PLT-6, QLT-24, SEC-7 |
| **Capability** | CAP-32, CAP-34, CAP-35 |
| **Invariant** | INV-10, INV-11 |
| **OKR** | OKR-5, OKR-6, OKR-7 |
| **Epic** | all |

### AD-34 — Toolchain, dependensi dan paket terpatok

| Bidang | Isi |
|---|---|
| **Status** | Provisional (TV-1, TV-15); baseline CPU dipilih setelah TV-16 (OQ-23) |
| **Konteks** | Blood pre-1.0, tanpa penanaman berkas, dan target bawaan membutuhkan AVX2. |
| **Masalah** | Bagaimana build dan paket dapat dipercaya? |
| **Keputusan** | [Aturan di spine](arch-spine-native-blood.md#ad-34--toolchain-dependensi-dan-paket-terpatok) |
| **Alternatif** | Dependensi mengikuti cabang (ditolak: SEC-15). Satu binary untuk GUI dan CLI (ditolak: subsistem Windows berbeda). |
| **Alasan** | Patokan versi dan build ganda membuat perubahan terlihat. |
| **Trade-off** | Naik versi compiler menjadi pekerjaan tersendiri. |
| **Akibat** | Installer menulis daftar berkas nyata. |
| **Risiko** | Baseline AVX2 gagal di CPU lama (OQ-23). |
| **Bergantung pada** | AD-30 |
| **Dapat dibalik** | Ya. |
| **Validasi** | TV-1, TV-15 |
| **Requirement** | NAT-2, NAT-3, NAT-14, PLT-10 sampai PLT-23, MIG-1 sampai MIG-7, APP-12, QLT-3, QLT-30, SEC-15 |
| **Capability** | CAP-1, CAP-32, CAP-36, CAP-37, CAP-38 |
| **Invariant** | INV-1, INV-3, INV-17 |
| **OKR** | OKR-1, OKR-8 |
| **Epic** | E01, E16 |
