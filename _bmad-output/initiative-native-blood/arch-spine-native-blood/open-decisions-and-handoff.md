---
title: "Native Blood: keputusan terbuka dan handoff arsitektur"
parent_doc: arch-spine-native-blood.md
status: final
created: "2026-12-28"
updated: "2026-12-28"
---

# Native Blood: keputusan terbuka dan handoff arsitektur

Pendamping [Architecture Spine](arch-spine-native-blood.md).

## Table of Contents

- [Keadaan pertanyaan PRD](#keadaan-pertanyaan-prd)
- [Keputusan maintainer](#keputusan-maintainer)
- [Kesiapan E01](#kesiapan-e01)
- [Handoff untuk UX Designer](#handoff-untuk-ux-designer)
- [Handoff untuk Product Owner](#handoff-untuk-product-owner)
- [Handoff untuk Migration Plan](#handoff-untuk-migration-plan)
- [Handoff untuk Technical Evaluation](#handoff-untuk-technical-evaluation)

## Keadaan pertanyaan PRD

| ID | Pertanyaan | Jawaban arsitektur | Status |
|---|---|---|---|
| OQ-9 | Container `.nala` | ZIP berprofil dengan codec sendiri (AD-12) | Menunggu TV-10 |
| OQ-10 | Model dokumen dan arti API lama | Arena lossless, halaman kerja, rentang teks (AD-4, AD-8, AD-9) | Disetujui, OQ-20 |
| OQ-11 | VM JavaScript | Port dan gerbang bukti; mode non-strict di VM (AD-22) | Menunggu TV-3 |
| OQ-12 | Jalur GPU | Raster di CPU, GPU untuk shader dan tampilan (AD-18) | Provisional sampai TV-4 dan TV-16 |
| OQ-13 | Transport dan kredensial | Klien HTTP dan penyimpanan milik OS (AD-26) | Menunggu TV-8 dan TV-9 |
| OQ-14 | Skrip di luar folder dokumen | Ditolak secara bawaan. Usulan: salin ke dalam dokumen | Milik Architect bersama UX Designer, sebelum E07 |
| OQ-15 | Alur migrasi, pemulihan, laporan, pengembalian | Data untuk alurnya tersedia | UX Designer |
| OQ-16 | Pembaca layar dan IME Linux | Pilihan ditulis di [batas UX](security-and-platform.md#batas-untuk-keputusan-ux) | Menunggu TV-19 |
| OQ-19 | Halaman dan slide | Kedua pilihan sama murahnya | UX Designer dan maintainer |

## Keputusan maintainer

Maintainer menerima pilihan (a) pada kesembilan pertanyaan pada 28 Desember 2026, dan mengizinkan compiler Blood 0.0.25 yang sudah terpasang di mesin pengembangan Linux dijalankan untuk validasi teknis. `BLOOD_TOOLCHAIN_AUTO=1` tetap dilarang.

**Yang belum dijawab dan kembali ke maintainer:**

| Dari | Yang ditanyakan | Kapan |
|---|---|---|
| OQ-22 | Siapa yang menghubungi pemelihara BloodJS tentang lisensi. Agen tidak menghubungi pihak luar tanpa izin tertulis | Secepatnya; menahan E07 |
| OQ-22 | Daftar pesan internal VM yang boleh berbeda dari golden | Sebelum TV-3 dinilai |
| OQ-23 | Baseline CPU akhir | Setelah TV-16 |
| OQ-24 | Konfirmasi memakai host bertambal, disertai angka ukur | Hanya bila TV-2 atau TV-16 gagal |
| OQ-26 | Daftar perbedaan letak huruf | Setelah acuan teks direkam |

### OQ-20 — Bentuk dokumen dan arti perintah lama

**Masalah.** Dokumen baru dapat memiliki banyak halaman dan teks bergaya campuran. Skrip, agen dan klien lama hanya mengenal satu daftar layer dan teks satu gaya. Kita harus menetapkan apa yang mereka lihat.

| Pilihan | Akibat |
|---|---|
| **(a) Perintah lama bekerja pada halaman yang sedang dibuka** (dipilih) | Dokumen lama terlihat sama persis. Skrip lama aman pada dokumen baru. Agen harus memakai opsi baru untuk melihat halaman lain |
| (b) Perintah lama melihat semua halaman sekaligus | Agen melihat semuanya, tetapi dapat mengubah atau menumpuk layar di halaman yang tidak Anda lihat |
| (c) Skrip lama ditolak pada dokumen berhalaman banyak | Paling aman, tetapi memutus klien MCP yang ada |

- **Bagian kedua:** bila skrip lama mengganti isi teks bergaya campuran, gaya campurannya hilang dan laporan menyebutnya. Pilihan lain, menebak rentang mana yang bertahan, memberi hasil yang sulit diduga.
- **Parity dan performa:** (a) tidak mengubah golden. Model arena menghilangkan penyalinan seluruh dokumen per edit.
- **Pure Blood:** tidak terpengaruh.
- **Dapat diubah:** arti perintah dapat diubah sampai E14 dirilis. Bentuk model sulit diubah setelah E02.

### OQ-21 — Proses kedua untuk pekerjaan berisiko

**Masalah.** Di Blood, satu bug di bagian mana pun menutup seluruh aplikasi. Skrip, berkas impor dan driver GPU adalah sumber kegagalan yang paling mungkin.

| Pilihan | Akibat |
|---|---|
| **(a) Jalankan skrip, impor dan shader di proses pembantu dari binary yang sama; raster menyusul di E03** (dipilih) | Kegagalan di sana hanya membatalkan pekerjaannya. Ada proses kedua yang terlihat di pengelola tugas, dan sedikit memori tambahan |
| (b) Semua di satu proses, andalkan salinan pemulihan | Lebih sederhana dan lebih cepat dibuat. Skrip yang merusak VM menutup aplikasi, dan APP-13 butuh pengecualian |
| (c) Semua termasuk raster sejak E01 | Paling aman, tetapi menambah risiko pada epic pertama |

- **Sisa risiko yang diterima:** pembaca dokumen milik sendiri, pembaca font, dan layout tetap di proses utama karena dibutuhkan setiap saat. Bug di sana masih dapat menutup aplikasi, sehingga INV-15 tidak terpenuhi seratus persen. Yang melindungi adalah fuzzing dan salinan pemulihan.
- **Parity dan performa:** (a) menyamai Go yang memulihkan kegagalan. Biaya raster di proses lain diukur sebelum diputuskan.
- **Pure Blood:** proses pembantu juga Blood. Bila pipa terlalu lambat, Windows butuh satu modul memori bersama lewat API OS.
- **Dapat diubah:** ya, per jenis pekerjaan.

### OQ-28 — Kriteria selesai E01 dan urutan antar epic

**Masalah.** PRD menyatakan E01 selesai bila semua fixture tampil sama dengan aplikasi Go. Tetapi teks dikerjakan di E04, gradient, efek dan ikon di E05, serta komponen dan variabel di E06. Menurut urutan itu, E01 tidak pernah dapat selesai sendiri.

| Pilihan | Akibat |
|---|---|
| **(a) Batasi kriteria E01, dan pindahkan beberapa komponen dasar lebih awal** (dipilih) | E01 selesai bila fixture tampil sama untuk bentuk, warna, gambar, stroke, clip, layout, komponen dan variabel. Teks tampil lewat jalur minimal dan ditandai belum setara. Gradient, efek, ikon dan shader menyusul di E05 |
| (b) Gabungkan E04 dan E05 ke E01 | Kriteria PRD tidak berubah, tetapi pratinjau pertama menjadi sangat besar |

**Yang pindah lebih awal pada (a):**

| Komponen | Dari | Ke | Sebab |
|---|---|---|---|
| Resolver komponen dan variabel, baca saja | E06 | E01 | Fixture memakainya |
| Jalur teks minimal | E04 | E01 | Dokumen tanpa teks tidak berguna untuk pratinjau |
| Unduhan tanpa kunci (`SecureHttp`) | E18 | E01 | Gambar dari URL |
| Codec container | E14 | E03 | Salinan pemulihan |
| Ledger giliran | E08 | E02 | Harus dicatat sejak transaksi pertama |
| Inti MCP server dan `approve` | E10 | E08 | Claude Code CLI memakainya |

**Tiga penafsiran kecil yang ikut disetujui:** naik versi dari 0.1.0 berarti migrasi folder data, karena rilis itu tidak memiliki installer (KNF-23). Byte deterministik berlaku untuk versi penulis dan font yang sama (KNF-27). Pengembalian giliran berlaku selama dokumen terbuka (KNF-28).

- **Parity dan performa:** tidak ada requirement yang dilonggarkan. Yang berubah adalah kapan masing-masing dibuktikan.
- **Pure Blood:** tidak terpengaruh.
- **Dapat diubah:** ya. Product Owner mencatatnya saat Epic Inception; PRD diperbarui hanya atas permintaan Anda.

### OQ-24 — Bila host UI tidak cukup cepat atau lengkap

**Masalah.** Host jendela standar mengunggah gambar kanvas dengan cara yang mungkin terlalu lambat di Windows, dan beberapa fungsi belum ada. Perbaikan terbaiknya ada di proyek Blood sendiri, tetapi jadwalnya bukan milik kita.

| Pilihan | Akibat |
|---|---|
| **(a) Kirim perbaikan ke hulu; sementara menunggu, pakai salinan host dengan tambalan yang dipatok dan tercatat** (dipilih) | Pekerjaan tidak tertahan. Kita merawat tambalan C kecil sementara waktu |
| (b) Tunggu rilis hulu | Tanpa perawatan, tetapi E01 dapat tertahan |
| (c) Tulis permukaan kanvas sendiri lewat API Windows, dalam Blood | Sejalan dengan band Excellent. Pekerjaan besar di awal |

- **Kebijakan:** `AGENTS.md` meminta kode aplikasi baru dalam Blood. Arah ini disetujui, tetapi tambalan pertama pada C milik hulu tetap dikonfirmasi ke Anda dengan hasil ukurnya.
- **Kapan:** hanya bila TV-2 atau TV-16 menunjukkan ubin tidak cukup.
- **Parity dan performa:** menentukan apakah OKR-5 tercapai di Windows.
- **Pure Blood:** (a) dan (b) tetap memakai host C yang sudah disetujui OQ-2. (c) menguranginya.
- **Dapat diubah:** ya.

### OQ-27 — Mesin build dan uji otomatis

**Masalah.** Repository belum memiliki CI (DEP-14). Bukti parity, fuzzing dan pemeriksa dependensi membutuhkannya sejak E01.

| Pilihan | Akibat |
|---|---|
| **(a) CI di GitHub dengan mesin Linux dan Windows; uji GPU dan performa tetap di PC Anda** (dipilih) | Setiap PR diperiksa. Compiler Blood dipasang di mesin CI dari arsip dengan hash, dan izinnya sudah diberikan |
| (b) Hanya skrip lokal | Tanpa layanan luar. Bukti bergantung pada disiplin manual |

- **Parity dan performa:** (a) membuat bukti parity berjalan di setiap PR. Angka performa tetap dari PC acuan.
- **Pure Blood:** tidak terpengaruh. Mesin CI juga membuktikan build tanpa Go.
- **Dapat diubah:** ya, kapan saja.

### OQ-22 — VM JavaScript

**Masalah.** Kandidat terkuat, BloodJS, tidak memiliki berkas lisensi sampai commit `b817a5d`, 28 Desember 2026. Tanpa lisensi, kodenya tidak boleh disertakan atau diubah. Kedua kandidat juga menolak cara menyimpan nilai yang diajarkan panduan agen kita.

| Pilihan | Akibat |
|---|---|
| **(a) Minta kejelasan lisensi sekarang, uji keduanya di TV-3, dan izinkan fork yang dipatok bila hulu belum menerima perubahan** (dipilih) | Tidak terkunci. Mungkin merawat fork |
| (b) Hanya PsychoScript Blood | Lisensinya jelas, tetapi versinya menargetkan Blood 0.0.23 dan perubahannya lebih besar |
| (c) Rencanakan VM C lama di dalam proses pembantu sebagai pengecualian sementara | Paling pasti berhasil. Menahan band Good OKR-8 |

- **Masih dibutuhkan dari maintainer:** siapa yang menghubungi pemelihara BloodJS. Agen tidak menghubungi pihak luar tanpa izin tertulis.
- **Juga masih perlu disetujui:** daftar pesan internal VM yang boleh berbeda dari golden, sebelum TV-3 dinilai.
- **Parity dan performa:** (a) dan (b) harus lulus golden yang sama. Kecepatan VM belum diukur.
- **Pure Blood:** (a) dan (b) memenuhinya. (c) membutuhkan pengecualian NAT-13 dan menahan band Good OKR-8.
- **Dapat diubah:** ya, itu tujuan port-nya.

### OQ-23 — CPU minimum

**Masalah.** Pengaturan bawaan Blood menghasilkan program yang hanya berjalan di CPU dengan AVX2. Sebagian PC Windows 10 tidak memilikinya.

| Pilihan | Akibat |
|---|---|
| **(a) Ukur dulu di TV-16, lalu pilih baseline umum bila selisihnya kecil** (dipilih) | Keputusan berdasar angka |
| (b) AVX2 wajib, installer memeriksa dan menolak dengan pesan | Raster lebih cepat. Pengguna CPU lama kehilangan dukungan |
| (c) Baseline umum sekarang | Semua dapat memakai. Raster mungkin lebih lambat |

- **Parity dan performa:** baseline umum menjaga dukungan Windows 10 seperti aplikasi Go, dengan kemungkinan raster lebih lambat.
- **Pure Blood:** tidak terpengaruh.
- **Dapat diubah:** ya, per rilis.

### OQ-25 — Compiler shader milik Windows

**Masalah.** Shader dokumen diterjemahkan oleh kode Blood sampai bentuk HLSL. Direct3D lalu membutuhkan bytecode, dan pembuatnya adalah `d3dcompiler_47.dll` bawaan Windows.

| Pilihan | Akibat |
|---|---|
| **(a) Hitung sebagai batas OS, seperti driver, dan catat di inventaris** (dipilih) | Konsisten dengan Metal dan Vulkan, yang juga mengompilasi di OS atau driver. Band Good OKR-8 tetap mungkin |
| (b) Hitung sebagai komponen asing untuk logika produk | Butuh pengecualian NAT-13, atau penulis bytecode di Blood |

- **Parity dan performa:** tidak berubah; aplikasi Go juga mengompilasi lewat driver.
- **Pure Blood:** inti pertanyaannya. (a) menganggapnya milik OS.
- **Dapat diubah:** ya.

### OQ-26 — Acuan teks

**Masalah.** Aplikasi Go menghitung lebar teks dengan satu cara dan menggambarnya dengan cara lain. Pada teks kanan-ke-kiri, teks dengan letter spacing, dan beberapa aksara, keduanya tidak sama. Versi baru hanya boleh punya satu cara.

| Pilihan | Akibat |
|---|---|
| **(a) Ikuti cara ukur** (dipilih) | Tata letak dokumen lama tidak bergeser. Letak huruf di beberapa teks berubah sedikit |
| (b) Ikuti cara gambar | Huruf tetap di tempatnya. Kotak dan pemenggalan baris dapat berubah |

- **Kapan:** setelah acuan direkam, supaya Anda memilih dengan melihat contoh nyata. Tidak menahan E01.
- **Parity dan performa:** keduanya berbeda dari Go pada sebagian teks. (a) menjaga layout, (b) menjaga piksel huruf.
- **Pure Blood:** tidak terpengaruh.
- **Dapat diubah:** sulit setelah pratinjau 2, karena dokumen pengguna ikut bergeser.

## Kesiapan E01

**Belum siap dimulai.** Rancangan untuk E01 sudah lengkap di tingkat Initiative. Persetujuannya sudah ada. Yang kurang adalah bukti, CI dan Epic Technical Design.

| Yang dibutuhkan | Keadaan |
|---|---|
| Persetujuan spine, OQ-20, OQ-21, OQ-27 dan OQ-28 | Selesai, 28 Desember 2026 |
| Izin memasang dan menjalankan compiler di mesin yang dipakai | Diizinkan di mesin pengembangan Linux dan mesin CI. Belum pernah dijalankan untuk repository ini. Pemasangan di PC Windows dilakukan maintainer |
| TV-18 dan TV-1 | Belum dijalankan |
| TV-16, TV-2, bagian `worker` dari TV-17 | Belum dijalankan |
| TV-12 dan TV-4 bagian E01 | Belum dijalankan |
| CI (OQ-27) | Disetujui, belum dibuat |
| Epic Technical Design E01 | Setelah semua di atas |

**Urutan kerja yang diusulkan:** TV-18 dan pemeriksa dependensi di Linux, TV-1 di PC maintainer, lalu harness TV-16 sejajar dengan TV-2.

## Handoff untuk UX Designer

**Baca:** [arsitektur UI](security-and-platform.md#arsitektur-ui), [kesenjangan host](security-and-platform.md#kesenjangan-host-ui), [arti API lama](document-and-format.md#arti-api-lama), [pemilik state](document-and-format.md#pemilik-state).

**Yang dapat diandalkan:**

- Setiap perintah berakhir dengan berhasil atau gagal beserta sebab. Tidak ada kegagalan diam.
- Edit tetap dapat dilakukan saat agen bekerja. Selama skrip berjalan, biasanya sebentar tetapi dapat sampai 30 detik, edit tertahan lalu diterapkan. **UX perlu memutuskan bagaimana keadaan "tertahan" terlihat.**
- Mengetik teks tetap terlihat selama skrip berjalan. Yang tertahan adalah perubahan objek.
- Pengembalian giliran, laporan kehilangan, migrasi dan pemulihan tersedia sebagai data sebelum diterapkan.
- Setiap pekerjaan latar punya kemajuan dan tombol batal yang seragam.

**Batas yang perlu dihormati:**

- Peran aksesibilitas yang tersedia hanya 14. Tab, slider, menu dan tree item belum ada di host.
- Lima bentuk kursor. Crosshair dan grab belum ada.
- Dialog OS menahan jendela di Windows.
- Gerakan jari pada trackpad selain gulir belum tersedia.

**Keputusan yang menunggu Anda:** OQ-14 bersama Architect, OQ-15, OQ-19 bersama maintainer, tampilan contoh perbedaan teks OQ-26, daftar halaman (UIX-37), dan gaya pada rentang teks (UIX-38).

## Handoff untuk Product Owner

- **Jangan memecah E01 menjadi story sebelum TV-1, TV-2 dan TV-16 selesai.** Validasi itu adalah pekerjaan pertama epic.
- **Terapkan OQ-28:** catat kriteria selesai E01 dan enam komponen yang pindah lebih awal sebagai Constraint di epic asal dan epic tujuan.
- **Pekerjaan tanpa epic yang jelas:** program perekam acuan, pemeriksa dependensi, dan CI. Usulan: E01.
- **Ukuran:** port pengurai SVG adalah potongan terbesar di E05. Pertimbangkan memisahkannya.
- **Kontrak** di [contract index](arch-spine-native-blood.md#contract-index) memiliki epic pemilik. Story yang mengubah kontrak harus menyebut CT-nya.
- **Issue lama** (OQ-17) tidak terpengaruh arsitektur ini.

## Handoff untuk Migration Plan

Dapat dibuat sekarang. Isi yang sudah ditetapkan di sini:

- Tiga asal: 0.1.0 (zip saja), 0.2.0 (installer), aplikasi Go. Dua folder: data dan konfigurasi.
- Folder data baru, disalin, langkah tercatat, dapat diulang ([pasang dan naik versi](security-and-platform.md#pasang-naik-dan-turun-versi)).
- Kunci dan dokumen adalah dua migrasi terpisah ([rahasia](security-and-platform.md#rahasia-dan-transport)).
- Dokumen pindah satu per satu saat disimpan, tidak massal ([simpan](document-and-format.md#simpan-save-as-dan-ekspor)).

**Yang harus dijawab rencana itu:** urutan langkah pada pembukaan pertama, isi laporan, uji turun versi per asal, apa yang terjadi bila dua versi dipakai bergantian, pemindahan acuan uji sebelum pohon Go dihapus, dan isi PR cutover.

## Handoff untuk Technical Evaluation

Dibuat per validasi, dimulai dari gelombang 0 dan 1. Setiap evaluasi memakai [lembar TV](quality-and-validation.md#rincian-tv) sebagai kontraknya dan berakhir dengan catatan keputusan.

| Evaluasi | Kandidat | Yang membuat keputusan mudah |
|---|---|---|
| VM JavaScript (TV-3) | BloodJS, PsychoScript Blood | Port dan korpus yang sama |
| Presentasi kanvas (TV-2, TV-16) | Ubin di host standar, host bertambal, permukaan sendiri | Angka waktu unggah |
| Rasterizer (TV-4) | Port harfiah, port dengan SIMD Blood | Golden dan waktu |
| Shaping (TV-6) | Fork bloodbuzz, fibrin, port shaper | Acuan teks |
| GPU untuk shader (TV-5) | bgpu, API OS langsung | Pemulihan perangkat dan batas tunggu |
| Transport (TV-8) | WinHTTP, URLSession, libcurl | Uji Stop dan callback |

**Aturan evaluasi:** kode percobaan tidak masuk produk, hasil disimpan sebagai [catatan bukti](quality-and-validation.md#catatan-bukti), dan tidak ada kandidat yang menjadi dependensi sebelum catatan keputusannya disetujui.
