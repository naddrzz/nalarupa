---
title: "Kelir: bekerja bersama agen"
parent_doc: ux-system-native-blood.md
status: final
version: 1.1.0
approval: "1.1.0 disetujui maintainer, 28 Desember 2026"
created: "2026-12-28"
updated: "2026-12-28"
---

# Kelir: bekerja bersama agen

Yang disetujui, yang menunggu, dan yang belum terbukti: [status keputusan](decisions-and-handoff.md#status-keputusan). Pendamping [EXPERIENCE.md](EXPERIENCE.md). Dokumen ini menetapkan apa yang dilihat dan dikendalikan pengguna saat mereka dan agen mengubah dokumen yang sama. **Tanda ‡** dengan nomor berarti bagian itu bergantung pada baris bernomor sama di [handoff untuk Winston](decisions-and-handoff.md#handoff-untuk-winston), yang belum dijawab. Sampai dijawab, epic membangun cadangan di baris itu, bukan versi idealnya. Teks antarmuka ditulis dalam bahasa Inggris, seperti aplikasinya.

## Table of Contents

- [Empat janji](#empat-janji)
- [Kosakata](#kosakata)
- [Di mana setiap hal terlihat](#di-mana-setiap-hal-terlihat)
- [Keadaan satu agen](#keadaan-satu-agen)
- [Anda mengedit saat agen bekerja](#anda-mengedit-saat-agen-bekerja)
- [Stop](#stop)
- [Hasil giliran](#hasil-giliran)
- [Melihat perubahan](#melihat-perubahan)
- [Mengembalikan satu giliran](#mengembalikan-satu-giliran)
- [Undo dengan dua penulis](#undo-dengan-dua-penulis)
- [Beberapa agen](#beberapa-agen)
- [Agen di tempat lain](#agen-di-tempat-lain)
- [Izin](#izin)
- [Klien luar](#klien-luar)
- [Yang diumumkan ke pembaca layar](#yang-diumumkan-ke-pembaca-layar)
- [Yang dibutuhkan dari arsitektur](#yang-dibutuhkan-dari-arsitektur)

## Empat janji

1. **Tangan Anda didahulukan.** Edit Anda diterima saat itu juga. Bila harus menunggu, ia terlihat menunggu di tempatnya.
2. **Yang belum pasti terlihat belum pasti.** Garis putus-putus berarti belum menjadi isi dokumen, milik siapa pun.
3. **Selalu ada satu Stop, di tempat yang sama.** Paling kiri di baris status, dari panel dan halaman mana pun. Tidak ada Stop kedua.
4. **Setiap giliran berakhir dengan satu kalimat** yang menyebut apa yang disimpan, apa yang tidak, dan apa yang terjadi pada edit Anda.

## Kosakata

Kata internal tidak pernah tampil di antarmuka, pesan kesalahan atau pembaca layar.

| Di arsitektur | Di antarmuka | Contoh |
|---|---|---|
| Transaksi agen | step | "Kept 3 finished steps" |
| Giliran | turn | "Revert turn" |
| Pratinjau | tidak disebut; terlihat sebagai garis putus-putus. Bila perlu kata: preview | "The unfinished time picker was removed" |
| Commit | kept | "Nothing from this step was kept" |
| Lease, edit tertahan | waiting | "2 edits waiting" |
| Rollback skrip | removed, not kept | sama dengan di atas |
| Salinan pemulihan | copy, dengan waktunya | "Copy from 14.02.10" |
| Epoch, ledger, worker, tiket, scope | tidak pernah | – |

## Di mana setiap hal terlihat

| Tempat | Menjawab | Selalu terlihat |
|---|---|---|
| **Baris status** | Siapa bekerja, di mana, dan berapa edit saya yang menunggu. Memuat Stop | Ya |
| **Daftar agen** di atas percakapan | Satu baris per agen: nama, keadaan, waktu. Ada bila agennya lebih dari satu, karena untuk satu agen baris status sudah menyebutnya. Ada juga untuk satu klien luar, dan tetap ada selama ia memuat edit yang gagal dan belum ditutup | Saat tab Agent terbuka |
| **Percakapan** | Langkah, alasan, hasil | Saat tab Agent terbuka |
| **Kanvas** | Objek mana yang sedang disentuh, dan oleh siapa | Bila objeknya terlihat |
| **Inspector** | Apakah nilai yang saya ubah sudah berlaku | Bila objek itu terpilih |
| **Layers dan daftar halaman** | Halaman mana yang dikerjakan agen | Saat tab Layers terbuka |

Informasi yang sama memakai kata yang sama di semua tempat.

## Keadaan satu agen

Kolom keadaan mengikuti [mesin agen](../arch-spine-native-blood/script-agent-mcp.md#mesin-agen). Yang bertanda "lihat" dapat dibuka di [mockup editor](mockups/editor.html). Menyiapkan, memeriksa, menunggu jeda provider dan berhenti karena batas hanya ditulis di sini.

| Keadaan | Kanvas | Baris status | Panel Agent | Berakhir ketika |
|---|---|---|---|---|
| **Menyiapkan** | Bilah belum ada | "Candra is getting ready" | Brief tampil | Konteks siap |
| **Berpikir** ([lihat](mockups/editor.html?state=thinking)) | Label "Candra thinking" [menepi ke judul frame](DESIGN.md#tanda-di-kanvas) terakhir | "Candra thinking" | Langkah berjalan menyebut yang dibaca, misalnya "Reading the landing page and its colors" | Skrip atau jawaban mulai |
| **Menulis skrip, pratinjau tampil** ([lihat](mockups/editor.html?state=live)) | Isi tampil apa adanya. Bagian yang sedang dibuat setiap agen dibingkai putus-putus ‡20. Bilah berada di bagian terakhir | "Candra drawing Reservation" | Langkah berjalan menyebut objek yang dibuat | Skrip selesai, gagal atau dihentikan |
| **Langkah disimpan** | Garis menjadi utuh 0,9 detik lalu hilang | Tidak berubah | Langkah bertanda centang dan durasi | – |
| **Mengubah beberapa bagian** | Satu garis per objek, paling banyak 30, lalu satu kotak gabungan berjumlah. Bilah hanya di bagian terakhir | "Candra changing 14 layers" | Satu langkah, bukan 14 | Sama |
| **Langkah gagal, dicoba lagi** ([lihat](mockups/editor.html?state=failed)) | Pratinjau hilang, isi kembali seperti sebelum langkah | "Candra trying a step again" | "Drawing the time picker failed", lalu "Nothing from this step was kept. Candra is trying again." | Percobaan berikut |
| **Koneksi diam** ([lihat](mockups/editor.html?state=noprovider)) | Label "Candra waiting" | "Candra waiting for Anthropic, 40 s" | Mulai 20 detik tanpa balasan: "No reply from Anthropic for 40 s. Your message is safe. It stops by itself after 4 minutes." Batasnya 7 menit untuk thinking tinggi dan gambar (AGT-8), dan kalimatnya mengikuti | Balasan datang, Stop, atau batas AGT-8 |
| **Menunggu provider** | Label menepi, sama | "Candra waiting 20 s for the model" | "The model is busy. Trying again in 20 s." dengan hitung mundur | Jeda selesai |
| **Butuh jawaban Anda** ([lihat](mockups/editor.html?state=permission)) | Label "Candra needs you" | "Candra needs your answer" warna `warn`. Tombol "Answer" hanya bila kartunya tidak sedang terlihat | [Kartu izin](#izin) | Dijawab atau Stop |
| **Memeriksa** | Label "Candra checking" menepi, sama | "Candra checking the result" | "Checking contrast, overflow and shared colors" | Lolos, atau putaran perbaikan |
| **Berhenti karena batas** | – | Hilang | "Stopped after 80 rounds. The design so far is kept." dengan "Continue" | Pengguna memilih |

- **Nama langkah menyebut hasil, bukan alat.** "Drew the form panel", bukan "execute · 42 lines". Isi skrip dapat dibuka dari langkah itu.
- **Agen tidak pernah menggerakkan kamera, mengganti halaman, memindah fokus, mengganti tab, atau mengubah seleksi Anda.**
- **Frame yang sedang dikerjakan agen tidak dikunci.** Anda boleh mengubahnya kapan saja.
- **Layer yang sudah ada** tetap dapat dipilih dan disunting walau agen sedang mengubahnya. **Layer baru yang masih pratinjau** belum dapat dipilih, karena belum ada di dokumen:

| Anda melakukan ini pada pratinjau | Yang terjadi |
|---|---|
| Klik ‡17 | Seleksi **dikosongkan**, seperti klik di kanvas kosong. Layer lama yang tertutup di bawahnya tidak ikut terpilih. Label agen menulis "Not ready to edit yet" selama 2 detik |
| Klik pada frame yang memuatnya | Frame itu terpilih seperti biasa |
| Delete, panah, sesudah klik itu | Tidak ada yang terjadi, karena tidak ada yang terpilih |

- **Objek yang akan dihapus agen** ‡17 tidak hilang diam-diam dari pratinjau. Tempatnya dibingkai putus-putus dengan label "Removing" sampai langkahnya disimpan. Selama itu objeknya masih ada di dokumen.
- Langkah yang selesai kurang dari 1 detik tidak menampilkan durasi.

## Anda mengedit saat agen bekerja

Selama satu skrip berjalan, perubahan objek menunggu ([lease](../arch-spine-native-blood/runtime-and-editor.md#skrip-lease-dan-pratinjau)). Biasanya sebentar, dan paling lama 30 detik. Lamanya yang nyata belum diukur. Di luar itu, edit berlaku langsung walau agen sedang bekerja.

![Edit menunggu](mockups/png/05-edit-menunggu.png)

*Tombol sudah ditarik ke bawah. Gambarnya sudah berada di sana, berbingkai putus-putus. Gambar lamanya memudar sampai langkah Candra selesai.*

| Yang Anda lakukan selama skrip berjalan | Yang terjadi | Yang terlihat |
|---|---|---|
| Geser, zoom, pilih, buka panel, tab atau menu | Langsung | Biasa |
| **Mengetik teks di kanvas** | Huruf tampil langsung. Yang menunggu hanya penyimpanan saat Anda selesai | Biasa. Setelah selesai, teks baru tetap tampil dan node mendapat bingkai menunggu |
| Menarik, mengubah ukuran, memutar | Bayangan, yaitu gambar objek itu sendiri, mengikuti pointer. Objek menyusul setelah langkah selesai | Garis putus-putus nila, label "Waiting for Candra" setelah dilepas |
| Mengubah nilai di Inspector | Field memuat nilai baru | Alas putus-putus dan jam pada field itu |
| Menghapus | Diterima dan mengantre | Objeknya digambar pudar dengan bingkai menunggu |
| **Menempel, menggandakan** | Diterima dan mengantre | Bayangan hasilnya tampil di tempatnya. Tanpa ini orang mengira tempelnya gagal, mengulang, dan mendapat tiga salinan |
| Group, align, urutan, ganti nama, sembunyikan | Diterima dan mengantre | Ikon jam di baris Layers yang terkena, dan jumlah di baris status |
| Menambah, menghapus, mengurutkan halaman | Diterima dan mengantre | Ikon jam di baris halaman |
| Undo ‡9 ‡13 | Bila ada edit Anda yang menunggu, edit terakhir itu ditarik saat itu juga, dan **Redo mengembalikannya ke antrean**. Bila langkahnya sudah selesai saat Redo ditekan, edit itu langsung berlaku, atau dilaporkan gagal. Hal yang sama berlaku bila barisnya dibuang dari daftar. Bila tidak ada, undo mengantre dan **terikat pada langkah yang tertulis saat ditekan** | Bingkai menunggu hilang, atau jam di tombol Undo. Redo mengantre dengan aturan yang sama |
| Menggambar bentuk baru | Bayangannya tampil, dan alat dapat langsung dipakai lagi. Objek itu belum dapat dipilih sampai langkah selesai | Bingkai menunggu di setiap bentuk |
| Mengklik dengan alat Text ‡10 | Papan ketik langsung milik kotak teks itu. Huruf tampil di tempatnya | Bingkai menunggu. Cadangannya: alat Text mati selama skrip berjalan, dan menekannya menyebut sebabnya |
| Save | Bila tidak ada edit yang menunggu, langsung. Bila ada, menunggu langkah itu selesai | "Saving after Candra's step…" |
| **Export, Present, Copy, Cut** ‡11 | Langsung, tanpa menunggu, dan [memuat edit Anda](#yang-keluar-sama-dengan-yang-terlihat) | Biasa. Penghapusan oleh Cut mengantre seperti Delete |

#### Yang keluar sama dengan yang terlihat

‡11 Cadangannya: ekspor dan presentasi menunggu langkah itu selesai seperti Save, dan Copy menyebut "Copied without 2 waiting edits".

Hari ini ekspor memakai dokumen tanpa edit yang menunggu, jadi harga yang sudah dikoreksi di field dapat keluar dengan nilai lama. Aturannya:

- Export, Present, Copy dan Cut memakai **salinan dokumen dengan edit Anda yang menunggu sudah diterapkan**, seperti yang dilakukan [salinan pemulihan](../arch-spine-native-blood/runtime-and-editor.md#skrip-lease-dan-pratinjau). Langkah agen yang belum selesai tidak ikut.
- Tidak ada yang ditunda. Copy yang tiba 30 detik kemudian dapat menimpa sesuatu yang Anda salin sesudahnya.
- Bila satu edit tidak dapat diterapkan di salinan itu, hasilnya menyebutnya: "Exported 12 files, without 1 of your edits."

#### Apa yang dihitung satu edit

Satu gestur yang selesai, atau satu nilai field yang berlaku, adalah satu edit. Itu satuan untuk angka di baris status, `Ctrl+Z` dan Redo.

- Daftar hanya **mengelompokkan** edit menurut objek. Tanda silang di satu baris menarik seluruh kelompoknya, dan satu Redo mengembalikan kelompok itu.
- Contoh: menarik satu tombol dua kali berarti "2 edits waiting", satu baris di daftar, dan `Ctrl+Z` hanya menarik tarikan kedua.
- Undo yang mengantre bukan edit yang menunggu dan tidak ikut dihitung. Bila tidak ada edit Anda yang menunggu, setiap `Ctrl+Z` berikutnya mengantrekan undo untuk langkah yang lebih lama.

#### Bayangan adalah objeknya

Selama menunggu, bayangan dan objeknya diperlakukan sebagai satu benda, supaya edit kedua tidak dimulai dari tempat lama.

- Berlaku untuk objek yang sudah ada di dokumen. Bentuk baru, hasil tempel dan hasil duplikat belum dapat dipilih sampai langkah selesai. **Membuatnya mengosongkan seleksi**, supaya panah atau Delete berikutnya tidak mengenai objek aslinya. Setelah langkah selesai, objek baru itu terpilih, kecuali Anda sudah memilih yang lain.
- Seleksi, handle dan label berada di bayangan. Klik di sana memilih objeknya; klik di gambar lama yang memudar tidak melakukan apa pun.
- Edit berikutnya mulai dari nilai yang terlihat. Dua kali panah berarti dua langkah dari bayangan. Beberapa edit pada objek yang sama tampil sebagai satu baris di daftar.
- Handle yang ditarik lagi, `Esc` dan snapping berlaku seperti biasa, terhadap bayangan itu.

**Undo yang mengantre tidak pernah membatalkan hal lain.** Bila langkah yang tertulis tidak lagi paling atas saat gilirannya tiba, tidak ada yang dibatalkan, dan pesannya: "Nothing was undone. Candra's step came in first. Press Ctrl+Z to undo that step."

**Ambang waktu**, supaya layar tidak berkedip:

| Lama menunggu | Yang tampil |
|---|---|
| Sampai 0,4 detik | Tidak ada tanda. Bayangan gestur tetap mengikuti pointer |
| Lebih dari 0,4 detik | Bingkai, jam di field, dan "1 edit waiting" di baris status |
| Lebih dari 5 detik | "2 edits waiting for Candra's step". Menekan teks itu membuka daftarnya |

**[Daftar edit yang menunggu](mockups/editor.html?state=waitlist)** ‡8 menyebut objek dan perubahannya, dan setiap baris dapat dibuang. Di bawahnya: "They apply when this step ends, or right away if you press Stop." Stop adalah satu-satunya cara mempercepat, karena arsitektur menghentikan seluruh giliran, bukan satu langkah.

**Setelah langkah selesai:**

- Berhasil: bingkai hilang, objek berada di tempat baru. Tanpa pesan.
- Tidak dapat diterapkan (EDT-9): pesan kesalahan yang menetap, misalnya "Width of “Card” wasn't changed. Candra deleted that layer while your edit was waiting." Aksinya "Undo Candra's step" **hanya selama langkah itu paling atas di riwayat**; setelah itu "Show changes". Nilai di Inspector kembali ke nilai dokumen.
- ‡12 Teks yang Anda ketik pada node yang dihapus tidak hilang: [kotak ketiknya tetap terbuka](EXPERIENCE.md#text), lalu menjadi layer baru. Pesannya memuat "Undo" dan "Copy my text".
- **Yang gagal juga dicatat di kartu hasil**: "3 of your 10 edits weren't applied", dengan daftarnya. Klien luar tidak punya kartu hasil, jadi catatannya tampil di baris klien itu pada daftar agen sampai ditutup. Pesan dibatasi tiga dan dapat ditutup, jadi pesan saja tidak cukup.

**Gestur yang sudah berjalan saat skrip mulai** tidak terputus. Objek berhenti di posisi terakhir yang diterima, bayangan meneruskan gerak Anda. `Esc` membatalkan keduanya.

**Agen memakai nilai lama.** Skrip bekerja atas salinan saat ia dimulai, jadi agen tidak melihat edit yang masih menunggu. Karena edit Anda diterapkan sesudahnya, nilai Anda yang menang.

## Stop

[Lihat keadaan setelah Stop](mockups/editor.html?state=stopped).

- **Letak:** paling kiri di baris status, tepat di bawah composer. Bentuk, lebar dan posisinya tidak berubah selama giliran, juga ketika ada izin, halaman lain, atau tugas lain.
- **Di luar editor:** Home menampilkan baris status yang sama selama ada yang berjalan. Selama presentasi tidak ada tombol Stop di layar, tetapi `Ctrl+.` tetap bekerja dan "Stopped" tampil 2 detik.
- **Keyboard:** `Ctrl+.` dari mana saja ([UXD-14](decisions-and-handoff.md#uxd-14--pintasan-baru)). `Esc` tidak pernah menghentikan agen.
- **Seketika:** tombol menjadi "Stopping…", pratinjau hilang, edit Anda yang menunggu diterapkan.
- **Paling lama 5 detik:** kartu hasil muncul.

| Yang terjadi pada | Nasibnya |
|---|---|
| Langkah yang sudah selesai | Tetap ada |
| Langkah yang belum selesai | Dibuang seluruhnya |
| Edit Anda yang menunggu | Diterapkan |
| Pesan yang mengantre ‡21 | Kembali ke composer beserta lampirannya, menurut urutan, di atas draf yang sedang ditulis. Dipisah baris kosong |
| Izin yang belum dijawab | Ditutup, tercatat "Not answered" |

Kalimatnya: "Kept 3 finished steps: 11 layers on Site. The unfinished time picker was removed. Your 2 edits were applied."

Pesan antrean yang kembali menjadi draf adalah perubahan dari aplikasi sekarang, yang membuangnya.

## Hasil giliran

Setiap giliran ditutup satu kartu. Susunannya sama: **hasil, apa yang berubah dan di halaman mana, nasib edit Anda bila ada yang menunggu, masalah bila ada, lalu "Show changes" dan "Revert turn".**

| Judul | Kapan | Isi tambahan |
|---|---|---|
| "Done" | Semua berhasil | Hasil pemeriksaan: "Checks passed after 1 fix: contrast on the hint text." |
| "Done, with 1 problem" ([lihat](mockups/editor.html?state=partial)) | Edit berhasil, sebagian keluaran gagal | Satu baris per masalah dengan sebab dan aksinya: "Reservation.png wasn't exported: the disk is full. The design itself is safe." |
| "Done, 2 things to check" | Ada temuan yang tidak diperbaiki agen, atau gaya teks yang hilang | Setiap temuan memilih objeknya saat ditekan |
| "Stopped" | Stop | Apa yang disimpan dan dibuang |
| "Stopped after 80 rounds" | Batas giliran tercapai (AGT-43) | "The design so far is kept." dengan "Continue" |
| "Couldn't finish" | Kesalahan provider, atau skrip yang terus gagal | Sebab dan apa yang tersimpan. **Belum ada langkah yang selesai:** pesannya kembali ke composer, dan "Try again" mengirim pesan itu serta mengosongkannya dari composer, supaya tidak terkirim dua kali. **Sudah ada:** "Continue", dan pesan itu tidak dikembalikan, supaya mengirim ulang tidak menggambar halaman kedua. Draf yang sedang Anda tulis tidak disentuh. Pesan yang mengantre kembali menjadi draf, seperti setelah Stop |
| "No changes" | Hanya jawaban | Tanpa "Show changes" dan "Revert turn" |

**Bila beberapa berlaku**, judulnya yang pertama dari: "Stopped"; "Couldn't finish", hanya bila tidak ada agen yang selesai; "Done, with 2 problems"; "Done, 2 things to check"; "Done". Agen yang gagal di antara agen lain yang selesai dihitung satu masalah dan disebut di barisnya.

**Pemakaian** satu baris di bawah kartu: "1 min 4 s · 38k tokens", dengan rincian saat ditekan: masuk, keluar, cache, jumlah putaran, dan biaya bila backend melaporkannya (AGT-27, AGT-28).

Kartu tetap ada di percakapan. Bila tab Agent tidak terbuka, satu [pesan](EXPERIENCE.md#kabar-dan-tugas) memuat judul yang sama dan aksi "Show".

## Melihat perubahan

![Melihat perubahan satu giliran](mockups/png/06-lihat-perubahan.png)

*Frame terluar bertanda agen. Judul bertanda nila karena sudah diubah pengguna. "Form" bertanda karena barisnya di daftar sedang ditunjuk.*

- Dibuka dari kartu hasil. Satu giliran pada satu waktu. `Esc` atau "Done" menutupnya. "Revert turn" hanya ada di kartunya, tidak diulang di kanvas.
- Kanvas menandai objek **terluar** yang ditambah, dan setiap objek yang diubah. Anak dari objek baru ditandai hanya saat barisnya ditunjuk atau difokus. Dua puluh empat kotak sekaligus menutupi karya yang sedang dinilai.
- Panel mendaftar yang **ditambah**, **diubah** dan **dihapus**, masing-masing dengan jumlahnya. Yang ditambah berupa pohon yang terlipat di objek terluar, menampilkan dua anak pertama lalu "21 more". Yang diubah menyebut nilai lama dan barunya ‡19: "Fill: FFF8E7 to F2B632".
- ‡19 Klik kanan pada objek menawarkan "Show the turn that changed this", supaya percakapan panjang tidak perlu digulir.
- Bila giliran itu mengubah beberapa halaman, daftarnya dikelompokkan menurut halaman.
- Anda tetap dapat mengedit selama tampilan ini terbuka. Objek yang Anda ubah berpindah ke nila.
- Bila langkah yang sama sudah di-undo, ia tidak dihitung.

## Mengembalikan satu giliran

![Pengembalian dengan konflik](mockups/png/07-kembalikan-giliran.png)

Menjawab bagian pengembalian dari [OQ-15](decisions-and-handoff.md#oq-15--migrasi-pemulihan-laporan-dan-pengembalian). Dasarnya [ledger giliran](../arch-spine-native-blood/script-agent-mcp.md#mengembalikan-satu-giliran).

```mermaid
flowchart TD
    A[Revert turn] --> B{Ada konflik, atau giliran sesudahnya?}
    B -- tidak --> C[Langsung diterapkan]
    C --> D["Pesan: Reverted Candra's turn. Undo"]
    B -- ya --> E[Dialog: yang pergi, yang dipertahankan dan sebabnya]
    E -- Cancel --> F[Tidak ada yang berubah]
    E -- Revert turn --> G[Diterapkan sebagai satu langkah]
    G --> H[Yang dipertahankan terpilih di kanvas]
    H --> D
```

- **Tidak ada pilihan yang menghapus edit Anda.** INV-9 melarangnya. Bila Anda memang ingin membuang sisanya, objek yang dipertahankan sudah terpilih setelah pengembalian, jadi cukup tekan Delete.
- **Dialog hanya muncul bila ada yang dipertahankan, atau ada giliran sesudahnya.** Selain itu pengembalian langsung berlaku, karena dapat di-undo.

| Konflik | Kalimat | Hasil |
|---|---|---|
| Anda mengubah apa pun pada objek **buatan** giliran itu: teks, warna, posisi | "You changed the text" | Objek dan induknya dipertahankan |
| Objek buatan agen memuat objek Anda | "It holds Headline" | Dipertahankan |
| Agen lain, atau giliran sesudahnya, mengubahnya | "Wulan changed it later", "Candra changed it in a later turn" | Dipertahankan |
| Variabel, komponen atau style dipakai layar lain | "Used by 3 layers in Menu" | Definisi dipertahankan |
| Objek yang dihapus atau dipindah agen tidak punya tempat kembali | "Its frame was deleted" | Ditaruh di tingkat teratas halamannya, dan disebut |

- **Objek yang sudah ada sebelum giliran itu** tidak pernah menjadi konflik. Setiap nilainya kembali ke tulisan terakhir yang bukan milik giliran itu, jadi nilai Anda tetap. Kalimat pembuka menyebutnya: "Everything you changed stays."
- **Hitungan di dialog** menyebut ketiga jenis bila ada: layer yang ditambah dan pergi, yang diubah dan kembali, yang dihapus dan dipulihkan. Contoh di gambar: 24 dibuat, 2 dipertahankan, 22 pergi, 1 perubahan kembali, 1 layer dipulihkan.
- **Bukan kembali ke masa lalu.** Bila ada giliran sesudahnya, dialog menyebutnya: "2 later turns stay".
- **Giliran yang sudah dikembalikan** bertanda "Reverted 14.10" dan tombolnya menjadi "Undo revert" selama itu langkah terakhir.
- **Tidak dapat dikembalikan lagi:** setelah dokumen ditutup, atau bila catatannya sudah dibuang karena terlalu tua. Tombolnya mati dengan alasan "Turns can be reverted until you close the document" "This turn is too old to revert", atau, selama [celah dua giliran](decisions-and-handoff.md#celah-arsitektur-yang-memengaruhi-janji-ux) belum ditutup ‡22, "Undo the other revert first". Kalimat pertama juga ada di Settings, Chats.
- Selama agen lain bekerja, pengembalian ikut mengantre seperti edit lain. Rencananya dihitung ulang saat gilirannya tiba. Bila konfliknya bertambah, dialog muncul lagi dengan "This changed while you waited."

## Undo dengan dua penulis

Riwayat tetap satu urutan, seperti hari ini. Yang ditambah adalah nama.

- ‡2 Tooltip tombol: "Undo Candra's step: Draw the form panel (Ctrl+Z)" atau "Undo your move (Ctrl+Z)".
- Saat Ctrl+Z membatalkan langkah **agen**, muncul pesan singkat "Undid Candra's step: Draw the form panel". Langkah Anda sendiri tidak diberi pesan.
- Bila objek yang berubah tidak terlihat, pesan memuat "Show". Kamera tidak bergerak sendiri.

| Ingin | Pakai |
|---|---|
| Mundur langkah demi langkah, siapa pun penulisnya | Undo |
| Membuang seluruh pekerjaan satu giliran, walau sudah lama | Revert turn |
| Menghentikan yang sedang berjalan | Stop |

## Beberapa agen

[Lihat tiga agen](mockups/editor.html?state=multi).

- Daftar agen memuat satu baris per agen, diurutkan: yang butuh jawaban, lalu yang bekerja, lalu yang selesai. Lebih dari tiga: baris selebihnya menjadi "3 more working". Di [jendela pendek](EXPERIENCE.md#responsive-and-platform) daftar itu menyusut menjadi satu baris yang dapat dibuka ([lihat enam agen](mockups/editor.html?state=six)).
- Baris status memuat jumlahnya dan jumlah yang butuh Anda: "3 agents · 1 needs your answer".
- **Menekan nama agen** membawa kamera ke tempatnya dan menyaring percakapan ke agen itu.
- Stop menghentikan seluruh giliran dan berbunyi "Stop all". Bila klien luar bekerja bersamaan, langkah klien itu ikut dihentikan, dan pesannya menyebut keduanya. Menghentikan satu agen tidak ditawarkan, karena scope pembatalan adalah giliran.
- Agen yang selesai lebih dulu tetap tampil "Done" sampai giliran berakhir. Kartu hasil dibuat satu kali untuk seluruh giliran, dengan satu baris per agen, dan "Revert turn" berlaku untuk seluruhnya. Setiap baris punya "Select", yang memilih semua buatan agen itu. Untuk menyimpan satu usulan dari tiga: pilih dua yang lain, lalu Delete.
- Side by side menaruh hasil berdampingan dengan nama agen di judul frame selama giliran berjalan. Setelah selesai, judul kembali menjadi nama frame.
- Warna mengikuti urutan kedatangan. Agen ketujuh dalam satu chat memakai lagi warna pertama yang agennya sudah selesai.

## Agen di tempat lain

| Letak agen | Yang terlihat | Aksi |
|---|---|---|
| Halaman lain ([lihat](mockups/editor.html?state=otherpage)) | Baris status "Candra drawing on Checkout". Bilah di baris halaman itu pada daftar halaman | "Go there" |
| Halaman ini, di luar pandangan ([lihat](mockups/editor.html?state=offscreen)) | Label agen menempel di tepi kanvas terdekat dan menunjuk ke arahnya | Tekan untuk pergi |
| Terlihat | Bilah dan label | – |

- **"Go there"** memindah halaman dan kamera. Setelah itu tersedia "Back" selama 6 detik di pesan yang sama.
- Berpindah halaman mengosongkan seleksi ([arti API lama](../arch-spine-native-blood/document-and-format.md#arti-api-lama)), jadi kembali memulihkan kamera, bukan seleksi.
- Agen bekerja pada halaman yang aktif saat giliran dimulai. Karena itu composer menampilkan chip halaman bila dokumen punya lebih dari satu: "On Site".
- **Antrean punya satu halaman.** ‡15 Semua pesan yang mengantre digabung menjadi satu giliran (AGT-18), jadi seluruhnya memakai halaman saat pesan **pertama** dalam antrean dikirim. Chip pesan berikutnya menampilkan halaman itu: "On Site, with your queued messages". **Chip dapat ditekan untuk memilih halaman lain** ‡16, dan pilihan itu berlaku untuk seluruh antrean. Setelah Stop, pesan yang kembali menjadi draf membawa halamannya. Cadangannya: chip antrean berbunyi "On the page that's open when it starts".
- **Menghapus halaman yang sedang dikerjakan agen** meminta keputusan, karena pekerjaan agen yang berhenti tidak dapat di-undo: "Candra is working on “Checkout”. Stop Candra and delete the page?" dengan "Keep working" dan "Stop and delete". Giliran dihentikan dulu, baru halaman dihapus. Undo mengembalikan halaman, bukan gilirannya.

## Izin

![Permintaan izin](mockups/png/08-izin.png)

| Bagian | Isi |
|---|---|
| **Apa** | "Candra wants to run a command", lalu perintahnya utuh dengan huruf kode |
| **Akibat** | Satu kalimat: di mana berjalan dan apa yang dapat disentuhnya |
| **Jawaban** | "Deny", "Allow once", "Don't ask again…" |

**Perilaku kartu.** Ini satu-satunya tempat aturannya ditulis lengkap.

| Hal | Aturan |
|---|---|
| Letak | Menempel di atas composer sampai dijawab, tidak ikut menggulir bersama percakapan |
| Muncul | Tidak pernah mengambil fokus. Enter di composer tidak menjawab izin |
| "Answer" | Satu-satunya jalan fokus masuk ke kartu. Perintahnya diumumkan, lalu fokus berada di "Deny" |
| Lebih dari satu | Satu kartu pada satu waktu, "1 of 2" |
| Jeda aman | Semua tombol kartu yang baru muncul mengabaikan **pointer dan keyboard** selama 0,5 detik, termasuk ulangan tombol yang masih ditahan. Kartu kedua muncul di tempat kartu pertama; tanpa jeda, klik ganda pada "Allow once" ikut menyetujui yang belum dibaca |
| Perintah panjang | Tampil empat baris, dengan "Show all 9 lines to allow". Judul, akibat dan tombolnya selalu terlihat |
| Sebelum seluruh perintah dibuka | "Allow once" dan "Don't ask again…" mati, karena bagian yang berbahaya dapat berada di baris yang tersembunyi. "Deny" selalu dapat ditekan |
| Jendela setinggi kurang dari 600 | Satu baris, "Bayu needs your answer" dengan "Answer", jadi Anda tetap dapat menulis dan mengantre pesan. "Answer" membuka kartu penuh, menyembunyikan composer, dan memendekkan perintah menjadi dua baris. `Esc` mengembalikan composer beserta drafnya |
| Setelah dijawab | Fokus ke composer. Permintaan berikutnya, di jendela pendek, tampil lagi sebagai satu baris. Kartu menyusut menjadi "You allowed a command · 14.03" di percakapan; aplikasi sekarang menghapusnya tanpa jejak |

- Ketiganya adalah Deny, Allow dan Auto pada AGT-30. "Auto" diganti kata yang menjelaskan akibatnya.
- **Akibatnya ditulis jujur.** Perintah berjalan dengan akun pengguna, dapat mengubah berkas di luar folder, dan dapat memakai internet. Kartu mengatakan itu, tidak hanya folder awalnya.
- **"Don't ask again…"** meminta cakupan sebelum berlaku: "This exact command, in this chat" (bawaan ‡18; cadangannya cakupan chat), "Any command, in this chat", atau "Any command, until I remove it in Settings". Daftarnya ada di [Settings, Permissions](mockups/editor.html?state=settings) dan dapat dicabut (SEC-11).
- Bila tab Agent tertutup, baris status menampilkan "Answer". Bila jendela tidak aktif, judul jendela diawali "Needs you ·". Notifikasi OS tidak tersedia di host Windows.

## Klien luar

Agen lewat MCP tampil sama: bilah, nama klien, langkah, dan Stop. Bedanya:

- ‡24 Namanya nama klien yang dikirim saat `initialize`. Cadangannya: semua klien bernama "Connected app", karena server tidak menyimpan state per koneksi.
- Warnanya diambil dari enam warna yang sama.
- Percakapannya tidak ada di panel. Daftar agen menampilkan "Claude Code, through MCP" dan langkahnya.
- Tidak ada giliran, jadi pembatalannya lewat Undo. Kartu "Revert turn" tidak ditawarkan.
- **Halamannya mengikuti Anda.** ‡23 Klien luar bekerja di halaman yang terbuka saat setiap panggilannya dimulai, berbeda dari agen bawaan. Karena itu baris status selalu menyebut halamannya, "Claude Code on Site", dan berpindah halaman memunculkan satu pesan bila klien itu memanggil dalam 10 menit terakhir: "Claude Code follows the page you open. Its next step runs here." dengan "Go back".
- **Stop hanya menghentikan langkah itu.** Klien boleh memulai lagi, dan kita tidak dapat mencegahnya. Pesannya mengatakan itu: "Stopped this step. Claude Code can start another." dengan "Connected apps…", yang membuka Settings.
- **Permintaan membuka dokumen ditolak** bila dokumen Anda kotor atau sibuk (MCP-9). Klien menerima alasannya, dan Anda melihat "Claude Code asked to open “poster.nala”. Save first, or open it yourself."
- **Klien dapat membuka dokumen lain** bila dokumen Anda bersih (MCP-9). Undo dan pengembalian giliran dokumen lama ikut hilang, jadi pesannya menetap dan menyebutnya: "Claude Code opened “poster”. “Pagi Kawung” was saved, but its undo history is gone." dengan "Open “Pagi Kawung”".

## Yang diumumkan ke pembaca layar

Semua sopan (tidak menyela), kecuali yang diberi tanda.

| Kejadian | Kalimat |
|---|---|
| Giliran mulai | "Candra started." |
| Langkah selesai | Tidak diumumkan satu per satu. Setiap 20 detik paling banyak satu ringkasan: "Candra: 3 steps done." |
| Edit Anda menunggu lebih dari 0,4 detik | "Your change is waiting for Candra." Sekali per langkah agen, bukan per edit |
| Edit yang menunggu diterapkan | "3 edits applied." Satu kalimat untuk semuanya |
| Nilai field ditolak (menyela) | "21a isn't a number. The width is still 212." |
| Simpan gagal (menyela) | "Not saved. The disk is full." |
| Simpan berhasil lewat `Ctrl+S` | "Saved." |
| Edit gagal diterapkan (menyela) | Kalimat pesan kesalahannya |
| Butuh jawaban (menyela) | "Candra needs your answer: run a command." |
| Selesai, berhenti, gagal | Judul dan kalimat pertama kartu hasil |

Selama presentasi, pengumuman tentang **agen** ditahan supaya tidak terdengar oleh penonton. Yang tentang presentasi dan tentang tindakan Anda sendiri tetap: "Slide 3 of 12, Pricing.", "Stopped."

## Yang dibutuhkan dari arsitektur

**Sudah tersedia di kontrak:** status lease dan jumlah edit tertahan (CT-2), rencana pengembalian sebelum diterapkan, dan alasan sebuah giliran tidak dapat dikembalikan (CT-14). UI wajib menyebut alasan itu.

**Belum dijawab:** semua yang bertanda ‡ di dokumen ini. Permintaan, kontrak, cadangan dan waktunya ada di satu tabel, [handoff untuk Winston](decisions-and-handoff.md#handoff-untuk-winston). Nomor di sebelah ‡ adalah nomor barisnya.
