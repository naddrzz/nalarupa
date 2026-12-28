---
name: Kelir
status: final
approval: "disetujui maintainer, 28 Desember 2026"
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

**Disetujui maintainer pada 28 Desember 2026.** Tampilan ada di [DESIGN.md](DESIGN.md). Kerja bersama agen ada di [co-editing.md](co-editing.md). Keputusan dan alasannya ada di [decisions-and-handoff.md](decisions-and-handoff.md). Dokumen menang bila berbeda dari mockup.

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
- **Alur kerja dibaca dari kiri ke kanan:** niat dan struktur di kiri, karya di tengah, ketepatan di kanan.

## Information Architecture

### Permukaan

| Permukaan | Dicapai dari | Untuk |
|---|---|---|
| **Home** | Membuka aplikasi tanpa dokumen; tombol Home | Memulai, melanjutkan, memulihkan ([mockup](mockups/home.html)) |
| **Editor** | Membuka atau membuat dokumen | Bekerja ([mockup](mockups/editor.html)) |
| **Presentasi** | `Ctrl+Enter`, tombol Present | Menampilkan deck ([mockup](mockups/present.html)) |
| **Settings** | Ikon di Home; menu judul dokumen; tautan dari pesan | Mengatur, melihat, mencabut ([mockup](mockups/editor.html?state=settings)) |

Kembali ke Home tidak menutup dokumen. Home menampilkan "Back to {document}" di atas daftar terbaru selama dokumen masih terbuka, dan baris status selama ada yang berjalan.

### Rangka editor

| Daerah | Isi | Urutan F6 |
|---|---|---|
| **Bilah atas** | Home, judul dokumen dan status simpan, tujuh alat, Undo, Redo, Present, Export, Save | 1 |
| **Panel kiri** | Tab Agent, Layers, Slides | 2 |
| **Kanvas** | Halaman yang terbuka | 3 |
| **Panel kanan** | Design: Inspector untuk seleksi | 4 |
| **Baris status** | Halaman, agen dan Stop, edit yang menunggu, tugas, zoom, sembunyikan panel | 5 |

```text
┌ Home │ Judul ▾  Unsaved changes │ ▷ # □ ○ T ✎ ✋ │ ↶ ↷        Present  Export  [Save] ┐
├ Agent  Layers  Slides ┬──────────────────────────────────────┬ Design ───────────────┤
│                       │                                      │                       │
│  niat dan struktur    │                karya                 │  ketepatan            │
│                       │                                      │                       │
├───────────────────────┴──────────────────────────────────────┴───────────────────────┤
└ ▯ Page 1/3 ▾ │ Candra drawing … [Stop] │ 2 edits waiting        Exporting 3/12   47% ▯ ┘
```

- **Agent di kiri, Design di kanan, keduanya selalu dapat terbuka bersama.** Di aplikasi sekarang keduanya berbagi satu panel, jadi pengguna tidak dapat melihat agen bekerja sambil mengubah nilai.
- **Panel tidak pernah berganti sendiri.** Memilih objek tidak memindah tab. Aplikasi sekarang berpindah dari Agent ke Design bila chat kosong.
- Tab terakhir diingat per jendela. Dokumen baru membuka Agent; dokumen lama membuka tab terakhir.
- Judul dokumen adalah menu: Rename, Save, Save as…, Export…, Show in folder, Document info, Settings, Close document.
- **Lapisan:** kanvas, lalu tanda di kanvas, popover, pesan, dialog. Satu dialog pada satu waktu. Popover tidak membuka popover, kecuali submenu satu tingkat.

### Baris status

Baris ini adalah satu-satunya tempat untuk hal yang **sedang berlangsung**. Urutannya tetap, dan bagian yang kosong tidak memakan tempat.

| Bagian | Tampil ketika | Isi |
|---|---|---|
| Halaman | Selalu | Nama dan nomor. Membuka [daftar halaman](#halaman) |
| Agen | Agen bekerja | Bilah, nama, kegiatan, Stop. Tekan untuk membuka tab Agent |
| Menunggu | Ada edit yang menunggu lebih dari 0,4 detik | "2 edits waiting". Tekan untuk daftarnya |
| Tugas | Ekspor, impor, unduhan, pemindahan | "Exporting 3 of 12", kemajuan, Cancel. Lebih dari satu: "3 tasks", membuka daftar |
| Zoom | Selalu | Kurangi, persentase, tambah, pas. Persentase membuka menu: Fit all, Fit selection, 50%, 100%, 200% |

Bila sempit, yang dipendekkan lebih dulu adalah kegiatan agen, lalu nama halaman. Stop, jumlah yang menunggu dan persentase zoom tidak pernah hilang.

### Tempat setiap kemampuan

Kemampuan dari [inventaris PRD](../prd-native-blood/parity-matrix.md) yang tidak punya layar sendiri.

| Kemampuan | Tempat |
|---|---|
| Lampiran, skill, konteks halaman | Composer: tombol klip dan `/`. `Ctrl+L` melampirkan seleksi |
| Model, thinking, Fast mode, jumlah agen, cara kerja, variasi | Satu popover [setelan giliran](mockups/editor.html?state=setup). Tombolnya menulis pilihan yang bukan bawaan: "Sonnet 5.6 · 2 agents, side by side" |
| Meter konteks | Persentase di composer. Tekan untuk rinciannya. Warna `warn` mulai 85% |
| Riwayat chat, chat baru | Menu di kepala tab Agent |
| Ambil halaman web, anotasi browser | Tombol klip, "Web page…". Selama jendela browser terbuka, statusnya tampil sebagai tugas dengan "Close browser" |
| AI Pen | Tampil sebagai agen bernama yang sedang menggambar |
| Penilaian TypeSafe | Baris di kartu hasil giliran. Dinyalakan di Settings |
| Durasi, token, cache, putaran, biaya | Baris pemakaian di bawah kartu hasil giliran |
| Hubungkan klien MCP | Settings, Connected apps |
| Ekspor seleksi, dokumen dan deck | Export di bilah atas untuk semuanya; seksi Export di Inspector untuk seleksi; ikon di tab Slides untuk deck |
| Script node, shader, komponen, font, gambar, variabel atau library bermasalah | [Masalah di dokumen](#masalah-di-dokumen) |
| Laporan crash, versi, lisensi | Home setelah berhenti mendadak; Settings, About |
| CLI, `design-eval` | Tanpa UI. Pesannya mengikuti [Voice and Tone](#voice-and-tone) |

### Settings

Sembilan bagian: Agents and models, Keys, Permissions, What leaves this computer, Connected apps, Chats, Files and recovery, This system, About. Perubahan berlaku langsung. Yang dapat gagal, seperti kunci dan provider, memakai tombol "Save" di bagiannya sendiri.

- **Files and recovery** juga memuat "Browser sign-ins and cookies" dari jendela anotasi, dengan tombol "Delete" (BRW-9).
- **Keys:** kunci tampil sebagai "Saved · ends in 4f2a". Tidak pernah dapat ditampilkan utuh. Mengubah alamat provider mengosongkan kunci dan menyebut sebabnya (SEC-5).
- **Chats:** "Chats are deleted 20 days after you last used them", dengan pilihan 7, 20, 90 hari atau tidak pernah (AGT-33).
- **What leaves this computer:** satu baris per layanan: apa yang dikirim, dan kapan (SEC-12, [mockup](mockups/editor.html?state=privacy)).
- **This system:** daftar kemampuan yang tidak tersedia di komputer ini ([OQ-16](decisions-and-handoff.md#oq-16--kemampuan-platform-yang-belum-ada)).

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

- **Berlaku** saat Enter, Tab, atau fokus pindah. `Esc` mengembalikan nilai sebelum diedit. Enter mengembalikan fokus ke kanvas; Tab ke field berikutnya.
- **Angka:** panah 1, Shift+panah 10, tarik huruf kiri untuk menggeser. Selama ditarik, kanvas ikut berubah, dan seluruh tarikan menjadi satu langkah undo.
- **Campuran:** field menampilkan "Mixed". Nilai baru berlaku untuk semua objek terpilih; panah menggeser setiap objek dari nilainya masing-masing (UIX-15).
- **Tidak diterima:** kalimat muncul di bawah field, menyebut nilai yang tetap berlaku. Fokus tidak dipaksa tinggal.
- **Nilai rumit** (gradient, gambar, efek, shader) tampil sebagai ringkasan yang dapat dibaca, misalnya "Linear, 3 colors". Menekannya membuka popover dengan editor teks JSON seperti hari ini, ditambah kesalahan per baris. Picker visual (UIX-17) kelak mengisi popover yang sama.

### Popover, menu, tooltip

- Terbuka dari pemicunya, tertutup oleh `Esc`, klik di luar, atau memilih. Fokus kembali ke pemicu.
- Menu mendukung panah, Home, End dan mengetik huruf awal. Setiap baris menampilkan pintasannya.
- Tooltip pertama menunggu 450 ms, yang berikutnya langsung selama 300 ms. Isinya nama dan pintasan. Tidak pernah memuat tombol atau informasi yang hanya ada di sana.

### Menu konteks

Klik kanan memilih objek di bawah pointer bila belum terpilih, lalu membuka menu (UIX-21). Aplikasi sekarang hanya punya satu baris di menu ini.

| Sasaran | Isi, berurutan |
|---|---|
| Objek | Attach to message · Cut, Copy, Paste, Duplicate · Group, Frame selection, Add auto layout · Bring forward, Send backward · Hide, Rename · Move to page ▸ · Delete |
| Instance | Ditambah: Go to main component, Detach instance |
| Area kosong | Attach this view to message · Paste · Fit all · Select all |
| Baris Layers | Sama dengan objek |
| Halaman | Rename, Duplicate, Delete |

### Dialog

Dialog hanya untuk keputusan yang tidak dapat di-undo atau yang menahan pekerjaan. Yang dapat di-undo langsung dikerjakan. **Dua pengecualian dari PRD:** menghapus komponen utama yang masih dipakai menyebut jumlah instance lebih dulu (CMP-7), dan mengembalikan giliran mendaftar konfliknya lebih dulu (AGT-40).

- `Esc` dan tombol tutup berarti Cancel. Enter menjalankan tombol yang berfokus.
- **Fokus awal ditetapkan per dialog**, pada pilihan yang tidak menghilangkan apa pun:

| Dialog | Fokus awal |
|---|---|
| Menutup atau mengganti dokumen | "Save", atau "Keep working" bila tidak ada yang perlu disimpan |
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
- Kegagalan sebagian menyebut yang berhasil, yang gagal, sebabnya, dan satu aksi untuk mencoba yang gagal saja (EXP-13, [mockup](mockups/editor.html?state=exportfail)).

### Laporan kehilangan

Satu bentuk untuk simpan, ekspor, impor dan tempel (FMT-2, FMT-7, FMT-25, NLA-25).

| Saat | Bentuk | Aksi |
|---|---|---|
| **Sebelum menulis** `.pen` atau `.nala` format lama yang tidak memuat semuanya | Dialog, dikelompokkan menurut fitur: nama, jumlah, apa yang terjadi ([mockup](mockups/png/12-data-tidak-muat.png)) | "Save in new .nala format" (utama), "Cancel", "Save .pen anyway" atau "Save older format anyway" |
| **Setelah impor atau tempel** | Pesan "Opened with 14 changes", membuka daftar di panel kiri | Menekan baris memilih objeknya |
| **Tidak ada yang hilang** | Di impor: "Checked. Nothing was lost." Di simpan: tanpa pesan | – |

- **Setelah tetap menyimpan dengan kehilangan**, dokumen **tidak** dianggap tersimpan utuh. Statusnya "Saved as .pen · 2 pages not included", dan menutup tetap bertanya. Dialog yang sama tidak diulang pada setiap `Ctrl+S`, kecuali daftarnya bertambah.

Laporan yang tidak dapat dihitung ditulis sebagai "couldn't be checked", tidak pernah sebagai nol.

### Masalah di dokumen

Font, gambar, komponen, variabel, library, script atau shader yang bermasalah tidak pernah diam (INV-7).

- **Di kanvas:** penanda di tempat objeknya. Gambar hilang: pola penanda. Shader gagal: arsir. Script gagal: kartu berisi nama dan kalimat pertama kesalahan.
- **Di Inspector:** baris dengan nama dan sebabnya, misalnya "“Kalam” isn't installed. Shown in Noto Sans."
- **Ringkasannya** satu entri di menu judul: "3 things to fix", membuka daftar menurut jenis. Daftar yang sama dipakai laporan impor.

## State Patterns

### Status dokumen

Selalu berupa kata di sebelah judul, bukan hanya titik.

| Status | Teks | Catatan |
|---|---|---|
| Bersih | "Saved 14.02" | Warna `ink-3` |
| Kotor | "Unsaved changes" | Edit yang menunggu dan teks yang sedang diketik ikut dihitung |
| Menyimpan | "Saving…" | Baru tampil setelah 0,4 detik |
| Menunggu langkah agen | "Saving after Candra's step…" | Bila ada edit yang menunggu |
| Gagal | "Not saved" warna `danger`, ditambah pesan yang menetap | Aksi: "Try again", "Save as…" |
| Tersimpan sebagian | "Saved as .pen · 2 pages not included" | Masih dihitung belum tersimpan |
| Baru | "Not saved yet" | – |
| Hanya-baca | Tag "Read-only" dan banner bersebab | Alat ubah mati, seleksi dan zoom hidup |

- **Pratinjau, tersimpan di dokumen, dan tersimpan di disk adalah tiga hal.** Garis putus-putus: belum di dokumen. Isi biasa dengan "Unsaved changes": di dokumen, belum di disk. "Saved": di disk.
- Bila disimpan saat agen menulis: "Saved 14.02 · without Candra's unfinished step".

### Memuat, kosong, gagal, pulih

| Permukaan | Memuat | Kosong | Gagal | Pulih |
|---|---|---|---|---|
| **Home** | Kartu tampil tanpa gambar, gambar menyusul | "Start with a frame", templat di kiri | Pesan di atas daftar: sebab dan yang masih bisa dilakukan | Salinan pemulihan di atas daftar |
| **Kanvas** | Setelah 0,4 detik: "Opening {name}…" dengan Cancel. Isi muncul dari tengah | "Draw a frame, or describe one" | Dokumen lama tetap terbuka | Banner "Recovered copy from today, 14.02.10" |
| **Layers** | Sama dengan kanvas | "Frames you draw show up here" | – | – |
| **Agent** | Langkah berjalan | "What are you making?" dan tiga contoh yang mengisi composer tanpa mengirim | Kartu "Couldn't finish" | "Stopped when Nalarupa closed" pada langkah yang tertinggal |
| **Slides** | Bingkai seukuran slide, gambar menyusul | "Top-level frames on this page become slides" | Bingkai dengan sebabnya | – |
| **Browser** | Tugas di baris status | "Open a page, then click what you like" | Sebab: diblokir, minta login, tidak ada browser | "Open again" |
| **Ekspor** | Tugas dengan hitungan | "Select something, or export the page" | Daftar berhasil dan gagal | "Try the 2 again" |
| **Settings, provider** | "Testing…" di tombolnya | "Add a provider" | Di field yang salah | – |

Kerangka abu-abu berdenyut tidak dipakai. Lebih dari 2 detik selalu ada hitungan atau Cancel.

### Offline

Membuka, menyunting, menyimpan dan mengekspor tetap berjalan (QLT-23), tanpa banner. Yang butuh jaringan menyebutnya di tempatnya: composer menulis "Can't reach Anthropic. Your message is kept.", dan font menulis nama penggantinya.

### Sibuk

Mengganti dokumen saat agen, AI Pen atau ekspor berjalan ditolak (UIX-5) dengan pesan yang menyediakan jalan keluarnya: "Candra is still working on Pagi Kawung." dengan aksi "Stop and open…". Aksi itu membuka [dialog menutup](#menutup) yang sama, jadi perubahan yang belum tersimpan tetap ditanyakan. Aplikasi sekarang hanya menolak.

## Interaction Primitives

### Kanvas

Perilaku klik, klik ganda, `Ctrl`+klik, marquee, snap, resize, rotasi, radius dan Alt-tarik mengikuti [EDT](../prd-native-blood/requirements.md#editor-engine-edt) tanpa perubahan. Yang ditambahkan:

| Hal | Aturan |
|---|---|
| **`Esc` saat menarik** | Objek kembali ke tempat semula (EDT-35) |
| **Memutar** | Daerah putar tetap di luar sudut. Pegangan kecil muncul di atas kotak seleksi saat pointer mendekat, supaya dapat ditemukan |
| **Petunjuk modifier** | Selama menarik, baris status menampilkan yang berlaku: "Shift: straight · Alt: copy · Ctrl: no snapping" |
| **Klik tanpa tarik saat menggambar** | Batasnya 4 piksel layar, bukan unit dokumen. Aplikasi sekarang memakai 3 unit, sehingga pada zoom 25% getaran kecil membuat bentuk mungil |
| **Melepas ke kanvas kosong** | Mendapat tanda sasaran yang sama dengan melepas ke frame |
| **Pointer** | Dalam jarak 5 dari handle, handle membesar 1. Host hanya punya lima bentuk kursor, jadi alat gambar menampilkan nama alat di dekat pointer selama 1 detik setelah dipilih |

### Pintasan

Seluruh [daftar parity](../prd-native-blood/parity-matrix.md#daftar-pintasan) berlaku tanpa perubahan arti. Tambahan di bawah disetujui di [UXD-14](decisions-and-handoff.md#uxd-14--pintasan-baru).

| Pintasan | Aksi | Aktif saat mengetik |
|---|---|---|
| `F6`, `Shift+F6` | Pindah antar daerah editor | Ya |
| `Ctrl+.` | Stop | Ya |
| `Ctrl+N`, `Ctrl+O` | Dokumen baru, buka berkas | Tidak |
| `Ctrl+\`, `Ctrl+Alt+\` | Sembunyikan panel kiri, kanan | Tidak |
| `PageUp`, `PageDown` di kanvas | Halaman sebelumnya, berikutnya | Tidak |
| `F2` di Layers dan daftar halaman | Ganti nama | Tidak |
| `Ctrl+B`, `Ctrl+I`, `Ctrl+U` saat menyunting teks di kanvas | Tebal, miring, garis bawah | Hanya di sana |

### Siapa menerima tombol

Fokus menentukan arti. Urutannya: komposisi IME, field teks, menu atau dialog, daftar yang berfokus, kanvas, lalu jendela.

| Tombol | Kanvas | Daftar (Layers, halaman, slide) | Tombol | Presentasi | Field teks |
|---|---|---|---|---|---|
| Space | Tangan sementara | Pilih | Tekan | Slide berikutnya | Spasi |
| Enter | Masuk ke anak, atau edit teks | Pilih | Tekan | Slide berikutnya | Berlaku; kirim di composer |
| Panah | Geser objek 1 | Pindah baris, buka, tutup | – | Pindah slide | Pindah kursor |
| Delete, Backspace | Hapus seleksi | Hapus baris yang berfokus: layer, atau halaman | – | Backspace: slide sebelumnya | Hapus huruf |
| `Ctrl+Enter` | Presentasi | Presentasi | Presentasi | – | Presentasi, bukan kirim (UIX-12) |
| `/` | – | – | – | – | Skill, di awal composer |

- **Panah di daftar tidak pernah menggeser objek.** Aplikasi sekarang meneruskan panah ke kanvas di ujung daftar, sehingga objek bergeser tanpa disengaja.
- **Menekan tombol dengan pointer mengembalikan fokus ke kanvas.** Daftar, field dan composer memegang fokus setelah diklik, jadi panah, `F2` dan Delete berlaku di sana. Setelah aksi lewat keyboard, fokus tinggal di kontrolnya.

**Tangga `Esc`.** Satu tekan, satu anak tangga, dari atas:

1. Batalkan komposisi IME.
2. Tutup menu, popover atau dialog.
3. Batalkan gestur yang sedang berjalan.
4. Selesaikan edit teks di kanvas dan simpan isinya, seperti hari ini.
5. Batalkan ganti nama atau nilai field.
6. Keluar dari mode: lihat perubahan, pilih objek untuk dilampirkan, langkah pen.
7. Kembali ke alat Move.
8. Kosongkan seleksi.

`Esc` tidak pernah menghentikan agen, menutup dokumen, atau membuang pekerjaan.

### Dilarang di semua epic

- Aksi yang hanya ada saat hover, atau hanya lewat pintasan.
- Kegagalan tanpa pesan. Setiap perintah yang gagal menyebut perintah dan sebabnya (APP-8).
- Memindah kamera, halaman, tab, fokus atau seleksi tanpa aksi pengguna.
- Konfirmasi untuk hal yang dapat di-undo, kecuali CMP-7 dan AGT-40.
- Mode tersembunyi. Setiap mode punya tanda di kanvas dan jalan keluar lewat `Esc`.
- Istilah internal di antarmuka.

## Document Safety

### Simpan

| Dokumen | Save |
|---|---|
| Belum pernah disimpan | Dialog Save milik OS, terisi `Documents\Nalarupa` dan nama dokumen ([UXD-13](decisions-and-handoff.md#uxd-13--simpan-pertama)) |
| `.nala` lama, pertama kali | [Pilih format](mockups/png/11-pilih-format.png) sekali: format baru (bawaan) atau tetap format lama (NLA-26). Salinan asal bernama "{name} (original).nala" di folder yang sama; bila sudah ada, "(original 2)" |
| `.pen` atau `.nala` format lama, dengan isi yang tidak muat | [Laporan kehilangan](#laporan-kehilangan) lebih dulu, kapan pun isi itu ditambahkan (FMT-7) |
| Save as… | Dialog OS dengan tiga pilihan: `.nala`, `.nala` format lama, `.pen`. Selama host tidak mengembalikan pilihan itu, `.pen` dikenali dari ekstensi, dan untuk `.nala` aplikasi bertanya lewat dialog format yang sama |
| Berkas berubah di disk | Dialog: "“Pagi Kawung” changed on disk at 14.10." dengan "Save as…" (utama), "Replace it", "Cancel" (DOC-20) |
| Hanya-baca | "Save a copy to edit…" |

Save yang gagal tidak menutup apa pun dan tidak mengubah status kotor. Bila tujuan terkunci program lain, pesannya menyebut itu dan menawarkan "Save as…".

### Menutup

Satu dialog untuk menutup jendela, keluar, dan mengganti dokumen. Isinya disusun dari yang sedang berlaku, jadi gabungan apa pun punya jawaban.

| Bagian | Tampil ketika | Kalimat |
|---|---|---|
| **Judul** | Ada perubahan belum tersimpan | "Save “Pagi Kawung” before closing?" |
| | Tidak ada, tetapi agen berjalan | "Stop Candra and close?" |
| | Tidak ada, hanya ekspor berjalan | "Close while exporting?" |
| **Baris agen** | Agen berjalan | "Candra is still working and will be stopped." |
| **Baris ekspor** | Ekspor berjalan | Kotak centang, menyala: "Finish the export first (3 of 12 done)" |
| **Baris simpan** | Ada perubahan | "Your last save was at 14.02." |
| **Tombol** | Ada perubahan | Don't save · Cancel, Save |
| | Tidak ada | Keep working, Close |

Saat mengganti dokumen, kata "closing" menjadi "opening “poster”".

**Urutan setelah tombol ditekan:** agen berhenti, edit yang menunggu diterapkan, ekspor diselesaikan atau dihentikan, **baru berkas ditulis**. Dengan begitu langkah terakhir agen ikut tersimpan. Bila dokumen yang tadinya bersih menjadi kotor karena langkah agen yang selesai saat berhenti, dialog muncul lagi dengan judul simpan. Bila simpan gagal, jendela tetap terbuka.

### Pemulihan

![Pemulihan di Home](mockups/png/10-home-pemulihan.png)

- Setelah berhenti tidak normal, Home menampilkan setiap salinan: nama, waktu salinan, dan waktu simpan terakhir berkasnya. "Open copy" membukanya sebagai dokumen baru (MIG-10).
- **Salinan hanya hilang lewat dua jalan:** dokumen hasil pemulihannya berhasil disimpan, atau pengguna memilih "Discard copy…" dan mengonfirmasinya. Membukanya, menutupnya dengan "Don't save", atau berhenti mendadak lagi tidak menghapusnya.
- Kartu berkas yang sama di daftar terbaru menulis "Newer copy above", supaya pengguna tidak membuka versi lama tanpa sadar.
- Kalimatnya tidak menjanjikan lebih dari yang ada. Salinan ditulis 2 detik setelah perubahan terakhir dan paling lambat setiap 10 detik (AD-14, menunggu TV-10), jadi detik terakhir dapat hilang. Yang disebut adalah waktu salinannya.
- Bila salinan tidak dapat ditulis: pesan yang menetap, satu kali, "Nalarupa can't keep a safety copy: the disk is full. Save your work." Pemberitahuan diulang hanya bila sebabnya berubah.

### Berkas rusak

Yang masih terbaca dibuka sebagai salinan, dan yang hilang disebut: "3 of 4 pages can still be read. The file stays as it is." ([mockup](mockups/home.html?state=missing)).

### Data dari versi lama

Satu halaman di Home pada pembukaan pertama, bukan rangkaian layar ([mockup](mockups/home.html?state=migrate)). Isinya disalin, tidak dipindah. Kunci memakai dua langkah: disalin ke penyimpanan OS dan diperiksa, lalu ditanya apakah salinan teks biasa boleh dihapus ([laporan](mockups/home.html?state=report)). "Start fresh" dapat diubah nanti lewat Settings, Files and recovery.

### Berkas di luar folder dokumen

Script dan shader di luar folder diblokir saat dibuka (SEC-10). Banner menawarkan peninjauan, lalu [satu dialog](mockups/editor.html?state=outside) untuk semuanya. Rinciannya di [OQ-14](decisions-and-handoff.md#oq-14--script-dan-shader-di-luar-folder-dokumen).

## Pages, Slides and Presenting

### Halaman

Satu komponen, dua tempat: di atas pohon Layers, dan di popover baris status. Dokumen dengan satu halaman hanya menampilkan satu baris dan tombol tambah.

| Aksi | Pointer | Keyboard |
|---|---|---|
| Buka | Klik | Panah lalu Enter; `PageUp` dan `PageDown` dari kanvas |
| Tambah | Tombol + | Tab ke tombol |
| Ganti nama | Klik ganda | `F2` |
| Urutkan | Tarik | `Alt+↑`, `Alt+↓` |
| Duplikat, hapus | Menu konteks | Tombol menu atau `Shift+F10`; `Delete` |

- Halaman baru bernama "Page 2" dan langsung dapat diganti namanya.
- Hapus tidak meminta konfirmasi, karena dapat di-undo. Pesannya: "Deleted “Checkout” with 34 layers. Undo". Halaman terakhir tidak dapat dihapus, dan alasannya ada di tooltip.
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
- Ekspor PDF menyebut halaman dan jumlahnya sebelum menulis.

Urutan slide dan pohon Layers berlawanan arah, karena Layers menaruh yang paling depan di atas. Nomor slide tampil di sebelah nama frame teratas di Layers supaya keduanya dapat dicocokkan.

### Presentasi

- Mulai dari slide yang memuat seleksi, atau slide pertama.
- Bilah kecil di bawah: sebelumnya, "1 / 12", berikutnya, "Full screen", "Exit". Hilang setelah 2 detik tanpa gerak pointer, dan kembali saat pointer bergerak atau Tab ditekan ([mockup](mockups/present.html)).
- Klik kiri maju, klik kanan dan tengah mundur, seperti hari ini. Layar penuh memakai monitor tempat jendela berada.
- Slide yang belum siap menampilkan slide sebelumnya paling lama 1 detik, lalu bingkai kosong dengan nama slide. Tidak ada layar hitam tanpa penjelasan.
- **`Esc` sekali keluar dari layar penuh dan presentasi sekaligus.** Kamera kembali dan slide terakhir terpilih.
- Agen tetap bekerja selama presentasi, tetapi tandanya tidak tampil di atas slide. Pertanyaan izin menunggu. Setelah keluar, pesannya: "Candra has waited for your answer since 14.20." dengan "Answer".

## Text

![Gaya pada sebagian teks](mockups/png/09-rentang-teks.png)

*Sebagian teks terpilih di kanvas. Inspector menyebut lingkupnya sebelum nilai apa pun.*

- **Menyunting di kanvas** memakai font, bungkus baris dan rotasi akhir (TXT-20). Enter dan `Esc` menyimpan, Shift+Enter membuat baris baru, seperti hari ini.
- **Sesi edit tetap terbuka selama fokus berada di Inspector.** Enter di field menerapkan nilai, lalu mengembalikan fokus ke teks dengan rentang yang sama. Mengetik setelah itu mengganti isi rentang, seperti di editor teks mana pun, dan tidak pernah memicu pintasan alat. Sesi berakhir oleh `Esc`, Enter di kanvas, klik di luar teks, atau `Ctrl+S`.
- **Lingkup selalu tertulis** di atas seksi Text:

| Yang terpilih | Tertulis | Nilai baru berlaku untuk |
|---|---|---|
| Node text | Tanpa keterangan | Seluruh teks. Bila sebelumnya campuran, field menampilkan "Mixed" dan nilai baru menyatukannya |
| Sebagian teks | "13 characters selected", dengan "Whole layer" yang memilih seluruh teks tanpa menutup sesi | Rentang itu saja (UIX-38) |
| Kursor tanpa rentang | "Next text you type" | Huruf berikutnya |

- **Saat fokus di Inspector, sorotan rentang menyusut menjadi garis bawah nila.** Sorotan penuh mewarnai huruf, padahal saat itulah pengguna memilih warnanya.
- Rentang bercampur nilai menampilkan "Mixed", termasuk warna: "Mixed, 2 colors".
- Yang dapat diberi gaya per rentang: keluarga, ukuran, bobot, miring, garis bawah, coret, letter spacing, line height, fill. Perataan dan cara mengubah ukuran berlaku untuk seluruh layer, dan seksinya menulis "Applies to the whole layer".
- "Reset style" mengembalikan rentang ke gaya layer. Muncul hanya bila berbeda.
- Beberapa node text terpilih: gaya berlaku untuk semuanya.
- **Bila agen atau skrip mengganti isi teks bercampur gaya**, gayanya hilang menurut AD-9. Hal yang sama terjadi pada satu sifat bila agen mengubah sifat itu untuk seluruh layer. Kartu hasil menyebut keduanya: "“Headline” lost its mixed styles when Candra replaced the text."
- **IME:** teks komposisi digambar di kanvas dengan garis bawah, dan jendela kandidat mengikuti kursor. Enter selama komposisi memilih kandidat, tidak pernah mengirim pesan atau menyimpan teks.

## Accessibility Floor

PRD mewajibkan WCAG AA untuk teks (UIX-26). Sistem ini juga memakai batas AA untuk kontras tepi kontrol (3 : 1), ukuran sasaran (24 × 24) dan fokus.

- **Keyboard:** setiap kontrol dicapai dengan Tab, urut dari kiri atas. Pohon Layers, daftar halaman dan daftar slide masing-masing satu perhentian, dengan panah di dalamnya. Kanvas satu perhentian. `F6` melompati daerah, supaya tidak perlu melewati sekitar 40 kontrol.
- **Fokus** tidak pernah hilang. Bila kontrol yang berfokus lenyap, fokus pindah ke induknya, lalu ke kanvas.
- **Nama** menyebut aksi atau nilai, bukan bentuk: "Hide layer", bukan "eye". Dua kontrol bernama sama di satu daerah memuat objeknya: "Hide Headline".

### Peran dan padanannya

Host 0.0.25 mengenal 14 peran. Yang kosong memakai padanan, dan keadaannya ditulis di nama atau nilai sampai hulu menambahkannya (TV-2).

| Komponen | Peran ideal | Peran di host sekarang | Yang ditulis di nama atau nilai |
|---|---|---|---|
| Tab | Tab | RadioButton | "Layers, tab 2 of 3" |
| Pohon Layers | Tree, TreeItem | List, ListItem | "Headline, text, level 3, hidden". Buka dan tutup di nilai |
| Menu | Menu, MenuItem | List, Button | "Duplicate, Ctrl+D" |
| Gagang geser angka | Slider | Tidak diekspos. Field di sebelahnya mengatur nilai yang sama | – |
| Kemajuan | ProgressBar | Label | "Exporting, 3 of 12" |
| Kotak centang | CheckBox | Switch | – |
| Kanvas | Canvas | Group | Lihat di bawah |
| Pesan, banner | Alert, Status | Label, ditambah pengumuman host | Kalimatnya |

**Kanvas** membacakan seleksi: "Button / Primary, instance, 212 by 60, in Actions. 1 of 11 layers." Dengan beberapa objek: "3 layers selected". Pohon Layers adalah jalan utama pembaca layar untuk isi dokumen, dan setiap aksi di kanvas punya padanan di sana atau di Inspector. Menggambar bebas dengan pen tidak punya padanan, dan itu disebut sebagai batas.

- **Reduced motion** mematikan semua gerak (UIX-28). Tidak ada informasi yang hanya ada di gerak.
- **Warna** tidak pernah menjadi satu-satunya pembeda.
- **Pengumuman** saat agen bekerja ada di [co-editing.md](co-editing.md#yang-diumumkan-ke-pembaca-layar). Paling banyak satu ringkasan per 20 detik.

## Responsive and Platform

![Delapan keadaan di 1024 × 640](mockups/png/14-minimum-1024.png)

| Lebar jendela | Yang berubah |
|---|---|
| 1280 ke atas | Panel 312 dan 264 |
| 1024 sampai 1279 | Panel 264 dan 240. Tidak ada yang disembunyikan |
| Di bawah 1024, atau tinggi di bawah 640 | Panel kanan menutup lebih dulu, lalu kiri. Bilah atas memindah Present dan Export ke menu judul. Stop dan Save tetap terlihat |

- **Pada 1024 × 640 selalu dapat dicapai:** composer utuh, Stop, Save, Export di bilah atas, kontrol panel, dan semua seksi Inspector dengan menggulir (UIX-29).
- Laptop 1366 × 768 pada skala 125% hanya memberi 614 titik logis. Baris terakhir tabel berlaku di sana, dan itu keadaan yang nyata, bukan kasus tepi.
- Pindah ke monitor berskala lain: ukuran logis tetap, garis dibulatkan ulang, kanvas tajam kembali setelah ubinnya siap (UIX-7).
- Jendela pulih di dalam area kerja. Bila monitornya sudah tidak ada, jendela dibuka di monitor utama.
- **Kemampuan yang kosong di suatu OS** mengikuti [pola OQ-16](decisions-and-handoff.md#oq-16--kemampuan-platform-yang-belum-ada): disebut di tempat ia dibutuhkan, satu kali, dengan jalan lain.

## Key Flows

Tokohnya dari [PRD](../prd-native-blood/prd-native-blood.md#journeys). Setiap alur menyebut jalur gagalnya.

### UJ-1: Raka pindah tanpa kehilangan

1. Raka memasang versi baru dan membukanya. Home menampilkan "Bring your work from the earlier Nalarupa?" dengan daftar yang ditemukan.
2. Ia menekan "Bring them over". Tugas berjalan di halaman yang sama dengan hitungan.
3. Laporan muncul: 14 chat, 2 kunci di penyimpanan OS, 1 dokumen terbaru tidak ditemukan. Ia memilih "Delete plain copies".
4. Ia membuka "Kebun belakang". Tampilannya sama seperti dulu.
5. Ia menekan Save. Dialog bertanya sekali tentang format. Ia memilih yang baru.
6. **Puncak:** judul menulis "Saved 09.14", dan di foldernya ada dua berkas: yang baru, dan "Kebun belakang (original).nala".

**Gagal:** pemindahan terputus. Pembukaan berikutnya melanjutkan tanpa duplikat dan menyebut "Continued from yesterday". Kunci tidak dapat ditulis ke OS: kunci dipakai hanya sampai aplikasi ditutup, salinan lama tidak dihapus, dan Settings menyebutnya.
**Kembali ke versi lama:** ia membuka berkas "(original)". Berkas format baru ditolak versi lama tanpa diubah.

### UJ-2: Sari dari brief ke desain

1. Sari membuat dokumen Design. Tab Agent terbuka, composer siap.
2. Ia menulis brief. Candra menyatakan arah desainnya dalam satu kalimat, lalu mulai menggambar. Bagian yang belum selesai berbingkai putus-putus.
3. Sari mengganti judul di kanvas saat Candra menulis skrip. Hurufnya tampil saat diketik.
4. Skrip selesai. Judul Sari bertahan, tanpa pesan apa pun.
5. Kartu hasil: "Done. Added 24 layers on Site. Checks passed after 1 fix: contrast on the hint text."
6. Ia tidak menyukainya. "Revert turn" membuka dialog: 22 layer pergi, judulnya dan frame yang memuatnya dipertahankan.
7. **Puncak:** ia menekan "Revert turn". Yang tersisa hanya pekerjaannya sendiri, sudah terpilih, dan `Ctrl+Z` dapat membatalkan semuanya.
8. Ia mengirim brief yang lebih tajam, lalu mengekspor PDF.

**Gagal:** skrip gagal, langkahnya dibuang dan dicoba lagi. Provider putus: kartu "Couldn't finish", langkah yang selesai tetap ada, pesannya kembali ke composer. Layer yang Sari ubah dihapus agen: pesan yang menetap menyebutnya, dan pengembalian giliran memulihkan layer itu.

### UJ-3: Dewi menyunting sendiri

1. Dewi menekan F dan menggambar kartu. Inspector di kanan langsung memuat ukurannya.
2. Shift+A menambah auto layout. Ia mengatur gap dengan menarik huruf G.
3. "Make component" di Inspector mengubah ikonnya menjadi kawung terisi. Ia menyalinnya; salinannya kawung garis.
4. Ia mengubah teks satu instance. Inspector menulis "1 change from the main component".
5. Ia mengetik Latin dan Arab dalam satu baris, lalu menebalkan dua kata dengan memilihnya.
6. **Puncak:** tab Agent tidak pernah dibuka, dan tidak ada apa pun di layar yang memintanya.

**Gagal:** ia menghapus layer di dalam instance. Perintah ditolak dengan sebab dan pilihan "Hide it in this instance". Font tidak punya aksara Arab: Inspector menyebut penggantinya.

### UJ-4: Bagas dari terminal

1. Settings, Connected apps. Ia menekan "Connect" pada kliennya. Dialog menampilkan berkas yang akan diubah dan baris yang ditambahkan.
2. Kliennya membaca dokumen. Baris status menampilkan nama kliennya.
3. Klien mengambil referensi web dan menjalankan skrip. Bilahnya bergerak di kanvas.
4. **Puncak:** Bagas mengubah warna saat skrip berjalan. Editnya menunggu lalu berlaku, sama seperti dengan agen bawaan.
5. Skrip CI-nya mengekspor lewat CLI. Kegagalan sebagian ditulis per berkas dan kode keluar bukan nol.

**Gagal:** dua klien terhubung sekaligus. Keduanya bernama "Connected app" sampai server dapat membedakannya. `open_document` ditolak karena ada perubahan belum tersimpan. Klien menerima alasannya, dan Bagas melihat pesan "Claude Code asked to open “poster.nala”. Save first, or open it yourself."

### UJ-5: aplikasi Lina berhenti mendadak

1. Listrik padam. Lina menyalakan lagi dan membuka Nalarupa.
2. Home menampilkan "Nalarupa closed unexpectedly. A copy of your work was kept." dengan dua waktu: salinan 14.02.10, berkas 13.40.
3. Ia menekan "Open copy". Dokumen terbuka sebagai "Pagi Kawung (recovered)" dengan banner bahwa berkas aslinya tidak berubah.
4. **Puncak:** pekerjaan 22 menit ada di sana. Yang hilang hanya beberapa kata terakhir, dan waktu salinannya sudah menyebutnya sebelum ia membuka.
5. Ia memilih Save as dan menaruhnya di sebelah berkas asli.

**Gagal:** ia menutup salinan itu tanpa menyimpan. Salinannya masih ditawarkan di Home. Salinannya rusak: yang masih terbaca dibuka, yang hilang disebut. Tidak ada salinan: Home menyebut waktu simpan terakhir berkasnya, tanpa menjanjikan apa pun.

### UJ-6: Tomo membawa berkas `.fig`

Kelas T, setelah cutover.

1. Tomo membuka berkas `.fig` berisi tiga halaman. Tugas "Opening, page 2 of 3" berjalan dengan Cancel.
2. Dokumen terbuka dengan judul nama berkasnya dan status "Not saved yet".
3. Pesan "Opened with 14 changes" membuka daftar di panel kiri, dikelompokkan: diratakan, diganti, dibuang.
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
| E02 | Isi setiap seksi Inspector, menu "+" di judul seksi, gerak pen tool, perataan |
| E03 | Dialog konflik di disk, daftar salinan lebih dari tiga, pengelolaan ruang salinan |
| E04 | Pemilih font berbentuk daftar, penanda aksara tanpa font, komposisi IME per OS |
| E05 | Editor teks efek dan shader, kartu shader gagal |
| E06 | Detach dan perubahan instance, peringatan hapus komponen, masalah library |
| E07 | Kartu script gagal, input script node di Inspector |
| E08 | Rinci percakapan, rencana kerja, lampiran, AI Pen, riwayat chat, `/` skill |
| E09 | Daftar temuan pemeriksaan, tampilan skor |
| E10 | Dialog Connect per klien |
| E11 | Jendela anotasi dan bilahnya |
| E12 | Dialog Export: format, skala, nama berkas |
| E13 | Kepadatan thumbnail, slide di deck panjang |
| E14 | Salin objek antar halaman, daftar aset, laporan migrasi per dokumen |
| E15 | Laporan impor lengkap per format |
| E16 | Halaman pemindahan, layar installer, Settings, About |
| E17 | Tempel dengan bagian yang tidak terbawa |
| E18 | Tambah dan uji provider, kunci, login |

Aturan untuk Epic UX: pakai token dan komponen di sini. Bila satu epic membutuhkan komponen, warna, pintasan atau saluran kabar baru, usulkan lewat perubahan dokumen ini, bukan di epic itu saja.
