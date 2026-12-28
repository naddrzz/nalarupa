---
title: "Kelir: keputusan UX dan handoff"
parent_doc: ux-system-native-blood.md
status: final
approval: "disetujui maintainer, 28 Desember 2026"
created: "2026-12-28"
updated: "2026-12-28"
---

# Kelir: keputusan UX dan handoff

## Table of Contents

- [Keputusan maintainer](#keputusan-maintainer)
- [Penyelarasan PRD yang diusulkan](#penyelarasan-prd-yang-diusulkan)
- [Pertanyaan dari PRD dan arsitektur](#pertanyaan-dari-prd-dan-arsitektur)
- [Yang diputuskan UX](#yang-diputuskan-ux)
- [Batas host](#batas-host)
- [Celah arsitektur yang memengaruhi janji UX](#celah-arsitektur-yang-memengaruhi-janji-ux)
- [Bagian terlemah](#bagian-terlemah)
- [Handoff untuk Winston](#handoff-untuk-winston)
- [Handoff untuk Sofia](#handoff-untuk-sofia)

## Keputusan maintainer

Maintainer menyetujui sistem ini dan memilih (a) pada keenam pertanyaan pada 28 Desember 2026. Persetujuan ini mencakup rancangan, bukan bukti teknisnya: baris yang menyebut TV tetap menunggu hasil TV.

| ID | Yang diputuskan | Pilihan | Mulai berlaku |
|---|---|---|---|
| [UXD-1](#uxd-1--arah-ruang-kerja) | Arah ruang kerja dan gaya visual | **(a) Kelir** | E01 |
| [UXD-2](#uxd-2--warna-kanvas) | Kanvas putih atau putih teduh | **(a) Teduh, `#EEECEA`** | E01 |
| [OQ-19](#oq-19--halaman-frame-slide-dan-deck) | Frame mana yang menjadi slide | **(a) Halaman yang terbuka** | E13 |
| [UXD-14](#uxd-14--pintasan-baru) | Pintasan baru, dua di antaranya aktif saat mengetik | **(a) Semuanya** | E02, E08, E14 |
| [UXD-13](#uxd-13--simpan-pertama) | Simpan pertama membuka dialog | **(a) Dialog** | E03 |
| [UXD-15](#uxd-15--kolom-brief-di-home) | Kolom brief di Home | **(a) Ya, kelas T** | Setelah E08, tidak menahan cutover |

### UXD-1 — Arah ruang kerja

Ketiganya digambar dengan isi, keadaan dan ukuran yang sama. Buka [A](mockups/editor.html?state=live), [B](mockups/directions.html?dir=b), [C](mockups/directions.html?dir=c).

| | **(a) Kelir** | (b) Meja | (c) Lepas |
|---|---|---|---|
| | ![A](mockups/png/01-arah-a.png) | ![B](mockups/png/02-arah-b.png) | ![C](mockups/png/03-arah-c.png) |
| **Susunan** | Agen di kiri, Design di kanan, baris status di bawah | Seperti sekarang: Design dan Agent berbagi panel kanan | Panel mengambang di atas kanvas, composer di tengah bawah |
| **Watak** | Gelap hangat, garis alas, tenang | Gelap dingin, kotak penuh, paling dikenal | Membulat, ringan, lebih ramai di atas karya |
| **Melihat agen sambil mengubah nilai** | Ya | Tidak | Ya, tetapi percakapan harus dibuka terpisah |
| **Kanvas yang tidak tertutup, 1024 × 640** | 520 × 568 | 512 × 596 | 572 × 430 |
| **Kanvas yang tidak tertutup, 1440 × 900** | 864 × 828 | 892 × 856 | 920 × 690 |
| **Biaya belajar pengguna lama** | Sedang: Agent berpindah sisi | Paling kecil | Paling besar |
| **Biaya di host Blood** | Dua panel tetap, mudah | Sama | Lebih tinggi: panel bertumpuk di atas ubin kanvas |

- **Rekomendasi: (a).** Inti produk ini adalah orang dan agen bekerja pada dokumen yang sama. Hanya (a) dan (c) membuat keduanya terlihat bersamaan, dan (c) menutup karya. Panel mengambang terlihat lega, tetapi hasil hitungnya justru paling sempit di jendela minimum.
- **Akibat (a):** tab Agent pindah dari kanan ke kiri, dan zoom pindah ke bawah. Nama tab, alat dan pintasan tidak berubah.
- **Dapat diubah:** gaya visual mudah, karena semua lewat token. Susunan sulit setelah E02 selesai.
- Boleh dicampur, misalnya susunan (a) dengan warna (b). Sebutkan bila Anda menginginkannya.

### UXD-2 — Warna kanvas

![Pembanding: kanvas putih murni](mockups/png/04-kanvas-putih.png)

*Yang tidak dipilih. Semua gambar lain memakai kanvas teduh.*

| Pilihan | Akibat |
|---|---|
| **(a) Putih teduh `#EEECEA`** | Frame putih terlihat tepinya. Silau berkurang: luminansnya 84% dari putih. Tetap jelas terang |
| (b) Putih murni `#FFFFFF`, seperti aplikasi Go | Tidak ada yang berubah. Frame putih hanya dibatasi garis tipis |

- **Yang perlu Anda tahu:** aplikasi sekarang memakai putih murni sejak commit `74d7b0f`, dan `app/round11_ux_grid_white_canvas_test.go` menguncinya. Saya membacanya sebagai pilihan sengaja, jadi saya tidak mengubahnya sendiri.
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

## Penyelarasan PRD yang diusulkan

Keputusan di atas menyentuh teks PRD. **PRD belum diubah**, karena perubahannya memerlukan permintaan maintainer. Sampai itu terjadi, tabel ini adalah catatan resminya.

| Tempat di PRD | Yang perlu ditambah |
|---|---|
| [UIX-12](../prd-native-blood/requirements.md#ux-desktop-uix) | `Ctrl+.` dan `F6` ikut bekerja saat bidang teks memegang fokus |
| [Daftar pintasan](../prd-native-blood/parity-matrix.md#daftar-pintasan) | Pintasan baru dari UXD-14, ditandai bukan parity |
| [Perbedaan yang disengaja](../prd-native-blood/parity-matrix.md#perbedaan-yang-disengaja) | Kanvas teduh; dialog pada simpan pertama; Agent di kiri; memilih objek tidak mengganti tab; pesan antrean kembali sebagai draf; tiga perbaikan gestur (UXD-19) |
| [Katalog UIX](../prd-native-blood/requirements.md#ux-desktop-uix) | Satu requirement kelas T baru untuk kolom brief di Home (UXD-15) |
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
- "Keep blocked" diingat untuk dokumen itu, dan peninjauan tetap ada di menu judul.

### OQ-15 — Migrasi, pemulihan, laporan dan pengembalian

**Diputuskan UX.**

| Bagian | Bentuk | Rincian |
|---|---|---|
| Migrasi data | Satu halaman di Home, lalu laporan di tempat yang sama. Kunci dua langkah | [Data dari versi lama](EXPERIENCE.md#data-dari-versi-lama) |
| Migrasi dokumen | Satu pertanyaan saat simpan pertama. Tidak massal | [Simpan](EXPERIENCE.md#simpan) |
| Pemulihan | Bagian di Home, bukan dialog, karena bisa ada beberapa salinan | [Pemulihan](EXPERIENCE.md#pemulihan) |
| Laporan kehilangan | Satu komponen untuk simpan, ekspor, impor dan tempel | [Laporan kehilangan](EXPERIENCE.md#laporan-kehilangan) |
| Pengembalian giliran | Langsung bila tanpa konflik; dialog bila ada yang dipertahankan. Tidak ada pilihan yang membuang edit pengguna | [Mengembalikan satu giliran](co-editing.md#mengembalikan-satu-giliran) |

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

**Diputuskan maintainer pada 28 Desember 2026: pilihan (a).** Ketiganya sama murahnya bagi arsitektur.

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
- Angka di mockup rekaan. Belum ada acuan yang direkam.

## Yang diputuskan UX

Berada dalam kewenangan UX, dan berlaku sejak sistem ini disetujui.

| ID | Keputusan | Alasan | Berbeda dari aplikasi sekarang |
|---|---|---|---|
| UXD-3 | **Baris status** sebagai satu-satunya tempat untuk yang sedang berlangsung | Stop, edit yang menunggu dan tugas tetap terlihat dari panel mana pun | Baru |
| UXD-4 | **Nila milik pengguna**, enam warna milik agen, selalu dengan nama | Warna agen sekarang dapat sama dengan warna seleksi | 12 warna acak menjadi 6 berurutan |
| UXD-5 | **Putus-putus berarti belum di dokumen**, utuh berarti sudah | Satu aturan bentuk untuk pratinjau agen dan edit yang menunggu | Cahaya, sinar dan jejak dihapus |
| UXD-6 | **Edit yang menunggu terlihat setelah 0,4 detik** | Kebanyakan langkah lebih pendek, dan kedipan mengganggu | Baru |
| UXD-7 | **Satu kartu hasil per giliran** | Pengguna tahu nasib pekerjaannya tanpa membaca percakapan | Hari ini hanya "stopped after 34s" |
| UXD-8 | **Memilih objek tidak mengganti tab** | Panel yang berpindah sendiri memutus pekerjaan | `app/app_state.go:393` memindah tab bila chat kosong, dan `ui_test.go:99` menguncinya |
| UXD-10 | **Menu konteks penuh** | Isinya hari ini satu baris | Diperluas |
| UXD-11 | **Daftar halaman** di atas Layers dan di baris status | Halaman harus terjangkau dari tab mana pun | Baru (UIX-37) |
| UXD-12 | **Lingkup gaya selalu tertulis** di Inspector | Tanpa itu pengguna tidak tahu apakah ia mengubah kata atau seluruh teks | Baru (UIX-38) |
| UXD-16 | **Font sistem** untuk antarmuka | Tajam, mencakup banyak aksara, tanpa berkas tambahan (AD-34) | Sama |
| UXD-17 | **Pesan antrean kembali sebagai draf** setelah Stop | Tulisan pengguna tidak boleh hilang | Hari ini dibuang dengan "Queued message discarded." |
| UXD-19 | **Tiga perbaikan gestur dan fokus**: batas klik saat menggambar 4 piksel layar; panah di daftar tidak menggeser objek; melepas ke kanvas kosong punya tanda sasaran | Hari ini 3 unit dokumen, sehingga pada zoom 25% getaran kecil membuat bentuk mungil | Ya. Menyentuh perilaku kelas P, jadi rekaman gestur E02 mencatatnya sebagai perbedaan yang disengaja |
| UXD-18 | **Setelan giliran dalam satu popover** yang meringkas pilihannya | Composer sekarang memuat enam baris kontrol di lebar 280 | Disederhanakan |
| UXD-20 | **Reduced motion mematikan pudar juga** | Bunyi UIX-28: "menghentikan animasi" | Sama |

Nomor UXD-9 tidak dipakai; keputusannya memakai OQ-19.

## Batas host

Dibaca dari Blood v0.0.25 oleh Architect, dan sebagian saya periksa ulang di `pkg/ui`. Tidak ada yang dijalankan. "Menahan" berarti requirement kelas P atau B di Windows yang tidak dapat lulus tanpanya.

| Pengalaman ideal | Yang dipakai sementara | Yang terlihat pengguna | Bukti | Dampak rilis |
|---|---|---|---|---|
| Peran Tab, Tree, Menu, Slider, Progress | [Padanan dan keterangan di nama](EXPERIENCE.md#peran-dan-padanannya) | Pembaca layar menyebut "radio button" untuk tab | TV-2 | Menahan bila uji nyata tidak dapat mengoperasikan kontrol inti (UIX-27, CUT-11) |
| Kursor silang, genggam, diagonal | Panah dan tangan, ditambah penanda di kanvas | Alat gambar kurang jelas dari kursor | TV-2 | Tidak menahan; perlu disebut di laporan parity |
| Pinch di trackpad | `Ctrl`+roda. Banyak trackpad Windows mengirim pinch sebagai itu; belum diperiksa | Mungkin tidak ada bedanya | TV-2 | Menahan bagian gestur UIX-8 bila tidak terkirim |
| Jatuhkan berkas ke kanvas | Tempel, dan "Insert image…" di menu konteks | Menjatuhkan tidak melakukan apa pun | FMT-18; kemampuan `FileDrop` masih dicadangkan di host | Menahan (B) |
| Clipboard HTML dan data khusus | Tidak ada jalan lain | Layer dari aplikasi lain tidak dapat ditempel | EDT-34, FMT-14 | Menahan (P) |
| Reduced motion dibaca dari OS | Pilihan di Settings | Harus dinyalakan sendiri | UIX-28 | Menahan (P); fungsinya ada tanpa binding |
| Warna dan tebal cincin fokus | Cincin bawaan host, warna teks 80% | Cincin putih, bukan nila | – | Tidak menahan |
| Cincin fokus kanvas di atas latar terang | Digambar aplikasi di sisi dalam kanvas | Tidak ada bedanya | – | Tidak menahan |
| Digit selebar sama dan letter spacing di UI | Tidak memakai letter spacing; digit bawaan Segoe UI | Angka mungkin bergeser sedikit saat berubah | TV-2 | Tidak menahan |
| Editor teks banyak baris dengan IME | Mesin edit milik sendiri | – | TXT-16, TV-2 | Menahan (P) |
| Dialog Save dengan pilihan format | Dialog OS, lalu format dari ekstensi | Mengganti ekstensi mengganti format | UIX-36, TV-2 | Menahan bila dialog tidak mengembalikan jalur lengkap |
| Notifikasi OS saat agen selesai | Judul jendela | Harus melihat ke taskbar | – | Tidak diminta PRD |
| Logoff menunggu penyimpanan | Salinan pemulihan | Ditawari salinan saat masuk lagi | UIX-4 | Tidak menahan |
| Pembaca layar, IME, dialog di Linux | [Pola OQ-16](#oq-16--kemampuan-platform-yang-belum-ada) | Disebut di tempatnya | TV-19 | Tidak menahan Windows. Menahan rilis Linux |

Tidak ada requirement yang dihapus atau diturunkan kelasnya di dokumen ini.

## Celah arsitektur yang memengaruhi janji UX

Empat temuan peninjau pada PR #662 belum dijawab. Sistem ini menjanjikan hal yang dapat dilanggar olehnya, jadi saya mencatatnya di sini tanpa mengubah arsitektur.

| Janji di sini | Yang dapat melanggarnya |
|---|---|
| "Saved" berarti tersimpan | Penanda kotor memakai nomor posisi riwayat. Simpan, undo, lalu edit baru memberi nomor yang sama, sehingga dokumen tampak bersih padahal belum disimpan |
| "Stop and save" menyimpan semuanya | Langkah agen dapat masuk setelah snapshot simpan diambil |
| Pengembalian mengembalikan nilai Anda | Mengembalikan dua giliran berurutan dapat memunculkan lagi nilai dari giliran yang sudah dikembalikan |
| Salinan pemulihan memuat gambar | Penyalinan aset tertanam berjalan di latar belakang setelah edit pertama |

Baris kedua ditutup oleh urutan di [Menutup](EXPERIENCE.md#menutup): agen berhenti lebih dulu, baru berkas ditulis.

## Bagian terlemah

1. **Belum ada pengguna yang mencobanya.** Agen di kiri adalah alasan yang masuk akal, bukan hasil uji. Cara termurah mengujinya: lima orang mencoba mockup sebelum E02.
2. **Ambang 0,4 dan 5 detik adalah dugaan.** Belum ada yang tahu berapa lama skrip di Blood berjalan. Bila kebanyakan lebih dari sedetik, tanda menunggu akan sering tampil dan perlu diredam.
3. **Pembaca layar di atas 14 peran.** Padanannya mungkin benar secara teknis tetapi melelahkan. Hanya uji nyata yang dapat menjawab.
4. **Enam agen sekaligus.** Rancangan teruji di gambar untuk tiga. Enam label di satu frame kecil akan padat walau ada aturan tabrakan.
5. **Inspector pada tinggi 640** masih menggulir untuk Effects, Component dan Export.

## Handoff untuk Winston

**Permintaan pada kontrak**, tanpa mengubah AD. Setiap baris punya cadangan bila ditolak.

| Permintaan | Kontrak | Cadangan |
|---|---|---|
| Daftar edit tertahan: objek, perubahan, dan perintah untuk membuang satu | CT-2 | Hanya jumlah |
| Undo yang membuang edit tertahan terakhir, dan undo yang terikat pada satu langkah | CT-2 | Undo mati selama skrip berjalan |
| Kotak teks baru dapat diketik sebelum nodenya ada | CT-2, CT-10 | Alat Text mati selama skrip berjalan |
| Pesan antrean mengingat halaman saat dikirim | CT-13, AD-8 | Chip menyebut halaman saat gilirannya mulai |
| Nama klien MCP dikaitkan ke panggilan berikutnya | CT-15 | Semua bernama "Connected app" |
| Salinan pemulihan bertahan sampai hasil pemulihannya disimpan atau dibuang | [Penutupan](../arch-spine-native-blood/runtime-and-editor.md#penutupan-aplikasi), langkah 8 | Tidak ada; ini perlindungan data |
| Status "tersimpan sebagian" setelah menulis format yang tidak memuat semuanya | CT-2 | Dianggap kotor biasa |
| Cakupan izin per perintah persis | CT-13 | Cakupan tersempit adalah chat |
| Asal dan label langkah undo dan redo berikutnya | CT-2 | "Undo" tanpa nama |
| Kueri objek yang disentuh satu giliran: ditambah, diubah, dihapus, per halaman, dengan penulis terakhir | CT-14 | "Show changes" hanya menampilkan jumlah |
| Kotak pratinjau per aliran | CT-9 | Satu kotak untuk semua |
| Pesan antrean kembali ke draf saat Stop | CT-13 | Tetap di percakapan sebagai "Not sent" yang dapat disalin |
| Rentang teks, dan gaya untuk ketikan berikutnya, bertahan setelah fokus pindah dan draf menjadi transaksi | CT-10 | UI menyimpan keduanya dan memintanya lagi |
| Simpan saat menutup mengambil keadaan setelah scope chat berhenti | [Penutupan](../arch-spine-native-blood/runtime-and-editor.md#penutupan-aplikasi) | Dialog kedua bila ada perubahan baru |
| Alasan terstruktur untuk setiap perintah yang gagal: perintah, objek, sebab | CT-2 | Teks saja |

**Yang perlu diperiksa di TV-2:** arti `MotionPref.Instant`, digit Segoe UI, tombol dengan AltGr, pinch, cincin fokus, dan apakah semua bentuk di [DESIGN.md](DESIGN.md#mewujudkan-di-host-blood) dapat digambar.

**Bersama Anda:** OQ-14 (rekomendasi di atas).

## Handoff untuk Sofia

- **Belum siap dipecah.** Sistem ini sudah disetujui, tetapi E01 masih menunggu TV, CI dan Epic Technical Design ([kesiapan E01](../arch-spine-native-blood/open-decisions-and-handoff.md#kesiapan-e01)). Tidak ada ticket yang dibuat pada tahap ini.
- **Bekal setiap Epic UX:** [DESIGN.md](DESIGN.md) dan [EXPERIENCE.md](EXPERIENCE.md) diwariskan baca saja. [Yang tersisa per epic](EXPERIENCE.md#left-to-epic-ux) sudah didaftar.
- **Komponen bersama perlu pemilik lebih awal daripada pemakainya:**

| Bagian | Pemilik yang diusulkan | Dipakai oleh |
|---|---|---|
| Token, tombol, field, tab, baris, menu, tooltip, pembungkus bernama | E01, dilengkapi E02 | Semua |
| Baris status dan daftar tugas | E01 untuk zoom, E03 untuk tugas | E07, E08, E12, E15 |
| Pesan, banner, dialog, status simpan | E03 | Semua |
| Laporan kehilangan, daftar masalah dokumen | E03, dilengkapi E14 | E06, E12, E15, E17 |
| Bilah, tanda pratinjau, edit menunggu, kartu hasil | E07 untuk edit menunggu, E08 untuk sisanya | E09, E10, E13 |
| Daftar halaman | E14, tempatnya disiapkan E02 | E13 |

- **Aturan yang layak menjadi Constraint epic:** tidak ada kegagalan tanpa pesan; panel dan kamera tidak bergerak sendiri; setiap mode punya jalan keluar `Esc`; setiap mockup epic diperiksa pada 1024 × 640.
- Pengaturan `design_system` BMad yang hari ini menunjuk `app/theme.go` sebaiknya diarahkan ke [DESIGN.md](DESIGN.md), supaya agen berikutnya tidak memakai token lama.
- **Uji pengguna kecil** atas UXD-1 sebaiknya dijadwalkan sebelum E02, karena susunan sulit diubah sesudahnya.
