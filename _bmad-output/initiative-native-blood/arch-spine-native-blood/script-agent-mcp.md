---
title: "Native Blood: skrip, agen, MCP dan web"
parent_doc: arch-spine-native-blood.md
status: final
created: "2026-12-28"
updated: "2026-12-28"
---

# Native Blood: skrip, agen, MCP dan web

Pendamping [Architecture Spine](arch-spine-native-blood.md). Menjawab OQ-11. Aturan yang mengikat ada di AD-7, AD-8, AD-11, AD-22 sampai AD-25 dan AD-27.

## Table of Contents

- [Jawaban singkat](#jawaban-singkat)
- [Kontrak skrip yang harus sama](#kontrak-skrip-yang-harus-sama)
- [Mode non-strict](#mode-non-strict)
- [Port JsEngine](#port-jsengine)
- [Memilih VM](#memilih-vm)
- [Batas dan isolasi](#batas-dan-isolasi)
- [Script node](#script-node)
- [Mesin agen](#mesin-agen)
- [Skill, lampiran, konteks dan pemakaian](#skill-lampiran-konteks-dan-pemakaian)
- [Agen paralel](#agen-paralel)
- [Mengembalikan satu giliran](#mengembalikan-satu-giliran)
- [Provider dan CLI](#provider-dan-cli)
- [Izin, sesi dan konteks](#izin-sesi-dan-konteks)
- [MCP server](#mcp-server)
- [Browser](#browser)
- [Penjaga mutu](#penjaga-mutu)

## Jawaban singkat

- **VM belum dipilih.** BloodJS adalah kandidat pertama. Ia tidak dapat dipakai apa adanya: global implisit, rejection tanpa penanganan, nomor baris dan pembatalan luar perlu perubahan, dan repository-nya tidak memuat lisensi.
- **Yang dikunci sekarang adalah batasnya:** port kecil, VM berjalan di `worker` atas salinan dokumen, dan semua perilaku khas Nalarupa berada di luar VM.
- **Agen** adalah state machine dengan satu pemilik. Setiap perubahan membawa giliran asalnya, sehingga satu giliran dapat dikembalikan.

## Kontrak skrip yang harus sama

Dibaca dari `core-go/script` dan dikunci oleh `core-go/testdata/exec`.

| Hal | Perilaku |
|---|---|
| **Evaluasi** | Kode global non-strict bernama `input`, VM baru per panggilan |
| **Host functions** | Sinkron dari sudut pandang skrip. Argumen dan hasil lewat JSON |
| **`document`** | Teks `"document"` |
| **`Get`** | Dengan jalur: salinan lepas. Dengan pengunjung: larik hasil yang bukan `undefined` |
| **Global** | Hanya nilai yang lolos JSON. Fungsi, `let`, `const`, `class`, `undefined`, BigInt dan siklus tidak terbawa. Panggilan gagal tidak menyimpan apa pun |
| **Promise** | Antrean dihabiskan dalam batas waktu yang sama. Rejection tanpa penanganan menggagalkan panggilan |
| **Kesalahan** | `Nama: pesan (line N)`. Berhenti dan batas waktu mengalahkan pesan lain |
| **Batas** | 30 detik, 64 MiB, stack yang memberi `RangeError` |
| **Perbaikan** | `editId`, `find` unik kecuali `all` |
| **Peringatan** | Dihitung host setelah skrip selesai, bukan oleh VM |
| **Tangkapan layar, ekspor, pena** | Dicatat selama skrip, dijalankan setelah commit |

## Mode non-strict

Panduan agen Nalarupa **mengajarkan** `heroId = Insert(...)` tanpa deklarasi sebagai cara menyimpan nilai antar panggilan (`core-go/guide/md/execute.md`). Kedua kandidat VM Blood menghasilkan `ReferenceError` untuk itu. Jadi ini bukan kasus tepi, melainkan jalur utama.

**Yang ditemukan di repository:** global implisit di tujuh berkas golden `exec`, sekitar 30 potongan replay, dan delapan penugasan di dua contoh kode panduan. Tidak ditemukan `with`, `eval`, `arguments`, oktal lama, parameter ganda atau `delete nama`. Skrip pengguna nyata tidak ada di repository, jadi nol di sini bukan bukti.

**Mengapa menyisipkan deklarasi otomatis tidak cukup:**

| Kasus | Yang berubah bila `var` disisipkan |
|---|---|
| `x = f()` dan `f` gagal | Global sudah ada sebelum `f` dipanggil; `typeof x` dan `"x" in globalThis` berbeda |
| Penugasan di dalam fungsi | `var` di dalam fungsi membuat variabel lokal yang hilang |
| Global yang dipulihkan dari panggilan lama | Penyisip harus tahu nama yang sudah ada |
| `delete` dan daftar global | Global implisit dapat dihapus, `var` tidak; urutan laporan "global yang terbawa" berubah |
| `[a, b.c] = ...`, `for (k in o)` | Perlu parser penuh untuk menemukan sasarannya |
| Perbaikan `find` dan nomor baris | Sumber yang disimpan tidak lagi sama dengan yang ditulis agen |
| Pratinjau per potongan | Setiap potongan memberi jawaban berbeda tentang nama yang belum dideklarasikan |

**Pendekatan: mode itu berada di VM.** Penugasan ke nama yang tidak terselesaikan dalam kode non-strict membuat properti pada objek global, seperti `PutValue` di ECMAScript. Kode dengan `"use strict"` tetap strict. Keamanan tidak berkurang: batas skrip adalah host functions dan proses, bukan mode bahasa.

| Tingkat dukungan | Isi | Status |
|---|---|---|
| **Wajib** | Global implisit, termasuk destructuring, `for`, dan dari dalam fungsi | SCR-2, diuji TV-3 |
| **Diperiksa di korpus** | `this` pada fungsi biasa, tulisan ke properti baca-saja yang diabaikan, fungsi di dalam blok, parameter ganda, oktal lama | Didukung bila korpus memakainya; selain itu dicatat sebagai perbedaan |
| **Tidak didukung** | `with`, `eval`, `Function()` | Diajukan sebagai perbedaan yang disetujui bila korpus tidak memakainya |

Korpus skrip lama untuk TV-3: golden, replay, panduan, dan skrip dari sesi chat maintainer yang diizinkan dan dibersihkan.

## Port JsEngine

| Operasi | Guna |
|---|---|
| Buat dengan batas heap, stack, waktu, seed | `execute`, pratinjau dan script node memakai batas berbeda |
| Daftarkan host function: nama, teks masuk, teks keluar | Satu bentuk untuk semua fungsi |
| Jalankan potongan dengan nama | Pratinjau menjalankan beberapa potongan di sesi yang sama |
| Habiskan antrean Promise | Dengan batas waktu yang tersisa |
| Daftar rejection tanpa penanganan | SCR-7 |
| Batalkan dari luar | SCR-11 |
| Error: nama, pesan, baris, stack | SCR-24 |
| Pemakaian heap | SCR-9 |

**Di luar port, milik `script`:** prelude, penyaring global, pemotong pernyataan lengkap untuk aliran, `editId`, cakupan agen, peringatan hasil, dan teks laporan. Pemotong pernyataan adalah pemindai tulisan tangan di Go dan tidak membutuhkan parser VM; ia di-port beserta goldennya.

**Dua seed yang berbeda.** *Seed ID* selalu ada dan menentukan ID node, supaya pratinjau dan hasil akhir sama. *Mode deterministik* hanya aktif bila pemanggil memintanya, misalnya `--seed` di CLI atau tes. Mode itu juga mengatur `Math.random` dan membekukan `Date`, sehingga SCR-18 terpenuhi. Panggilan agen biasa tidak memakainya, jadi skrip yang membaca waktu tetap bekerja seperti hari ini.

**Tingkat bahasa.** Panduan menjanjikan ES2022. TV-3 menguji fitur yang dipakai korpus dan panduan. Fitur yang tidak didukung kandidat, misalnya field privat kelas, dicatat dan panduan disesuaikan bila perlu.

## Memilih VM

| Kriteria | BloodJS | PsychoScript Blood | VM sendiri | QuickJS-ng (C) |
|---|---|---|---|---|
| Murni Blood | Ya | Ya, inti | Ya | Tidak |
| Blood 0.0.25 | CI Linux milik hulu lulus; belum dicoba di sini | README menyebut 0.0.23 | – | – |
| Lisensi | **Tidak ada berkas lisensi** | MIT | – | MIT |
| Global implisit | Menolak saat berjalan; satu cabang di `vm/scope.blood (set_global)` | Compiler menyisipkan `ReferenceError` yang dilempar saat pernyataan dijalankan | Dirancang | Ya |
| Rejection tanpa penanganan | Dicatat tetapi tidak dapat dibaca | Menjadi peringatan | Dirancang | Ya |
| Nomor baris error | Ada untuk kesalahan sintaks, tidak ada untuk error saat berjalan | Ada di stack | Dirancang | Ya |
| Pembatalan luar | Lewat jam host yang ditanya berkala | Host dapat menginterupsi | Dirancang | Ya |
| Sesi menetap untuk pratinjau | Ya | Sebagian | Dirancang | Ya |
| Heap terbatas | Perkiraan | Ya | Dirancang | Ya |
| Usia dan pemelihara | Beberapa hari, satu organisasi | Aktif, satu organisasi | – | Matang |

**Gerbang TV-3.** Setiap kandidat dijalankan lewat port yang sama terhadap golden, korpus dan tes batas. Kandidat dipilih bila semua ini benar: golden lulus kecuali daftar pesan internal yang disetujui, global implisit benar, Stop bekerja saat loop dan saat host berjalan, heap dan stack berakhir sebagai error, lisensi jelas, dan ada jalur untuk mengirim perubahan ke hulu.

**Urutan bila gagal:**

1. Perubahan diterima hulu.
2. Fork yang dirawat, dipatok ke commit (OQ-22).
3. Kandidat berikutnya.
4. VM sendiri di atas parser kandidat yang lisensinya mengizinkan.
5. QuickJS-ng di dalam `worker`, dengan pengecualian NAT-13 dan tanggal tinjau. Ini menahan band Good OKR-8.

**Daftar pesan internal** perlu disetujui sebelum TV-3 dinilai. Golden memuat teks khas VM lama, misalnya kedalaman 146 frame pada `testdata/script/golden/probes.scripts.json` dan nomor baris pada kehabisan memori.

## Batas dan isolasi

```mermaid
sequenceDiagram
    participant E as Editor
    participant S as Pengawas worker
    participant W as worker skrip
    participant V as VM
    E->>S: jalankan (lease, batas 30 s, 64 MiB)
    S->>W: salinan dokumen, sumber, global
    W->>V: prelude, host functions, sumber
    loop setiap panggilan host
        V->>W: Insert, Update, Get
        W->>W: periksa cakupan, ubah salinan, catat operasi
        W-->>V: hasil
    end
    alt selesai
        W-->>S: operasi, laporan, global
        S-->>E: usulan transaksi
    else batas di VM
        V-->>W: error yang dapat dilaporkan
        W-->>S: gagal, laporan, editId
    else VM macet atau trap
        S->>W: hentikan proses
        S-->>E: gagal, dokumen tidak tersentuh
    end
```

| Lapis | Menahan |
|---|---|
| **VM** | Heap, stack, langkah, waktu. Memberi error yang rapi |
| **Host functions** | Cakupan container, validasi schema, batas kedalaman. Tidak ada akses berkas, jaringan atau proses (SCR-23) |
| **Pengawas** | Waktu dinding, memori proses, bingkai pesan rusak |
| **Editor** | Lease, epoch, cakupan sekali lagi, transaksi utuh |

Skrip yang memuat byte NUL ditolak sebelum VM dibuat, dengan pesan yang sama seperti hari ini.

## Script node

- Batas: 2 detik, 16 MiB, 1.000 node, seed nol. Paling banyak delapan berjalan bersamaan.
- Kunci hasil: isi sumber, input, ukuran, jalur relatif. Hasil terakhir tetap tampil selama yang baru dihitung.
- Anak yang dihasilkan tidak disimpan dan tidak dapat diedit.
- Kegagalan menjadi kartu kesalahan di kanvas (SCR-21).
- Sumber di luar folder dokumen ditolak (SEC-10). Go menerima jalur mana pun, jadi ini perilaku baru. Cara pengguna memberi izin menunggu OQ-14.

## Mesin agen

```mermaid
stateDiagram-v2
    [*] --> Diam
    Diam --> Menyiapkan: pesan diterima
    Menyiapkan --> Berjalan: konteks, skill, gambar siap
    Berjalan --> MenungguTool: model memanggil tool
    MenungguTool --> Berjalan: hasil tool
    MenungguTool --> MenungguIzin: tool di luar kumpulan yang diizinkan
    MenungguIzin --> MenungguTool: allow atau auto
    MenungguIzin --> Berjalan: deny, dikembalikan sebagai hasil
    Berjalan --> MenungguUlang: 429, 5xx, atau gagal sambung sebelum keluaran pertama
    MenungguUlang --> Berjalan: jeda selesai
    Berjalan --> Memeriksa: run terakhir selesai
    Memeriksa --> Berjalan: revisi otomatis
    Memeriksa --> Diam: tidak ada variasi dan antrean
    Memeriksa --> Menyiapkan: variasi berikut, lalu antrean
    Berjalan --> Menghentikan: Stop
    MenungguTool --> Menghentikan: Stop
    MenungguIzin --> Menghentikan: Stop
    MenungguUlang --> Menghentikan: Stop
    Memeriksa --> Menghentikan: Stop
    Menghentikan --> Diam: semua scope selesai, paling lama 5 detik
```

*Keadaan satu giliran. Setiap agen paralel memiliki run sendiri di dalamnya.*

**Hub** memproses satu event pada satu waktu: `(keadaan, event) → (keadaan, efek)`. Efek, misalnya "kirim permintaan" atau "jalankan tool", dilaksanakan tugas lain yang mengirim event kembali. Fungsi itu murni, jadi rekaman SSE dapat diputar ulang tanpa jaringan.

| Aturan urutan | Isi |
|---|---|
| Dalam satu run | Mulai, delta, tool dimulai, kemajuan, pesan selesai, tool selesai, selesai |
| Antar run | Boleh berselang-seling. Setiap event membawa giliran, run dan agen |
| Selesai semua | Dikirim sekali setelah run terakhir |
| Kehilangan | Tidak ada. Hub memiliki transkrip; UI meminta ulang dari nomor urut |
| Simpan | Pesan masuk riwayat model dan transkrip dalam satu tulisan. Di Go keduanya dapat berbeda setelah crash |

**Pemutus arus:** 80 iterasi per run lewat API dengan alasan yang ditampilkan (AGT-12, AGT-43), enam desainer, lima anak, enam variasi, revisi otomatis paling banyak lima putaran, 64 token keluaran minimum. Pratinjau paling cepat setiap 90 ms.

## Skill, lampiran, konteks dan pemakaian

Perilakunya ditetapkan PRD. Yang diputuskan di sini adalah pemilik dan batasnya.

| Bagian | Pemilik | Aturan |
|---|---|---|
| **Skill** | Hub | Ditemukan di folder yang sama dengan aplikasi Go. Isi dibatasi 24 KiB per skill dan 64 KiB seluruhnya. Selalu berlabel data (AGT-21, SEC-16) |
| **Lampiran** | Hub | Sampai sepuluh gambar per pesan. Didekode dan diperkecil sebelum dikirim. Disimpan sekali per isi (AGT-22) |
| **Konteks kanvas** | Editor menghasilkan, hub memakai | Metadata, JSON terbatas dan gambar dari satu revisi yang sama (AGT-23) |
| **Anggaran token** | Hub | Jendela konteks dari data model atau pengguna. Pemadatan sebelum kirim. Kurang dari 64 token keluaran menghentikan permintaan |
| **Pemakaian dan biaya** | Hub | Dihitung dari angka provider, bukan perkiraan. Biaya hanya dari backend yang melaporkannya (AGT-27, AGT-28) |
| **Effort dan Fast mode** | Data model | Hanya ditawarkan bila data model menyatakannya (AGT-5) |
| **Antrean dan variasi** | Hub | Variasi didahulukan, lalu antrean digabung menjadi satu giliran (AGT-17, AGT-18) |
| **Draf pesan** | Hub | Dihapus hanya setelah pesan diterima (AGT-42) |
| **Revisi otomatis** | Hub | Dua putaran secara bawaan, satu sampai lima lewat pengaturan, seperti hari ini |
| **Masa simpan chat** | Layanan pengaturan | 20 hari, terlihat dan dapat diubah (AGT-33) |

## Agen paralel

```mermaid
flowchart TD
    M["Agen utama"] -- "spawn_agents: prompt dan container" --> C{"Container tidak bertumpuk,<br/>slot tersedia?"}
    C -- tidak --> X["Ditolak, tidak ada agen dibuat"]
    C -- ya --> A1["Anak 1: container A"]
    C -- ya --> A2["Anak 2: container B"]
    A1 --> Q["Antrean lease Editor"]
    A2 --> Q
    M --> Q
    Q --> K{"Sasaran di dalam container?"}
    K -- ya --> T["Transaksi"]
    K -- tidak --> G["Panggilan gagal"]
    T --> V["Variabel yang sudah ada: diabaikan untuk anak"]
```

- **Cakupan** diperiksa di salinan `worker` supaya pesannya muncul di baris skrip yang salah, dan sekali lagi saat commit.
- **Pengecualian:** anak boleh membuat komponen `reusable` di tingkat teratas.
- **Layar lama terlindungi:** ketika satu giliran mendefinisikan ulang variabel, layar dari giliran sebelumnya tetap memakai nilai lama (AGT-16). Cara Go membuat variabel pengganti dipertahankan karena terlihat di dokumen dan golden, dan dicatat di ledger sehingga ikut dikembalikan.
- **Global skrip** terpisah per agen. ID agen unik lintas proses, supaya sesi yang dipulihkan tidak bertabrakan.

## Mengembalikan satu giliran

Editor menyimpan **ledger**: catatan berurutan semua transaksi yang sedang berlaku, beserta asal dan gilirannya, sejak giliran tertua yang masih dapat dikembalikan. Undo mengeluarkan transaksi dari catatan, redo memasukkannya lagi. Hasil pena dicatat atas nama giliran yang memulainya.

**Aturan dasar.** Mengembalikan giliran `T` berarti: setiap nilai menjadi seperti bila tulisan `T` tidak pernah ada. Untuk satu properti, itu adalah **tulisan terakhir yang bukan milik `T`**, atau nilai awal bila tidak ada.

| Urutan tulisan | Setelah dikembalikan | Sebab |
|---|---|---|
| 10, agen 100 | 10 | Tidak ada tulisan lain |
| 10, agen 100, pengguna 150 | 150 | Tulisan pengguna terakhir |
| 10, agen 100, pengguna 150, agen 200 (giliran sama) | 150 | Pekerjaan pengguna di tengah tidak hilang |
| 10, agen 100, agen 200, pengguna undo sekali | 10 | Transaksi yang sudah di-undo tidak lagi dihitung |

**Untuk struktur:**

1. **Node yang dibuat `T`.** Bila tidak ada tulisan pihak lain di dalamnya, hapus. Bila ada, pertahankan bagian itu beserta induknya, dan catat konflik.
2. **Node yang dihapus `T`.** Kembalikan di sebelah saudara asalnya bila induknya masih ada. Bila tidak, konflik.
3. **Node yang dipindah `T`.** Kembalikan ke tempat menurut tulisan terakhir yang bukan milik `T`, bila induk itu masih ada.
4. **Definisi bersama** (variabel, komponen, style). Bila layar lain mulai memakainya setelah `T`, konflik beserta daftar pemakainya.

**Tanpa konflik**, rencana dapat langsung diterapkan. **Dengan konflik**, daftarnya tersedia sebelum penerapan (AGT-40). Pilihan bawaan mempertahankan pekerjaan pengguna. Bentuk dialog dan pilihan lain milik UX Designer (OQ-15). Hasilnya satu transaksi biasa yang dapat di-undo.

**Contoh.** Agen membuat kartu berisi judul dan tombol. Pengguna mengganti teks judul. Pengembalian giliran menghapus tombol, karena seluruhnya buatan agen. Kartu dan judul dipertahankan, karena judul memuat pekerjaan pengguna.

**Rollback penjaga mutu** (DQA-7) memakai aturan yang sama, dibatasi pada satu layar dan giliran revisi otomatis. Hari ini Go menimpa edit pengguna yang terjadi antara penilaian terbaik dan penilaian berikutnya; di Blood edit itu bertahan.

**Batas.** Ledger hidup selama dokumen terbuka dan dalam anggaran memori. AGT-39 tidak menyebut batas ini, jadi ia dicatat sebagai [KNF-28](traceability.md#konflik-dan-celah). Perubahan klien MCP luar dicatat per panggilan dan dibatalkan lewat undo.

## Provider dan CLI

```mermaid
flowchart LR
    H["Hub"] --> N["Bentuk internal: pesan, tool, gambar"]
    N --> P1["Anthropic Messages"]
    N --> P2["OpenAI Chat Completions"]
    N --> P3["OpenAI Responses"]
    P1 --> SH["SecureHttp milik OS"]
    P2 --> SH
    P3 --> SH
    SH --> BY["Byte aliran"]
    BY --> SS["Pembaca SSE"]
    SS --> NE["Event normal"]
    NE --> H
    H --> CL["Claude Code CLI: stdin, stdout NDJSON"]
    CL --> NE
```

| Hal | Aturan |
|---|---|
| **Pembaca SSE** | Milik sendiri, menerima pemotongan di byte mana pun, menerima event terakhir tanpa baris kosong. Pembaca milik Blood membuangnya |
| **Aliran terpotong** | Setiap format memiliki tanda selesai yang diperiksa. Go tidak memeriksanya untuk format Anthropic |
| **Coba ulang** | Hanya sebelum keluaran pertama. 429 dan 5xx menunggu jeda yang diminta (AGT-10) |
| **Redirect** | Dimatikan. Tujuan lain asal menghentikan permintaan (SEC-6) |
| **URL provider berubah** | Kunci diminta lagi sebelum permintaan apa pun (SEC-5) |
| **Provider lokal tanpa kunci** | `http` loopback diizinkan tanpa header kunci |
| **CLI** | Dijalankan dengan environment yang disaring. Seluruh pohon prosesnya dihentikan saat Stop. Login tetap milik CLI |
| **Prompt pena** | Lewat stdin, bukan argumen yang terlihat di daftar proses |

## Izin, sesi dan konteks

- **Izin** dimiliki hub. Kumpulan yang diizinkan tanpa bertanya tetap seperti AGT-30. `Auto` berlaku sesuai cakupan yang dipilih, ditampilkan, dan dapat dicabut (SEC-11). Stop menjawab semua izin tertunda.
- **Sesi** memakai format v1 yang sama supaya sesi Go terbuka utuh, dengan kunci tambahan untuk giliran. Kunci yang tidak dikenal dipertahankan.
- **Konteks** dirakit dari bagian berlabel: panduan, instruksi pengguna, isi skill, isi kanvas, teks web. Tiga yang terakhir selalu ditandai sebagai data.
- **Pemadatan** deterministik: gambar lama, lalu giliran lama, lalu hasil besar. Pasangan panggilan dan hasil tidak pernah dipisah (AGT-25).
- **Panduan** menjelaskan model Nalarupa yang berlaku (AGT-41). Setiap perubahan diukur dengan `design-eval`. Saat E14 menambah halaman dan rich text, panduan diperbarui di epic itu.

## MCP server

**Siapa membangun apa.** Claude Code CLI menjangkau tool kanvas dan `approve` lewat MCP server ini. Karena itu inti server, dispatcher dan jalur agen dibangun di **E08**. E10 melengkapi jalur klien luar: Connect, klien nyata dan golden penuh.

Kontraknya dikunci oleh [PRD](../prd-native-blood/parity-matrix.md#kontrak-tool-mcp) dan golden yang direkam dari aplikasi Go.

| Hal | Perilaku yang dipertahankan |
|---|---|
| **Alamat** | `127.0.0.1`, port bebas pertama dari 47700 sampai 47719 |
| **Rute** | `/mcp`, `/mcp/`, `/mcp/<id agen>`; query diabaikan |
| **Urutan pemeriksaan** | `Origin` salah 403, `Host` salah 403 (baru, MCP-12), rute 404, metode 405 dengan `Allow: POST`, badan tak terbaca 400 |
| **Badan** | Dipotong pada 64 MiB |
| **Balasan** | 200 JSON. Hanya notifikasi: 202 |
| **Batch** | Diproses berurutan. Item yang bukan objek dilewati |
| **ID** | Dikembalikan apa adanya, termasuk `null` |
| **`initialize`** | Versi klien, atau `2025-06-18` |
| **Kode error** | `-32700`, `-32601`, `-32602` |
| **Tool per identitas** | `spawn_agents` untuk agen utama paralel, `approve` hanya di jalur agen, anak tanpa `get_editor_state` |

**Mengapa bukan pustaka Blood.** `pkg/mcp` menolak batch dan menegosiasikan versi sendiri. `pkg/jsonrpc` mewajibkan `jsonrpc: "2.0"` dan menolak ID pecahan. `pkg/http` membawa TLS Blood ke graf dependensi. Kebutuhan kita kecil dan kontraknya khas.

**Jalur kerja:** tool pendek, tool panjang (`execute`, web), dan `approve` memiliki batas serentak sendiri. Empat izin yang menunggu pengguna tidak menghabiskan slot tool lain.

**Sesi:** server tidak menyimpan state per koneksi. Identitas berasal dari jalur. Tidak ada metode pembatalan di protokol hari ini; yang menghentikan `execute` klien luar adalah pengguna lewat Stop, dan itu perbaikan atas Go.

**Klien terputus:** permintaan yang belum mulai dibatalkan. `execute` yang sudah berjalan tetap diselesaikan, seperti hari ini, supaya hasilnya tidak bergantung pada koneksi. Pengambilan web untuk klien yang terputus dibatalkan.

**Jalur agen** berisi ID yang sulit ditebak, karena siapa pun yang mengetahuinya dapat bertindak sebagai agen itu. Token akses untuk klien luar adalah kelas T (MCP-15).

**`open_document`** tetap menolak dokumen kotor atau sibuk dan boleh membuat berkas baru, kecuali untuk ekstensi asing (FMT-23).

## Browser

- Browser berbasis Chromium yang terpasang dijalankan sebagai proses luar. Kendalinya lewat WebSocket loopback, karena `spawn_io` di Blood hanya membuka stdin, stdout dan stderr.
- Klien WebSocket ditulis sendiri untuk loopback. Handshake-nya memakai SHA-1 atas angka acak publik. Tidak ada rahasia yang lewat, jadi kebijakan `AGENTS.md` tentang crypto Blood tidak dilanggar.
- **Satu fungsi keputusan alamat** memeriksa skema, host, IP hasil DNS dan IP saat koneksi. Ia dipakai mode headless dan jendela anotasi untuk navigasi, redirect dan sumber daya (BRW-3, BRW-8).
- Mengunci IP saat koneksi di browser luar membutuhkan proxy lokal milik aplikasi. TV-14 memutuskan antara proxy dan intersepsi protokol.
- Profil pengambilan bersifat sementara. Profil anotasi menetap, hanya dapat dibaca pemiliknya, dan dapat dihapus (BRW-9).
- Teks web ditandai tidak tepercaya sebelum sampai ke model (BRW-7).

## Penjaga mutu

- **Audit** berjalan di luar Editor atas snapshot commit yang sudah memuat kotak layout. Hasilnya ditambahkan ke laporan `execute`.
- **TypeSafe** hanya menerima gambar layar, lewat `SecureHttp`, dengan kunci pengguna. Nilai yang tiba untuk hash layar lama dibuang (DQA-6).
- **`design-eval`** menjalankan CLI, membaca event dari log bernomor yang sama dengan UI, dan menghasilkan bentuk keluaran yang dapat dibandingkan dengan run Go.
