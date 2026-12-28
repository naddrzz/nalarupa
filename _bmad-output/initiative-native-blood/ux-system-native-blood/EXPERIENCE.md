---
name: Kelir
status: final
version: 1.1.0
approval: "1.1.0 disetujui maintainer, 28 Desember 2026"
updated: "2026-12-28"
sources:
  - ../prd-native-blood/prd-native-blood.md
  - ../prd-native-blood/requirements.md
  - ../prd-native-blood/parity-matrix.md
  - ../arch-spine-native-blood/runtime-and-editor.md
  - ../arch-spine-native-blood/document-and-format.md
  - ../arch-spine-native-blood/script-agent-mcp.md
  - ../arch-spine-native-blood/security-and-platform.md
  - app/ (b9f0fcd)
---

# Kelir: kontrak pengalaman Nalarupa

Yang disetujui, yang menunggu, dan yang belum terbukti: [status keputusan](decisions-and-handoff.md#status-keputusan). Tampilan ada di [DESIGN.md](DESIGN.md). Kerja bersama agen ada di [co-editing.md](co-editing.md). Keputusan dan alasannya ada di [decisions-and-handoff.md](decisions-and-handoff.md). Dokumen menang bila berbeda dari mockup. **Tanda ‡** dengan nomor berarti bagian itu menunggu jawaban Architect atas baris bernomor sama di [handoff untuk Winston](decisions-and-handoff.md#handoff-untuk-winston); yang dibangun lebih dulu adalah cadangan di baris itu.

## Table of Contents

- [Foundation](#foundation)
- [Information Architecture](#information-architecture)
- [Voice and Tone](#voice-and-tone)
- [Component Patterns](#component-patterns)
- [State Patterns](#state-patterns)
- [Interaction Primitives](#interaction-primitives)
- [Document Safety](#document-safety)
- [Pages, Slides and Presenting](#pages-slides-and-presenting)
- [Text](#text)
- [Accessibility Floor](#accessibility-floor)
- [Responsive and Platform](#responsive-and-platform)
- [Key Flows](#key-flows)
- [Left to Epic UX](#left-to-epic-ux)

## Foundation

Satu aplikasi desktop, satu jendela utama, satu dokumen terbuka. Windows lebih dulu, lalu macOS dan Linux. Semua gambar UI dibuat oleh aplikasi; bingkai jendela, dialog berkas dan font milik OS.

- **UI adalah proyeksi** (AD-28). UI menampilkan keadaan dan mengirim perintah. Karena itu setiap perintah berakhir dengan salah satu dari tiga hal yang terlihat: berlaku, menunggu, atau gagal beserta sebabnya.
- **Bahasa antarmuka: Inggris**, seperti aplikasi sekarang dan label di PRD ("Cancel", "Don't save", "Mixed"). Penerjemahan tidak ada di PRD.
- **Urutan kemunculan.** Sebelum epic pemiliknya selesai, sebuah bagian tidak ditampilkan: tidak ada tombol mati bertuliskan "coming soon", dan letak bagian lain tidak bergeser karenanya. Contoh: Stop dan edit yang menunggu muncul di E07, tab Agent di E08, Export di E12, Present dan tab Slides di E13, daftar halaman dan tombol halaman di E14.
- **Alur kerja dibaca dari kiri ke kanan:** niat dan struktur di kiri, karya di tengah, ketepatan di kanan.

## Information Architecture

### Permukaan

| Permukaan | Dicapai dari | Untuk |
|---|---|---|
| **Home** | Membuka aplikasi tanpa dokumen; tombol Home | Memulai, melanjutkan, memulihkan ([mockup](mockups/home.html)) |
| **Editor** | Membuka atau membuat dokumen | Bekerja ([mockup](mockups/editor.html)) |
| **Presentasi** | `Ctrl+Enter`, tombol Present | Menampilkan deck ([mockup](mockups/present.html)) |
| **Settings** | Ikon di Home; menu judul dokumen; tautan dari pesan | Mengatur, melihat, mencabut ([mockup](mockups/editor.html?state=settings)) |

**Susunan Home:** salinan pemulihan bila ada, empat templat di satu garis, lalu dokumen terbaru. Pada pemakaian pertama templat digambar lebih besar dan mendapat fokus awal. Dokumen terbaru yang berkasnya tidak ditemukan tidak ditampilkan (UIX-2). Templat dan kartu memakai kolom yang sama. Gambar pratinjau mengisi kartunya dan dipotong di kanan dan bawah. Berkas `.pen` dan `.nala` format lama tidak punya gambar pratinjau (NLA-15), jadi kartunya gelap, dengan nama formatnya.

Kembali ke Home tidak menutup dokumen. Home menampilkan "Back to {document}" di atas daftar terbaru selama dokumen masih terbuka, dan baris status selama ada yang berjalan.

### Rangka editor

| Daerah | Isi | Urutan F6 |
|---|---|---|
| **Bilah atas** | Selebar panel kiri: Home, judul dokumen, status simpan di bawahnya. Lalu tujuh alat, Undo, Redo. Di kanan: Present, Export, Save | 1 |
| **Panel kiri** | Tab Agent, Layers, Slides | 2 |
| **Kanvas** | Halaman yang terbuka | 3 |
| **Panel kanan** | Inspector untuk seleksi, tanpa baris judul. Nama daerahnya bagi pembaca layar "Design" | 4 |
| **Baris status** | Kiri: Stop dan agen, edit yang menunggu, tugas. Kanan: halaman, zoom. Di kedua ujung: sembunyikan panel | 5 |

```text
┌ ⌂  Judul ▾            │ ▷ # □ ○ T ✎ ✋ │ ↶ ↷              Present  Export  [Save] ┐
│    • Unsaved changes  │                                                              │
├ Agent  Layers  Slides ┼──────────────────────────────────────┬───────────────────────┤
│                       │                                      │                       │
│  niat dan struktur    │                karya                 │  ketepatan            │
│                       │                                      │                       │
├───────────────────────┴──────────────────────────────────────┴───────────────────────┤
└ ▯ [Stop] Candra drawing … │ 2 edits waiting │ Exporting 3 of 12     Site 1/3 ▾ │ 47% ▯ ┘
```

- **Agent di kiri, Design di kanan, keduanya selalu dapat terbuka bersama.** Di aplikasi sekarang keduanya berbagi satu panel, jadi pengguna tidak dapat melihat agen bekerja sambil mengubah nilai.
- **Panel tidak pernah berganti sendiri.** Memilih objek tidak memindah tab. Aplikasi sekarang berpindah dari Agent ke Design bila chat kosong.
- Tab terakhir diingat per jendela. Dokumen baru membuka Agent; dokumen lama membuka tab terakhir. `Ctrl+L` membuka Agent, melampirkan seleksi dan memindah fokus ke composer, seperti hari ini.
- Memilih objek di kanvas membuka dan menggulir pohon Layers sampai barisnya terlihat, juga saat tab lain terbuka, sehingga Layers sudah siap ketika dibuka.
- Judul dokumen adalah menu: New, Open…, Rename, Save, Save as…, Export…, Show in folder, Document info, Settings, Close document. Dua baris lagi hanya bila perlu: ["3 things to fix"](#masalah-di-dokumen) dan ["Review blocked files"](#berkas-di-luar-folder-dokumen).
- **Lapisan:** kanvas, lalu tanda di kanvas, popover, pesan, dialog. Satu dialog pada satu waktu. Popover tidak membuka popover, kecuali submenu satu tingkat.

### Baris status

Baris ini adalah satu-satunya tempat untuk hal yang **sedang berlangsung**. Kiri menjawab "apa yang berjalan", kanan menjawab "di mana saya melihat". Bagian yang kosong tidak memakan tempat.

| Bagian | Tampil ketika | Isi |
|---|---|---|
| **Stop** | Agen bekerja | Selalu paling kiri, lebar tetap. Tidak ada teks di sebelah kirinya, jadi letaknya tidak pernah berubah |
| Agen | Agen bekerja | Bilah, nama, kegiatan. Tekan untuk membuka tab Agent. Lebih dari satu: "3 agents · 1 needs your answer" |
| Aksi agen | Perlu | "Answer" bila kartunya tidak sedang terlihat, atau "Go there" |
| Menunggu | Ada edit yang menunggu lebih dari 0,4 detik | "2 edits waiting". Tekan untuk daftarnya ‡8 |
| Tugas | Ekspor, impor, unduhan, pemindahan | "Exporting 3 of 12", Cancel. Lebih dari satu: "3 tasks", membuka daftar |
| Halaman | Selalu | Nama dan nomor. Membuka [daftar halaman](#halaman) |
| Zoom | Selalu | Kurangi, persentase, tambah, pas. Persentase membuka menu: Fit all, Fit selection, 50%, 100%, 200% |

Di bawah lebar 900, tombol zoom kurang, tambah dan pas hilang lebih dulu; ketiganya tetap ada di menu persentase. Setelah itu, urutan yang dipendekkan: kegiatan agen dipotong, tombol halaman paling lebar 150 dengan nomor yang tidak pernah dipotong, dan kata dipendekkan ("12 waiting", "Export 3 of 120"). Stop, **nama agen**, jumlah yang menunggu, nomor halaman dan persentase zoom tidak pernah hilang ([lihat pada 1024](mockups/editor.html?state=long&size=1024)).

### Tempat setiap kemampuan

Kemampuan dari [inventaris PRD](../prd-native-blood/parity-matrix.md) yang tidak punya layar sendiri.

| Kemampuan | Tempat |
|---|---|
| Lampiran, skill, konteks halaman | Composer: tombol klip dan `/`. `Ctrl+L` melampirkan seleksi |
| Model, thinking, Fast mode, jumlah agen, cara kerja, variasi dan jenisnya (Layout atau Style), memori | Satu popover [setelan giliran](mockups/editor.html?state=setup). Tombolnya menulis yang paling berakibat lebih dulu: "2 agents · Sonnet 5.6". Popover menjelaskan variasi dengan satu kalimat: "Runs the whole job again with another look, one after the other" |
| Yang dibaca agen | Chip di composer: halaman bila dokumen punya lebih dari satu, dan seleksi bila ada ("1 layer selected"). Agen bawaan memang menerima keduanya, hari ini tanpa pemberitahuan |
| Meter dan batas konteks (AGT-26) | Selalu ada di popover setelan giliran, dengan angka dan batasnya. Batasnya diubah di Settings, Agents and models, seperti hari ini. Di composer tampil sebagai "Memory 72%" mulai 60%, `warn` mulai 85%. Angka kecil tanpa kata tidak berarti apa pun bagi kebanyakan orang |
| Riwayat chat, chat baru | Menu di kepala tab Agent |
| Ambil halaman web, anotasi browser | Tombol klip, "Web page…". Selama jendela browser terbuka, statusnya tampil sebagai tugas dengan "Close browser" |
| AI Pen | Tampil sebagai agen bernama yang sedang menggambar |
| Penilaian TypeSafe | Baris di kartu hasil giliran. Dinyalakan di Settings |
| Durasi, token, cache, putaran, biaya | Baris pemakaian di bawah kartu hasil giliran |
| Hubungkan klien MCP | Settings, Connected apps |
| Ekspor seleksi, dokumen dan deck | Export di bilah atas untuk semuanya, termasuk `.nala` format lama (NLA-25), yang tidak mengubah status simpan dokumen; seksi Export di Inspector untuk seleksi; ikon di tab Slides untuk deck |
| Script node, shader, komponen, font, gambar, variabel atau library bermasalah | [Masalah di dokumen](#masalah-di-dokumen) |
| Laporan crash, versi, lisensi | Home setelah berhenti mendadak; Settings, About |
| CLI, `design-eval` | Tanpa UI. Pesannya mengikuti [Voice and Tone](#voice-and-tone) |

### Settings

Sembilan bagian: Agents and models, Keys, Permissions, What leaves this computer, Connected apps, Chats, Files and recovery, This system, About. Perubahan berlaku langsung. Yang dapat gagal, seperti kunci dan provider, memakai tombol "Save" di bagiannya sendiri.

- **Agents and models** juga memuat login CLI: statusnya, "Sign in", "Cancel" selama berjalan, dan "Sign out" (AGT-6), serta batas konteks (AGT-26).
- **Files and recovery** juga memuat "Browser sign-ins and cookies" dari jendela anotasi, dengan tombol "Delete" (BRW-9).
- **Keys:** kunci tampil sebagai "Saved · ends in 4f2a". Tidak pernah dapat ditampilkan utuh. Mengubah alamat provider mengosongkan kunci dan menyebut sebabnya (SEC-5).
- **Chats:** "Chats are deleted 20 days after you last used them", dengan pilihan 7, 20, 90 hari atau tidak pernah (AGT-33).
- **What leaves this computer:** satu baris per layanan: apa yang dikirim, dan kapan (SEC-12, [mockup](mockups/editor.html?state=privacy)). Daftarnya harus lengkap, termasuk kata pencarian agen dan layanan foto sementara, yang dipakai aplikasi sekarang.
- **This system:** daftar kemampuan yang tidak tersedia di komputer ini ([OQ-16](decisions-and-handoff.md#oq-16--kemampuan-platform-yang-belum-ada)), "Reduce motion" selama host tidak membacanya dari OS, perekaman layar (UIX-33), dan "Interface size".
- **Interface size** (kelas T, [UXD-22](decisions-and-handoff.md#uxd-22--ukuran-antarmuka)): 90%, 100%, 115%, 130%, 150%. Bawaannya 100%.
  - **Hanya yang muat yang ditawarkan:** 800 × 440 dikali pilihannya harus muat di area kerja monitor. Yang tidak muat tetap terlihat, mati, dengan alasan "Doesn't fit this screen".
  - Berlaku langsung, dan aplikasi mengembalikan jendela ke dalam area kerja. Di monitor yang lebih kecil dipakai pilihan terbesar yang muat, dan pilihan Anda kembali saat jendelanya kembali.
  - [Aturan lebar dan tinggi](#responsive-and-platform) dihitung setelah skala ini. Zoom kanvas, presentasi dan ekspor tidak ikut berubah.
  - Pada 90%, teks terkecil menjadi 10,8 dan sasaran 21,6, di bawah [lantai aksesibilitas](#accessibility-floor). Itu hanya terjadi bila pengguna memilihnya.

## Voice and Tone

Nalarupa berbicara seperti rekan studio yang teliti: menyebut benda dan akibatnya, tanpa menghibur dan tanpa menyalahkan.

| Aturan | Tulis | Jangan |
|---|---|---|
| Sebut objek dan sebabnya | "Width of “Card” wasn't changed. Candra deleted that layer." | "Update failed." |
| Sebut apa yang aman | "The design itself is safe." | Diam tentang nasib pekerjaan |
| Tombol menyebut hasilnya | "Revert turn", "Copy into document" | "OK", "Yes", "Submit" |
| Angka, bukan kira-kira | "2 of 12 files weren't exported" | "Some files failed" |
| Kata sehari-hari | "kept", "waiting", "copy" | "commit", "lease", "rollback", "sync" |
| Pelaku disebut | "Candra added 24 layers" | "24 layers were generated" |
| Waktu nyata | "Copy from 14.02.10" | "A recent version" |

- Kalimat biasa dengan huruf besar di awal saja. Tanda seru tidak dipakai. "Please", "Oops" dan "Successfully" tidak dipakai.
- Elipsis di akhir label berarti ada langkah berikut: "Save as…". Pekerjaan berjalan ditulis dengan kata kerja: "Exporting 3 of 12".
- Bentuk tunggal dan jamak ditulis terpisah: "1 edit waiting", "2 edits waiting".
- Tanggal dan angka mengikuti pengaturan OS. Pintasan ditulis menurut OS: Ctrl di Windows dan Linux, ⌘ di macOS.
- Pesan dari pihak lain (provider, OS) disaring dari rahasia, diletakkan di bawah "Details", dan tidak pernah menjadi kalimat utama.

## Component Patterns

Tampilan ada di [DESIGN.md](DESIGN.md#components). Di sini hanya perilaku.

### Field dan nilai

- **Berlaku** saat Enter, Tab, atau fokus pindah. `Esc` mengembalikan nilai sebelum diedit. Di Inspector, Enter mengembalikan fokus ke kanvas; Tab ke field berikutnya. **Di dalam daftar** (ganti nama layer atau halaman), Enter dan `Esc` mengembalikan fokus ke barisnya, supaya panah berikutnya tidak menggeser objek.
- **Angka:** panah 1, Shift+panah 10, tarik huruf kiri untuk menggeser. Selama ditarik, kanvas ikut berubah, dan seluruh tarikan menjadi satu langkah undo.
- **Campuran:** field menampilkan "Mixed". Nilai baru berlaku untuk semua objek terpilih; panah menggeser setiap objek dari nilainya masing-masing (UIX-15).
- **Mode ukuran** ("Fixed", "Hug", "Fill") berada di field W dan H. Bila angkanya panjang, katanya menyusut menjadi panah. `Alt+↓` di dalam field membuka menu yang sama. Untuk teks, pilihan yang hari ini bernama Auto, Wrap dan Fixed menjadi gabungan keduanya: Hug dan Hug, Fixed dan Hug, Fixed dan Fixed.
- **Jarak auto layout** punya mode "Packed" atau "Spread". Spread sama dengan "Between" hari ini, dan angka gap menjadi mati karena dihitung sendiri.
- **Terikat variabel:** field menampilkan nama variabelnya. Mengetik `$nama` tetap berlaku seperti hari ini; mengetik nilai biasa melepas ikatannya, dan itu satu langkah undo.
- **Tidak diterima:** kalimat muncul di bawah field, menyebut nilai yang tetap berlaku. Fokus tidak dipaksa tinggal.
- **Nilai rumit** (gradient, gambar, efek, shader) tampil sebagai ringkasan yang dapat dibaca, misalnya "Linear, 3 colors". Menekannya membuka popover dengan editor teks JSON seperti hari ini, ditambah kesalahan per baris. Picker visual (UIX-17) kelak mengisi popover yang sama.

### Susunan Inspector

| Urutan | Seksi | Isi yang wajib ada |
|---|---|---|
| 1 | Nama | Ikon jenis, nama, sembunyikan. Untuk instance: "1 change", yang membuka daftar perbedaannya, dan "Go to main". Untuk frame dan group: "Make component". Untuk komponen utama: "Turn back into a frame", dengan jumlah instance bila masih dipakai. Aplikasi sekarang menyebutnya "Detach component"; di sini "Detach" hanya berarti melepas instance (CMP-6) |
| 2 | Perataan | Enam arah |
| 3 | Ukuran | X, Y, W, H, rotasi, radius, **opacity** |
| 4 | Teks, ikon, atau Layout | Teks: isi teks, font, ukuran, bobot, line height, letter spacing, perataan. Ikon: nama ikon dan library. Layout: arah, petak perataan, gap, padding, clip |
| 5 | Fill, Stroke, Effects | Stroke memuat tebal, posisi dan sisi. Seksi kosong hanya judul dan tombol tambah |
| 6 | Export | Format untuk seleksi: PNG, JPEG, WebP, SVG, HTML dan PDF. Skala dan kualitas dirinci di E12 |

- Isi teks dapat diubah dari Inspector, seperti hari ini. Pembaca layar belum dapat menelusurinya di host sekarang, sama dengan composer ([batas host](decisions-and-handoff.md#batas-host)).
- Menghapus, memindah atau menyisipkan layer di dalam instance ditolak dengan sebabnya dan pilihan "Hide it in this instance" (CMP-3), dari mana pun perintahnya datang.
- Duplicate, Delete dan urutan lapisan, yang hari ini berupa tombol di Inspector, pindah ke [menu konteks](#menu-konteks) dan pintasannya.
- Tidak ada yang terpilih: "Nothing selected" dan satu kalimat cara memilih. Tidak ada daftar pintasan atau ilustrasi.
- [Beberapa objek terpilih](mockups/editor.html?state=several): nama menjadi "3 layers selected". Seksi yang tidak berlaku untuk semuanya tidak tampil.

### Warna seleksi

Kelas T, setelah E02 ([UXD-23](decisions-and-handoff.md#uxd-23--mencari-layer-dan-warna-seleksi)). Bila seksi Fill bertuliskan "Mixed", di bawahnya ada satu baris per nilai: contoh warna, nilainya, dan "4 layers".

- Mengubah satu baris hanya mengenai layer yang memakai nilai itu, dan menjadi satu langkah undo. Nilai yang diketik di field utama tetap berlaku untuk semuanya (UIX-15).
- Yang dihitung hanya objek terpilih, bukan isinya. Nilai yang sama persis menjadi satu baris. Warna dari variabel punya baris sendiri dengan nama variabelnya, dan menggantinya melepas ikatannya, seperti di field lain.
- Urut dari yang paling banyak dipakai. Lebih dari enam: enam baris, lalu "Show all 14".

### Mencari layer

Kelas T, setelah E02 ([UXD-23](decisions-and-handoff.md#uxd-23--mencari-layer-dan-warna-seleksi)). Tombol "Find layer" di judul Layers membuka satu kolom di tempat judul itu.

- Menyaring pohon halaman yang terbuka menurut nama, tanpa membedakan huruf besar. Induk dari yang cocok tetap tampil dengan warna redup, supaya letaknya jelas. Judulnya menyebut jumlahnya: "4 of 312".
- Tidak ada yang cocok: "No layer named “harga” on this page."
- `↓` atau Enter memindah fokus ke hasil pertama. `Esc` mengosongkan kolom, lalu menutupnya. Berpindah halaman juga menutupnya.
- Mencari tidak mengubah seleksi. Layer yang terpilih selalu ikut tampil, walau namanya tidak cocok.
- Mengurutkan dengan menarik mati selama menyaring, dengan alasan "Clear the search to reorder", karena tetangganya tersembunyi.

### Popover, menu, tooltip

- Terbuka dari pemicunya, tertutup oleh `Esc`, klik di luar, atau memilih. Fokus kembali ke pemicu.
- Menu mendukung panah, Home, End dan mengetik huruf awal. Setiap baris menampilkan pintasannya.
- Terbuka ke arah yang punya tempat. Bila tidak muat di kedua arah, isinya menggulir.
- Tooltip pertama menunggu 450 ms, yang berikutnya langsung selama 300 ms. Isinya nama dan pintasan. Tampil juga saat kontrol difokus lewat keyboard. Tidak pernah memuat tombol atau informasi yang hanya ada di sana.

### Menu konteks

Klik kanan memilih objek di bawah pointer bila belum terpilih, lalu membuka menu (UIX-21). `Shift+F10` membuka menu yang sama untuk seleksi di kanvas. Di Layers, halaman dan slide ia **memilih baris yang berfokus lebih dulu**, sama seperti klik kanan, jadi menu dan Delete selalu mengenai objek yang sama. Aplikasi sekarang hanya punya satu baris di menu ini.

[Lihat](mockups/editor.html?state=menu). Bila jendelanya pendek, menunya menggulir.

| Sasaran | Isi, berurutan |
|---|---|
| Objek | Attach to message, Show the turn that changed this · Cut, Copy, Paste, Duplicate · Group, Frame selection, Add auto layout · Bring forward, Send backward · Hide, Rename · Move to page ▸ · Delete |
| Instance | Ditambah: Go to main component, Detach instance |
| Area kosong | Attach this view to message · Paste, Insert image… · Fit all · Select all |
| Baris Layers | Sama dengan objek |
| Halaman | Rename, Duplicate, Delete |
| Slide | Present from here, Rename, Hide, Export PDF… |

### Dialog

Dialog hanya untuk keputusan yang tidak dapat di-undo atau yang menahan pekerjaan. Yang dapat di-undo langsung dikerjakan. **Dua pengecualian dari PRD:** menghapus komponen utama yang masih dipakai menyebut jumlah instance lebih dulu (CMP-7), dan mengembalikan giliran mendaftar konfliknya lebih dulu (AGT-40). Aturan untuk giliran yang sudah disusul giliran lain ada di [co-editing.md](co-editing.md#mengembalikan-satu-giliran).

- `Esc` dan tombol tutup berarti Cancel. Enter menjalankan tombol yang berfokus.
- **Fokus awal ditetapkan per dialog**, pada pilihan yang tidak menghilangkan apa pun:

| Dialog | Fokus awal |
|---|---|
| Menutup atau mengganti dokumen | "Save", atau "Keep working" bila tidak ada yang perlu disimpan |
| Menutup saat ada isi yang tidak dimuat berkasnya | "Save all as .nala" |
| Pilih format | "New .nala format" |
| Laporan kehilangan sebelum menulis | "Save in new .nala format" |
| Berkas berubah di disk | "Save as…" |
| Berkas di luar folder | "Keep blocked" |
| Mengembalikan giliran, membuang salinan, menghapus halaman yang dikerjakan agen | "Cancel" atau "Keep working" |

- Fokus terkurung di dalam dialog, lalu kembali ke tempat semula.
- Dialog berkas dan peringatan sistem memakai milik OS.

### Kabar dan tugas

```mermaid
flowchart TD
    A[Ada yang perlu diketahui pengguna] --> B{Masih berlangsung?}
    B -- ya --> C[Baris status]
    B -- tidak --> D{Tentang satu kontrol?}
    D -- ya --> E[Di kontrol itu]
    D -- tidak --> F{Keadaan dokumen yang menetap?}
    F -- ya --> G[Banner di bawah bilah atas]
    F -- tidak --> H{Pekerjaan hilang tanpa keputusan pengguna?}
    H -- ya --> I[Dialog]
    H -- tidak --> J[Pesan di kanan bawah kanvas]
```

- **Pesan sukses** hilang setelah 4 detik, atau 6 detik bila punya aksi. Waktunya berhenti selama pointer atau fokus berada di atasnya. **Pesan kesalahan menetap sampai ditutup** (UIX-22).
- Pesan yang sama digabung dengan jumlah. Paling banyak tiga; selebihnya "4 more messages".
- Keberhasilan yang sudah terlihat tidak diberi pesan: menggeser objek, mengganti nama, menyimpan. Status simpan di bilah atas sudah menyebutnya.
- **Setiap tugas** punya nama, kemajuan berupa hitungan bila diketahui, dan Cancel sejak awal. Tugas selesai menjadi pesan.
- **Lewat keyboard:** `F6` berhenti di pesan lebih dulu bila ada. Fokus menghentikan waktunya. `Esc` menutup pesan itu dan mengembalikan fokus. Banner dan bilah "Showing changes" termasuk daerah kanvas.
- **Satu banner pada satu waktu**, menurut urutan ini: tidak ada salinan pengaman, salinan pemulihan, hanya-baca, berkas yang diblokir. Sisanya di balik "2 more" pada banner itu.
- Kegagalan sebagian menyebut yang berhasil, yang gagal, sebabnya, dan satu aksi untuk mencoba yang gagal saja (EXP-13, [mockup](mockups/editor.html?state=exportfail)).

### Laporan kehilangan

Satu bentuk untuk simpan, ekspor, impor dan tempel (FMT-2, FMT-7, FMT-25, NLA-25).

| Saat | Bentuk | Aksi |
|---|---|---|
| **Sebelum menulis** `.pen` atau `.nala` format lama yang tidak memuat semuanya | Dialog, dikelompokkan menurut fitur: nama, jumlah, apa yang terjadi ([mockup](mockups/png/12-data-tidak-muat.png)) | "Save in new .nala format" (utama), "Cancel", "Save .pen anyway" atau "Save older format anyway" |
| **Setelah impor atau tempel** | Pesan "14 things changed when this was opened", **menetap sampai ditutup**, membuka daftarnya. Daftar itu menggantikan isi panel kiri untuk sementara, dengan judul dan tombol "Back"; "Back" atau `Esc` mengembalikan tab semula. Setelah pesannya ditutup, daftarnya tetap ada di "3 things to fix", yang memakai tampilan yang sama | Menekan baris memilih objeknya |
| **Tidak ada yang hilang** | Di impor: "Checked. Nothing was lost." Di simpan: tanpa pesan | – |

- **Setelah tetap menyimpan dengan kehilangan**, dokumen **tidak** dianggap tersimpan utuh. Statusnya "Saved as .pen, without 2 pages", dan [menutupnya](#menutup) memakai dialog khusus.
- Laporan yang sama tidak diulang pada setiap `Ctrl+S`, kecuali daftarnya bertambah.
- Tujuan "Save in new .nala format" ada di [Simpan](#simpan).

Laporan yang tidak dapat dihitung ditulis sebagai "couldn't be checked", tidak pernah sebagai nol.

### Masalah di dokumen

Font, gambar, komponen, variabel, library, script atau shader yang bermasalah tidak pernah diam (INV-7).

- **Di kanvas:** penanda di tempat objeknya. Gambar hilang: pola penanda. Shader gagal: arsir. Script gagal: kartu berisi nama dan kalimat pertama kesalahan.
- **Di Inspector:** baris dengan nama dan sebabnya, misalnya "“Kalam” isn't installed. Shown in Noto Sans."
- **Ringkasannya** satu entri di menu judul: "3 things to fix", membuka daftar menurut jenis. Daftar yang sama dipakai laporan impor.

## State Patterns

### Status dokumen

Selalu berupa kata di bawah judul. Titik jingga hanya menemaninya.

| Status | Teks | Catatan |
|---|---|---|
| Bersih | "Saved 14.02" | Warna `ink-3`. Hanya boleh tampil bila benar; lihat [syarat rilis](decisions-and-handoff.md#celah-arsitektur-yang-memengaruhi-janji-ux) |
| Kotor | "Unsaved changes" | Edit yang menunggu dan teks yang sedang diketik ikut dihitung |
| Menyimpan | "Saving…" | Baru tampil setelah 0,4 detik |
| Menunggu langkah agen | "Saving after Candra's step…" | Bila ada edit yang menunggu |
| Gagal | "Not saved" warna `danger`, ditambah pesan yang menetap ([lihat](mockups/editor.html?state=savefail); di gambar itu salinan pengaman juga gagal, jadi kalimatnya yang lebih berat) | Aksi: "Try again", "Save as…" |
| Tersimpan sebagian ‡26 | "Saved as .pen, without 2 pages" | Masih dihitung belum tersimpan |
| Baru | "Not saved yet" | Titik jingga muncul begitu ada isi yang dapat hilang |
| Tanpa salinan pengaman | "Unsaved, no safety copy" | Bersama banner, selama sebabnya masih ada |
| Hanya-baca | Tag "Read-only" dan banner bersebab | Alat ubah mati, seleksi dan zoom hidup |

- **Bila beberapa berlaku sekaligus, tampilkan yang pertama dari urutan ini:** Read-only; "Saving…"; "Saving after…"; "Unsaved, no safety copy"; "Not saved", sampai simpan berikutnya berhasil; "Not saved yet"; "Unsaved changes"; "Saved as .pen, without…"; "Saved".
- **Pratinjau, tersimpan di dokumen, dan tersimpan di disk adalah tiga hal.** Garis putus-putus: belum di dokumen. Isi biasa dengan "Unsaved changes": di dokumen, belum di disk. "Saved": di disk.
- Bila disimpan saat agen menulis: "Saved 14.02, before Candra’s step". Kalimat status paling panjang 33 huruf, supaya muat di panel 264.

### Isi yang besar

Aturan ini diuji di mockup dengan [30 halaman dan nama panjang](mockups/editor.html?state=long&size=1024) dan [enam agen](mockups/editor.html?state=six&size=1024).

| Yang tumbuh | Aturan |
|---|---|
| **Halaman** | Daftar setinggi lima baris, lalu menggulir. [Lebih pendek](#responsive-and-platform) di jendela pendek. Jumlahnya tertulis di judul mulai enam. Halaman yang terbuka selalu digulirkan agar terlihat |
| **Layer** | Hanya baris yang terlihat yang dibuat. Lekukan 14 per tingkat sampai tingkat 6, lalu 3, paling jauh 120, sama dengan aplikasi sekarang. Panel dapat ditarik sampai 420. [Mencari layer](#mencari-layer) menyusul sebagai kelas T |
| **Nama** | Dipotong di akhir, dengan teks penuh di tooltip dan nama aksesibilitas. Judul dokumen, halaman, layer dan status masing-masing punya lebar tetap, jadi satu nama panjang tidak mendorong yang lain |
| **Percakapan** | Membuka di pesan terakhir dan mengikuti langkah yang berjalan. Bila Anda menggulir ke atas, ia berhenti mengikuti, dan "Latest" muncul di atas composer. Giliran lama dilipat menjadi permintaan, jawaban dan kartu hasil |
| **Composer** | Satu baris saat kosong, tumbuh sampai 40% tinggi panel, lalu menggulir di dalam |
| **Perintah dalam kartu izin** | Dipendekkan, dengan tombol yang selalu terlihat. Lihat [Izin](co-editing.md#izin) |
| **Agen** | Lihat [Beberapa agen](co-editing.md#beberapa-agen) |

### Memuat, kosong, gagal, pulih

| Permukaan | Memuat | Kosong | Gagal | Pulih |
|---|---|---|---|---|
| **Home** | Kartu tampil tanpa gambar, gambar menyusul | "Start with a frame", templat digambar besar | Pesan di atas daftar: sebab dan yang masih bisa dilakukan | Salinan pemulihan di atas daftar |
| **Kanvas** | Setelah 0,4 detik: "Opening {name}…" dengan Cancel. Isi muncul dari tengah | "Draw a frame, or describe one" | Dokumen lama tetap terbuka | Banner "Recovered copy from today, 14.02.10" |
| **Layers** | Sama dengan kanvas | "Frames you draw show up here" | – | – |
| **Agent** | Langkah berjalan | "What are you making?" dan tiga contoh yang mengisi composer tanpa mengirim | Kartu "Couldn't finish" | "Stopped when Nalarupa closed" pada langkah yang tertinggal |
| **Slides** | Bingkai seukuran slide, gambar menyusul | "Top-level frames on this page become slides" | Bingkai dengan sebabnya | – |
| **Browser** | Tugas di baris status | "Open a page, then click what you like" | Sebab: diblokir, minta login, tidak ada browser | "Open again" |
| **Ekspor** | Tugas dengan hitungan | "Select something, or export the page" | Daftar berhasil dan gagal | "Try the 2 again" |
| **Settings, provider** | "Testing…" di tombolnya | "Add a provider" | Di field yang salah | – |

Kerangka abu-abu berdenyut tidak dipakai. Lebih dari 2 detik selalu ada hitungan atau Cancel.

**Koneksi lambat** bukan "berpikir". Bila provider tidak mengirim apa pun selama 20 detik, langkahnya berubah menjadi ["Waiting for a reply"](mockups/editor.html?state=noprovider), menyebut berapa lama dan kapan ia berhenti sendiri (AGT-8).

### Offline

Membuka, menyunting, menyimpan dan mengekspor tetap berjalan (QLT-23), tanpa banner. Yang butuh jaringan menyebutnya di tempatnya: composer menulis "Can't reach Anthropic. Your message is kept.", dan font menulis nama penggantinya.

### Sibuk

Mengganti dokumen saat agen, skrip, AI Pen atau ekspor berjalan ditolak (UIX-5) dengan pesan yang menyediakan jalan keluarnya: "Candra is still working on Pagi Kawung." dengan aksi "Stop and open…". Aksi itu membuka [dialog menutup](#menutup) yang sama, jadi perubahan yang belum tersimpan tetap ditanyakan. Aplikasi sekarang hanya menolak.

## Interaction Primitives

### Kanvas

Perilaku klik, klik ganda, `Ctrl`+klik, marquee, snap, resize, rotasi, radius dan Alt-tarik mengikuti [EDT](../prd-native-blood/requirements.md#editor-engine-edt) tanpa perubahan. Yang ditambahkan:

| Hal | Aturan |
|---|---|
| **Menggeser pandangan** | Space ditahan, tombol tengah, alat Hand, roda (Shift+roda ke samping), dan geser dua jari di trackpad (UIX-8). Cubit di trackpad menunggu TV-2 |
| **Zoom** | Titik di bawah pointer tidak bergeser, dari 0,02× sampai 64× (UIX-9). Dari tombol, menu atau keyboard: pusatnya tengah kanvas |
| **`Esc` saat menarik** | Objek kembali ke tempat semula (EDT-35) |
| **Memutar** | Daerah putar tetap di luar sudut. Pegangan kecil muncul di atas kotak seleksi saat pointer mendekat, supaya dapat ditemukan |
| **Petunjuk modifier** | Selama menarik, baris status menampilkan yang berlaku: "Shift: straight · Alt: copy · Ctrl: no snapping". Teks ini mengganti kegiatan agen saja, dan tidak tampil bila sisanya kurang dari 240 |
| **Klik tanpa tarik saat menggambar** | Batasnya 4 piksel layar, bukan unit dokumen. Aplikasi sekarang memakai 3 unit, sehingga pada zoom 25% getaran kecil membuat bentuk mungil |
| **Melepas ke kanvas kosong** | Mendapat tanda sasaran yang sama dengan melepas ke frame |
| **Pointer** | Dalam jarak 5 dari handle, handle membesar 1. Host hanya punya lima bentuk kursor, jadi alat gambar menampilkan nama alat di dekat pointer selama 1 detik setelah dipilih |

### Pintasan

Seluruh [daftar parity](../prd-native-blood/parity-matrix.md#daftar-pintasan) berlaku, dengan satu arti yang berubah: Enter saat alat gambar aktif. Tambahan di bawah disetujui di [UXD-14](decisions-and-handoff.md#uxd-14--pintasan-baru) dan [UXD-21](decisions-and-handoff.md#uxd-21--pintasan-tab-dan-menggambar-lewat-keyboard), dan yang bertanda † bersama versi 1.1.0. Semuanya bukan parity.

| Pintasan | Aksi | Aktif saat mengetik |
|---|---|---|
| `F6`, `Shift+F6` | Pindah antar daerah editor | Ya |
| `Ctrl+.` | Stop | Ya |
| `Ctrl+1`, `Ctrl+2`, `Ctrl+3` | Tab Agent, Layers, Slides | Ya |
| Enter di kanvas, saat alat Frame, Rectangle, Ellipse atau Text aktif | Menaruh bentuk di tengah pandangan | Tidak |
| `Ctrl+N`, `Ctrl+O` | Dokumen baru, buka berkas | Tidak |
| `Ctrl+\`, `Ctrl+Alt+\` | Sembunyikan panel kiri, kanan | Tidak |
| `PageUp`, `PageDown` di kanvas | Halaman sebelumnya, berikutnya | Tidak |
| `F2` di Layers dan daftar halaman | Ganti nama | Tidak |
| `Shift+F10` † | Menu konteks | Tidak |
| `Alt+↑`, `Alt+↓` di daftar halaman † | Urutkan halaman | Tidak |
| `Alt+↓` di field W, H dan gap † | Buka pilihan mode | Hanya di field itu |
| `Ctrl+B`, `Ctrl+I`, `Ctrl+U` saat menyunting teks di kanvas | Tebal, miring, garis bawah | Hanya di sana |

**Pintasan tab** membuka tabnya dan memindah fokus ke dalamnya. Tidak pernah menutup panel; bila panel kiri tersembunyi, panelnya dibuka.

- `Ctrl+1` mendarat di composer, tanpa melampirkan seleksi. Yang melampirkan tetap `Ctrl+L`.
- `Ctrl+2` mendarat di baris layer yang terpilih, atau baris pertama. `Ctrl+3` di slide yang terpilih, atau slide pertama.
- Dari composer, drafnya tetap. Dari field, nilainya berlaku seperti saat fokus pindah. Dari teks di kanvas, sesinya selesai dan tersimpan.
- Tidak aktif selama dialog, presentasi, atau komposisi IME.

**Menggambar lewat keyboard** memakai ukuran yang sama dengan sekali klik hari ini: frame 400 × 300, persegi dan elips 100 × 100, teks menurut isinya.

- Titik tengah bentuk berada di tengah pandangan. Induknya adalah frame di titik itu, dengan aturan yang sama seperti klik.
- Setelahnya bentuk itu terpilih, alat kembali ke Move, dan fokus tetap di kanvas. Teks langsung masuk ke mode edit.
- Ulangan dari Enter yang masih ditahan diabaikan. Tanpa itu, ulangan pertama langsung masuk ke anak atau mengedit.
- Memilih alat mengumumkan caranya: "Rectangle tool. Press Enter to place one." Menaruhnya mengumumkan hasilnya: "Rectangle, 100 by 100, in Hero."
- Alat Pen tidak punya padanan ini.

### Siapa menerima tombol

Fokus menentukan arti. Urutannya: komposisi IME, field teks, menu atau dialog, daftar yang berfokus, kanvas, lalu jendela.

| Tombol keyboard | Kanvas | Daftar (Layers, halaman, slide) | Tombol di layar | Presentasi | Field teks |
|---|---|---|---|---|---|
| Space | Tangan sementara | Pilih | Tekan | Slide berikutnya | Spasi |
| Enter | Masuk ke anak, atau edit teks. Saat alat gambar aktif: [taruh bentuk](#pintasan) | Pilih | Tekan | Slide berikutnya | Berlaku; kirim di composer |
| Huruf alat (V, F, R…) | Pilih alat | Pilih alat, seperti hari ini | – | – | Huruf |
| Panah | Geser objek 1 | Pindah baris, buka, tutup | – | Pindah slide | Pindah kursor |
| Delete, Backspace | Hapus seleksi | Layers: **hapus seleksi**, seperti hari ini. Bila baris yang berfokus bukan bagian seleksi, pesannya menyebut yang dihapus: "Deleted “Lead”. Undo". Halaman: hapus baris yang berfokus. Slides: hapus frame yang berfokus, yaitu slide yang terpilih | – | Backspace: slide sebelumnya | Hapus huruf |
| `Ctrl+Enter` | Presentasi | Presentasi | Presentasi | – | Presentasi, bukan kirim (UIX-12) |
| `/` | – | – | – | – | Skill, di awal composer |

- **Panah di daftar tidak pernah menggeser objek.** Aplikasi sekarang meneruskan panah ke kanvas di ujung daftar, sehingga objek bergeser tanpa disengaja.
- **Menekan tombol dengan pointer mengembalikan fokus ke kanvas.** Daftar, field dan composer memegang fokus setelah diklik, jadi panah, `F2` dan Delete berlaku di sana. Setelah aksi lewat keyboard, fokus tinggal di kontrolnya.

**Tangga `Esc`.** Satu tekan, satu anak tangga, dari atas. **Kontrol yang berfokus didahulukan.**

1. Batalkan komposisi IME.
2. Tutup menu yang terbuka.
3. Batalkan gestur yang sedang berjalan.
4. Tinggalkan field atau ganti nama yang berfokus. Nilainya kembali bila sudah diubah, dan **fokus selalu pindah**: dari Inspector ke kanvas dengan seleksi tetap, dari ganti nama ke barisnya. Di popover, tekan pertama mengembalikan nilai yang sudah diubah dan popover tetap terbuka; bila tidak ada yang diubah, langsung anak tangga berikutnya. Sesi teks di kanvas tetap terbuka, dan fokus kembali ke sana.
5. Tutup popover, dialog, pesan yang berfokus, atau panel yang dibuka di atas kanvas.
6. Selesaikan edit teks di kanvas dan simpan isinya, seperti hari ini.
7. Keluar dari mode: lihat perubahan, pilih objek untuk dilampirkan, langkah pen.
8. Kembali ke alat Move.
9. Kosongkan seleksi.

Di presentasi hanya satu anak tangga: [keluar](#presentasi). Di composer, `Esc` menutup menu skill, lalu memindah fokus ke kanvas. **Drafnya tidak pernah dihapus.**

`Esc` tidak pernah menghentikan agen, menutup dokumen, atau membuang pekerjaan.

### Fokus

- **Fokus tidak pernah hilang.** Bila kontrol yang berfokus lenyap, fokus pindah ke kontrol berikutnya **di daerah yang sama**. Fokus baru pindah ke kanvas bila seluruh daerahnya tertutup, karena di kanvas Delete dan panah mengubah desain.
- **Yang muncul sendiri tidak pernah mengambil fokus**, termasuk kartu izin, pesan dan banner. Aturan lengkap kartu izin ada di [Izin](co-editing.md#izin).
- **Fokus yang dipindah aplikasi karena kontrolnya lenyap** tidak pernah mendarat di jawaban izin atau tombol yang menghilangkan pekerjaan, dan mengabaikan Enter serta Space selama 0,5 detik, termasuk ulangan dari tombol yang masih ditahan.
- **Kontrol yang tergulung keluar** tetap masuk urutan Tab. Aplikasi menggulirkannya dulu, baru memberi fokus. Host tidak melakukan ini sendiri; lihat [batas host](decisions-and-handoff.md#batas-host).
- **Kontrol mati** tetap dapat difokus, jadi penanda mati bawaan host tidak dipakai, karena ia menghapus fokusnya. Namanya diakhiri "unavailable", dan menekannya menampilkan serta mengumumkan sebabnya. Kontrol yang tidak dapat difokus tidak dapat menjelaskan dirinya.
- **`Ctrl+.`** dipasang ulang di setiap dialog, popover dan presentasi, karena host menghentikan pintasan di belakang lapisan penuh. Varian dengan Shift dipasang juga, untuk tata letak yang menaruh titik di sana.
- **Jalan lain ke Stop:** selama agen bekerja, `F6` yang tiba di baris status mendarat **di Stop**, bukan di tombol panel sebelah kirinya.

### Dilarang di semua epic

Satu-satunya daftar aturan lintas epic. **Selalu:**

- "Saved" hanya tampil bila benar.
- Stop, alat dan zoom tidak bergeser.
- Mockup epic diperiksa pada 1024 × 640 dan 1093 × 534, dengan nama panjang dan isi yang banyak.
- Token dan komponen berasal dari dokumen ini. Komponen, warna, pintasan atau saluran kabar baru diusulkan lewat perubahan dokumen ini, bukan di satu epic saja.

**Tidak pernah:**

- Aksi yang hanya ada saat hover, atau hanya lewat pintasan.
- Kegagalan tanpa pesan. Setiap perintah yang gagal menyebut perintah, objek dan sebabnya (APP-8) ‡3.
- Memindah kamera, halaman, tab, fokus atau seleksi tanpa aksi pengguna.
- Konfirmasi untuk hal yang dapat di-undo, kecuali CMP-7 dan AGT-40.
- Mode tersembunyi. Setiap mode punya tanda di kanvas dan jalan keluar lewat `Esc`.
- Istilah internal di antarmuka.

## Document Safety

### Simpan

**Sebelum E14** format native belum ada. Dokumen baru dan `.nala` lama disimpan sebagai `.nala` 2.19 tanpa pertanyaan format, `.pen` tetap `.pen`, dan "Save as…" menawarkan dua format itu. Pertanyaan format, laporan kehilangan saat simpan, dan halaman lebih dari satu datang bersama E14.

Tabel ini berlaku penuh sejak E14:

| Dokumen | Save |
|---|---|
| Belum pernah disimpan | Dialog Save milik OS, terisi `Documents\Nalarupa` dan nama dokumen ([UXD-13](decisions-and-handoff.md#uxd-13--simpan-pertama)). Untuk salinan pemulihan: folder berkas aslinya, dengan nama "Pagi Kawung (recovered)" |
| `.nala` lama, pertama kali | [Pilih format](mockups/png/11-pilih-format.png) sekali: format baru (bawaan) atau tetap format lama (NLA-26). Salinan asal bernama "{name} (original).nala" di folder yang sama; bila sudah ada, "(original 2)" |
| `.pen` atau `.nala` format lama, dengan isi yang tidak muat | [Laporan kehilangan](#laporan-kehilangan) lebih dulu, kapan pun isi itu ditambahkan (FMT-7) |
| Open… | Dialog OS dengan filter `.nala` dan `.pen` (UIX-34) |
| Save as… | Dialog OS dengan tiga pilihan: `.nala`, `.nala` format lama, `.pen`. Selama host tidak mengembalikan pilihan itu, `.pen` dikenali dari ekstensi, dan untuk `.nala` aplikasi bertanya lewat dialog format yang sama |
| Berkas berubah di disk | Dialog: "“Pagi Kawung” changed on disk at 14.10." dengan "Save as…" (utama), "Replace it", "Cancel" (DOC-20) |
| Hanya-baca | "Save a copy…". Apa yang ikut ke salinan itu [belum ditetapkan arsitektur](decisions-and-handoff.md#celah-arsitektur-yang-memengaruhi-janji-ux) (celah 8). Aturan UX-nya tetap: bila ada yang tidak ikut, [laporan kehilangan](#laporan-kehilangan) tampil lebih dulu |

**Ke mana "Save in new .nala format" dan "Save all as .nala" menulis.** Dari `.pen`: dialog Save milik OS terbuka di folder yang sama dengan nama yang sama. Dari `.nala` format lama: baris simpan pertama di atas, beserta salinan "(original)". Sesudahnya dokumen yang terbuka adalah berkas baru itu; berkas asalnya tidak berubah.

Save yang gagal tidak menutup apa pun dan tidak mengubah status kotor. Bila tujuan terkunci program lain, pesannya menyebut itu dan menawarkan "Save as…".

### Menutup

Satu dialog untuk menutup jendela, keluar, dan mengganti dokumen. Isinya disusun dari yang sedang berlaku, jadi gabungan apa pun punya jawaban.

| Bagian | Tampil ketika | Kalimat |
|---|---|---|
| **Judul** | Ada isi yang tidak dimuat format berkasnya | "2 pages aren’t saved anywhere yet" ([dialog](mockups/editor.html?state=closepen)) |
| | Ada perubahan belum tersimpan | "Save “Pagi Kawung” before closing?" |
| | Tidak ada, tetapi agen berjalan | "Stop Candra and close?" |
| | Tidak ada, hanya ekspor berjalan | "Close while exporting?" |
| **Baris agen** | Agen berjalan | "Candra is still working and will be stopped." |
| **Baris ekspor** | Ekspor berjalan | Kotak centang, menyala: "Finish the export first (3 of 12 done)" |
| **Baris simpan** | Ada perubahan | "Your last save was at 14.02." Belum pernah disimpan: "This document has never been saved." |
| **Baris tugas lain** | Impor, unduhan atau pemindahan berjalan | "2 other tasks will be cancelled: …", dengan namanya |
| **Tombol** | Ada isi yang tidak dimuat | Don't save · Cancel, Save all as .nala. Bila juga ada perubahan sesudah simpan terakhir: ditambah "Save .pen only", atau "Save older format only", di sebelah Don't save |
| | Ada perubahan | Don't save · Cancel, Save |
| | Tidak ada | Keep working, Close |

Saat mengganti dokumen, kata "closing" menjadi "opening “poster”", "Stop Candra and close?" menjadi "Stop Candra and open “poster”?", dan tombol "Close" menjadi "Open".

**Bila berkasnya tidak memuat semuanya** (`.pen` atau `.nala` format lama), tombol "Save" biasa tidak ditawarkan, karena menekannya tetap menghilangkan isi itu. Kalimatnya menyebut semua yang akan hilang, termasuk perubahan sesudah simpan terakhir.

**Semua pertanyaan lebih dulu, baru ada yang dihentikan:** ‡14

1. Tanya simpan, lalu lokasi, format, laporan kehilangan dan berkas yang berubah di disk, bila berlaku. Cancel di langkah ini kembali ke pekerjaan, dan agen terus berjalan.
2. Agen berhenti, edit yang menunggu diterapkan, ekspor diselesaikan atau dihentikan.
3. Berkas ditulis. Dengan begitu langkah terakhir agen ikut tersimpan.

Bila langkah 2 mengubah jawaban di langkah 1, misalnya dokumen yang tadinya bersih menjadi kotor atau ada kehilangan baru, pertanyaan itu saja yang muncul lagi. Saat itu agen sudah berhenti, dan dialognya mengatakan itu. Bila simpan gagal, jendela tetap terbuka.

### Pemulihan

![Pemulihan di Home](mockups/png/10-home-pemulihan.png)

- Setelah berhenti tidak normal, Home menampilkan setiap salinan: nama, waktu salinan, dan waktu simpan terakhir berkasnya. "Open copy" membukanya sebagai dokumen baru (MIG-10).
- **Membuka berkasnya langsung tidak melewati tawaran ini.** ‡5 Orang sering mengklik ganda berkas dari Explorer (UIX-32), dan Home tidak pernah tampil. Karena itu setiap berkas yang punya salinan pemulihan dibuka dengan [banner](mockups/editor.html?state=newercopy): "A copy with unsaved work was kept today at 14.02.10", dengan "Open copy" dan "Discard copy…". Banner ini tidak punya tombol tutup, dan **tidak bergantung pada jam**: ia tetap ada setelah berkasnya disimpan lagi, sampai setiap salinan dibuka dan disimpan, atau dibuang. Lebih dari satu: "2 copies with unsaved work were kept", dengan daftarnya.
- Setiap salinan menyebut foldernya, karena dua dokumen dapat bernama sama.
- **Salinan hanya hilang lewat dua jalan:** ‡6 dokumen hasil pemulihannya berhasil disimpan, atau pengguna memilih "Discard copy…" dan mengonfirmasinya. Membukanya, menutupnya dengan "Don't save", atau berhenti mendadak lagi tidak menghapusnya.
- Kartu berkas yang sama di daftar terbaru menulis "Unsaved copy above", supaya pengguna tidak membuka versi lama tanpa sadar.
- Kalimatnya tidak menjanjikan lebih dari yang ada. Salinan ditulis 2 detik setelah perubahan terakhir dan paling lambat setiap 10 detik (AD-14, menunggu TV-10), jadi detik terakhir dapat hilang. Yang disebut adalah waktu salinannya.
- Bila salinan tidak dapat ditulis: **banner selama sebabnya masih ada**, "Nalarupa can't keep a safety copy: the disk is full. Save your work.", dan status "Unsaved, no safety copy". Pesan yang dapat ditutup tidak cukup, karena satu jam kemudian pengguna mengira dirinya terlindungi.

### Berkas rusak

Berlaku untuk dokumen dan untuk salinan pemulihan. Bila setelah crash tidak ada salinan sama sekali, Home menyebut waktu simpan terakhir berkasnya, tanpa menjanjikan apa pun. Yang masih terbaca dibuka sebagai salinan, dan yang hilang disebut: "3 of 4 pages can still be read. The file stays as it is." ([mockup](mockups/home.html?state=missing)).

### Data dari versi lama

Satu halaman di Home pada pembukaan pertama, bukan rangkaian layar ([mockup](mockups/home.html?state=migrate)). Isinya disalin, tidak dipindah. Kunci memakai dua langkah: disalin ke penyimpanan OS dan diperiksa, lalu ditanya apakah salinan teks biasa boleh dihapus ([laporan](mockups/home.html?state=report)). "Start fresh" dapat diubah nanti lewat Settings, Files and recovery.

- **Terputus:** pembukaan berikutnya melanjutkan tanpa duplikat dan menyebut "Continued from yesterday" (MIG-4).
- **Kunci tidak dapat ditulis ke OS:** kunci dipakai hanya sampai aplikasi ditutup, salinan lama tidak dihapus, dan Settings menyebutnya (AD-26).

### Berkas di luar folder dokumen

Script dan shader di luar folder diblokir saat dibuka (SEC-10). Banner menawarkan peninjauan, lalu [satu dialog](mockups/editor.html?state=outside) untuk semuanya. Rinciannya di [OQ-14](decisions-and-handoff.md#oq-14--script-dan-shader-di-luar-folder-dokumen), **masih menunggu Architect**. Yang sudah pasti hanya pemblokirannya.

## Pages, Slides and Presenting

### Halaman

Satu komponen, dua tempat: di atas pohon Layers, dan di popover baris status. Dokumen dengan satu halaman hanya menampilkan satu baris dan tombol tambah.

| Aksi | Pointer | Keyboard |
|---|---|---|
| Buka | Klik | Panah lalu Enter; `PageUp` dan `PageDown` dari kanvas |
| Tambah | Tombol + | Tab ke tombol |
| Ganti nama | Klik ganda | `F2` |
| Urutkan | Tarik | `Alt+↑`, `Alt+↓` |
| Duplikat, hapus | Menu konteks | `Shift+F10`; `Delete` |

- Halaman baru bernama "Page 2" dan langsung dapat diganti namanya.
- Hapus tidak meminta konfirmasi, karena dapat di-undo. Pesannya: "Deleted “Checkout” with 34 layers. Undo". Halaman terakhir tidak dapat dihapus, dan menekannya [menyebut alasannya](#fokus).
- Kamera diingat per halaman selama dokumen terbuka. Seleksi dikosongkan saat berpindah.
- Objek dipindah lewat "Move to page ▸", atau dengan menarik baris Layers ke baris halaman. Setelah itu halaman yang terbuka tidak berganti, dan pesan menawarkan "Go there".
- Halaman yang sedang dikerjakan agen memuat bilah agen itu.

### Deck

**Deck adalah frame teratas yang tampil pada halaman yang terbuka**, dalam urutan dokumen. Tab Slides, presentasi dan PDF membaca daftar yang sama (UIX-18). Diputuskan maintainer di [OQ-19](decisions-and-handoff.md#oq-19--halaman-frame-slide-dan-deck).

![Tab Slides](mockups/png/13-slides.png)

*Nama halaman dan frame yang tidak ikut selalu disebut.*

Karena halaman menentukan isi deck, namanya selalu disebut:

- Kepala tab: "12 slides on “Deck”". Frame tersembunyi disebut: "1 hidden frame isn't in the deck".
- Tooltip Present: "Present 12 slides on “Deck”".
- Menekan Present pada halaman tanpa frame, sementara halaman lain punya: "“Notes” has no slides. “Deck” has 12." dengan aksi "Present “Deck”".
- Ekspor PDF menyebut halaman dan jumlahnya sebelum menulis. Bila sebuah font melarang penyematan, peringatan menyebut font itu dengan pilihan melanjutkan (TXT-18).

Urutan slide dan pohon Layers berlawanan arah, karena Layers menaruh yang paling depan di atas. Nomor slide tertulis di tab Slides, dan di tooltip serta nama aksesibilitas frame teratas di Layers. Menulisnya di setiap baris Layers akan memberi nomor juga pada halaman yang bukan deck.

### Presentasi

- Mulai dari slide yang memuat seleksi, atau slide pertama.
- Presentasi menampilkan isi dokumen, tidak pernah pratinjau. Slide yang sedang tampil tidak berubah di depan penonton ‡25: perubahan dari agen baru terlihat saat slide itu dibuka lagi.
- Presentasi mulai seketika. Edit Anda yang masih menunggu sudah ikut tampil ‡11; langkah agen yang belum selesai tidak. Lihat [Yang keluar sama dengan yang terlihat](co-editing.md#yang-keluar-sama-dengan-yang-terlihat).
- Bilah kecil di bawah: sebelumnya, "1 / 12", berikutnya, "Full screen", "Exit". Hilang setelah 2 detik tanpa gerak pointer, dan kembali saat pointer bergerak atau Tab ditekan ([mockup](mockups/present.html)). Selama fokus berada di bilah itu, ia tidak hilang, dan Space serta Enter menekan tombolnya, bukan memajukan slide.
- Klik kiri maju, klik kanan dan tengah mundur, seperti hari ini. Layar penuh memakai monitor tempat jendela berada.
- Slide yang belum siap menampilkan slide sebelumnya paling lama 1 detik, lalu bingkai kosong dengan nama slide. Tidak ada layar hitam tanpa penjelasan.
- **`Esc` sekali keluar dari layar penuh dan presentasi sekaligus.** Kamera kembali dan slide terakhir terpilih.
- Agen tetap bekerja selama presentasi, tetapi tandanya tidak tampil di atas slide. `Ctrl+.` tetap menghentikannya, dan "Stopped" tampil 2 detik di bilah bawah. Pertanyaan izin menunggu. Setelah keluar, pesannya: "Candra has waited for your answer since 14.20." dengan "Answer".

## Text

![Gaya pada sebagian teks](mockups/png/09-rentang-teks.png)

*Sebagian teks terpilih di kanvas. Inspector menyebut lingkupnya sebelum nilai apa pun.*

- **Menyunting di kanvas** memakai font, bungkus baris dan rotasi akhir (TXT-20). Enter dan `Esc` menyimpan, Shift+Enter membuat baris baru, seperti hari ini.
- **Sesi edit tetap terbuka selama fokus berada di Inspector.** ‡7 Enter di field menerapkan nilai, lalu mengembalikan fokus ke teks dengan rentang yang sama. Mengetik setelah itu mengganti isi rentang, seperti di editor teks mana pun, dan tidak pernah memicu pintasan alat. Sesi berakhir oleh `Esc`, Enter di kanvas, klik di luar teks, `Ctrl+S`, atau pindah tab dengan `Ctrl+1` sampai `Ctrl+3`.
- **Lingkup selalu tertulis** di atas seksi Text:

| Yang terpilih | Tertulis | Nilai baru berlaku untuk |
|---|---|---|
| Node text | Tanpa keterangan | Seluruh teks. Bila sebelumnya campuran, field menampilkan "Mixed" dan nilai baru menyatukannya |
| Sebagian teks | "13 characters", dengan "Whole layer" yang memilih seluruh teks tanpa menutup sesi | Rentang itu saja (UIX-38) |
| Kursor tanpa rentang | "Next text you type" | Huruf berikutnya |

- **Selama sesi teks, Inspector hanya memuat Text, Fill dan Paragraph.** Posisi dan ukuran kembali setelah sesi berakhir, supaya setiap nilai yang tampil memang berlaku untuk teks.
- **Kotak ketik hidup lebih lama daripada layernya.** ‡12 Bila agen menghapus layer yang sedang Anda ketik, kotaknya tetap terbuka sampai Anda selesai, dengan kalimat "Candra deleted this layer. Your text is kept here." Setelah Anda selesai, teks itu **menjadi layer baru di tempat yang sama**, dan pesannya memuat "Undo" dan "Copy my text". Save, menutup dokumen dan berpindah halaman menyelesaikan kotak itu dengan cara yang sama, jadi teksnya selalu ikut tersimpan. Tanpa ini, huruf berikutnya jatuh ke kanvas dan menjalankan pintasan alat.
- **Saat fokus di Inspector, sorotan rentang menyusut menjadi garis bawah nila.** Sorotan penuh mewarnai huruf, padahal saat itulah pengguna memilih warnanya.
- Rentang bercampur nilai menampilkan "Mixed", termasuk warna: "Mixed, 2 colors".
- Yang dapat diberi gaya per rentang: keluarga, ukuran, bobot, miring, garis bawah, coret, letter spacing, line height, fill. Perataan dan cara mengubah ukuran berlaku untuk seluruh layer, dan seksinya menulis "Applies to the whole layer".
- "Reset style" mengembalikan rentang ke gaya layer. Muncul hanya bila berbeda.
- Beberapa node text terpilih: gaya berlaku untuk semuanya.
- **Bila agen atau skrip mengganti isi teks bercampur gaya**, gayanya hilang menurut AD-9. Hal yang sama terjadi pada satu sifat bila agen mengubah sifat itu untuk seluruh layer. Kartu hasil menyebut keduanya: "“Headline” lost its mixed styles when Candra replaced the text."
- **IME:** teks komposisi digambar di kanvas dengan garis bawah, dan jendela kandidat mengikuti kursor. Enter selama komposisi memilih kandidat, tidak pernah mengirim pesan atau menyimpan teks.

## Accessibility Floor

PRD mewajibkan WCAG AA untuk teks (UIX-26). Sistem ini juga memakai batas AA untuk kontras tepi kontrol (3 : 1), ukuran sasaran (24 × 24) dan fokus.

- **Keyboard:** setiap kontrol dicapai dengan Tab, urut dari kiri atas, termasuk yang sedang tergulung keluar. Pohon Layers, daftar halaman dan daftar slide masing-masing satu perhentian, dengan panah di dalamnya. Kanvas satu perhentian. `F6` melompati daerah, supaya tidak perlu melewati sekitar 40 kontrol.
- **Fokus** mengikuti [aturannya sendiri](#fokus).
- **Nama** menyebut aksi atau nilai, bukan bentuk: "Hide layer", bukan "eye". Dua kontrol bernama sama di satu daerah memuat objeknya: "Hide Headline".

### Peran dan padanannya

Host 0.0.25 mengenal 14 peran. Di Windows ia hanya menyampaikan tekan, nilai field dan sakelar. **"Terpilih", "terbuka" dan nilai baris daftar tidak sampai ke pembaca layar.** Karena itu keadaan ditulis di **nama** sampai hulu menambahkannya (TV-2).

| Komponen | Peran ideal | Peran di host sekarang | Yang ditulis di nama |
|---|---|---|---|
| Tab, segmented | Tab | RadioButton | "Layers, tab 2 of 3, selected". Di macOS host sudah menyampaikan terpilih dan terbuka, jadi kata itu tidak ditulis di nama |
| Pohon Layers | Tree, TreeItem | List, ListItem | "Hero, frame, level 2, expanded, selected". Satu tombol per baris memuat seluruh nama itu |
| Menu | Menu, MenuItem | List, Button | "Duplicate, Ctrl+D" |
| Gagang geser angka | Slider | Tidak diekspos. Field di sebelahnya mengatur nilai yang sama | – |
| Kemajuan | ProgressBar | Label | "Exporting, 3 of 12" |
| Kotak centang | CheckBox | Switch | – |
| Kanvas, dialog, kelompok | Canvas, Dialog | Group, Dialog. Keduanya **tidak dapat bernama** di host | Diumumkan; lihat di bawah |
| Composer dan teks di kanvas | Edit banyak baris | Tidak terbaca: host tidak menyampaikan kursor, seleksi atau perubahan | Baris yang sedang disunting diumumkan. Lihat [batas host](decisions-and-handoff.md#batas-host) |
| Pesan, banner | Alert, Status | Label, ditambah pengumuman host | Kalimatnya |

**Kanvas** mengumumkan seleksi setiap kali berubah: "Button / Primary, instance, 212 by 60, in Actions. 1 of 11 layers." Dengan beberapa objek: "3 layers selected". Setelah digeser dengan panah: "X 72, Y 594", sekali saat tombolnya dilepas, bukan per langkah. **Dialog** mengumumkan judul dan kalimat pertamanya saat terbuka. Pohon Layers adalah jalan utama pembaca layar untuk isi dokumen, dan setiap aksi di kanvas punya padanan di sana atau di Inspector. Frame, persegi, elips dan teks dibuat dengan [Enter](#pintasan). Menggambar bebas dengan pen tidak punya padanan, dan itu disebut sebagai batas.

- **Reduced motion** mematikan semua gerak (UIX-28). Tidak ada informasi yang hanya ada di gerak.
- **Warna** tidak pernah menjadi satu-satunya pembeda.
- **Pengumuman** saat agen bekerja ada di [co-editing.md](co-editing.md#yang-diumumkan-ke-pembaca-layar). Paling banyak satu ringkasan per 20 detik.

## Responsive and Platform

![Delapan keadaan di 1024 × 640](mockups/png/14-minimum-1024.png)

*Termasuk dokumen berisi 30 halaman dan enam agen dengan perintah panjang.*

| Lebar jendela | Yang berubah |
|---|---|
| 1280 ke atas | Panel 312 dan 240 |
| 1024 sampai 1279 | Panel 264 dan 240. Tidak ada yang disembunyikan |
| Di bawah 1024 | Panel kanan menutup, panel kiri tetap. Panel kanan dapat dibuka di atas kanvas; fokus pindah ke dalamnya, dan `Esc` menutupnya lagi. Di bawah 900 Present dan Export pindah ke menu judul. Stop dan Save tetap terlihat |

| Tinggi jendela | Yang berubah |
|---|---|
| 720 ke atas | Tidak ada |
| Di bawah 720 | Daftar agen menyusut menjadi satu baris bila agennya lebih dari tiga |
| Di bawah 600 | **Panel tidak menutup**, karena menutupnya tidak menambah tinggi. Panel menggulir, daftar halaman menjadi tiga baris, dan [permintaan izin](co-editing.md#izin) menjadi satu baris di atas composer |

Panel dapat ditarik; [batas lebarnya](DESIGN.md#layout--spacing) ada di DESIGN.md. Bila jendela mengecil sampai kanvas kurang dari 360, panel kanan lalu panel kiri kembali ke lebar bawaannya. Lebar tarikan Anda kembali saat tempatnya ada lagi.

Lebar dan tinggi dihitung dalam titik setelah skala OS dan [Interface size](#settings). Ukuran jendela terkecil 800 × 440, supaya layar 1920 × 1080 pada skala 200% masih dapat memuatnya. Janji UIX-29 berlaku mulai 1024 × 640.

- **Pada 1024 × 640 selalu dapat dicapai:** composer utuh, Stop, Save, Export di bilah atas, kontrol panel, dan semua seksi Inspector dengan menggulir (UIX-29).
- **Laptop yang umum** (perkiraan setelah taskbar dan judul jendela): 1920 × 1080 pada 150% memberi sekitar 1280 × 640; 1366 × 768 pada 125% memberi sekitar [1093 × 534](mockups/editor.html?state=live&size=1093); 1920 × 1080 pada 200% memberi sekitar [960 × 460](mockups/editor.html?state=manual&size=960). Ketiganya nyata, bukan kasus tepi.

![Laptop kecil](mockups/png/18-laptop-kecil.png)

*Atas: 1093 × 534. Bawah: 960 × 460, dengan panel kanan tertutup.*

- Pindah ke monitor berskala lain: ukuran logis tetap, garis dibulatkan ulang, kanvas tajam kembali setelah ubinnya siap (UIX-7).
- Jendela pulih di dalam area kerja. Bila monitornya sudah tidak ada, jendela dibuka di monitor utama.
- **Kemampuan yang kosong di suatu OS** mengikuti [pola OQ-16](decisions-and-handoff.md#oq-16--kemampuan-platform-yang-belum-ada): disebut di tempat ia dibutuhkan, satu kali, dengan jalan lain.

## Key Flows

Tokohnya dari [PRD](../prd-native-blood/prd-native-blood.md#journeys). Setiap alur menyebut jalur gagalnya.

### UJ-1: Raka pindah tanpa kehilangan

1. Raka memasang versi baru dan membukanya. Home menampilkan "Bring your work from the earlier Nalarupa?" dengan daftar yang ditemukan, dan menyebut bahwa dokumennya tetap di tempatnya. Daftar terbaru memuat 8 dari 40 dokumennya; 32 lainnya dibuka lewat "Open a file…".
2. Ia menekan "Bring them over". Tugas berjalan di halaman yang sama dengan hitungan.
3. Laporan muncul: 14 chat, 2 kunci di penyimpanan OS, 1 dokumen terbaru tidak ditemukan. Ia memilih "Delete plain copies".
4. Ia membuka "Kebun belakang". Tampilannya sama seperti dulu.
5. Ia menekan Save. Dialog bertanya sekali tentang format. Ia memilih yang baru.
6. **Puncak:** judul menulis "Saved 09.14", dan di foldernya ada dua berkas: yang baru, dan "Kebun belakang (original).nala".

**Gagal:** pemindahan terputus. Pembukaan berikutnya melanjutkan tanpa duplikat dan menyebut "Continued from yesterday". Kunci tidak dapat ditulis ke OS: kunci dipakai hanya sampai aplikasi ditutup, salinan lama tidak dihapus, dan Settings menyebutnya.
**Kembali ke versi lama:** ia membuka berkas "(original)". Berkas format baru ditolak versi lama tanpa diubah. Pengaturan dan chat lamanya masih terbuka di sana, karena yang dipindah hanya salinannya.

### UJ-2: Sari dari brief ke desain

1. Sari membuat dokumen Design. Tab Agent terbuka, composer siap.
2. Ia menulis brief. Candra menyatakan arah desainnya dalam satu kalimat, lalu mulai menggambar. Bagian yang belum selesai berbingkai putus-putus.
3. Sari mengganti judul di kanvas saat Candra menulis skrip. Hurufnya tampil saat diketik.
4. Skrip selesai. Judul Sari bertahan, tanpa pesan apa pun.
5. Kartu hasil: "Done. Added 24 layers on Site. Checks passed after 1 fix: contrast on the hint text."
6. Ia tidak menyukainya. "Revert turn" membuka dialog: 22 layer pergi, judulnya dan frame yang memuatnya dipertahankan.
7. **Puncak:** ia menekan "Revert turn". Yang tersisa hanya pekerjaannya sendiri, sudah terpilih, dan `Ctrl+Z` dapat membatalkan semuanya.
8. Ia mengirim brief yang lebih tajam, lalu mengekspor PDF.

**Gagal:** skrip gagal, langkahnya dibuang dan dicoba lagi. Provider putus sebelum ada langkah yang selesai: kartu "Couldn't finish", dan pesannya kembali ke composer. Putus sesudahnya: langkah yang selesai tetap ada, kartunya menawarkan "Continue", dan pesan itu tidak kembali ke composer, supaya halaman yang sama tidak digambar dua kali. Layer yang Sari ubah dihapus agen: pesan yang menetap menyebutnya, dan pengembalian giliran memulihkan layer itu.

### UJ-3: Dewi menyunting sendiri

1. Dewi menekan F dan menggambar kartu. Inspector di kanan langsung memuat ukurannya.
2. Shift+A menambah auto layout. Ia mengatur gap dengan menarik huruf G.
3. "Make component" di Inspector mengubah ikonnya menjadi kawung terisi. Ia menyalinnya; salinannya kawung garis.
4. Ia mengubah teks satu instance. Inspector menulis "1 change", dan menekannya menyebut teks mana yang berbeda dari komponen utamanya.
5. Ia mengetik Latin dan Arab dalam satu baris, lalu menebalkan dua kata dengan memilihnya.
6. **Puncak:** tab Agent tidak pernah dibuka, dan tidak ada apa pun di layar yang memintanya.

**Gagal:** ia menghapus layer di dalam instance. Perintah ditolak dengan sebab dan pilihan "Hide it in this instance". Font tidak punya aksara Arab: Inspector menyebut penggantinya.

### UJ-4: Bagas dari terminal

1. Settings, Connected apps. Ia menekan "Connect" pada kliennya. Dialog menampilkan berkas yang akan diubah dan baris yang ditambahkan.
2. Kliennya membaca dokumen. Baris status menampilkan nama klien dan halaman yang dikerjakannya: "Claude Code on Site".
3. Klien mengambil referensi web, menjalankan skrip dan mengambil screenshot. Bilahnya bergerak di kanvas.
4. **Puncak:** Bagas mengubah warna saat skrip berjalan. Editnya menunggu lalu berlaku, sama seperti dengan agen bawaan.
5. Skrip CI-nya mengekspor lewat CLI. Kegagalan sebagian ditulis per berkas dan kode keluar bukan nol.

**Gagal:** Bagas menekan Stop, dan kliennya mencoba lagi. Pesannya sudah menyebutnya: "Stopped this step. Claude Code can start another." Bagas berpindah halaman saat klien bekerja: satu pesan menyebut bahwa langkah berikutnya mengikuti halaman yang terbuka. Dua klien terhubung sekaligus. Keduanya bernama "Connected app" sampai server dapat membedakannya. `open_document` ditolak karena ada perubahan belum tersimpan. Klien menerima alasannya, dan Bagas melihat pesan "Claude Code asked to open “poster.nala”. Save first, or open it yourself." Bila dokumennya bersih, permintaan itu berhasil, dan pesannya menyebut akibatnya: "Claude Code opened “poster”. “Pagi Kawung” was saved, but its undo history is gone." dengan "Open “Pagi Kawung”".

### UJ-5: aplikasi Lina berhenti mendadak

1. Listrik padam. Lina menyalakan lagi dan membuka Nalarupa.
2. Home menampilkan "Nalarupa closed unexpectedly. A copy of your work was kept." dengan dua waktu: salinan 14.02.10, berkas 13.40.
3. Ia menekan "Open copy". Dokumen terbuka sebagai "Pagi Kawung (recovered)" dengan banner bahwa berkas aslinya tidak berubah.
4. **Puncak:** pekerjaan 22 menit ada di sana. Yang hilang hanya beberapa kata terakhir, dan waktu salinannya sudah menyebutnya sebelum ia membuka.
5. Ia menekan Save. Dialog sudah terbuka di folder berkas asli, jadi salinannya berada di sebelahnya.

**Gagal:** ia membuka berkasnya langsung dari Explorer, bukan lewat Home. Banner menawarkan salinannya sebelum ia mengulang pekerjaannya. Ia menutup salinan itu tanpa menyimpan. Salinannya masih ditawarkan di Home. Salinannya rusak: yang masih terbaca dibuka, yang hilang disebut. Tidak ada salinan: Home menyebut waktu simpan terakhir berkasnya, tanpa menjanjikan apa pun.

### UJ-6: Tomo membawa berkas `.fig`

Kelas T, setelah cutover.

1. Tomo membuka berkas `.fig` berisi tiga halaman. Tugas "Opening, page 2 of 3" berjalan dengan Cancel.
2. Dokumen terbuka dengan judul nama berkasnya dan status "Not saved yet".
3. Pesan "14 things changed when this was opened" menetap sampai ditutup. Ia membuka daftar di panel kiri, dikelompokkan: diratakan, diganti, dibuang.
4. Ia menekan satu baris. Kanvas menuju objeknya.
5. **Puncak:** ia menekan Save. Dialog mengarah ke `.nala` baru, dan berkas asalnya tidak disentuh.

**Gagal:** sebagian tidak terbaca: yang terbaca dibuka, sisanya disebut. Dibatalkan: tidak ada dokumen yang terbuka dan dokumen sebelumnya tetap.

### UJ-7: Maya mempresentasikan

1. Maya membuka halaman "Deck". Tab Slides menulis "12 slides on “Deck”" dan menyebut satu frame tersembunyi.
2. Ia menekan `Ctrl+Enter`. Slide memenuhi jendela, mulai dari slide yang terpilih.
3. Ia menekan "Full screen".
4. **Puncak:** kontrol menghilang, hanya slide yang tersisa, dan panah memajukannya.
5. Setelah `Esc`, ia menekan ikon ekspor di tab Slides. Dialog menulis "12 slides on “Deck”, one PDF".

**Gagal:** font melarang penyematan: peringatan sebelum menulis, dengan nama font dan pilihan melanjutkan (TXT-18). Ia berada di halaman tanpa slide: pesan menawarkan "Present “Deck”".

## Left to Epic UX

Dokumen ini mengunci yang harus sama di semua epic. Yang di bawah sengaja belum dirinci.

| Epic | Yang dirancang di sana |
|---|---|
| E01 | Layar buka dokumen besar, tampilan baca saja, urutan ubin |
| E02 | Rincian setiap seksi Inspector di dalam [urutannya](#susunan-inspector), isi dasar [menu konteks](#menu-konteks) (aksi agennya ditambah E08), menu "+" di judul seksi, gerak pen tool, perataan. Kelas T: [mencari layer](#mencari-layer), [warna seleksi](#warna-seleksi) |
| E03 | Dialog konflik di disk, daftar salinan lebih dari tiga, pengelolaan ruang salinan |
| E04 | Pemilih font berbentuk daftar, penanda aksara tanpa font, komposisi IME per OS |
| E05 | Editor teks efek dan shader, kartu shader gagal |
| E06 | Daftar perbedaan instance, peringatan hapus komponen, masalah library |
| E07 | Kartu script gagal, input script node di Inspector |
| E08 | Rinci percakapan, login CLI, rencana kerja, lampiran, AI Pen, riwayat chat, `/` skill |
| E09 | Daftar temuan pemeriksaan, tampilan skor |
| E10 | Dialog Connect per klien |
| E11 | Jendela anotasi dan bilahnya |
| E12 | Dialog Export: format, skala, nama berkas |
| E13 | Kepadatan thumbnail, slide di deck panjang |
| E14 | Salin objek antar halaman, daftar aset, laporan migrasi per dokumen |
| E15 | Laporan impor lengkap per format |
| E16 | Halaman pemindahan, layar installer, Settings, About. Kelas T: [Interface size](#settings) |
| E17 | Tempel dengan bagian yang tidak terbawa |
| E18 | Tambah dan uji provider, kunci |

Aturan untuk semuanya ada di [satu daftar](#dilarang-di-semua-epic).
