---
title: "Kelir: bekerja bersama agen"
parent_doc: ux-system-native-blood.md
status: final
approval: "disetujui maintainer, 28 Desember 2026"
created: "2026-12-28"
updated: "2026-12-28"
---

# Kelir: bekerja bersama agen

Pendamping [EXPERIENCE.md](EXPERIENCE.md). Dokumen ini menetapkan apa yang dilihat dan dikendalikan pengguna saat mereka dan agen mengubah dokumen yang sama. Teks antarmuka ditulis dalam bahasa Inggris, seperti aplikasinya.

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
3. **Selalu ada satu Stop, di tempat yang sama.** Di baris status, dari panel dan halaman mana pun.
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
| **Kepala panel Agent** | Satu baris per agen: nama, waktu, keadaan. Memuat Stop yang sama | Saat tab Agent terbuka |
| **Percakapan** | Langkah, alasan, hasil | Saat tab Agent terbuka |
| **Kanvas** | Objek mana yang sedang disentuh, dan oleh siapa | Bila objeknya terlihat |
| **Inspector** | Apakah nilai yang saya ubah sudah berlaku | Bila objek itu terpilih |
| **Layers dan daftar halaman** | Halaman mana yang dikerjakan agen | Saat tab Layers terbuka |

Informasi yang sama memakai kata yang sama di semua tempat.

## Keadaan satu agen

Kolom keadaan mengikuti [mesin agen](../arch-spine-native-blood/script-agent-mcp.md#mesin-agen). Semua keadaan dapat dibuka di [mockup editor](mockups/editor.html).

| Keadaan | Kanvas | Baris status | Panel Agent | Berakhir ketika |
|---|---|---|---|---|
| **Menyiapkan** | Bilah belum ada | "Candra is getting ready" | Brief tampil, kepala panel muncul | Konteks siap |
| **Berpikir** ([lihat](mockups/editor.html?state=thinking)) | Bilah diam di dekat objek terakhir, label "Candra thinking" | "Candra thinking" | Langkah berjalan menyebut yang dibaca, misalnya "Reading the landing page and its colors" | Skrip atau jawaban mulai |
| **Menulis skrip, pratinjau tampil** ([lihat](mockups/editor.html?state=live)) | Isi tampil apa adanya. Bagian yang sedang dibuat dibingkai putus-putus. Bilah berada di bagian terakhir | "Candra drawing Reservation" | Langkah berjalan menyebut objek yang dibuat | Skrip selesai, gagal atau dihentikan |
| **Langkah disimpan** | Garis menjadi utuh 0,9 detik lalu hilang | Tidak berubah | Langkah bertanda centang dan durasi | – |
| **Mengubah beberapa bagian** | Satu garis per objek, paling banyak 60, lalu satu kotak gabungan berjumlah. Bilah hanya di bagian terakhir | "Candra changing 14 layers" | Satu langkah, bukan 14 | Sama |
| **Langkah gagal, dicoba lagi** ([lihat](mockups/editor.html?state=failed)) | Pratinjau hilang, isi kembali seperti sebelum langkah | "Candra trying a step again" | "Drawing the time picker failed", lalu "Nothing from this step was kept. Candra is trying again." | Percobaan berikut |
| **Menunggu provider** | Bilah diam | "Candra waiting 20 s for the model" | "The model is busy. Trying again in 20 s." dengan hitung mundur | Jeda selesai |
| **Butuh jawaban Anda** ([lihat](mockups/editor.html?state=permission)) | Label "Candra needs you" | "Candra needs your answer" warna `warn`, tombol "Answer" | [Kartu izin](#izin) | Dijawab atau Stop |
| **Memeriksa** | Tidak ada tanda | "Candra checking the result" | "Checking contrast, overflow and shared colors" | Lolos, atau putaran perbaikan |
| **Berhenti karena batas** | – | Hilang | "Stopped after 80 rounds. The design so far is kept." dengan "Continue" | Pengguna memilih |

- **Nama langkah menyebut hasil, bukan alat.** "Drew the form panel", bukan "execute · 42 lines". Isi skrip dapat dibuka dari langkah itu.
- **Agen tidak pernah menggerakkan kamera, mengganti halaman, memindah fokus, mengganti tab, atau mengubah seleksi Anda.**
- **Frame yang sedang dikerjakan agen tidak dikunci.** Anda boleh mengubahnya kapan saja.
- Langkah yang selesai kurang dari 1 detik tidak menampilkan durasi.

## Anda mengedit saat agen bekerja

Selama satu skrip berjalan, perubahan objek menunggu ([lease](../arch-spine-native-blood/runtime-and-editor.md#skrip-lease-dan-pratinjau)). Biasanya sebentar, dan paling lama 30 detik. Lamanya yang nyata belum diukur. Di luar itu, edit berlaku langsung walau agen sedang bekerja.

![Edit menunggu](mockups/png/05-edit-menunggu.png)

*Tombol sudah ditarik ke posisi baru. Bayangannya di sana, objek lama masih di tempatnya sampai langkah Candra selesai.*

| Yang Anda lakukan selama skrip berjalan | Yang terjadi | Yang terlihat |
|---|---|---|
| Geser, zoom, pilih, buka panel, tab atau menu | Langsung | Biasa |
| **Mengetik teks di kanvas** | Huruf tampil langsung. Yang menunggu hanya penyimpanan saat Anda selesai | Biasa. Setelah selesai, teks baru tetap tampil dan node mendapat bingkai menunggu |
| Menarik, mengubah ukuran, memutar | Bayangan mengikuti pointer. Objek menyusul setelah langkah selesai | Garis putus-putus nila, label "Waiting for Candra" setelah dilepas |
| Mengubah nilai di Inspector | Field memuat nilai baru | Alas putus-putus dan jam pada field itu |
| Menghapus, menempel, group, align | Diterima dan mengantre | Objek yang dihapus digambar pudar dengan bingkai menunggu. Yang lain: jumlah di baris status |
| Undo | Bila ada edit Anda yang menunggu, edit terakhir itu dibuang saat itu juga. Bila tidak ada, undo mengantre dan **terikat pada langkah yang tertulis saat ditekan** | Bingkai menunggu hilang, atau jam di tombol Undo. Redo mengantre dengan aturan yang sama |
| Menggambar bentuk baru | Bayangannya tampil, dan alat dapat langsung dipakai lagi. Objek itu belum dapat dipilih sampai langkah selesai | Bingkai menunggu di setiap bentuk |
| Mengklik dengan alat Text | Papan ketik langsung milik kotak teks itu. Huruf tampil di tempatnya | Bingkai menunggu. Bila [permintaan ini](#yang-dibutuhkan-dari-arsitektur) ditolak: alat Text mati selama skrip berjalan, dengan sebab di tooltip |
| Save | Bila tidak ada edit yang menunggu, langsung. Bila ada, menunggu giliran | "Saving after Candra's step…" |

**Undo yang mengantre tidak pernah membatalkan hal lain.** Bila langkah yang tertulis tidak lagi paling atas saat gilirannya tiba, tidak ada yang dibatalkan, dan pesannya: "Nothing was undone. Candra's step came in first. Press Ctrl+Z to undo that step."

**Ambang waktu**, supaya layar tidak berkedip:

| Lama menunggu | Yang tampil |
|---|---|
| Sampai 0,4 detik | Tidak ada tanda. Bayangan gestur tetap mengikuti pointer |
| Lebih dari 0,4 detik | Bingkai, jam di field, dan "1 edit waiting" di baris status |
| Lebih dari 5 detik | "2 edits waiting for Candra's step". Menekan teks itu membuka daftarnya |

**Daftar edit yang menunggu** menyebut objek dan perubahannya, dan setiap baris dapat dibuang. Di bawahnya: "They apply when this step ends, or right away if you press Stop." Stop adalah satu-satunya cara mempercepat, karena arsitektur menghentikan seluruh giliran, bukan satu langkah.

**Setelah langkah selesai:**

- Berhasil: bingkai hilang, objek berada di tempat baru. Tanpa pesan.
- Tidak dapat diterapkan (EDT-9): pesan kesalahan yang menetap, misalnya "Width of “Card” wasn't changed. Candra deleted that layer while your edit was waiting." Aksinya "Undo Candra's step" **hanya selama langkah itu paling atas di riwayat**; setelah itu "Show changes". Nilai di Inspector kembali ke nilai dokumen.
- Teks yang Anda ketik pada node yang dihapus tidak hilang: pesannya memuat "Copy my text".

**Gestur yang sudah berjalan saat skrip mulai** tidak terputus. Objek berhenti di posisi terakhir yang diterima, bayangan meneruskan gerak Anda. `Esc` membatalkan keduanya.

**Agen memakai nilai lama.** Skrip bekerja atas salinan saat ia dimulai, jadi agen tidak melihat edit yang masih menunggu. Karena edit Anda diterapkan sesudahnya, nilai Anda yang menang.

## Stop

[Lihat keadaan setelah Stop](mockups/editor.html?state=stopped).

- **Letak:** baris status dan kepala panel Agent. Bentuk dan posisinya tidak berubah selama giliran.
- **Di luar editor:** Home menampilkan baris status yang sama selama ada yang berjalan. Selama presentasi tidak ada tombol Stop di layar, tetapi `Ctrl+.` tetap bekerja.
- **Keyboard:** `Ctrl+.` dari mana saja ([UXD-14](decisions-and-handoff.md#uxd-14--pintasan-baru)). `Esc` tidak pernah menghentikan agen.
- **Seketika:** tombol menjadi "Stopping…", pratinjau hilang, edit Anda yang menunggu diterapkan.
- **Paling lama 5 detik:** kartu hasil muncul.

| Yang terjadi pada | Nasibnya |
|---|---|
| Langkah yang sudah selesai | Tetap ada |
| Langkah yang belum selesai | Dibuang seluruhnya |
| Edit Anda yang menunggu | Diterapkan |
| Pesan yang mengantre | Kembali ke composer beserta lampirannya, menurut urutan, di atas draf yang sedang ditulis. Dipisah baris kosong |
| Izin yang belum dijawab | Ditutup, tercatat "Not answered" |

Kalimatnya: "Kept 3 finished steps: 11 layers on Site. The unfinished time picker was removed. Your 2 edits were applied."

Pesan antrean yang kembali menjadi draf adalah perubahan dari aplikasi sekarang, yang membuangnya.

## Hasil giliran

Setiap giliran ditutup satu kartu. Susunannya sama: **hasil, apa yang berubah dan di halaman mana, masalah bila ada, lalu "Show changes" dan "Revert turn".**

| Judul | Kapan | Isi tambahan |
|---|---|---|
| "Done" | Semua berhasil | Hasil pemeriksaan: "Checks passed after 1 fix: contrast on the hint text." |
| "Done, with 1 problem" ([lihat](mockups/editor.html?state=partial)) | Edit berhasil, sebagian keluaran gagal | Satu baris per masalah dengan sebab dan aksinya: "Reservation.png wasn't exported: the disk is full. The design itself is safe." |
| "Done, 2 things to check" | Ada temuan yang tidak diperbaiki agen, atau gaya teks yang hilang | Setiap temuan memilih objeknya saat ditekan |
| "Stopped" | Stop | Apa yang disimpan dan dibuang |
| "Stopped after 80 rounds" | Batas giliran tercapai (AGT-43) | "The design so far is kept." dengan "Continue" |
| "Couldn't finish" | Kesalahan provider, atau skrip yang terus gagal | Sebab, apa yang tersimpan, dan "Try again" |
| "No changes" | Hanya jawaban | Tanpa "Show changes" dan "Revert turn" |

**Pemakaian** satu baris di bawah kartu: "1 min 4 s · 38k tokens", dengan rincian saat ditekan: masuk, keluar, cache, jumlah putaran, dan biaya bila backend melaporkannya (AGT-27, AGT-28).

Kartu tetap ada di percakapan. Bila tab Agent tidak terbuka, satu [pesan](EXPERIENCE.md#kabar-dan-tugas) memuat judul yang sama dan aksi "Show".

## Melihat perubahan

![Melihat perubahan satu giliran](mockups/png/06-lihat-perubahan.png)

*Tanda berbilah untuk yang masih seperti dibuat agen. Nila tanpa bilah untuk yang sudah Anda ubah sesudahnya.*

- Dibuka dari kartu hasil. Satu giliran pada satu waktu. `Esc` atau "Done" menutupnya.
- Kanvas menandai objek yang **ditambah** dan **diubah**. Panel mendaftar juga yang **dihapus**, karena tidak dapat ditandai di kanvas.
- Bila giliran itu mengubah beberapa halaman, daftarnya dikelompokkan menurut halaman.
- Anda tetap dapat mengedit selama tampilan ini terbuka. Objek yang Anda ubah berpindah ke nila.
- Bila langkah yang sama sudah di-undo, ia tidak dihitung.

## Mengembalikan satu giliran

![Pengembalian dengan konflik](mockups/png/07-kembalikan-giliran.png)

Menjawab bagian pengembalian dari [OQ-15](decisions-and-handoff.md#oq-15--migrasi-pemulihan-laporan-dan-pengembalian). Dasarnya [ledger giliran](../arch-spine-native-blood/script-agent-mcp.md#mengembalikan-satu-giliran).

```mermaid
flowchart TD
    A[Revert turn] --> B{Ada konflik?}
    B -- tidak --> C[Langsung diterapkan]
    C --> D["Pesan: Reverted Candra's turn. Undo"]
    B -- ya --> E[Dialog: yang pergi, yang dipertahankan dan sebabnya]
    E -- Cancel --> F[Tidak ada yang berubah]
    E -- Revert turn --> G[Diterapkan sebagai satu langkah]
    G --> H[Yang dipertahankan terpilih di kanvas]
    H --> D
```

- **Tidak ada pilihan yang menghapus edit Anda.** INV-9 melarangnya. Bila Anda memang ingin membuang sisanya, objek yang dipertahankan sudah terpilih setelah pengembalian, jadi cukup tekan Delete.
- **Dialog hanya muncul bila ada yang dipertahankan.** Tanpa konflik, pengembalian langsung berlaku karena dapat di-undo.

| Konflik | Kalimat | Hasil |
|---|---|---|
| Anda mengubah apa pun pada objek **buatan** giliran itu: teks, warna, posisi | "You changed the text" | Objek dan induknya dipertahankan |
| Objek buatan agen memuat objek Anda | "It holds Headline" | Dipertahankan |
| Agen lain mengubahnya | "Wulan changed it later" | Dipertahankan |
| Variabel, komponen atau style dipakai layar lain | "Used by 3 layers in Menu" | Definisi dipertahankan |
| Objek yang dihapus atau dipindah agen tidak punya tempat kembali | "Its frame was deleted" | Ditaruh di tingkat teratas halamannya, dan disebut |

- **Objek yang sudah ada sebelum giliran itu** tidak pernah menjadi konflik. Setiap nilainya kembali ke tulisan terakhir yang bukan milik giliran itu, jadi nilai Anda tetap. Kalimat pembuka menyebutnya: "Everything you changed stays."
- **Hitungan di dialog** adalah layer buatan giliran itu dikurangi yang dipertahankan. Contoh di gambar: 24 dibuat, 2 dipertahankan, 22 pergi.
- **Giliran yang sudah dikembalikan** bertanda "Reverted 14.10" dan tombolnya menjadi "Undo revert" selama itu langkah terakhir.
- **Tidak dapat dikembalikan lagi:** setelah dokumen ditutup, atau bila catatannya sudah dibuang karena terlalu tua. Tombolnya mati dengan alasan "Turns can be reverted until you close the document" atau "This turn is too old to revert". Kalimat pertama juga ada di Settings, Chats.
- Selama agen lain bekerja, pengembalian ikut mengantre seperti edit lain. Rencananya dihitung ulang saat gilirannya tiba. Bila konfliknya bertambah, dialog muncul lagi dengan "This changed while you waited."

## Undo dengan dua penulis

Riwayat tetap satu urutan, seperti hari ini. Yang ditambah adalah nama.

- Tooltip tombol: "Undo Candra's step: Draw the form panel (Ctrl+Z)" atau "Undo your move (Ctrl+Z)".
- Saat Ctrl+Z membatalkan langkah **agen**, muncul pesan singkat "Undid Candra's step: Draw the form panel". Langkah Anda sendiri tidak diberi pesan.
- Bila objek yang berubah tidak terlihat, pesan memuat "Show". Kamera tidak bergerak sendiri.

| Ingin | Pakai |
|---|---|
| Mundur langkah demi langkah, siapa pun penulisnya | Undo |
| Membuang seluruh pekerjaan satu giliran, walau sudah lama | Revert turn |
| Menghentikan yang sedang berjalan | Stop |

## Beberapa agen

[Lihat tiga agen](mockups/editor.html?state=multi).

- Kepala panel memuat satu baris per agen, diurutkan: yang butuh jawaban, lalu yang bekerja, lalu yang selesai. Lebih dari tiga: baris selebihnya menjadi "2 more working".
- Baris status memuat bilah setiap agen, jumlahnya, dan jumlah yang butuh Anda: "3 agents · 1 needs you".
- **Menekan nama agen** membawa kamera ke tempatnya dan menyaring percakapan ke agen itu.
- Stop di kepala menghentikan seluruh giliran dan berbunyi "Stop all". Menghentikan satu agen tidak ditawarkan, karena scope pembatalan adalah giliran.
- Agen yang selesai lebih dulu tetap tampil "Done" sampai giliran berakhir. Kartu hasil dibuat satu kali untuk seluruh giliran, dengan satu baris per agen, dan "Revert turn" berlaku untuk seluruhnya.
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
- Agen bekerja pada halaman yang aktif saat giliran dimulai. Karena itu composer menampilkan chip halaman bila dokumen punya lebih dari satu: "On Site". **Pesan yang mengantre memakai halaman saat ia dikirim**, bukan halaman saat gilirannya mulai. Itu permintaan ke arsitektur. Bila ditolak, chip pada pesan antrean berbunyi "On the page that's open when it starts".
- **Menghapus halaman yang sedang dikerjakan agen** meminta keputusan, karena pekerjaan agen yang berhenti tidak dapat di-undo: "Candra is working on “Checkout”. Stop Candra and delete the page?" dengan "Keep working" dan "Stop and delete". Giliran dihentikan dulu, baru halaman dihapus. Undo mengembalikan halaman, bukan gilirannya.

## Izin

![Permintaan izin](mockups/png/08-izin.png)

| Bagian | Isi |
|---|---|
| **Apa** | "Candra wants to run a command", lalu perintahnya utuh dengan huruf kode |
| **Akibat** | Satu kalimat: di mana berjalan dan apa yang dapat disentuhnya |
| **Jawaban** | "Deny", "Allow once", "Don't ask again…" |

- Ketiganya adalah Deny, Allow dan Auto pada AGT-30. "Auto" diganti kata yang menjelaskan akibatnya.
- **Akibatnya ditulis jujur.** Perintah berjalan dengan akun pengguna, dapat mengubah berkas di luar folder, dan dapat memakai internet. Kartu mengatakan itu, tidak hanya folder awalnya.
- **"Don't ask again…"** meminta cakupan sebelum berlaku: "This exact command, in this chat" (bawaan), "Any command, in this chat", atau "Any command, until I remove it in Settings". Daftarnya ada di [Settings, Permissions](mockups/editor.html?state=settings) dan dapat dicabut (SEC-11).
- Tidak ada fokus otomatis ke "Allow once", dan Enter di composer tidak menjawab izin.
- Setelah dijawab, kartu menyusut menjadi satu baris: "You allowed a command · 14.03". Aplikasi sekarang menghapusnya tanpa jejak.
- Bila tab Agent tertutup, baris status menampilkan "Answer". Bila jendela tidak aktif, judul jendela diawali "Needs you ·". Notifikasi OS tidak tersedia di host Windows.

## Klien luar

Agen lewat MCP tampil sama: bilah, nama klien, langkah, dan Stop. Bedanya:

- Namanya nama klien yang dikirim saat `initialize`. Server tidak menyimpan state per koneksi, jadi ini permintaan. Tanpa itu semua klien bernama "Connected app".
- Warnanya diambil dari enam warna yang sama.
- Percakapannya tidak ada di panel. Kepala panel menampilkan "Claude Code, through MCP" dan langkahnya.
- Tidak ada giliran, jadi pembatalannya lewat Undo. Kartu "Revert turn" tidak ditawarkan.

## Yang diumumkan ke pembaca layar

Semua sopan (tidak menyela), kecuali yang diberi tanda.

| Kejadian | Kalimat |
|---|---|
| Giliran mulai | "Candra started." |
| Langkah selesai | Tidak diumumkan satu per satu. Setiap 20 detik paling banyak satu ringkasan: "Candra: 3 steps done." |
| Edit Anda menunggu lebih dari 0,4 detik | "Your change is waiting for Candra." |
| Edit yang menunggu diterapkan | "Applied." |
| Edit gagal diterapkan (menyela) | Kalimat pesan kesalahannya |
| Butuh jawaban (menyela) | "Candra needs your answer: run a command." |
| Selesai, berhenti, gagal | Judul dan kalimat pertama kartu hasil |

Selama presentasi, semua pengumuman ditahan supaya tidak terdengar oleh penonton.

## Yang dibutuhkan dari arsitektur

Semua tersedia atau dapat diturunkan dari kontrak yang ada, kecuali yang ditandai. Yang ditandai adalah permintaan untuk Winston, bukan perubahan arsitektur.

| Kebutuhan | Kontrak | Keadaan |
|---|---|---|
| Status lease dan jumlah edit tertahan | CT-2, proyeksi | Ada |
| Objek dan perubahan dari setiap edit tertahan, dan membuang satu di antaranya | CT-2 | **Diminta.** Tanpa ini: hanya jumlah, dan bayangan digambar UI dari gestur sendiri |
| Asal dan label langkah undo berikutnya | CT-2; transaksi sudah memuat asal dan label | **Diminta** di proyeksi. Tanpa ini: tooltip "Undo" saja |
| Objek yang disentuh satu giliran, menurut halaman dan jenis perubahan | CT-14 | Ada di ledger. **Diminta** sebagai kueri |
| Siapa penulis terakhir objek itu | CT-14 | Sama |
| Rencana pengembalian sebelum diterapkan | CT-14 | Ada |
| Alasan sebuah giliran tidak dapat dikembalikan | CT-14 | Ada; UI wajib menyebutnya |
| Membuang edit tertahan terakhir lewat undo, dan undo yang terikat pada satu langkah | CT-2 | **Diminta.** Tanpa ini: undo mati selama skrip berjalan |
| Kotak teks baru dapat diketik sebelum nodenya ada | CT-2, CT-10 | **Diminta.** Tanpa ini: alat Text mati selama skrip berjalan |
| Pesan mengingat halaman saat dikirim | CT-13 | **Diminta** |
| Batas area pratinjau per agen | CT-9, overlay | **Diminta**: kotak per aliran, karena semua aliran berbagi satu dokumen pratinjau |
| Pesan antrean kembali sebagai draf setelah Stop | CT-13 | **Diminta.** Hari ini dibuang |
| Nama klien MCP dari `initialize`, dikaitkan ke panggilan berikutnya | CT-15 | **Diminta**, tanpa mengubah kontrak klien |
