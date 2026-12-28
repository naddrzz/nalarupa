---
title: "Native Blood: runtime, editor dan konkurensi"
parent_doc: arch-spine-native-blood.md
status: final
created: "2026-12-28"
updated: "2026-12-28"
---

# Native Blood: runtime, editor dan konkurensi

Pendamping [Architecture Spine](arch-spine-native-blood.md). Menjelaskan bagaimana state berpindah, siapa menunggu siapa, dan apa yang terjadi saat gagal. Aturan yang mengikat ada di AD-1, AD-2, AD-5 sampai AD-7, AD-10 dan AD-11.

## Table of Contents

- [Sifat Blood yang membentuk rancangan](#sifat-blood-yang-membentuk-rancangan)
- [Alternatif konkurensi](#alternatif-konkurensi)
- [Peta proses dan thread](#peta-proses-dan-thread)
- [Pesan dan antrean](#pesan-dan-antrean)
- [Transaksi](#transaksi)
- [Undo, redo dan penyesuaian riwayat](#undo-redo-dan-penyesuaian-riwayat)
- [Sesi edit teks](#sesi-edit-teks)
- [Skrip, lease dan pratinjau](#skrip-lease-dan-pratinjau)
- [Identitas dan generasi](#identitas-dan-generasi)
- [Pembatalan dan callback terlambat](#pembatalan-dan-callback-terlambat)
- [Protokol worker](#protokol-worker)
- [Batas memori dan antrean](#batas-memori-dan-antrean)
- [Dua belas skenario](#dua-belas-skenario)
- [Penutupan aplikasi](#penutupan-aplikasi)
- [Padanan mekanisme Go](#padanan-mekanisme-go)
- [Yang harus dibuktikan TV-17](#yang-harus-dibuktikan-tv-17)

## Sifat Blood yang membentuk rancangan

Dibaca dari sumber dan dokumentasi Blood v0.0.25. Belum ada yang dijalankan.

| Fakta | Bukti | Akibat untuk Nalarupa |
|---|---|---|
| Trap di thread mana pun menghentikan executable dengan kode 101. `defer` tidak berjalan | `std/sys/thread.blood`, `docs/guide/traps.md`, `docs/guide/effects.md` | Pekerjaan berbahaya di proses lain. Invariant tidak boleh bergantung pada `defer` saat trap |
| Overflow, indeks di luar batas, potongan UTF-8 yang salah dan pembagian nol adalah trap | `docs/guide/traps.md` | Parser memakai akses `Option` dan aritmetika terperiksa |
| Setiap nilai punya satu pemilik, tanpa rujukan tersembunyi | `docs/guide/ownership.md` | Satu penulis; pesan memindahkan nilai |
| Parameter meminjam baca, `mut` meminjam eksklusif, `move` memindahkan | sama | Batas API menyatakan siapa pemilik setelah panggilan |
| `Shared<T>` bersifat linear dan wajib dilepas eksplisit | `std/sync/shared.blood` | Berbagi dipakai jarang, untuk blok besar yang tidak berubah |
| Closure yang menangkap nilai tidak dapat disimpan. Tidak ada `dyn` | `skills/blood/references/language.md` | Perintah dan event adalah enum, bukan callback tersimpan |
| `service` dan `layer` menyediakan antarmuka yang dapat diganti | `docs/guide/effects.md` | Batas OS dan pengganti untuk tes |
| Keluar dari `scope` menunggu semua anak | `docs/guide/concurrency.md` | Pekerjaan berumur panjang di-fork di scope terluar, bukan di handler UI |
| Pembatalan membangunkan `sleep`, kanal dan soket, tetapi bukan semua primitif dan bukan panggilan C | sama | Setiap penantian lain memiliki batas waktu |
| `par_for` tetap mengunjungi semua item setelah dibatalkan | sama | Raster memeriksa pembatalan per ubin |
| Panggilan C memegang slot pekerja | sama | Jaringan OS memakai mode asinkron |
| `Map` tidak tahan kunci bermusuhan | `docs/blood-defaults.md` | `SecureMap` untuk data luar |
| Tidak ada hook untuk crash | pencarian sumber | stderr dialihkan ke berkas saat mulai |
| Memori bersama baca-tulis ditolak di Windows (`ENOSYS`) | `std/sys/shared_rw_map.blood` | Piksel dari `worker` dikirim lewat pipa lebih dulu; memori bersama butuh modul `platform.windows` |

**Kesalahan dibagi tiga:**

| Jenis | Bentuk | Contoh | Penanganan |
|---|---|---|---|
| Diharapkan | `fails` dengan tipe domain | Node tidak ditemukan, disk penuh, berkas rusak | Pesan ke pemanggil, state tidak berubah |
| Sumber daya | `fails` atau batas yang tercapai | Heap skrip 64 MiB, batas ukuran impor | Pekerjaan digagalkan |
| Bug | Trap | Invariant model dilanggar | `worker`: mulai ulang. `app`: crash, lalu salinan pemulihan |

## Alternatif konkurensi

| Alternatif | Kelebihan | Mengapa tidak |
|---|---|---|
| Kunci engine dan gerbang edit seperti Go | Terbukti perilakunya | Benar hanya bila setiap pemanggil mematuhi urutan kunci. Render dan jaringan mudah kembali masuk ke dalam kunci |
| Dokumen di dalam `Shared<Mutex<T>>` | Sederhana di awal | Sama dengan di atas, ditambah trap saat masuk ulang |
| Pohon immutable dan compare-and-swap | Pembaca bebas | Biaya kepemilikan di setiap simpul (lihat [model dokumen](document-and-format.md#alternatif)) |
| CRDT atau operational transform | Penyuntingan banyak orang | Penyuntingan bersama antar-manusia di luar scope. Urutan tunggal sudah tersedia di satu proses |
| Event sourcing sebagai penyimpanan utama | Riwayat lengkap | Berkas pengguna harus berupa isi, bukan log. Kompaksi menjadi pekerjaan tetap |
| Proses terpisah untuk engine | Isolasi penuh | Setiap gerak pointer melintasi proses |
| **Satu penulis dengan kotak pesan** | Urutan total, tanpa kunci bersama, cocok dengan kepemilikan Blood, mudah dimodelkan | Dipilih. Biayanya: semua pembacaan lewat proyeksi atau salinan |

## Peta proses dan thread

| Pelaksana | Jumlah | Memiliki | Boleh menunggu | Tidak pernah |
|---|---|---|---|---|
| **UI thread** | 1 | Jendela, kamera, fokus, proyeksi terakhir, teks yang sedang diketik | Event OS | Menunggu Editor, disk atau jaringan |
| **Editor** | 1 | Dokumen, riwayat, seleksi, pratinjau, lease, layout, indeks geometri, ledger | Kotak pesannya sendiri | Menunggu balasan siapa pun |
| **Renderer** | 1 | Scene, ubin, cache piksel, jadwal | Kotak pesannya | Membaca dokumen, menunggu UI |
| **Pekerja CPU** | Mengikuti jumlah inti | Satu ubin, satu encode atau satu ekspor | – | Memegang state antar-pekerjaan |
| **Agent hub** | 1 | Percakapan, giliran, izin, antrean | Kotak pesannya | Memblokir pada jaringan |
| **Run agen** | Satu per agen aktif | Aliran provider, panggilan tool berjalan | Jaringan, hasil tool | Mengubah state hub langsung |
| **MCP** | Satu penerima, tugas per permintaan dengan batas | Soket | Editor, hub | – |
| **Pengawas `worker`** | Satu tugas per proses | Pipa, batas waktu, penghentian paksa | Pipa | Menyentuh dokumen |
| **Penulis berkas** | 1 | Antrean tulis, kunci sesi | Disk | Menahan snapshot lebih dari satu per tujuan |
| **Unduhan** | Kecil, tetap | Permintaan HTTP | Jaringan | Menyentuh dokumen |
| **`worker` skrip** | Satu per `execute`, sebagian dihangatkan | VM, salinan dokumen | stdin | Berbagi state antar agen |
| **`worker` pratinjau** | 1 | Satu dokumen pratinjau, satu sesi VM per aliran | stdin | Mengubah dokumen |
| **`worker` impor** | Satu per impor | Data mentah | stdin | – |
| **`worker` gambar** | 1 | Perangkat GPU, raster setelah E03 | stdin | – |

```mermaid
flowchart TD
    UI["UI thread"] -- "perintah, tanpa menunggu" --> ED["Editor"]
    UI -- "kamera, terbaru saja" --> RD["Renderer"]
    ED -- "proyeksi, terbaru saja" --> UI
    ED -- "delta scene, dipindah" --> RD
    RD -- "ubin, dipindah" --> UI
    RUN["Run agen"] -- "panggil tool, menunggu balasan" --> ED
    MCP["Tugas MCP"] -- "panggil tool, menunggu balasan" --> ED
    RUN -- event --> HUB["Agent hub"]
    HUB -- "delta transkrip" --> UI
    ED -- "salinan dokumen" --> SV["Pengawas worker"]
    SV -- "operasi atau gagal" --> ED
    SV <--> W1["worker"]
    ED -- "snapshot, dipindah" --> ST["Penulis berkas"]
    ST -- "selesai atau gagal" --> ED
    DL["Unduhan"] -- "aset siap, bertiket" --> ED
```

*Yang menunggu balasan hanya run agen, tugas MCP dan pengawas `worker`. UI, Editor, Renderer dan hub tidak pernah menunggu, karena setiap kirimannya langsung selesai: masuk, menggantikan yang lama, atau ditolak. Menurut rancangan, lingkaran tunggu tidak ada. TV-17 harus membuktikannya.*

**Kepemilikan berpindah hanya lewat pesan.** Snapshot dokumen, delta scene, ubin dan hasil unduhan dipindahkan (`move`). Pengirim tidak dapat memakainya lagi, dan penerima yang membuang pesan melepas memorinya.

**Membangunkan UI.** UI standar tidak memiliki cara mengirim isi kanal sebagai pesan UI. Pola yang dipakai: pengirim menaruh nilai di kanal, mengirim event kosong ke loop jendela, lalu loop `Runner` milik aplikasi mengosongkan kanal. Editor dan yang lain di-fork di scope yang membungkus loop itu. Di Windows, loop berhenti saat pengguna menarik bilah judul atau dialog OS terbuka, jadi tidak ada pekerjaan yang boleh bergantung pada UI untuk maju.

## Pesan dan antrean

| Jalur | Isi | Kapasitas | Saat penuh |
|---|---|---|---|
| **UI ke Editor, kendali** | Stop, tutup, batal gestur | Jalur tersendiri, dibaca lebih dulu | Tidak dapat penuh: satu slot per jenis |
| UI ke Editor, perintah | Enum perintah, termasuk mulai dan selesai gestur | 256 | Perintah ditolak dengan pesan terlihat |
| UI ke Editor, gerak gestur | Posisi terakhir **untuk satu gestur** | 1 per gestur | Diganti |
| Editor ke UI | Proyeksi | 1 | Digabung dengan yang belum dibaca, bukan dibuang (APP-7) |
| Editor ke UI, hasil perintah | ID, berhasil atau gagal beserta sebab | 256 | Digabung menjadi satu pesan ringkas |
| Editor ke Renderer | Delta scene dan overlay | 1 | Digabung |
| UI ke Renderer | Kamera | 1 | Diganti |
| Renderer ke UI | Ubin satu generasi | Dua generasi | Generasi yang belum diambil diganti yang lebih baru |
| Editor ke pengawas `worker` | Permintaan | 1 per `worker` | Tidak terjadi: satu permintaan pada satu waktu |
| Pengawas ke Editor | Hasil | Jalur kendali | Satu slot per permintaan |
| Unduhan, penulis berkas ke Editor | Selesai atau gagal | Sebanyak pekerjaan yang berjalan | Tidak terjadi |
| Tool ke Editor | Permintaan dengan kanal balasan | 32 | Pemanggil menunggu dalam scope-nya |
| Run ke hub | Event bernomor | 1.024 | Run menunggu; aliran jaringan ikut melambat |
| Hub ke UI | Delta transkrip dari nomor urut | 1 | UI meminta ulang dari nomor terakhir |
| Ke penulis berkas | Satu slot per tujuan | 1 per berkas | Terbaru menang |

Kapasitas adalah nilai awal. Yang mengikat ialah perilaku saat penuh, dan aturan bahwa pengiriman oleh UI, Editor, Renderer dan hub tidak pernah memblokir.

**Tiga jenis permintaan ke Editor:**

- **Perintah** mengubah state. Dibuat oleh UI, CLI, tool, tempel dan impor. Semuanya enum yang sama (APP-1). **Setiap perintah membawa ID sasarannya**, diambil dari proyeksi yang dilihat pengguna saat menekan tombol. Editor tidak pernah menafsirkan "seleksi sekarang" saat perintah akhirnya dijalankan.
- **Kueri** menghasilkan nilai milik pemanggil. Contoh: `get_editor_state`, isi satu node untuk Inspector.
- **Gestur** terdiri atas perintah mulai, gerak, dan perintah selesai. Perintah selesai membawa posisi terakhir dan modifier, sehingga hasilnya tidak bergantung pada gerak yang sempat digabung.

**Proyeksi untuk UI** memuat judul, halaman aktif, status kotor, seleksi, kotak dan bentuk terpilih, layer yang berubah sejak proyeksi yang terakhir dibaca, status lease dan jumlah edit tertahan, serta boleh atau tidaknya undo. UI tidak pernah menerima dokumen.

**Urutan yang dijamin:** perintah dari satu pengirim diproses menurut urutan kirim. Balasan sebuah perintah dikirim sebelum atau bersama proyeksi yang memuat akibatnya. Seleksi bukan mutasi dokumen, jadi ia berubah seketika walau ada edit tertahan.

## Transaksi

**Isi transaksi:** ID, asal (pengguna, agen, klien luar, sistem), giliran, label, kunci penggabungan, daftar operasi, daftar kebalikan, dan himpunan `(node, properti)` yang tersentuh.

**Operasi dasar:** sisip subtree, lepas subtree, pindah, tulis atau hapus properti, tulis data terstruktur (override, rentang teks, style, varian), tulis definisi (variabel, style, set varian, library), dan operasi halaman. Perintah tingkat tinggi seperti align, group atau tempel selalu diterjemahkan ke operasi ini.

```mermaid
sequenceDiagram
    participant P as Pemanggil
    participant E as Editor
    participant D as doc
    participant R as Renderer
    participant U as UI
    P->>E: Perintah(ID, epoch, isi)
    E->>E: periksa epoch, lease, cakupan agen
    E->>D: terapkan operasi satu per satu
    alt satu operasi gagal
        D-->>E: sebab
        E->>D: terapkan kebalikan, urutan terbalik
        E-->>P: gagal, dokumen sama persis
    else semua berhasil
        D-->>E: kebalikan dan himpunan tersentuh
        E->>E: catat riwayat, ledger, penanda isi
        E->>E: layout untuk bagian yang tersentuh
        E-->>P: berhasil, ID yang dibuat
        E->>R: delta scene (epoch, revisi)
        E->>U: proyeksi (revisi)
    end
```

| Hal | Aturan |
|---|---|
| **Validasi** | Setiap operasi memeriksa schema, kedalaman dan keberadaan sebelum menulis (DOC-6, DOC-7) |
| **Transaksi kosong** | Tidak menambah langkah undo dan tidak menaikkan revisi |
| **Batch** | Satu transaksi. Kegagalan satu item membatalkan semuanya (EDT-7) |
| **Penggabungan** | Transaksi dari asal dan giliran yang sama, dengan kunci dan himpunan sama, digabung ke langkah terakhir. Simpan, undo dan transaksi lain memutusnya (EDT-3, EDT-4) |
| **Baseline simpan** | Penanda isi saat simpan berhasil. Lihat [pemilik state](document-and-format.md#pemilik-state) |
| **Perubahan sistem** | Aset tiba dan hasil pena mengubah isi tanpa langkah undo. Font tiba hanya mengubah gambar |
| **Biaya** | Sebanding dengan jumlah yang berubah, bukan ukuran dokumen |

**Gestur** adalah transaksi terbuka. Saat dimulai, Editor mencatat nilai awal setiap properti yang disentuh. Setiap gerak menimpa nilai sekarang. Selama berlangsung gestur hanya menulis properti; pindah induk dan urutan baru terjadi saat dilepas, dan sebelumnya hanya tampil sebagai garis bantu. Selesai berarti satu transaksi. `Esc` mengembalikan nilai awal (EDT-35). Gestur yang berakhir di posisi semula tidak meninggalkan langkah.

## Undo, redo dan penyesuaian riwayat

Riwayat adalah dua tumpukan transaksi. Seratus langkah terakhir selalu disimpan (EDT-1). Langkah di atas itu dibuang bila anggaran memori terlampaui. Undo menerapkan kebalikan dan memindahkan langkah ke redo. Subtree yang dilepas dipindahkan ke catatan riwayat, bukan disalin.

Riwayat hanya disesuaikan dalam dua keadaan. Keduanya fungsi yang sama untuk semua epic.

**1. Commit asing di tengah gestur: seolah terjadi sebelum gestur dimulai.** Transaksi asing `F` tiba saat gestur `G` terbuka. Untuk setiap `(node, properti)` yang disentuh keduanya:

- nilai sebelum milik `F` diganti nilai awal `G`;
- nilai awal `G` diganti nilai yang ditulis `F`.

```mermaid
flowchart LR
    A["x = 10<br/>drag dimulai"] --> B["drag ke 40"]
    B --> C["agen menulis 100"]
    C --> D["langkah agen: 10 ke 100<br/>nilai awal drag: 100"]
    D --> E["drag selesai di 130<br/>langkah drag: 100 ke 130"]
    E --> F["undo: 100"]
    F --> G["undo: 10"]
```

*Kedua perubahan bertahan dan dapat dibatalkan terpisah (EDT-6). Hasilnya sama dengan gabungan tiga arah di Go.*

| `F` melakukan | Akibat pada gestur `G` |
|---|---|
| Menulis properti lain, atau node lain | Tidak ada |
| Menghapus node yang sedang ditarik, atau induknya | Gestur berakhir dan dilaporkan (EDT-9). Subtree yang dihapus disimpan dengan nilai awal `G`, sehingga undo mengembalikan keadaan sebelum drag |
| Memindahkan node yang sedang ditarik | Gestur berakhir dan dilaporkan |
| Menyisipkan atau mengurutkan saudara | Tidak ada. Tempat dicatat menurut saudara sebelumnya, bukan nomor urut |

**2. Perubahan sistem: seolah selalu ada sejak node itu dibuat.** Hasil pena AI menulis node tanpa langkah undo. Nilai itu dimasukkan ke setiap catatan riwayat yang memuat node yang sama: properti yang ditulis sistem dikeluarkan dari langkah lama, dan subtree tersimpan ikut diperbarui. Undo karena itu tidak pernah memunculkan gambar setengah jadi (AGT-36). Aset yang selesai diunduh tidak memerlukan ini, karena hanya tabel aset yang berubah (AD-15).

**Pengembalian giliran bukan penyesuaian.** Ia transaksi biasa di puncak tumpukan. Bila pengguna menulis 20, agen menulis 100, lalu giliran dikembalikan ke 20, tiga kali undo menghasilkan 100, 20, lalu nilai semula.

Undo diabaikan selama gestur, sama seperti Go. Undo yang diminta selama lease ikut antrean.

## Sesi edit teks

Teks yang sedang diketik adalah **draf milik Editor**, bukan milik UI dan bukan mutasi dokumen.

- UI meneruskan ketikan dan komposisi IME. Editor memperbarui draf, dan Renderer menggambar node dengan draf itu.
- Draf tetap berjalan selama lease, karena dokumen tidak berubah.
- Draf menjadi satu transaksi saat sesi berakhir, saat fokus pindah, dan **sebelum Save**. Ctrl+S di tengah mengetik menyimpan teks yang terlihat.
- Draf ikut masuk salinan pemulihan.
- Bila agen mengubah teks node yang sama selama sesi, draf pengguna menang saat commit. Bila node itu dihapus, pengguna diberi tahu dan teks drafnya tetap dapat disalin.

Kotak pesan agen memakai mesin edit yang sama, tetapi drafnya milik hub, bukan dokumen (AGT-42).

## Skrip, lease dan pratinjau

**Lease** adalah izin tunggal bagi satu panggilan `execute` untuk mengusulkan perubahan atas revisi tertentu. Hanya satu lease berlaku pada satu waktu; yang lain mengantre menurut urutan datang.

```mermaid
sequenceDiagram
    participant A as Agen atau klien MCP
    participant E as Editor
    participant W as worker skrip
    participant U as Pengguna
    A->>E: execute(sumber, agen, giliran)
    E->>E: beri lease L, revisi 42
    E->>W: salinan dokumen, sumber, global, seed, batas
    W->>W: jalankan, host functions bekerja pada salinan
    U->>E: ubah judul
    E->>E: tahan dalam antrean, L masih berlaku
    alt selesai
        W-->>E: operasi, laporan, global, permintaan ekspor
        E->>E: L berlaku, epoch dan revisi cocok
        E->>E: commit sebagai satu transaksi
        E->>E: jalankan antrean: judul berubah
        E-->>A: laporan
    else Stop, batas waktu, gagal, atau worker mati
        U->>E: Stop
        E->>E: cabut L, dokumen tidak pernah berubah
        E->>E: jalankan antrean: judul berubah
        E->>W: hentikan
        E-->>A: dibatalkan, editId
    end
```

- **Selama lease**, semua mutasi dokumen menunggu dalam antrean tertahan: perintah pengguna, undo, gerak gestur dan hasil pena. Pan, zoom, seleksi, mengetik draf, kueri, dan ekspor tetap berjalan.
- **Antrean tertahan** dibatasi 4.096 perintah setelah digabung. Nudge berulang pada sasaran yang sama digabung menjadi satu. Bila penuh, input berikutnya ditolak dengan pesan. Stop dan hasil skrip tidak lewat antrean ini.
- **Save berurutan dengan edit yang mendahuluinya.** Bila tidak ada edit tertahan, Save berjalan seketika atas dokumen sebelum skrip. Bila ada, Save menunggu gilirannya supaya berkas memuat edit itu.
- **Edit tertahan dihitung sebagai perubahan belum tersimpan** dan ikut salinan pemulihan: Editor menerapkannya pada salinan dokumen sebelum menyerahkannya ke penulis berkas.
- **Edit tertahan** yang tidak dapat diterapkan setelah commit, misalnya karena node-nya dihapus skrip, dilaporkan ke pengguna (EDT-9).
- **Global per agen**, `editId`, penanda placeholder dan permintaan pena baru disimpan saat commit.
- **Tangkapan layar dan ekspor** yang diminta skrip dijalankan setelah commit dari snapshot commit itu. Kegagalannya ditulis di laporan dan tidak membatalkan edit.
- **Panggilan bersarang.** Host function tidak pernah memanggil Editor, jadi `execute` tidak dapat masuk ulang. Skrip yang mencoba memicu `execute` lain hanya dapat melakukannya lewat antrean lease.

**Pratinjau langsung** (SCR-16):

```mermaid
flowchart LR
    T["Potongan teks model"] --> C["Pemotong pernyataan lengkap"]
    C --> S{"Hanya menambah di akhir?"}
    S -- ya --> K["Jalankan pernyataan baru di sesi yang sama"]
    S -- tidak --> Z["Mulai ulang sesi dari salinan dokumen"]
    Z --> K
    K --> P["Operasi pratinjau"]
    P --> V["Editor: dokumen pratinjau = dokumen + operasi"]
    V --> R["Renderer menggambar pratinjau"]
    F["Panggilan final"] --> L["Sesi pratinjau dibuang, VM baru, seed sama"]
    L --> X["Commit"]
```

*Pratinjau adalah dokumen kedua yang hanya untuk dilihat. ID node sama dengan hasil akhir karena seed yang sama (SCR-17).*

**Aturan pratinjau:**

1. **Satu dokumen pratinjau untuk semua aliran.** Semua aliran berjalan di satu `worker` pratinjau, bergantian, masing-masing dengan sesi VM sendiri. Dua agen yang memanggil `FindEmptySpace` karena itu melihat hasil satu sama lain.
2. **Disusun ulang setelah setiap commit**, dari siapa pun asalnya: pengguna, agen lain, klien luar atau sistem.
3. **Mencocokkan panggilan final dengan alirannya:** menurut ID panggilan bila ada. Claude Code CLI memanggil lewat MCP tanpa ID aliran, jadi dicocokkan menurut agen yang sama dan awalan sumber yang sama, seperti `takeStream` di Go.
4. **Font dan aset sama.** Daftar font beserta generasinya, dan status aset, dikirim bersama salinan dokumen. `worker` tidak mencari font sendiri. Kotak yang dihitung `worker` hanya dipakai skrip; Editor menghitung ulang layout setelah menerapkan operasi.

Aliran yang berakhir tanpa panggilan final membuang pratinjaunya. Dokumen pratinjau tidak pernah disimpan, diekspor atau masuk riwayat.

## Identitas dan generasi

| Identitas | Dibuat oleh | Hidup selama | Dipakai untuk |
|---|---|---|---|
| Epoch dokumen | Editor | Dokumen terbuka | Membuang frame, unduhan dan skrip dokumen lama |
| Revisi | Editor | Epoch | Naik saat isi berubah. Mencocokkan snapshot dan lease |
| Generasi gambar | Editor | Epoch | Naik saat apa pun yang terlihat berubah: isi, pratinjau, draf teks, font, aset, shader, halaman. Mencocokkan scene, ubin dan overlay |
| Transaksi | Editor | Epoch | Riwayat, ledger |
| Chat | Agent hub | Sesi tersimpan | Berkas sesi |
| Giliran | Agent hub | Satu pesan sampai semua agennya selesai | Atribusi, pengembalian, pembatalan |
| Run | Agent hub | Satu agen dalam satu giliran | Urutan event |
| Agen | Agent hub, unik lintas proses | Chat | Cakupan, warna, jalur MCP |
| Panggilan tool | Provider, atau hub bila kosong | Run | Mencocokkan hasil |
| Aliran | Sama dengan panggilan tool | Sampai panggilan final | Pratinjau |
| Lease | Editor | Satu `execute` | Menolak hasil terlambat |
| Generasi pembatalan | Pemilik scope | Scope | Menolak callback terlambat |

**Aturan penerimaan.** Hasil latar diterapkan hanya bila epoch sama, scope belum dibatalkan, dan syarat khususnya terpenuhi: lease cocok untuk skrip, aset masih dirujuk untuk unduhan, hash layar sama untuk penilaian. Hasil yang ditolak dihitung di trace, tidak diam-diam hilang.

## Pembatalan dan callback terlambat

```mermaid
flowchart TD
    APP["Scope aplikasi"] --> DOC["Scope dokumen (epoch)"]
    APP --> CHAT["Scope chat"]
    CHAT --> TURN["Scope giliran"]
    TURN --> R1["Run utama"]
    TURN --> R2["Run anak"]
    TURN --> PEN["Pena AI"]
    R1 --> NET["Permintaan jaringan"]
    R1 --> TOOL["Panggilan tool"]
    TOOL --> LS["Lease dan worker"]
    TOOL --> WEB["Browser"]
    DOC --> EXPO["Ekspor"]
    DOC --> DLD["Unduhan aset"]
    DOC --> RND["Pekerjaan render"]
```

*Membatalkan satu simpul membatalkan semua di bawahnya.*

| Yang dibatalkan | Cara berhenti | Batas |
|---|---|---|
| Aliran provider | Batalkan lewat klien OS, buang callback bergenerasi lama | 5 detik total (QLT-20) |
| Skrip | Cabut lease seketika, lalu hentikan proses | Lease: seketika. Proses: 5 detik (SCR-11) |
| CLI eksternal | Tutup stdin, hentikan pohon proses | 5 detik |
| Browser | Tutup halaman, hentikan pohon proses | 5 detik |
| Ekspor | Diperiksa per ubin dan per halaman; berkas sementara dihapus | Sebelum langkah berikutnya |
| Izin tertunda | Dijawab "ditolak karena berhenti" | Seketika |

**Callback dari OS.** WinHTTP dan URLSession dapat memanggil balik setelah dibatalkan, dari thread yang bukan milik Blood. Trap di callback mematikan aplikasi. Karena itu callback hanya menyalin byte ke penampung yang sudah dialokasikan dan memberi tanda. Penampung hidup sampai OS menyatakan handle ditutup. Tugas pembaca memeriksa generasi sebelum meneruskan byte.

**Kelaparan.** Editor memproses satu perintah pada satu waktu dan membagi pekerjaan panjang: layout seluruh dokumen saat buka dikerjakan sebelum epoch ditayangkan, dan layout halaman lain menyusul bertahap. Render ubin yang terlihat didahulukan. Ekspor memakai sebagian pekerja, tidak pernah semuanya.

## Protokol worker

| Hal | Aturan |
|---|---|
| **Cara mulai** | Binary yang sama dengan argumen peran internal. Tanpa konsol. Peran tidak dapat dipakai untuk membuka jendela |
| **Saluran** | stdin dan stdout berbingkai: panjang, jenis, ID permintaan, isi biner. stderr untuk diagnostik |
| **Batas** | Ukuran pesan, waktu, dan memori per jenis pekerjaan. Pesan rusak menghentikan `worker` |
| **Isi masuk** | Hanya data yang dibutuhkan: salinan dokumen, sumber, byte berkas, daftar gambar. Tanpa jalur dokumen pengguna kecuali untuk aset yang diizinkan |
| **Isi keluar** | Operasi, laporan, piksel, draf. Diperiksa ulang oleh penerima seperti data luar |
| **Environment** | Dibersihkan. Kunci API tidak diwariskan |
| **Mati** | Pekerjaan berjalan digagalkan dengan sebabnya. `worker` baru dimulai saat dibutuhkan |
| **Mati berulang** | Setelah tiga kali untuk masukan yang sama, masukan itu ditolak sampai berubah |
| **Isolasi agen** | `execute` tidak pernah berbagi proses dengan agen lain tanpa dimulai ulang. `worker` pratinjau dipakai bersama, tetapi hasilnya selalu dibuang |
| **CLI dan tes** | Kontrak yang sama dapat dijalankan di dalam proses |

**Pekerjaan mana di proses mana:**

| Pekerjaan | Proses | Sejak | Alasan |
|---|---|---|---|
| Skrip `execute`, pratinjau, script node | `worker` | E07 | Kode pengguna dan model |
| Clipboard luar, `.fig`, PDF, HTML, SVG sebagai node | `worker` | E17, E15 | Data luar, tidak peka waktu |
| Terjemahan dan eksekusi shader | `worker` | E05 | Driver dan sumber luar |
| Dekode gambar dan pengurai SVG untuk isian gambar | `app` di E01 dan E02, lalu `worker` | E03 | Mengikuti raster |
| Raster dokumen | `app` di E01 dan E02, lalu `worker` | E03 | APP-13; peka waktu, jadi diukur dulu |
| Codec milik sendiri: JSON 2.19, `.pen`, container dan JSON native | `app` | E01, E03, E14 | Menentukan waktu buka (OKR-6). Satu lexer yang di-fuzz |
| Pembaca font, shaping, layout | `app`, dan salinannya di `worker` | E01, E04 | Dibutuhkan di setiap edit |
| SSE, HTTP dan JSON-RPC | `app` | E08, E10 | Pembaca kecil milik sendiri, di-fuzz |

Baris yang tetap di `app` adalah sisa risiko: bug di sana menutup aplikasi, dan yang melindungi pekerjaan adalah salinan pemulihan. Maintainer menerima sisa risiko ini di [OQ-21](open-decisions-and-handoff.md#oq-21--proses-kedua-untuk-pekerjaan-berisiko).

**Raster di `worker` (mulai E03).** Daftar gambar dan piksel dikirim lewat pipa lebih dulu, karena itu tidak butuh kode OS baru. Hanya bila pipa melanggar OKR-5, memori bersama ditambahkan lewat modul `platform.windows`. Bila keduanya tidak cukup, maintainer memilih antara pengecualian APP-13 untuk raster atau target performa lain.

## Batas memori dan antrean

| Sumber pertumbuhan | Batas |
|---|---|
| Snapshot dokumen | Paling banyak satu per tujuan simpan, satu per ekspor aktif, satu per `worker` skrip |
| Riwayat | 100 langkah selalu disimpan. Di atas itu, langkah tertua dibuang bila anggaran byte terlampaui |
| Edit tertahan | 4.096 perintah |
| Ledger giliran | Anggaran byte per dokumen. Giliran yang dibuang tidak lagi menawarkan pengembalian, dan UI mengatakannya (KNF-28) |
| Ubin, gambar, glyph, shader | Lihat [anggaran cache](graphics-and-type.md#cache-dan-anggaran) |
| Transkrip | Di disk; memori menyimpan bagian terakhir |
| Pesan | Kapasitas per kanal, lihat [pesan dan antrean](#pesan-dan-antrean) |
| Badan permintaan MCP | 64 MiB, seperti hari ini |

## Dua belas skenario

| # | Skenario | Perpindahan state | Pemilik | Bila gagal |
|---|---|---|---|---|
| 1 | **Pengguna menarik objek ketika agen mengedit** | Gestur terbuka. Lease diberikan atas state sekarang. Gerak gestur itu ditahan, terbaru menang. Commit agen, riwayat disesuaikan, gerak terakhir diterapkan | Editor | Node yang ditarik dihapus agen: gestur berakhir, pengguna diberi tahu (EDT-9) |
| 2 | **Stop saat JavaScript berjalan** | Lease dicabut, antrean pengguna dijalankan, `worker` dihentikan | Editor, lalu hub | `worker` tidak menjawab: proses dimatikan. Hasilnya, bila tiba, ditolak karena lease |
| 3 | **Dokumen baru dibuka saat render lama berjalan** | Dokumen baru dimuat, epoch naik, scene lama dilepas | Editor, Renderer | Ubin epoch lama dibuang di Renderer dan di UI. Dokumen baru gagal dimuat: epoch tidak naik |
| 4 | **Save As ketika pratinjau aktif** | Edit tertahan yang mendahuluinya diterapkan lebih dulu. Snapshot dari dokumen, bukan pratinjau. Berkas ditulis. Jalur berubah. Pratinjau disusun ulang dari folder baru | Editor, penulis berkas | Berkas baru dan salinan gambar dihapus, jalur dan status tetap (MIG-12) |
| 5 | **Undo ketika aset selesai diunduh** | Undo menerapkan kebalikan. Aset memperbarui tabel. Keduanya tidak saling menulis ulang | Editor | Node sudah tidak ada: isi tetap di gudang, dibersihkan nanti |
| 6 | **Dua agen anak mengedit bagian berbeda** | Lease bergantian. Cakupan container diperiksa di salinan dan sekali lagi saat commit | Editor | Tulisan ke luar cakupan menggagalkan panggilan itu saja |
| 7 | **Ekspor gagal setelah transaksi berhasil** | Commit tetap. Kegagalan masuk laporan. Berkas yang sudah jadi didaftar | Tugas ekspor | Berkas setengah jadi tidak pernah muncul di nama akhirnya (EXP-14) |
| 8 | **Autosave bersamaan dengan edit** | Snapshot revisi 90, ditambah draf teks dan edit tertahan, dipindah ke penulis. Edit berlanjut ke 95. Autosave berikutnya mengambil 95 | Editor, penulis berkas | Disk penuh: salinan lama tetap ada, pengguna diberi tahu sekali |
| 9 | **Aplikasi ditutup saat provider masih streaming** | Lihat [penutupan](#penutupan-aplikasi). Pengguna memutuskan soal simpan lebih dulu, lalu giliran dibatalkan dan edit tertahan diterapkan | UI, hub | Lewat 3 detik: chat ditulis apa adanya, proses anak dimatikan |
| 10 | **Perangkat GPU hilang saat kanvas digambar** | Dokumen dan ubin CPU tidak terpengaruh. Host UI membuat ulang perangkat, ubin diunggah lagi. Shader: `worker` dimulai ulang | Renderer, UI | Shader tetap gagal: hasil terakhir dipakai, lalu arsir kesalahan (GFX-16) |
| 11 | **Dialog izin terbuka ketika agen dibatalkan** | Izin dijawab "berhenti", kartu ditutup dengan alasan, panggilan tool gagal | Hub | Jawaban pengguna yang datang terlambat diabaikan karena ID izin tidak berlaku |
| 12 | **Pengembalian satu giliran setelah pengguna mengedit** | Rencana dihitung dari ledger. Setiap nilai kembali ke tulisan terakhir yang bukan milik giliran itu. Konflik struktur didaftar, lalu satu transaksi | Editor | Pengguna membatalkan: tidak ada yang berubah |

## Penutupan aplikasi

1. **UI** menerima permintaan tutup dan menahannya.
2. **Dialog** muncul bila dokumen kotor: Cancel, Don't save, Save (UIX-4). Edit tertahan dan draf teks dihitung sebagai kotor. Ekspor berjalan: tawarkan menunggu atau membatalkan (APP-14). Cancel tidak menghentikan apa pun, termasuk agen.
3. **Hub** berhenti menerima pesan, membatalkan scope chat, dan menunggu paling lama 3 detik (APP-4).
4. **Editor** mencabut lease, menerapkan edit tertahan, dan mengubah draf teks menjadi transaksi. Bila dokumen yang tadinya bersih menjadi kotor karena agen sempat commit, dialog langkah 2 muncul lagi.
5. **MCP** menutup penerima. Permintaan berjalan dijawab gagal.
6. **Penulis berkas** menyelesaikan simpan, sesi dan pengaturan yang tertunda. Save yang gagal membatalkan penutupan dan menampilkan sebabnya.
7. `worker`, browser dan CLI dihentikan bersama turunannya.
8. Salinan pemulihan dihapus bila dokumen bersih atau pengguna memilih tidak menyimpan. Kunci sesi dilepas.
9. Jendela ditutup, proses keluar.

Keluar paksa oleh OS melewati semua langkah ini. Yang menyelamatkan pekerjaan adalah salinan pemulihan. Saat logoff Windows, host UI mengirim event keluar tetapi tidak dapat menahan logoff, jadi penyimpanan sebelum logoff tidak terjamin. Itu masuk daftar [kesenjangan host](security-and-platform.md#kesenjangan-host-ui).

## Padanan mekanisme Go

| Mekanisme Go | Tugasnya hari ini | Di Blood | Perilaku yang harus sama |
|---|---|---|---|
| `EditGate` | Edit pengguna menunggu skrip | Lease dan antrean Editor | Edit tidak hilang di urutan mana pun |
| `Engine.mu` | Menjaga semua state | Tidak ada. Editor adalah satu-satunya pemilik | – |
| `Dispatch` | Satu pintu perintah berbasis nama dan JSON | Enum perintah bertipe. Nama lama hanya di CLI dan `replay` | Hasil dan pesan kesalahan perintah |
| `CallTool` | Tool agen; `execute` berjalan tanpa kunci | Kueri atau lease | Poll, render dan Stop tetap menjawab |
| `ExecuteWithin` | Pratinjau CLI dengan anggaran waktu | `worker` dengan batas berbeda, tanpa commit | Laporan `exec --preview` |
| `ToolOut.Finish` | Tangkapan layar dan ekspor setelah kunci dilepas, menunggu aset 12 detik | Tugas ekspor atas snapshot commit | Batas 12 detik, teks tambahan, edit tidak dibatalkan |
| `SnapshotForRender` | Sinkron scene di dalam kunci, raster di luar | Delta scene dikirim setelah commit | Frame sesuai revisi |
| `TrySnapshotForRender` | Gagal cepat bila sibuk, pakai frame lama | Tidak diperlukan. Renderer selalu punya scene terakhir | Zoom tajam saat agen bekerja (QLT-7) |
| `StreamUpdate` | Pratinjau pada klon | Sesi pratinjau di `worker` | Replay aliran, ID sama |
| `ApplyGenerated` | Hasil pena ke dokumen, pratinjau dan riwayat | Perubahan sistem | Tanpa langkah undo, tanpa hasil setengah jadi |
| `ResolvePending` | Mengganti URL di dokumen dan seluruh riwayat | Tabel aset | Undo tidak memunculkan URL tertunda |
| `merge3` | Menggabung drag dan commit agen | Penyesuaian riwayat nomor 1 | Kedua langkah dapat di-undo terpisah |

## Yang harus dibuktikan TV-17

Model ditulis dengan `verify` dan dijelajahi secara menyeluruh pada ukuran kecil: satu pengguna, dua agen, satu dokumen baru, satu aset, Stop di titik mana pun. Implementasi lalu diuji kesesuaiannya terhadap model itu.

| Sifat | Bunyi |
|---|---|
| **Edit pengguna bertahan** | Setiap edit yang diterima akhirnya diterapkan, atau dilaporkan gagal |
| **Utuh** | Tidak ada keadaan teramati yang memuat sebagian transaksi |
| **Tidak ada hasil lama** | Hasil dengan epoch, lease atau generasi lama tidak pernah mengubah state |
| **Pratinjau bukan commit** | Dokumen tersimpan tidak pernah memuat operasi pratinjau |
| **Undo benar** | Setelah urutan apa pun, termasuk commit di tengah gestur dan pengembalian giliran, undo semua langkah kembali ke isi awal kecuali perubahan sistem |
| **Pengembalian benar** | Setelah giliran dikembalikan, setiap properti bernilai tulisan terakhir yang bukan milik giliran itu |
| **Sasaran tetap** | Edit tertahan diterapkan pada ID yang dipilih saat tombol ditekan |
| **Tidak macet** | Dari setiap keadaan, antrean Editor akhirnya kosong bila tidak ada masukan baru |
| **Stop tuntas** | Setelah Stop, tidak ada scope giliran itu yang masih hidup dalam batas waktunya |
| **Tunggu tak melingkar** | Graf tunggu nyata selama uji sama dengan yang digambar di atas |

Lulusnya model tidak membuktikan pustaka Blood. Karena itu TV-17 juga menjalankan `worker` nyata di Windows: mulai, mati karena trap, dihentikan paksa, banjir pesan, dan pipa yang penuh di kedua arah.
