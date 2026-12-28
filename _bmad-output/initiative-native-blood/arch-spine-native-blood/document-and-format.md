---
title: "Native Blood: dokumen, format dan penyimpanan"
parent_doc: arch-spine-native-blood.md
status: final
created: "2026-12-28"
updated: "2026-12-28"
---

# Native Blood: dokumen, format dan penyimpanan

Pendamping [Architecture Spine](arch-spine-native-blood.md). Menjawab OQ-10 (model dokumen) dan OQ-9 (container `.nala`). Aturan yang mengikat ada di AD-4, AD-8, AD-9 dan AD-12 sampai AD-16.

## Table of Contents

- [Jawaban singkat](#jawaban-singkat)
- [Model dokumen native](#model-dokumen-native)
- [Pemilik state](#pemilik-state)
- [Arti API lama](#arti-api-lama)
- [Siklus hidup dokumen](#siklus-hidup-dokumen)
- [Container .nala](#container-nala)
- [Simpan, Save As dan ekspor](#simpan-save-as-dan-ekspor)
- [Tulis atomik dan pemulihan](#tulis-atomik-dan-pemulihan)
- [Aset](#aset)
- [Adapter format](#adapter-format)
- [Yang dikunci sekarang dan yang ditunda](#yang-dikunci-sekarang-dan-yang-ditunda)

## Jawaban singkat

- **Model:** arena node bergenerasi dengan indeks ID, dan setiap node berupa daftar properti berurutan yang lossless. Hubungan antarnode disimpan sebagai data terstruktur.
- **Format:** satu berkas ZIP berprofil ketat dengan pembaca dan penulis milik Nalarupa.
- **Kompatibilitas:** `.nala` 2.19 dan `.pen` adalah codec lossless di atas model yang sama. Dokumen berhalaman satu tanpa rich text terlihat identik oleh skrip dan klien lama.

## Model dokumen native

### Kebutuhan yang saling menarik

| Kebutuhan | Yang diminta dari model |
|---|---|
| Fixture 2.19 tersimpan byte-identik (FMT-6, PAR-3) | Urutan kunci dan ejaan angka seperti `1.50` bertahan |
| Undo memulihkan urutan properti (EDT-2) | Urutan adalah bagian dari isi, bukan detail serialisasi |
| Properti dan tipe node asing bertahan (DOC-8, DOC-9) | Tidak ada struct tertutup per tipe node |
| Halaman, varian, rich text, style (DOC-15 sampai DOC-18, NLA-22, NLA-23) | Hubungan yang lebih kaya dari satu daftar anak |
| Dokumen 5.000 node, ≤ 1,10× Go (OKR-6) | Edit tidak menyentuh seluruh dokumen |
| Riwayat 100 langkah < 1/20 ukuran dokumen (QLT-14) | Langkah undo hanya menyimpan perubahan |

Blood menambah dua batas: setiap nilai punya satu pemilik tanpa penghitung rujukan tersembunyi, dan handle berbagi (`Shared<T>`) bersifat linear, artinya wajib dilepas secara eksplisit. Pohon immutable dengan berbagi struktur karena itu mahal ditulis dan mudah salah.

### Alternatif

Notasi: `n` jumlah node, `k` jumlah node yang berubah, `d` kedalaman.

| Kriteria | A. Pohon JSON (seperti Go) | B. Struct tertutup per tipe | C. Graf ber-ID tanpa arena | D. Pohon immutable berbagi struktur | **E. Arena + indeks ID + properti lossless** |
|---|---|---|---|---|---|
| Memori | Tinggi: peta kunci per objek | Terendah | Sedang | Sedang, ditambah penghitung atomik | Rendah sampai sedang |
| Biaya mutasi | O(n) di Go: salin akar lalu diff | O(k) | O(k) | O(k·d) | O(k) |
| Cari node dari ID | O(n) | O(1) dengan indeks | O(1) | O(1) dengan indeks tersendiri | O(1) |
| Snapshot | O(n) alokasi kecil | O(n) | O(n) | O(1) | O(n), blok besar |
| Undo dan redo | Patch dari diff | Operasi | Operasi | Akar lama | Operasi dan kebalikannya |
| Dokumen besar | Buruk per edit | Baik | Baik | Baik | Baik |
| Cache locality | Buruk | Terbaik | Buruk | Buruk | Baik |
| Cocok dengan pinjaman Blood | Pohon milik tunggal, mutasi dalam menyulitkan | Baik | Baik | Buruk: handle linear di setiap simpul | Baik: kunci `Copy`, satu pemilik |
| Serialisasi 2.19 persis | Alami | **Gagal** tanpa salinan mentah kedua | Perlu data tambahan | Alami bila isinya JSON | Alami |
| Perubahan bertahap untuk renderer | Perlu diff | Alami | Alami | Bandingkan pointer | Alami dari operasi |
| Dibaca bersamaan | Kunci atau salinan | Salinan | Salinan | Bebas | Salinan atau proyeksi |
| Perawatan satu orang | Mudah dibaca, aturan tersebar | Setiap field baru menyentuh banyak kode | Sedang | Sulit | Satu tabel schema sebagai data |

**Dipilih: E.** Hanya A, D dan E yang dapat menulis 2.19 secara persis tanpa data tambahan. A menyalin masalah performa dan ketergantungan format. B tidak dapat menyimpan `1.50`, properti asing atau `$variabel` di properti angka tanpa menyimpan dokumen dua kali. C kehilangan urutan dan locality. D membayar biaya kepemilikan di setiap baris kode untuk snapshot murah yang jarang dibutuhkan, karena AD-6 menghilangkan snapshot per edit.

### Struktur

| Bagian | Isi | Catatan |
|---|---|---|
| **Dokumen** | Metadata, halaman berurutan, arena node, indeks ID, variabel, style, set varian, library, tabel aset, data ekstensi, field akar yang asing | Satu nilai yang dapat dipindah antar thread |
| **Halaman** | ID, nama, daftar node teratas berurutan, properti asing | Dokumen 2.19 menjadi satu halaman |
| **Node** | ID, jenis, induk, anak berurutan, properti berurutan, bagian terstruktur | Jenis tak dikenal tetap menjadi node dengan teks jenis aslinya |
| **Properti** | Pasangan kunci dan nilai, berurutan | Kunci di-intern. Kunci yang tidak ada di tabel schema tetap disimpan |
| **Bagian terstruktur** | Instance dan override, rentang teks, rujukan style | Menempati posisi urutannya sendiri supaya 2.19 tertulis persis |
| **Tabel schema** | Kunci, tipe yang sah, jenis node yang memakainya, versi asal, nilai bawaan | Data, dibaca oleh validasi, resolver, Inspector dan spesifikasi terbit |

**Nilai properti:** null, boolean, angka, teks, rujukan variabel, daftar dan objek. Angka menyimpan `f64`, ditambah ejaan aslinya hanya bila ejaan kanonik berbeda. Nilai yang tidak sah menurut schema disimpan apa adanya dan diperlakukan sebagai tidak ada oleh resolver, sama seperti hari ini.

**Bagian yang diminta PRD dan tempatnya:**

| Konsep | Disimpan sebagai |
|---|---|
| Path vektor | Teks geometri dan `viewBox` pada node path, seperti 2.19. Bentuk terurai adalah hasil hitung |
| Transformasi | `x`, `y`, `rotation`, `flipX`, `flipY` pada node. Matriks adalah hasil hitung |
| Layout, padding, ukuran | Properti. Nilainya boleh berupa variabel |
| Efek, fill, stroke | Daftar bernilai di properti, atau rujukan style |
| Clipping | Properti `clip` pada frame |
| Constraint, wrap, mask, boolean | Properti native baru. Kelas T, tanpa perubahan bentuk model |
| Script dan shader | Rujukan aset dan input pada properti node |
| Metadata dan data ekstensi | Objek asing pada node atau dokumen, dibawa utuh |

**Aturan urutan.** Properti baru masuk di akhir. Menghapus properti meniru perilaku yang dikunci golden: elemen terakhir menempati posisi yang kosong (`core-go/jsonv/jsonv.go (Remove)`). Codec 2.19 bergantung pada aturan ini.

### Identitas

| Identitas | Bentuk | Berlaku | Tersimpan |
|---|---|---|---|
| **ID dokumen** | Acak, dibuat sekali | Berkas native, tetap setelah pindah folder; diganti pada Save As menjadi salinan | Ya, native |
| **Epoch dokumen** | Angka naik per proses | Satu dokumen yang sedang terbuka; berubah saat buka, baru, pulih | Tidak |
| **ID halaman** | Sama bentuknya dengan ID node, satu ruang nama | Dokumen | Ya, native |
| **ID node** | Lima karakter alfanumerik | Dokumen, lintas halaman | Ya |
| **Jalur instance** | `idInstance/idAnak/...` | Dokumen | Di kunci override |
| **Kunci arena** | Slot dan generasi | Satu snapshot di memori | Tidak pernah |
| **Revisi** | Angka naik per perubahan isi | Epoch | Tidak |

Generator ID, perbaikan deterministik dan seed mengikuti golden `ids.json` (DOC-3 sampai DOC-5).

### Hubungan

- **Komponen:** definisi adalah node bertanda `reusable`, di halaman mana pun. Instance menyimpan rujukan komponen, varian yang dipilih, dan override berurutan dengan kunci jalur ID. Sebuah override berupa tambalan properti atau pengganti penuh.
- **Varian:** set varian adalah relasi bernama: sumbu, nilai, dan node definisi untuk tiap kombinasi. Komponen tanpa set tetap berlaku. UI varian kelas T.
- **Style:** definisi bernama untuk warna, teks dan efek. Node merujuknya. Urutan prioritas: override instance, properti node, style, nilai bawaan.
- **Variabel:** definisi berurutan dengan nilai per mode. Aturan pencocokan tema subtree tetap seperti Go (CMP-9).
- **Library:** alias ke dokumen lain. Dimuat satu tingkat, dibaca saja, dalam lingkup sendiri.
- **Rujukan rusak:** disimpan, ditampilkan sebagai penanda, dan dilaporkan (CMP-4, CMP-12, CMP-19).

### Rich text

Node text memiliki **gaya dasar** pada properti node dan **daftar rentang** yang menutup seluruh teks. Sebuah rentang hanya menyimpan properti yang berbeda dari gaya dasar. Offset dihitung dalam batas grapheme cluster dan disimpan dalam byte UTF-8.

- Rentang yang bersebelahan dengan gaya sama selalu digabung. Bentuk kanonik ini membuat perbandingan dan penyimpanan deterministik.
- Dokumen tanpa rentang identik dengan 2.19.
- Menulis ke `.pen` atau 2.19 mempertahankan teks dan gaya dasar. Rentang yang hilang masuk laporan kehilangan sebelum berkas ditulis (FMT-7).

### Aturan yang selalu benar

Diuji sebagai property test setelah setiap transaksi acak:

1. Setiap node hidup punya tepat satu induk: node lain, halaman, atau pengganti override.
2. Indeks ID dan arena berisi himpunan yang sama. Tidak ada ID ganda.
3. Tidak ada siklus induk. Kedalaman tidak melewati 122 tingkat JSON (DOC-7).
4. Di antara jenis yang dikenal, hanya frame dan group yang memiliki anak. Node berjenis asing mempertahankan anaknya apa adanya (DOC-9).
5. Menerapkan transaksi lalu kebalikannya menghasilkan dokumen yang sama, termasuk urutan properti.
6. Menulis lalu membaca lewat codec apa pun menghasilkan model yang sama untuk fitur yang didukung codec itu.

## Pemilik state

| State | Pemilik tunggal | Umur | Dibaca oleh | Disimpan |
|---|---|---|---|---|
| **Dokumen** | Editor | Epoch | Lewat snapshot atau proyeksi | Berkas pengguna |
| **Aset: identitas dan status** | Editor | Epoch | Renderer, ekspor | Rujukan di dokumen, isi di berkas atau gudang aset |
| **Riwayat undo dan redo** | Editor | Epoch | UI: hanya boleh atau tidak | Tidak |
| **Ledger giliran** | Editor | Epoch, dengan anggaran | Agent hub | Tidak |
| **Seleksi dan halaman aktif** | Editor | Epoch | UI, `get_editor_state` | Tidak |
| **Edit tertahan dan lease** | Editor | Satu lease | UI: jumlahnya | Ikut salinan pemulihan |
| **Draf teks di kanvas** | Editor | Satu sesi edit | Renderer, UI | Ikut salinan pemulihan |
| **Global skrip per agen dan `editId`** | Editor | Epoch | `worker` skrip | Tidak |
| **Pratinjau** | Editor | Selama aliran hidup | Renderer | Tidak |
| **Gestur aktif** | Editor | Satu gestur | UI: overlay | Tidak |
| **Hasil resolusi, layout, indeks geometri** | Editor | Satu revisi | UI, skrip lewat salinan | Tidak, dapat dihitung ulang |
| **Kamera dan viewport** | UI, dilaporkan ke Editor saat diam | Jendela | Agen, `FindEmptySpace` | Tidak |
| **Scene, ubin, cache piksel** | Renderer | Epoch dan anggaran | UI: ubin | Tidak |
| **Font dan glyph** | Layanan font, satu per proses | Proses | Layout, Renderer | Cache unduhan |
| **Percakapan, izin, antrean, pemakaian** | Agent hub | Sesi chat | UI | Berkas sesi |
| **Referensi web dan anotasi** | Layanan browser | Proses, dengan batas jumlah | Agen, draf pesan | Tidak |
| **Pengaturan dan dokumen terbaru** | Layanan pengaturan | Proses | Semua, sebagai nilai | `settings.json` tanpa rahasia |
| **Salinan pemulihan** | Penulis berkas | Sampai simpan atau dibuang | Home | Folder pemulihan |

Layanan pengaturan dan salinan pemulihan memakai penulis berkas yang sama, tetapi pemilik nilainya tetap yang tertulis di tabel.

**Status kotor diturunkan, bukan disimpan sebagai bendera.** Penanda isi terdiri atas dua angka: posisi dalam riwayat, dan jumlah perubahan sistem pada isi. Dokumen bersih bila keduanya sama dengan saat simpan terakhir dan tidak ada draf atau edit tertahan.

- Undo kembali ke posisi lama, sehingga DOC-12 berlaku tanpa membandingkan isi.
- Bila pena AI selesai menggambar setelah simpan, angka kedua naik. Undo tidak lagi membuat dokumen tampak bersih, dan gambar itu tidak hilang diam-diam.
- Font yang tiba hanya mengubah gambar dan tidak menyentuh penanda (TXT-3).

## Arti API lama

Aturan ini berlaku untuk skrip `execute`, script node, agen internal dan klien MCP. Untuk dokumen berhalaman satu tanpa rich text, seluruh keluaran sama byte demi byte dengan aplikasi Go.

| Istilah | Dokumen 2.19 | Dokumen dengan banyak halaman |
|---|---|---|
| **`document`** | Induk node teratas | Halaman kerja pemanggil |
| **Root node** | `"document"` tetap kata cadangan | Tetap. Setiap halaman juga dapat dialamatkan dengan ID-nya sebagai induk |
| **`Get(id)`** | Node itu | Node itu, di halaman mana pun |
| **`Get()` dengan pengunjung** | Seluruh dokumen | Halaman kerja. Opsi tambahan `page` memilih halaman lain atau semuanya |
| **`Insert`, `Copy`, `Move` ke `document`** | Akhir daftar teratas | Akhir daftar teratas halaman kerja |
| **`FindEmptySpace`** | Seluruh kanvas | Halaman kerja |
| **`get_editor_state`** | Ringkasan hari ini | Ringkasan halaman kerja, ditambah baris daftar halaman dan halaman aktif |
| **Selection** | ID terpilih | ID terpilih di halaman aktif. Pindah halaman mengosongkan seleksi |
| **Top-level frame** | Anak langsung dokumen | Anak langsung halaman. Dipakai oleh isolasi layar, audit, slide dan TypeSafe |
| **Instance path** | `inst/anak` | Sama. Komponen boleh berada di halaman lain |

**Halaman kerja** ditentukan sekali dan tidak berubah di tengah pekerjaan:

| Pemanggil | Halaman kerja |
|---|---|
| Agen internal dan agen anaknya | Halaman aktif saat giliran dimulai |
| Klien MCP luar | Halaman aktif saat panggilan dimulai |
| CLI | Halaman pertama, atau yang dipilih argumen baru |
| Script node | Halaman tempat node itu berada |

Bila halaman kerja dihapus pengguna di tengah giliran, panggilan berikutnya gagal dengan pesan yang menyebut halaman itu. Agen dapat membaca `get_editor_state`, lalu bekerja di halaman lain lewat ID-nya.

**Fitur yang tidak dikenal skrip lama:**

| Fitur | Yang dibaca skrip lama | Akibat bila skrip lama menulis |
|---|---|---|
| **Rich text** | `content` berupa teks polos dan gaya dasar. Kunci tambahan `runs` hanya muncul bila ada rentang | `Update` gaya berlaku untuk seluruh node. Mengganti `content` menghapus rentang dan dicatat di laporan `execute`. `content` yang sama persis tidak mengubah apa pun. `Insert` atau `Replace` yang menyertakan `runs` hasil `Get` membuat rentang yang sama |
| **Varian** | Instance tetap `ref` ke node definisi yang terpilih. Kunci tambahan `variant` hanya muncul bila ada set | Mengganti `ref` seperti hari ini tetap diabaikan (DOC-10) |
| **Style** | Nilai efektif lewat `resolveVariables`. Kunci tambahan `styles` hanya muncul bila dipakai | Menulis properti langsung mengalahkan style |
| **Field asing** | Muncul apa adanya | Tidak dikirim berarti tidak berubah |

**Mengapa bukan pilihan lain.** Menjadikan `document` semua halaman membuat skrip lama yang menghitung posisi kosong atau menelusuri layar mengenai halaman yang tidak dilihat pengguna. Menolak skrip lama pada dokumen berhalaman banyak melanggar INV-8 secara praktik.

## Siklus hidup dokumen

```mermaid
stateDiagram-v2
    [*] --> Memuat: buka, baru, pulih, impor
    Memuat --> [*]: gagal, dokumen lama tetap terbuka
    Memuat --> Bersih: codec dan versi didukung
    Memuat --> HanyaBaca: versi JSON lebih baru, atau fitur wajib asing
    Bersih --> Kotor: transaksi
    Kotor --> Bersih: simpan berhasil
    Kotor --> Bersih: undo atau redo ke penanda tersimpan
    Kotor --> Kotor: simpan gagal, isi utuh
    HanyaBaca --> Bersih: Save As
    Bersih --> [*]: tutup
    Kotor --> [*]: pengguna memilih, atau proses mati
    note right of Kotor
        Salinan pemulihan ditulis
        paling lambat setiap 10 detik
    end note
```

Dokumen baru selesai dimuat dulu baru menggantikan yang lama. Epoch naik pada saat penggantian, dan semua hasil dari epoch lama dibuang (AD-10).

## Container .nala

### Alternatif

| Kriteria | A. JSON berversi, aset di folder | B. JSON berversi, aset base64 | **C. Paket ZIP berprofil** | D. Container biner sendiri | E. Basis data satu berkas |
|---|---|---|---|---|---|
| Berpindah mesin utuh (NLA-13) | Tidak | Ya | Ya | Ya | Ya |
| Aset 500 MB dalam anggaran memori (TV-10) | Ya | Tidak: seluruh teks di memori | Ya dengan codec aliran | Ya | Perlu dipecah |
| Baca pratinjau tanpa memuat dokumen (NLA-15) | Tidak | Tidak | Ya | Ya | Ya |
| Byte deterministik (NLA-21) | Ya | Ya | Ya | Ya | Tidak alami |
| Ganti utuh (NLA-18) | Sulit: banyak berkas | Ya | Ya | Ya | Mengedit di tempat |
| Pemulihan sebagian (NLA-20) | Sebagian | Sulit | Ya, per entri | Harus dibuat | Sulit |
| Dapat dibuka alat umum saat darurat | Ya | Ya | Ya | Tidak | Ya |
| Kode yang harus dirawat | Kecil | Kecil | Sedang | Besar | Besar |

**Dipilih: C**, bukan karena ZIP tersedia. Pustaka ZIP Blood justru tidak dapat dipakai: ia menyalin seluruh arsip ke memori dan bawaannya membatasi satu entri 64 MiB dan arsip 256 MiB (`pkg/zip/zip.blood`, v0.0.25). C menang karena memenuhi NLA-13, NLA-15, NLA-20 dan NLA-21 sekaligus, dan isi berkas rusak masih dapat diselamatkan dengan alat umum. Simpan bertahap dengan menambah di akhir berkas ditolak karena bertentangan dengan byte deterministik dan penggantian utuh.

### Isi

```text
dokumen.nala
  mimetype                 pertama, tanpa kompresi, isi tetap: identitas format
  manifest.json            versi, fitur wajib, daftar halaman, tabel aset, kebutuhan font, hash entri
  document.json            variabel, mode, style, set varian, library, metadata
  pages/<id>.json          satu berkas per halaman
  assets/<hash>.<ext>      tanpa kompresi, satu salinan per isi
  extensions/<nama>/...    data milik ekstensi, dibawa utuh
  preview.png              gambar pratinjau
```

| Hal | Aturan |
|---|---|
| **Pengenalan** | Tanda ZIP dan entri pertama `mimetype` dengan isi yang benar. ZIP lain bukan `.nala`. Awalan `{` berarti JSON 2.19 |
| **Encoding** | Data dokumen adalah JSON UTF-8 dari codec yang sama dengan 2.19. Aset disimpan apa adanya |
| **Kompresi** | DEFLATE untuk JSON. Tanpa kompresi untuk gambar dan `mimetype` |
| **Urutan entri** | Tetap: `mimetype`, manifest, dokumen, halaman menurut urutan, aset menurut hash, ekstensi menurut nama, pratinjau |
| **Header lokal** | Ukuran dan CRC selalu tertulis di depan, tanpa data descriptor, supaya pemindaian darurat mungkin |
| **Waktu dan atribut** | Tetap. Tidak ada waktu simpan di container |
| **Deterministik** | Byte sama untuk isi sama. Dua batas: versi penulis container yang sama, dan pratinjau yang digambar dengan font yang sama (KNF-27). Menyimpan ulang isi yang tidak berubah menyalin pratinjau lama |
| **Batas v1** | Berkas di bawah 4 GiB tanpa ZIP64, 65.535 entri, satu entri JSON 256 MiB setelah dekompresi. Nilai awal, diuji TV-10 |
| **Nama entri** | Hanya pola di atas. Jalur absolut, `..`, dan nama ganda menolak berkas |

### Versi

| Versi | Naik ketika | Pembaca yang tidak mengenalnya |
|---|---|---|
| **Container** | Susunan entri atau kompresi berubah | Menolak membuka dan menyebut versi yang dibutuhkan |
| **Schema** | Field atau nilai baru yang boleh diabaikan | Membuka, mempertahankan field dan nomor versi saat menyimpan |
| **Fitur wajib** | Fitur yang salah tampil bila diabaikan | Membuka hanya-baca dan menyebut nama fiturnya |

Versi tidak pernah diturunkan. Penulis menulis angka terbesar antara versi berkas dan versi yang dibutuhkan isinya.

### Membuka berkas besar

1. Baca direktori ZIP dan manifest. Periksa batas sebelum alokasi apa pun.
2. Muat `document.json`, semua halaman sebagai struktur, dan pratinjau untuk Home.
3. Layout dan scene hanya untuk halaman aktif. Halaman lain menyusul saat dibuka.
4. Aset dibaca saat terlihat, dengan potongan 1 MiB, dan hash-nya diperiksa selama dibaca. Aset tidak pernah dimuat utuh ke memori untuk disalin.

**Anggaran memori untuk TV-10:** membuka dokumen dengan aset 500 MB boleh menambah memori sebesar anggaran cache gambar, dan tidak lebih, dibanding dokumen yang sama tanpa aset itu. Angka totalnya ditetapkan bersama baseline TV-16.

Berkas dibuka dengan pembacaan berposisi, bukan memory mapping. Perilaku mengganti berkas yang sedang di-map di Windows tidak terdokumentasi di Blood.

### Kerusakan

| Keadaan | Yang terjadi |
|---|---|
| Hash satu halaman salah | Halaman lain dibuka sebagai salinan belum tersimpan. Halaman yang hilang disebut (NLA-20) |
| Aset rusak | Semua halaman dibuka sebagai salinan belum tersimpan. Node yang memakai aset itu digambar sebagai penanda dan didaftar |
| Direktori ZIP hilang karena terpotong | Pemindaian header lokal, lalu perlakuan yang sama |
| Manifest rusak | Dibangun ulang dari entri yang sah, dibuka sebagai salinan |
| Tidak ada halaman yang sah | Gagal dengan pesan. Berkas tidak disentuh |

## Simpan, Save As dan ekspor

| Dokumen dibuka dari | Save sebelum E14 | Save setelah E14 | Yang dijaga |
|---|---|---|---|
| Belum tersimpan | `.nala` 2.19 | `.nala` native | – |
| `.nala` 2.19 | 2.19 (FMT-27) | Pertama kali bertanya: native atau tetap 2.19 (NLA-26) | Salinan utuh berkas asal (NLA-5) |
| `.pen` | `.pen` | `.pen`; bila ada fitur native, daftar kehilangan muncul lebih dulu (FMT-7) | Urutan kunci dan ejaan angka |
| JSON di atas 2.19 | Hanya-baca | Hanya-baca, Save As ditawarkan (NLA-8) | Versi berkas |
| `.nala` native | – | Native | Versi dan field asing |
| Native dengan fitur wajib asing | – | Hanya-baca | Seluruh isi |
| Impor | – | Selalu berkas `.nala` baru (FMT-3) | Berkas sumber |

- **Save As** memilih folder, nama dan format (UIX-36). Untuk 2.19 dan `.pen`, gambar dari folder data disalin ke `./images/` dan rujukan relatif disesuaikan (MIG-11). Kegagalan menghapus berkas yang baru dibuat dan membiarkan dokumen seperti semula (MIG-12).
- **Ekspor ke 2.19** adalah ekspor, bukan simpan: jalur dan status kotor dokumen tidak berubah, dan kehilangan dilaporkan (NLA-25).
- **Kembali ke versi lama:** aplikasi Go membuka salinan asal atau hasil ekspor 2.19. Ia menolak berkas native dengan pesan JSON tidak sah dan tidak mengubahnya.
- **Berubah di disk:** sidik berkas (ukuran, waktu, ID berkas, hash) dicatat saat buka dan simpan, lalu diperiksa sebelum mengganti (DOC-20).

## Tulis atomik dan pemulihan

Satu modul di `runtime` melakukan urutan ini untuk setiap berkas milik pengguna atau aplikasi:

1. Selesaikan symlink ke berkas sebenarnya.
2. Periksa sidik berkas tujuan. Berbeda berarti berhenti dan bertanya.
3. Tulis ke berkas sementara unik di folder yang sama, dalam potongan yang dapat dibatalkan.
4. Sinkronkan isi ke disk.
5. Ganti nama di atas tujuan.
6. Sinkronkan folder. Di Windows langkah ini tidak melakukan apa pun di Blood 0.0.25.
7. Baru setelah itu perbarui jalur, penanda simpan dan dokumen terbaru.

| Proses mati pada | Yang ditemukan saat dibuka kembali |
|---|---|
| Langkah 1 sampai 4 | Berkas lama utuh, sisa berkas sementara dibersihkan pada pembukaan berikutnya |
| Antara 4 dan 5 | Berkas lama utuh |
| Selama 5 | Berkas lama atau baru, keduanya utuh. Ini klaim yang diuji TV-10, terutama di Windows |
| Setelah 5 | Berkas baru utuh |

**Bila tujuan terkunci program lain di Windows**, penggantian dicoba ulang singkat lalu gagal dengan berkas lama tetap utuh. Dokumen tetap kotor dan Save As ditawarkan.

**Salinan pemulihan** memakai container yang sama di folder data. Isinya data dokumen, draf teks, edit tertahan yang sudah diterapkan, dan rujukan ke gudang aset. Metadatanya mencatat jalur asal, folder dasar untuk rujukan relatif, format asal dan sidik berkas asal. Sebelum E14 datanya berupa JSON 2.19; setelah E14 schema native. Pembacanya adalah codec yang sama dengan berkas pengguna, sehingga salinan lama tetap terbuka setelah aplikasi diperbarui.

**Jadwalnya:** ia ditulis 2 detik setelah edit terakhir dan paling lambat setiap 10 detik selama kotor. Rancangan ini menyasar band Good OKR-7; angka nyatanya, termasuk waktu tulis di disk lambat, diukur dengan uji penghentian paksa. Setiap sesi memegang kunci berkas. Saat aplikasi dibuka dan menemukan sesi yang kuncinya sudah mati, Home menawarkan salinannya beserta waktunya. Memulihkan membuka dokumen belum tersimpan (MIG-8 sampai MIG-10).

Snapshot untuk simpan diambil oleh Editor. Penulisan berjalan di luar Editor, sehingga input tidak tertahan (QLT-5). Edit yang masuk selama penulisan membuat dokumen tetap kotor setelah simpan selesai.

## Aset

Nilai di dokumen tetap berupa teks supaya skrip lama membacanya.

| Bentuk nilai | Arti | Berlaku di |
|---|---|---|
| Jalur relatif | Berkas di dekat dokumen | 2.19, `.pen`, native sebagai aset tertaut |
| Jalur absolut, `data:`, `http(s):` | Seperti hari ini | Semua |
| `asset:<hash>` | Isi tertanam | Native |
| Penanda tertunda | Unduhan atau hasil generasi belum tiba | Hanya di memori |

- **Gudang aset** di folder data menyimpan isi dengan nama hash. Tempel, jatuhkan, unduh dan generasi menulis ke sana lebih dulu. Karena itu pemulihan tidak kehilangan gambar.
- **Aset yang sudah tertanam** di berkas native tidak langsung disalin saat dibuka. Setelah edit pertama, isinya disalin ke gudang di latar belakang, supaya pemulihan tidak bergantung pada berkas asal.
- **Sebelum sebuah berkas diganti**, aset lama yang tidak lagi dirujuk dokumen tetapi masih dirujuk riwayat atau ledger disalin ke gudang. Menghapus gambar, menyimpan, lalu undo karena itu tetap menampilkan gambar.
- **Penanda tertunda** diselesaikan di tabel aset. Dokumen dan riwayat tidak ditulis ulang. Saat menyimpan, penanda diganti nilai akhirnya. Penanda yang tersisa dari sesi lama dibersihkan saat dibuka (DOC-14).
- **Jalur relatif** mengingat folder dasarnya. Setelah Save As ke folder lain, langkah undo lama tetap menunjuk berkas yang benar tanpa ditulis ulang.
- **Pembersihan:** aset yang tidak dirujuk dokumen terbuka, riwayat, atau salinan pemulihan dihapus saat aplikasi dibuka, setelah masa tenggang.
- **Skrip dan shader** adalah aset juga. Aset di luar folder dokumen ditolak secara bawaan (SEC-10). Cara memberi izin menunggu OQ-14.
- **Font** tidak ditanam di v1. Manifest mencatat keluarga dan bobot (NLA-14). Penanaman memerlukan pemeriksaan izin font yang sama dengan TXT-18.

## Adapter format

```mermaid
flowchart LR
    B["Byte berkas atau clipboard"] --> D["Pengenalan: isi, lalu ekstensi"]
    D --> R["Pembaca: struktur asing, dengan batas"]
    R --> M["Pemeta: ID, fitur, aset"]
    M --> DR["Draf dokumen, aset, laporan kehilangan"]
    DR --> E["Editor: buka, atau tempel sebagai transaksi"]
    S["Snapshot dokumen"] --> P["Pemeta balik"]
    P --> W["Penulis: byte dan laporan kehilangan"]
    W --> A["Tulis atomik"]
```

*Importer berjalan di `worker`. Codec milik sendiri berjalan di `app`. Pembagian lengkapnya ada di [protokol worker](runtime-and-editor.md#protokol-worker). Adapter tidak pernah membuka atau menulis berkas sendiri.*

**Tiga jenis adapter:**

| Jenis | Janji | Contoh |
|---|---|---|
| **Codec** | Buka dan simpan tanpa kehilangan untuk fitur yang didukung | `.nala` native, `.nala` 2.19, `.pen` |
| **Importer** | Satu arah menjadi dokumen native, dengan laporan | `.fig`, SVG vektor, PDF, HTML, clipboard luar |
| **Exporter** | Satu arah keluar dari snapshot, dengan laporan | PNG, JPEG, WebP, SVG, PDF, HTML, 2.19 |

**Pernyataan kemampuan** adalah data yang ditulis setiap adapter dan diuji: open, import, edit, save, export, ditambah lima tingkat interoperabilitas di bawah (FMT-1). UI menampilkan tingkat yang terbukti oleh tes terakhir, bukan yang dinyatakan (FMT-4).

| Tingkat | Pertanyaan ujinya |
|---|---|
| 1. Readability | Apakah berkas terbaca tanpa error dan dalam batas? |
| 2. Visual fidelity | Apakah pikselnya sama dalam toleransi yang ditulis? |
| 3. Editability | Berapa persen node dapat diedit sebagai jenis aslinya, bukan gambar? |
| 4. Semantic fidelity | Apakah komponen, variabel, halaman dan teks tetap terhubung? |
| 5. Round-trip | Apakah tulis lalu baca kembali memberi model yang sama? |

**Laporan kehilangan** memuat node, fitur, tindakan (dibuang, diratakan, diganti), dan jumlah. Laporan kosong berarti sudah diperiksa, bukan tidak tahu.

| Format | Jenis | Epic | Catatan jalur |
|---|---|---|---|
| `.nala` native | Codec | E14, container di E03 | Satu-satunya codec yang memuat semua fitur |
| `.nala` 2.19 | Codec | E01 baca, E03 tulis | Lossless, termasuk field asing |
| `.pen` | Codec | E01 baca, E03 tulis | Versi 2.6 sampai 2.19, migrasi di pemeta |
| Clipboard Nalarupa dan `.pen` | Codec subset | E06, E17 | Membawa variabel dan komponen yang dipakai |
| Clipboard luar | Importer | E17 | Batas 256 MiB per bagian, 100.000 node, 64 tingkat; sisanya dilaporkan |
| SVG sebagai isian gambar | Codec gambar | E05, E17 | Diurai menjadi scene, bukan node |
| PNG, JPEG, WebP, GIF | Codec gambar | E01, E12, E17 | Kanvas membuat node dengan isian gambar |
| SVG, PDF, HTML ekspor | Exporter | E12, E13 | Dari scene atau layout yang sama |
| `.fig`, SVG vektor, PDF, HTML impor | Importer | E15 | Tidak menahan epic lain |

**Pemetaan ID.** Codec mempertahankan ID yang sah. Importer membuat ID baru dan menyimpan tabel ID asal ke ID baru selama impor, supaya rujukan komponen, style dan variabel tersambung kembali. ID asal disimpan sebagai data ekstensi hanya bila format itu membutuhkannya untuk impor ulang.

**Kegagalan adapter** tidak menyentuh dokumen terbuka: `worker` yang mati, batas yang terlampaui dan pembatalan semuanya berakhir sebagai pesan (INV-15). **Kemajuan** dilaporkan per tahap. **Asal impor** dicatat di metadata dokumen (NLA-17).

**Menambah format baru** berarti menambah satu package dan satu baris di daftar perakitan. `doc` tidak berubah, dan pemeriksa dependensi membuktikannya (FMT-24, INV-4).

## Yang dikunci sekarang dan yang ditunda

| Dikunci oleh arsitektur, dipakai sejak E01 | Ditunda ke epic |
|---|---|
| Dokumen selalu memiliki daftar halaman, walau hanya satu | Operasi dan UI halaman: E14 |
| ID unik se-dokumen, kunci arena tidak keluar proses | Penyimpanan override yang paling hemat: E06 |
| Properti lossless dan berurutan | Daftar kunci native: E14 |
| Tempat untuk rentang teks, varian, style dan ekstensi | Schema dan validasinya: E14 |
| Operasi sebagai satu-satunya cara mengubah | Daftar operasi lengkap: E02 |
| Container dan aturan versi | Schema pengguna: E14 |
| Nilai aset sebagai rujukan | Pembersihan gudang dan UI aset hilang: E03, E14 |
