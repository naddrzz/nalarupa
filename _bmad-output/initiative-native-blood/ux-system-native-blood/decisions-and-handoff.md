---
title: "Kelir: keputusan UX dan handoff"
parent_doc: ux-system-native-blood.md
status: final
version: 1.1.0
approval: "1.1.0 disetujui maintainer, 28 Desember 2026"
created: "2026-12-28"
updated: "2026-12-28"
---

# Kelir: keputusan UX dan handoff

## Table of Contents

- [Status keputusan](#status-keputusan)
- [Keputusan maintainer](#keputusan-maintainer)
- [Penyelarasan PRD yang diusulkan](#penyelarasan-prd-yang-diusulkan)
- [Pertanyaan dari PRD dan arsitektur](#pertanyaan-dari-prd-dan-arsitektur)
- [Yang diputuskan UX](#yang-diputuskan-ux)
- [Batas host](#batas-host)
- [Celah arsitektur yang memengaruhi janji UX](#celah-arsitektur-yang-memengaruhi-janji-ux)
- [Bagian terlemah](#bagian-terlemah)
- [Handoff untuk Winston](#handoff-untuk-winston)
- [Handoff untuk Sofia](#handoff-untuk-sofia)

## Status keputusan

**Disetujui berarti rancangannya dipilih. Tidak ada kemampuan teknis yang terbukti lewat persetujuan ini.**

| Status | Artinya | Yang termasuk |
|---|---|---|
| **Disetujui maintainer** | Mengikat semua epic | [Enam pilihan versi 1.0.0](#keputusan-maintainer), dan seluruh revisi 1.1.0 ([isinya](coverage-and-review.md#putaran-kritik-28-desember-2026)) pada 28 Desember 2026, serta UXD-21, UXD-22 dan UXD-23 pada hari yang sama |
| **Diputuskan UX** | Mengikat, dalam kewenangan UX | [Tabel UXD](#yang-diputuskan-ux), OQ-15, UIX-37, UIX-38 |
| **Menunggu Architect** | Rancangan punya cadangan bila ditolak | OQ-14, [semua permintaan kontrak](#handoff-untuk-winston), [celah arsitektur](#celah-arsitektur-yang-memengaruhi-janji-ux) |
| **Menunggu bukti** | Rancangan ada, kemampuannya belum dibuktikan | OQ-16 (TV-19), OQ-26 (acuan teks E04), semua [batas host](#batas-host) (TV-2) |

Tidak ada usulan rancangan yang menunggu jawaban maintainer. Yang masih akan ditanyakan: [penyelarasan PRD](#penyelarasan-prd-yang-diusulkan), [celah nomor 9](#celah-arsitektur-yang-memengaruhi-janji-ux), serta OQ-16 dan OQ-26 setelah buktinya ada.

## Keputusan maintainer

Maintainer menyetujui versi 1.0.0 dan memilih (a) pada keenam pertanyaan, lalu menyetujui versi 1.1.0, lalu memilih (a) pada UXD-21, UXD-22 dan UXD-23. Semuanya pada 28 Desember 2026. Persetujuan ini mencakup rancangan, bukan bukti teknisnya: baris yang menyebut TV tetap menunggu hasil TV.

| ID | Yang diputuskan | Pilihan | Mulai berlaku |
|---|---|---|---|
| [UXD-1](#uxd-1--arah-ruang-kerja) | Arah ruang kerja dan gaya visual | **(a) Kelir** | E01 |
| [UXD-2](#uxd-2--warna-kanvas) | Kanvas putih atau putih teduh | **(a) Teduh, `#EEECEA`** | E01 |
| [OQ-19](#oq-19--halaman-frame-slide-dan-deck) | Frame mana yang menjadi slide | **(a) Halaman yang terbuka** | E13 |
| [UXD-14](#uxd-14--pintasan-baru) | Pintasan baru, dua di antaranya aktif saat mengetik | **(a) Semuanya** | E02; `Ctrl+.` di E07; halaman dan gaya rentang di E14 |
| [UXD-13](#uxd-13--simpan-pertama) | Simpan pertama membuka dialog | **(a) Dialog** | E03 |
| [UXD-15](#uxd-15--kolom-brief-di-home) | Kolom brief di Home | **(a) Ya, kelas T** | Setelah E08, tidak menahan cutover |
| [UXD-21](#uxd-21--pintasan-tab-dan-menggambar-lewat-keyboard) | Pintasan tab, dan menggambar lewat keyboard | **(a) Keduanya** | E02; pintasan tiap tab menyusul bersama tabnya |
| [UXD-22](#uxd-22--ukuran-antarmuka) | Pilihan ukuran antarmuka | **(a) Ya, kelas T** | E16, tidak menahan cutover |
| [UXD-23](#uxd-23--mencari-layer-dan-warna-seleksi) | Mencari layer, dan mengubah satu warna di antara banyak layer | **(a) Keduanya, kelas T** | Setelah E02, tidak menahan cutover |

### UXD-1 — Arah ruang kerja

**Diputuskan maintainer, 28 Desember 2026: (a) Kelir.**

Ketiganya digambar dengan isi, keadaan dan ukuran yang sama. Gambar B dan C di bawah adalah yang dinilai saat memilih; halaman B dan C yang dapat dibuka memakai komponen terbaru. Buka [A](mockups/editor.html?state=live), [B](mockups/directions.html?dir=b), [C](mockups/directions.html?dir=c).

| | **(a) Kelir** | (b) Meja | (c) Lepas |
|---|---|---|---|
| | ![A](mockups/png/01-arah-a.png) | ![B](mockups/png/02-arah-b.png) | ![C](mockups/png/03-arah-c.png) |
| **Susunan** | Agen di kiri, Design di kanan, baris status di bawah | Seperti sekarang: Design dan Agent berbagi panel kanan | Panel mengambang di atas kanvas, composer di tengah bawah |
| **Watak** | Gelap hangat, garis alas, tenang | Gelap dingin, kotak penuh, paling dikenal | Membulat, ringan, lebih ramai di atas karya |
| **Melihat agen sambil mengubah nilai** | Ya | Tidak | Ya, tetapi percakapan harus dibuka terpisah |
| **Kanvas yang tidak tertutup, 1024 × 640** | 520 × 568 | 512 × 596 | 572 × 430 |
| **Kanvas yang tidak tertutup, 1440 × 900** | 864 × 828, kini 888 × 828 | 892 × 856 | 920 × 690 |
| **Biaya belajar pengguna lama** | Sedang: Agent berpindah sisi | Paling kecil | Paling besar |
| **Biaya di host Blood** | Dua panel tetap, mudah | Sama | Lebih tinggi: panel bertumpuk di atas ubin kanvas |

- **Alasannya:** inti produk ini adalah orang dan agen bekerja pada dokumen yang sama. Hanya (a) dan (c) membuat keduanya terlihat bersamaan, dan (c) menutup karya. Panel mengambang terlihat lega, tetapi hasil hitungnya justru paling sempit di jendela minimum.
- **Akibat (a):** tab Agent pindah dari kanan ke kiri, dan zoom pindah ke bawah. Nama tab, alat dan pintasan tidak berubah.
- **Dapat diubah:** gaya visual mudah, karena semua lewat token. Susunan sulit setelah E02 selesai.

### UXD-2 — Warna kanvas

**Diputuskan maintainer, 28 Desember 2026: (a) putih teduh `#EEECEA`.**

![Pembanding: kanvas putih murni](mockups/png/04-kanvas-putih.png)

*Yang tidak dipilih. Semua gambar lain memakai kanvas teduh.*

| Pilihan | Akibat |
|---|---|
| **(a) Putih teduh `#EEECEA`** | Frame putih terlihat tepinya. Silau berkurang: luminansnya 84% dari putih. Tetap jelas terang |
| (b) Putih murni `#FFFFFF`, seperti aplikasi Go | Tidak ada yang berubah. Frame putih hanya dibatasi garis tipis |

- **Berbeda dari aplikasi sekarang**, yang memakai putih murni sejak commit `74d7b0f` dan menguncinya di `app/round11_ux_grid_white_canvas_test.go`.
- UIX-30 meminta "kanvas terang". Keduanya memenuhinya. Ekspor dan golden tidak terpengaruh, karena warna kanvas bukan isi dokumen.
- Pilihan pengguna tidak ditawarkan. Satu nilai untuk semua orang membuat screenshot dan dukungan konsisten.

### UXD-14 — Pintasan baru

UIX-12 hanya mengizinkan empat pintasan editor saat mengetik. Dua tambahan di bawah harus bekerja di sana supaya berguna. `Ctrl+B`, `Ctrl+I` dan `Ctrl+U` adalah perintah teks milik field itu sendiri, bukan pintasan editor, jadi tidak menambah pengecualian.

| Pintasan | Untuk | Saat mengetik | Alasan |
|---|---|---|---|
| `Ctrl+.` | Stop | Ya | Saat mengetik brief berikutnya, tangan sudah di keyboard |
| `F6`, `Shift+F6` | Pindah daerah | Ya | Kebiasaan Windows; tanpa ini Tab melewati semua kontrol |
| `Ctrl+N`, `Ctrl+O` | Baru, buka | Tidak | Kebiasaan setiap aplikasi desktop, belum ada di aplikasi sekarang |
| `Ctrl+\`, `Ctrl+Alt+\` | Sembunyikan panel | Tidak | – |
| `PageUp`, `PageDown`, `F2` | Halaman, ganti nama | Tidak | – |
| `Ctrl+B`, `Ctrl+I`, `Ctrl+U` | Gaya rentang teks | Hanya saat menyunting teks di kanvas | UIX-38 |

- **(a) Setujui semuanya** (dipilih). UIX-12 perlu ditambah dua pengecualian; lihat [penyelarasan PRD](#penyelarasan-prd-yang-diusulkan). (b) Setujui yang tidak aktif saat mengetik saja. (c) Tanpa tambahan.
- Tidak ada yang bertabrakan dengan [daftar parity](../prd-native-blood/parity-matrix.md#daftar-pintasan). Risiko yang tersisa: `\`, `[`, `]` dan `Ctrl+Alt+G` di tata letak keyboard yang memakai AltGr. Diperiksa di TV-2.

### UXD-13 — Simpan pertama

Aplikasi sekarang menulis dokumen baru ke `Documents\Nalarupa\Untitled.nala` tanpa bertanya, lalu menampilkan jalurnya 3,5 detik.

- **(a) Buka dialog Save milik OS, sudah terisi folder dan nama itu** (dipilih). Satu Enter tetap cukup, dan pengguna tahu letak berkasnya.
- (b) Pertahankan. Lebih cepat satu ketukan, tetapi menghasilkan "Untitled-7.nala".

### UXD-15 — Kolom brief di Home

[Lihat](mockups/home.html?state=brief). Pengguna menulis brief di Home; aplikasi membuat kanvas kosong dan mengirimnya sebagai pesan pertama.

- **Ini kemampuan yang tidak ada di PRD.** Usul: kelas T, dikerjakan setelah E08, hanya tampil bila provider sudah siap.
- **(a) Ya, sebagai kelas T** (dipilih). (b) Tidak. Tanpa ini, jalannya: pilih templat, lalu tulis brief di tab Agent yang sudah terbuka. Itu tambahan satu klik.

### UXD-21 — Pintasan tab dan menggambar lewat keyboard

Dua celah yang ditemukan reviewer. Perilaku lengkapnya ada di [Pintasan](EXPERIENCE.md#pintasan).

| Pintasan | Untuk | Alasan |
|---|---|---|
| `Ctrl+1`, `Ctrl+2`, `Ctrl+3` | Tab Agent, Layers, Slides. **Aktif juga saat mengetik**, karena justru dari composer orang ingin ke Layers | Di aplikasi sekarang Layers dan Agent terlihat bersamaan. Di Kelir keduanya berbagi panel, jadi berpindah harus murah |
| Enter di kanvas, saat alat Frame, Rectangle, Ellipse atau Text aktif | Menaruh bentuk berukuran bawaan di tengah pandangan, langsung terpilih | Tanpa ini, orang yang tidak memakai pointer tidak dapat membuat bentuk apa pun (UIX-25) |

- **(a) Setujui keduanya** (dipilih). (b) Tab saja. (c) Tidak keduanya.
- `Ctrl+1` sampai `Ctrl+3` tidak dipakai di [daftar parity](../prd-native-blood/parity-matrix.md#daftar-pintasan). UIX-12 perlu ditambah tiga pengecualian.
- **Enter mengubah parity.** Hari ini Enter masuk ke anak, alat apa pun yang aktif. Itu berubah khusus saat alat gambar aktif; dengan alat Move artinya tetap.

### UXD-22 — Ukuran antarmuka

Teks terkecil 12. Host dapat memperbesar seluruh antarmuka 75% sampai 160%, tetapi tidak membaca pengaturan ukuran teks Windows. **Ada harganya:** host ikut memperbesar jendela dan ukuran minimumnya, jadi pada layar 1920 × 1080 di skala 200% pilihan 130% tidak muat.

- **(a) Tambah "Interface size" di Settings, This system: 90%, 100%, 115%, 130%, 150%** (dipilih). Aturannya ada di [Settings](EXPERIENCE.md#settings).
- (b) Tidak. Pengguna memakai skala Windows, yang membesarkan semua aplikasi sekaligus.
- **Satu kalimat usulannya saya koreksi.** Usulan menulis bahwa aplikasi membagi ukuran jendela minimum dengan skalanya. Itu bertentangan dengan "hanya pilihan yang muat yang ditawarkan", dan akan mengizinkan susunan yang lebih sempit dari 800 titik. Yang berlaku: minimum tetap 800 × 440 setelah skala, dan pilihan yang tidak muat tidak ditawarkan.
- Kemampuan ini tidak disebut PRD, jadi kelas T.

### UXD-23 — Mencari layer dan warna seleksi

Dua hal yang diminta reviewer yang menilai sebagai pemakai harian. Keduanya tidak ada di aplikasi sekarang dan tidak ada di PRD.

- **[Mencari layer](EXPERIENCE.md#mencari-layer):** satu kolom di judul Layers yang menyaring pohon menurut nama. Tanpa ini, dokumen berisi ratusan layer hanya dapat digulir.
- **[Warna seleksi](EXPERIENCE.md#warna-seleksi):** bila Fill bertuliskan "Mixed", daftarnya memuat setiap warna dengan jumlah layernya, dan mengubah satu warna hanya mengenai layer itu. UIX-15 tetap berlaku untuk nilai yang diketik di field utama.
- **(a) Ya, keduanya kelas T, setelah E02** (dipilih). (b) Salah satu. (c) Tidak.

## Penyelarasan PRD yang diusulkan

Keputusan di atas menyentuh teks PRD. **PRD belum diubah**, karena perubahannya memerlukan permintaan maintainer. Sampai itu terjadi, tabel ini adalah catatan resminya.

| Tempat di PRD | Yang perlu ditambah |
|---|---|
| [UIX-12](../prd-native-blood/requirements.md#ux-desktop-uix) | `Ctrl+.`, `F6`, dan `Ctrl+1` sampai `Ctrl+3` ikut bekerja saat bidang teks memegang fokus |
| [Daftar pintasan](../prd-native-blood/parity-matrix.md#daftar-pintasan) | Pintasan baru dari UXD-14 dan UXD-21, dan tiga yang bertanda † di [Pintasan](EXPERIENCE.md#pintasan), ditandai bukan parity. Baris Navigasi: Enter menaruh bentuk bila alat gambar aktif |
| [Perbedaan yang disengaja](../prd-native-blood/parity-matrix.md#perbedaan-yang-disengaja) | Setiap baris bertanda "Ya" di [Yang berubah dari aplikasi sekarang](coverage-and-review.md#yang-berubah-dari-aplikasi-sekarang). Yang bertanda "Menunggu Architect" menyusul setelah dijawab |
| [Katalog UIX](../prd-native-blood/requirements.md#ux-desktop-uix) | Empat requirement kelas T baru: kolom brief di Home (UXD-15), ukuran antarmuka (UXD-22), mencari layer dan warna seleksi (UXD-23) |
| [OQ-15 dan OQ-19](../prd-native-blood/prd-native-blood.md#keputusan-untuk-peran-lain) | Ditandai terjawab, dengan tautan ke dokumen ini |

## Pertanyaan dari PRD dan arsitektur

### OQ-14 — Script dan shader di luar folder dokumen

**Usulan UX, belum diputuskan: menunggu Architect.** [Mockup](mockups/editor.html?state=outside).

| Pilihan | Akibat |
|---|---|
| **(a) Salin ke dalam dokumen, atau biarkan terblokir** | Dokumen utuh saat berpindah komputer. Isi yang berjalan adalah isi yang disetujui |
| (b) Ditambah izin per berkas di komputer ini | Perubahan pada berkas asal ikut terbawa. Izin tidak ikut berpindah, dan isi berkas dapat berubah setelah diizinkan |

- **Rekomendasi: (a) saja.** SEC-10 meminta berkas di luar folder ditolak. Pilihan (b) melonggarkannya dan menambah konsep izin kedua di produk.
- **Alur:** berkas diblokir saat dibuka. Kanvas menampilkan kartu di tempat objeknya. Banner: "2 files outside this document's folder were blocked" dengan "Review". Dialog mendaftar nama, jalur dan jumlah layer. "Show the files" membuka foldernya supaya isinya dapat diperiksa dulu.
- **Setelah disalin:** objek langsung tampil, dan penyalinan adalah satu langkah undo.
- **Sebelum E14:** `.nala` 2.19 tidak dapat memuat berkas di dalamnya, jadi salinannya ditaruh di folder `scripts` di sebelah dokumen. Kalimatnya menjadi "Copy next to document".
- "Keep blocked" diingat untuk dokumen itu **di folder data aplikasi, tidak di berkas dokumen** (INV-10), dan peninjauan tetap ada di menu judul.
- **Sampai dijawab:** E07 memblokir berkas itu dan menyebutnya. Dialog salinnya tidak dibangun.

### OQ-15 — Migrasi, pemulihan, laporan dan pengembalian

**Diputuskan UX, disetujui bersama versi 1.1.0.** Yang belum terbukti: penulisan salinan (TV-10), pengembalian giliran (TV-17), dan [celah arsitektur](#celah-arsitektur-yang-memengaruhi-janji-ux).

| Bagian | Bentuk | Rincian |
|---|---|---|
| Migrasi data | Satu halaman di Home, lalu laporan di tempat yang sama. Kunci dua langkah | [Data dari versi lama](EXPERIENCE.md#data-dari-versi-lama) |
| Migrasi dokumen | Satu pertanyaan saat simpan pertama. Tidak massal | [Simpan](EXPERIENCE.md#simpan) |
| Pemulihan | Bagian di Home, dan banner di berkas yang dibuka langsung. Bukan dialog, karena bisa ada beberapa salinan | [Pemulihan](EXPERIENCE.md#pemulihan) |
| Laporan kehilangan | Satu komponen untuk simpan, ekspor, impor dan tempel | [Laporan kehilangan](EXPERIENCE.md#laporan-kehilangan) |
| Pengembalian giliran | Langsung bila tanpa konflik; dialog bila ada yang dipertahankan atau ada giliran sesudahnya. Tidak ada pilihan yang membuang edit pengguna | [Mengembalikan satu giliran](co-editing.md#mengembalikan-satu-giliran) |

### OQ-16 — Kemampuan platform yang belum ada

**Pola UX diputuskan di sini. Apakah rilis Linux boleh keluar tanpa kemampuan itu tetap milik Architect dan maintainer setelah TV-19.**

1. **Disebut di tempat dan saat dibutuhkan**, sekali per kemampuan. Tidak ada daftar permintaan maaf saat aplikasi dibuka.
2. **Selalu dengan jalan lain** yang dapat dipakai saat itu.
3. **Terdaftar** di Settings, This system: kemampuan, keadaannya, dan jalan lainnya.
4. **Disebut di catatan rilis** dan halaman unduhan OS itu.

| Kosong | Yang terjadi | Kalimat |
|---|---|---|
| Pembaca layar di Linux | Dideteksi saat aplikasi dibuka bila AT-SPI aktif. Pesan menetap | "Screen readers don't work with Nalarupa on Linux yet." dengan "What works" |
| IME di Wayland | Tidak dapat dideteksi saat mengetik. Tertulis di This system dan di bawah editor teks pertama kali | "If your input method doesn't appear, type elsewhere and paste here." |
| Dialog berkas | Pemilih berkas sederhana milik aplikasi: jalur, daftar, filter | Tanpa kalimat, karena berfungsi |
| Clipboard kaya | Teks biasa dan gambar tetap jalan | "Only the text was pasted. Layers from other apps don't come through on this system." |

### OQ-19 — Halaman, frame, slide dan deck

**Diputuskan maintainer pada 28 Desember 2026: pilihan (a).** Bagi arsitektur (a) dan (b) sama murahnya; (c) menambah data di dokumen.

| Pilihan | Akibat |
|---|---|
| **(a) Deck = frame teratas yang tampil pada halaman yang terbuka** | Sama dengan hari ini untuk dokumen lama. Konsep atau catatan dapat ditaruh di halaman lain. Menekan Present dari halaman yang salah perlu ditangani |
| (b) Semua halaman, berurutan | Deck selalu sama dari mana pun. Halaman konsep ikut tampil kecuali disembunyikan |
| (c) Pengguna menandai satu halaman sebagai deck | Paling jelas untuk dokumen besar. Konsep dan pengaturan baru, dan data baru di dokumen |

- **Dipilih: (a)**, sejalan dengan usulan PM. Kelemahannya ditutup dengan selalu menyebut nama halaman dan jumlah slide, dan menawarkan halaman yang punya slide bila halaman ini kosong. Lihat [Deck](EXPERIENCE.md#deck).
- **Jalan ke (c):** bila pengguna ternyata sering salah halaman, tanda "deck" dapat ditambahkan tanpa mengubah (a).

### OQ-26 — Pembanding letak huruf

**UX menetapkan cara menampilkannya. Menerima atau menolak tetap milik maintainer.** Menunggu acuan teks E04.

![Pembanding, dengan data rekaan](mockups/png/16-pembanding-teks.png)

- **Bentuk:** satu berkas HTML yang dibuat program di `tools/`, dibuka di browser, tanpa jaringan. Bukan bagian aplikasi.
- **Dikelompokkan menurut sebab**, karena [empat sebab](../arch-spine-native-blood/graphics-and-type.md#tipografi) sudah diketahui, dan Anda dapat menerima satu sebab sekaligus. Di dalamnya diurutkan dari pergeseran terbesar.
- **Tiga cara melihat:** berdampingan; bertumpuk, lama merah dan baru biru; bergantian di tempat yang sama dengan Spasi. Yang terakhir paling mudah menunjukkan pergeseran kecil.
- **Setiap contoh menyebut:** pergeseran terbesar dalam piksel, apakah kotak berubah, apakah baris berubah, font, dan commit acuannya. Perubahan baris diberi tanda, karena itu yang terlihat oleh pengguna.
- **Jawaban** disimpan sebagai catatan bukti: diterima, ditolak dengan alasan, atau tunda.
- Angka di mockup rekaan. **Belum ada acuan yang direkam, jadi belum ada perbedaan yang diterima atau ditolak.**

## Yang diputuskan UX

Berada dalam kewenangan UX, dan berlaku sejak sistem ini disetujui. **Yang bertanda ‡ belum mengikat sepenuhnya**: rancangannya disetujui, tetapi bergantung pada permintaan yang belum dijawab Architect. Sampai dijawab, yang dibangun adalah [cadangannya](#handoff-untuk-winston).

| ID | Keputusan | Alasan | Berbeda dari aplikasi sekarang |
|---|---|---|---|
| UXD-3 | **Baris status** sebagai satu-satunya tempat untuk yang sedang berlangsung | Stop, edit yang menunggu dan tugas tetap terlihat dari panel mana pun | Baru |
| UXD-4 | **Nila milik pengguna**, enam warna milik agen, selalu dengan nama | Warna agen sekarang dapat sama dengan warna seleksi | 12 warna acak menjadi 6 berurutan |
| UXD-5 | **Putus-putus berarti belum di dokumen**, utuh berarti sudah | Satu aturan bentuk untuk pratinjau agen dan edit yang menunggu | Cahaya, sinar dan jejak dihapus |
| UXD-6 | **Edit yang menunggu terlihat setelah 0,4 detik** | Kebanyakan langkah lebih pendek, dan kedipan mengganggu | Baru |
| UXD-7 ‡19 | **Satu kartu hasil per giliran** | Pengguna tahu nasib pekerjaannya tanpa membaca percakapan | Hari ini hanya "stopped after 34s" |
| UXD-8 | **Memilih objek tidak mengganti tab** | Panel yang berpindah sendiri memutus pekerjaan | `app/app_state.go:393` memindah tab bila chat kosong, dan `ui_test.go:99` menguncinya |
| UXD-10 | **Menu konteks penuh** | Isinya hari ini satu baris | Diperluas |
| UXD-11 | **Daftar halaman** di atas Layers dan di baris status | Halaman harus terjangkau dari tab mana pun | Baru (UIX-37) |
| UXD-12 | **Lingkup gaya selalu tertulis** di Inspector | Tanpa itu pengguna tidak tahu apakah ia mengubah kata atau seluruh teks | Baru (UIX-38) |
| UXD-16 | **Font sistem** untuk antarmuka | Tajam, mencakup banyak aksara, tanpa berkas tambahan (AD-34) | Sama |
| UXD-17 ‡21 | **Pesan antrean kembali sebagai draf** setelah Stop | Tulisan pengguna tidak boleh hilang | Hari ini dibuang dengan "Queued message discarded." |
| UXD-18 | **Setelan giliran dalam satu popover** yang meringkas pilihannya | Composer sekarang memuat enam baris kontrol di lebar 280 | Disederhanakan |
| UXD-19 | **Tiga perbaikan gestur dan fokus**: batas klik saat menggambar 4 piksel layar; panah di daftar tidak menggeser objek; melepas ke kanvas kosong punya tanda sasaran | Hari ini 3 unit dokumen, sehingga pada zoom 25% getaran kecil membuat bentuk mungil | Ya. Menyentuh perilaku kelas P, jadi rekaman gestur E02 mencatatnya sebagai perbedaan yang disengaja |
| UXD-20 | **Reduced motion mematikan pudar juga** | Bunyi UIX-28: "menghentikan animasi" | Sama |
| UXD-24 ‡11 | **Yang keluar sama dengan yang terlihat**: ekspor, presentasi dan salin memuat edit yang masih menunggu, tanpa menunda | Harga yang sudah dikoreksi di field tidak boleh keluar dengan nilai lama | Hari ini ekspor memakai dokumen saat itu |
| UXD-25 | **Tempat tetap** untuk Stop, alat dan identitas dokumen | Di versi 1.0.0 alat bergeser 104 piksel dan Stop 142 piksel menurut panjang teks | Alat sudah tetap di aplikasi sekarang; Stop baru |
| UXD-26 | **Satu Stop saja**, dan daftar agen hanya bila lebih dari satu | Dua Stop dan empat penyebutan untuk satu agen memakan 51 dari 568 piksel di jendela minimum | Hari ini Stop ada di kepala panel dan composer |
| UXD-27 | **Home tanpa bilah sisi**: templat di satu garis alas, lalu delapan dokumen terbaru | Kedelapannya terlihat tanpa menggulir di 1024 × 640; dulu enam | Ya, disusun ulang |
| UXD-28 | **Panel menutup karena lebar, bukan tinggi** | Laptop 1366 × 768 pada 125% kehilangan Inspector tanpa mendapat tinggi tambahan | Hari ini tidak ada aturannya |

Nomor UXD-9 tidak dipakai; keputusannya memakai OQ-19.

## Batas host

Dibaca dari Blood v0.0.25 oleh Architect, dan sebagian saya periksa ulang di `pkg/ui`. Tidak ada yang dijalankan. "Menahan" berarti requirement kelas P atau B di Windows yang tidak dapat lulus tanpanya; baris itu ditaruh paling atas.

**Yang pasti menahan rilis Windows:** teks yang disunting terbaca pembaca layar, Tab ke kontrol yang tergulung, nama untuk kanvas dan dialog, jatuhkan berkas, clipboard kaya, reduced motion dari OS, editor teks dengan IME, dan format pada dialog Save.

| Pengalaman ideal | Yang dipakai sementara | Yang terlihat pengguna | Bukti | Dampak rilis |
|---|---|---|---|---|
| Composer dan teks di kanvas dapat dibaca per huruf dan per baris | Baris yang disunting diumumkan | Pembaca layar tidak dapat menelusuri teks yang sedang ditulis | TV-2; host menandai setiap field hanya-baca dan tidak punya pola teks | **Menahan (P)**: UIX-27, TXT-16 |
| Tab mencapai kontrol yang tergulung keluar | Aplikasi mengatur urutan Tab dan menggulir lebih dulu | Tidak ada bedanya bila berhasil | TV-2; host hanya mendaftar kontrol yang terlihat (`routing/projection.blood`) | Menahan (P): UIX-25 |
| Nama untuk kanvas, dialog dan kelompok | Diumumkan saat berubah | Tidak dapat ditanyakan ulang lewat pembaca layar | TV-2 | Menahan bersama baris pertama |
| Jatuhkan berkas ke kanvas | Tempel, dan "Insert image…" di menu konteks | Menjatuhkan tidak melakukan apa pun | FMT-18; kemampuan `FileDrop` masih dicadangkan di host | Menahan (B) |
| Clipboard HTML dan data khusus | Tidak ada jalan lain | Layer dari aplikasi lain tidak dapat ditempel | EDT-34, FMT-14 | Menahan (P) |
| Reduced motion dibaca dari OS | Pilihan di Settings | Harus dinyalakan sendiri | UIX-28 | Menahan (P); fungsinya ada tanpa binding |
| Editor teks banyak baris dengan IME | Mesin edit milik sendiri | – | TXT-16, TV-2 | Menahan (P) |
| Dialog Save dengan pilihan format | Dialog OS, lalu format dari ekstensi | Mengganti ekstensi mengganti format | UIX-36, TV-2. Host tidak mengembalikan filter yang dipilih | Menahan (B) sampai dialog mengembalikan format yang dipilih; dua dari tiga format berakhiran `.nala`, jadi ekstensi saja tidak cukup |
| "Terpilih", "terbuka" dan nilai baris terdengar di pembaca layar | Ditulis di [nama](EXPERIENCE.md#peran-dan-padanannya) | Nama yang lebih panjang | TV-2; `win/uia_win.c` hanya menyampaikan tekan, nilai field dan sakelar | Menahan bila uji nyata tidak dapat mengoperasikan kontrol inti (UIX-27) |
| Peran Tab, Tree, Menu, Slider, Progress | [Padanan dan keterangan di nama](EXPERIENCE.md#peran-dan-padanannya) | Pembaca layar menyebut "radio button" untuk tab | TV-2 | Menahan bila uji nyata tidak dapat mengoperasikan kontrol inti (UIX-27, CUT-11) |
| Pinch di trackpad | `Ctrl`+roda. Banyak trackpad Windows mengirim pinch sebagai itu; belum diperiksa | Mungkin tidak ada bedanya | TV-2 | Menahan bagian gestur UIX-8 bila tidak terkirim |
| Tombol Menu di keyboard | `Shift+F10` | Tombolnya tidak melakukan apa pun | TV-2; tidak dipetakan di host Windows | Tidak menahan |
| Ukuran teks dan tema kontras dari Windows | Skala Windows, yang membesarkan semua aplikasi. [Interface size](#uxd-22--ukuran-antarmuka) menyusul sebagai kelas T | Teks saja tidak dapat dibesarkan; tema kontras tidak diikuti | Host tidak membaca ukuran teks. Tema kontras dibaca di C tetapi belum punya binding | Tidak menahan; disebut di This system |
| Kursor silang, genggam, diagonal | Panah dan tangan, ditambah penanda di kanvas | Alat gambar kurang jelas dari kursor | TV-2 | Tidak menahan; perlu disebut di laporan parity |
| Warna dan tebal cincin fokus | Baris dan field: garis tepi nila sendiri di sisi dalam. Tombol: cincin bawaan host | Cincin nila di daftar dan field, putih di tombol | TV-2; garis tepinya juga menyala saat ditekan | Tidak menahan |
| Cincin fokus kanvas di atas latar terang | Digambar aplikasi di sisi dalam kanvas | Tidak ada bedanya | – | Tidak menahan |
| Digit selebar sama dan letter spacing di UI | Tidak memakai letter spacing; digit bawaan Segoe UI | Angka mungkin bergeser sedikit saat berubah | TV-2 | Tidak menahan |
| Notifikasi OS saat agen selesai | Judul jendela | Harus melihat ke taskbar | – | Tidak diminta PRD |
| Logoff menunggu penyimpanan | Salinan pemulihan | Ditawari salinan saat masuk lagi | UIX-4 | Tidak menahan |
| Pembaca layar, IME, dialog di Linux | [Pola OQ-16](#oq-16--kemampuan-platform-yang-belum-ada) | Disebut di tempatnya | TV-19 | Tidak menahan Windows. Menahan rilis Linux |

Tidak ada requirement yang dihapus atau diturunkan kelasnya di dokumen ini.

## Celah arsitektur yang memengaruhi janji UX

PR #662 menerima 31 temuan peninjau yang belum dijawab. Sembilan di antaranya dapat melanggar janji sistem ini, jadi saya mencatatnya di sini tanpa mengubah arsitektur. Saya tidak memeriksa kebenaran teknisnya; itu bagian Winston.

| # | Janji di sini | Yang dapat melanggarnya | Dijawab sebelum |
|---|---|---|---|
| 1 | "Saved" berarti tersimpan | Penanda kotor memakai nomor posisi riwayat. Simpan, undo, lalu edit baru memberi nomor yang sama, sehingga dokumen tampak bersih padahal belum disimpan | E02 (DOC-12) |
| 2 | Menutup dengan "Save" menyimpan semuanya | Langkah agen dapat masuk setelah snapshot simpan diambil | E07 |
| 3 | Pengembalian mengembalikan nilai Anda | Mengembalikan dua giliran berurutan dapat memunculkan lagi nilai dari giliran yang sudah dikembalikan | E08 |
| 4 | Salinan pemulihan memuat gambar | Penyalinan aset tertanam berjalan di latar belakang setelah edit pertama | E03 |
| 5 | Stop selalu bekerja | Mesin agen tidak punya jalan Stop dari keadaan "Menyiapkan" | E08 |
| 6 | Tidak ada kegagalan tanpa pesan (APP-8) | Kanal hasil perintah yang penuh diringkas, sehingga perintah mana yang gagal dapat hilang | E02 |
| 7 | Gaya campuran yang hilang selalu disebut | AD-9 hanya melaporkan penggantian isi, bukan perubahan gaya lewat API lama | E14 |
| 8 | "Save a copy…" dari berkas hanya-baca | Tidak ditulis apa yang terjadi pada fitur wajib yang tidak dikenal | E03 |
| 9 | Aplikasi tetap terbuka saat berkas atau font rusak (INV-15) | Pembaca dokumen, font dan layout berada di proses utama. Maintainer menerima sisa risikonya di OQ-21, tetapi CUT-4 tetap meminta semua invariant lulus. **Kontradiksi ini perlu diputuskan maintainer** | Cutover |

Baris 2 ditutup oleh urutan di [Menutup](EXPERIENCE.md#menutup): agen berhenti lebih dulu, baru berkas ditulis.

**Baris 1 adalah syarat rilis, bukan sekadar label yang salah.** Dokumen yang keliru dianggap bersih juga tidak mendapat salinan pemulihan dan tidak ditanya saat ditutup. Ketiga jaring pengaman bergantung pada penanda yang sama, jadi edit itu hilang tanpa jejak. E03 tidak boleh menampilkan "Saved" sebelum celah ini ditutup dan diuji dengan urutan: simpan, undo, edit baru, tutup.

**Baris 3 adalah syarat rilis untuk pengembalian giliran** (AGT-39): kembalikan dua giliran berurutan, lalu periksa setiap nilai. Sampai lulus, hanya satu giliran yang dapat dikembalikan, dan tombol lainnya mati dengan alasan "Undo the other revert first".

## Bagian terlemah

1. **Belum ada pengguna yang mencobanya.** Versi ini sudah dikritik beberapa reviewer yang tidak ikut merancang, tetapi mereka agen, bukan orang. Cara termurah mengujinya: lima orang mencoba mockup sebelum E02.
2. **Layers dan Agent tidak terlihat bersamaan.** Di aplikasi sekarang keduanya terlihat. Itu harga dari menaruh Agent di sebelah Design. Pintasan tab (UXD-21) meringankannya, tidak menghapusnya.
3. **Pembaca layar di Windows.** Teks yang sedang ditulis tidak terbaca di host 0.0.25. Tidak ada jalan lain dari sisi rancangan; hulu perlu menambahkannya.
4. **Ambang 0,4, 5 dan 20 detik adalah dugaan.** Belum ada yang tahu berapa lama skrip di Blood berjalan. Bila kebanyakan lebih dari sedetik, tanda menunggu akan sering tampil dan perlu diredam.
5. **Klien luar.** Halaman kerjanya mengikuti pengguna, dan Stop tidak mencegahnya memulai lagi. Rancangan hanya dapat mengatakannya dengan jujur.
6. **Enam agen di satu frame kecil** tetap padat, walau labelnya tinggal nama.
7. **Inspector pada tinggi 640** masih menggulir untuk Effects dan Export.

## Handoff untuk Winston

**Permintaan pada kontrak**, tanpa mengubah AD, **semuanya belum dijawab**. Nomornya dirujuk dari dokumen lain sebagai ‡1 sampai ‡26. Setiap baris punya cadangan bila ditolak, kecuali yang melindungi data.

| # | Permintaan | Kontrak | Cadangan | Dijawab sebelum |
|---|---|---|---|---|
| 1 | **Penanda kotor yang benar** setelah simpan, undo, edit baru | [Status kotor](../arch-spine-native-blood/document-and-format.md#pemilik-state) | Tidak ada; syarat rilis | E02 |
| 2 | Asal dan label langkah undo dan redo berikutnya | CT-2 | "Undo" tanpa nama | E02 |
| 3 | Alasan terstruktur untuk setiap perintah yang gagal: perintah, objek, sebab | CT-2 | Teks saja | E02 |
| 4 | `Ctrl+.`, `Shift`+`Ctrl+.`, `F6`, dan `Ctrl+1` sampai `Ctrl+3` ikut diteruskan saat bidang teks memegang fokus | [Arsitektur UI](../arch-spine-native-blood/security-and-platform.md#arsitektur-ui), aturan empat pintasan | Tidak ada; disetujui maintainer di UXD-14 dan UXD-21 | E02 |
| 5 | Membuka berkas memberi tahu setiap salinan pemulihannya yang belum disimpan atau dibuang | AD-14 | Tidak ada; ini perlindungan data | E03 |
| 6 | Salinan pemulihan bertahan sampai hasil pemulihannya disimpan atau dibuang | [Penutupan](../arch-spine-native-blood/runtime-and-editor.md#penutupan-aplikasi), langkah 8 | Tidak ada; ini perlindungan data | E03 |
| 7 | Rentang teks, dan gaya untuk ketikan berikutnya, bertahan setelah fokus pindah dan draf menjadi transaksi | CT-10 | UI menyimpan keduanya dan memintanya lagi | E04 |
| 8 | Daftar edit tertahan: objek, perubahan, dan perintah untuk membuang satu | CT-2 | Hanya jumlah; bayangan digambar UI dari gestur sendiri | E07 |
| 9 | Undo yang terikat pada satu langkah | CT-2 | Undo mati selama skrip berjalan | E07 |
| 10 | Kotak teks baru dapat diketik sebelum nodenya ada | CT-2, CT-10 | Alat Text mati selama skrip berjalan | E07 |
| 11 | Ekspor, presentasi dan salin atas salinan yang memuat edit tertahan, dengan cara yang sudah dipakai salinan pemulihan | CT-2, AD-7 | Ekspor dan presentasi menunggu langkah agen selesai, seperti Save. Copy langsung dan menyebut "Copied without 2 waiting edits" | E07 untuk salin, E12 untuk ekspor, E13 untuk presentasi |
| 12 | Draf teks tanpa layer menjadi layer baru saat simpan, tutup atau pindah halaman | CT-10 | Save dan menutup bertanya dulu | E07 |
| 13 | Undo menarik edit tertahan terakhir, dan Redo mengembalikannya | CT-2 | Undo atas edit tertahan mati, dan membuangnya lewat daftar meminta konfirmasi | E07 |
| 14 | Simpan saat menutup mengambil keadaan setelah scope chat berhenti | [Penutupan](../arch-spine-native-blood/runtime-and-editor.md#penutupan-aplikasi) | Dialog kedua bila ada perubahan baru | E07 |
| 15 | Antrean mengingat halaman pesan pertamanya, karena semuanya digabung menjadi satu giliran | CT-13, AD-8 | Chip menyebut halaman saat gilirannya mulai | E08 |
| 16 | Halaman antrean dapat dipilih pengguna | CT-13 | Chip hanya menampilkan | E08 |
| 17 | Bingkai "Removing" dan uji titik terhadap pratinjau | CT-9 | Penghapusan baru terlihat setelah disimpan | E08 |
| 18 | Cakupan izin per perintah persis | CT-13 | Cakupan tersempit adalah chat | E08 |
| 19 | Kueri objek yang disentuh satu giliran: ditambah, diubah, dihapus, per halaman, dengan penulis terakhir, serta nilai lama dan baru | CT-14 | "Show changes" hanya menampilkan jumlah | E08 |
| 20 | Kotak pratinjau per aliran | CT-9 | Satu kotak untuk semua | E08 |
| 21 | Pesan antrean kembali ke draf saat Stop | CT-13 | Tetap di percakapan sebagai "Not sent" yang dapat disalin | E08 |
| 22 | **Pengembalian yang benar** setelah dua giliran dikembalikan berurutan | CT-14, AD-24 | Hanya satu giliran dapat dikembalikan; syarat rilis | E08 |
| 23 | Halaman kerja klien MCP yang tetap selama ia bekerja | [Halaman kerja](../arch-spine-native-blood/document-and-format.md#arti-api-lama) | Pesan saat pengguna berpindah halaman | E10 |
| 24 | Nama klien MCP dikaitkan ke panggilan berikutnya | CT-15 | Semua bernama "Connected app" | E10 |
| 25 | Slide yang tampil tidak berubah selama agen menyunting | CT-9 | Slide berubah setelah setiap langkah | E13 |
| 26 | Status "tersimpan sebagian" setelah menulis format yang tidak memuat semuanya | CT-2 | Dianggap kotor biasa | E14 |

**Yang perlu diperiksa di TV-2:** arti `MotionPref.Instant`, digit Segoe UI, tombol dengan AltGr, `Ctrl+.` di tata letak yang menaruh titik di Shift dan di IME yang memakainya, `Ctrl+1` sampai `Ctrl+3` di tata letak yang menaruh angka di Shift, pinch, cincin fokus, Tab ke kontrol yang tergulung, composer dengan pembaca layar, dan apakah semua bentuk di [DESIGN.md](DESIGN.md#mewujudkan-di-host-blood) dapat digambar.

**Waktunya** adalah epic pertama yang membutuhkannya. Lebih murah menjawab semua baris CT-2 saat kontraknya ditulis di E02, dan CT-10 di E04. OQ-14 dijawab sebelum E07.

**Bersama Anda:** OQ-14. UX merekomendasikan salin saja; arsitektur mengusulkan salin sebagai pilihan utama dan menyebut izin per berkas tetap mungkin.

## Handoff untuk Sofia

- **Belum siap dipecah.** Sistem ini sudah disetujui dan final, tetapi E01 masih menunggu TV, CI dan Epic Technical Design ([kesiapan E01](../arch-spine-native-blood/open-decisions-and-handoff.md#kesiapan-e01)). Tidak ada ticket yang dibuat pada tahap ini.
- **Bekal setiap Epic UX:** [DESIGN.md](DESIGN.md) dan [EXPERIENCE.md](EXPERIENCE.md) diwariskan baca saja. Tambahkan [co-editing.md](co-editing.md) untuk E07 sampai E13 dan E18. [Yang tersisa per epic](EXPERIENCE.md#left-to-epic-ux) sudah didaftar.
- **Komponen bersama perlu pemilik lebih awal daripada pemakainya:**

| Bagian | Pemilik yang diusulkan | Dipakai oleh |
|---|---|---|
| Token, tombol, field, tab, baris, menu, tooltip, pembungkus bernama | E01, dilengkapi E02 | Semua |
| Baris status dan daftar tugas | E01 untuk zoom, E03 untuk tugas | E07, E08, E12, E15 |
| Pesan, banner, dialog, status simpan | E03 | Semua |
| Menu konteks | E02 untuk isi dasar, E08 menambah aksi agen (UIX-21) | E06, E13, E14 |
| Laporan kehilangan, daftar masalah dokumen | E03, dilengkapi E14 | E06, E12, E15, E17 |
| Stop, edit yang menunggu | E07 (SCR-11) | E08, E10 |
| Bilah, tanda pratinjau, kartu hasil, kartu izin | E08 | E09, E10, E13 |
| Daftar halaman | E14, tempatnya disiapkan E02 | E13 |

- **Jangan dipecah menjadi story:** dialog salin OQ-14 (menunggu Architect), dan baris kelas T sebelum cutover, termasuk UXD-15, UXD-22 dan UXD-23. UXD-21 bukan kelas T: ia ikut E02, karena UIX-25 bergantung padanya.
- **Syarat rilis yang dibawa sebagai Constraint:** "Saved" (E03), pengembalian dua giliran (E08), dan delapan [batas host yang menahan](#batas-host). Rincian dua yang pertama di [celah arsitektur](#celah-arsitektur-yang-memengaruhi-janji-ux).
- **Penyelarasan PRD** ([daftarnya](#penyelarasan-prd-yang-diusulkan)) sebaiknya selesai sebelum E02 dipecah, karena story mengutip teks PRD.
- **Constraint untuk semua epic** ada di satu daftar: [Berlaku di semua epic](EXPERIENCE.md#dilarang-di-semua-epic). UXD-24 ("yang keluar sama dengan yang terlihat") baru masuk setelah Architect menjawab.
- Pengaturan `design_system` BMad yang hari ini menunjuk `app/theme.go` sebaiknya diarahkan ke [DESIGN.md](DESIGN.md), supaya agen berikutnya tidak memakai token lama.
- **Uji pengguna kecil** atas UXD-1 sebaiknya dijadwalkan sebelum E02, karena susunan sulit diubah sesudahnya.
