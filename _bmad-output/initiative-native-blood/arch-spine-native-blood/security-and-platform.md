---
title: "Native Blood: keamanan, UI native, platform dan rilis"
parent_doc: arch-spine-native-blood.md
status: final
created: "2026-12-28"
updated: "2026-12-28"
---

# Native Blood: keamanan, UI native, platform dan rilis

Pendamping [Architecture Spine](arch-spine-native-blood.md). Menjawab OQ-13 dan memberi batas teknis untuk OQ-14, OQ-15, OQ-16 dan OQ-19. Aturan yang mengikat ada di AD-3, AD-26 sampai AD-30, AD-33 dan AD-34.

## Table of Contents

- [Batas kepercayaan](#batas-kepercayaan)
- [Rahasia dan transport](#rahasia-dan-transport)
- [Tujuh keadaan gagal](#tujuh-keadaan-gagal)
- [Masukan tak tepercaya](#masukan-tak-tepercaya)
- [Izin dan akses berkas](#izin-dan-akses-berkas)
- [Arsitektur UI](#arsitektur-ui)
- [Aksesibilitas](#aksesibilitas)
- [Kesenjangan host UI](#kesenjangan-host-ui)
- [Batas untuk keputusan UX](#batas-untuk-keputusan-ux)
- [Port platform](#port-platform)
- [Inventaris komponen asing](#inventaris-komponen-asing)
- [Build dan rilis](#build-dan-rilis)
- [Pasang, naik dan turun versi](#pasang-naik-dan-turun-versi)

## Batas kepercayaan

```mermaid
flowchart LR
    subgraph T1["Tepercaya: proses app"]
        ED["Editor"]
        HB["Hub"]
        PL["platform.*"]
    end
    subgraph T2["Dibatasi: proses worker"]
        VM["Skrip"]
        PR["Parser"]
        GP["Shader"]
    end
    subgraph T3["Milik OS"]
        CR["Penyimpanan kredensial"]
        TL["TLS dan proxy"]
        DR["Driver GPU"]
    end
    subgraph T4["Tidak tepercaya"]
        FL["Berkas dan clipboard"]
        WB["Halaman web"]
        MD["Keluaran model"]
        CX["Klien MCP lokal"]
    end
    FL -- byte dan batas --> PR
    PR -- draf --> ED
    MD -- skrip --> VM
    VM -- operasi --> ED
    MD -- panggilan tool --> HB
    WB -- "teks berlabel data" --> HB
    CX -- "Origin, Host, cakupan" --> HB
    HB -- "nama kunci, bukan isi" --> PL
    PL <--> CR
    PL -- "kunci ditempel saat kirim" --> TL
    GP --> DR
```

| Batas | Yang diperiksa di batas | Yang tidak boleh melintas |
|---|---|---|
| Berkas ke `worker` | Ukuran, jenis, kedalaman, piksel | Jalur berkas lain |
| `worker` ke Editor | Bentuk pesan, cakupan, schema | Rahasia, dokumen lain |
| Model ke tool | Schema, izin, cakupan, folder | Perintah tanpa transaksi |
| Web ke model | Label data, batas panjang | Instruksi yang dianggap milik pengguna |
| Klien MCP ke hub | `Origin`, `Host`, ID agen | Akses dari luar loopback |
| Hub ke `platform` | Nama kunci dan tujuan | Isi kunci tidak pernah kembali ke hub |
| Aplikasi ke OS | Modul FFI bernama | Panggilan FFI dari package lain |

`caps` Blood membatasi apa yang dapat disediakan sebuah package, bukan apa yang diteruskan pemanggil, dan tidak membatasi kode C. Karena itu batas di atas ditegakkan oleh susunan package dan proses, dengan `caps` sebagai lapis tambahan.

## Rahasia dan transport

**Keputusan OQ-13 (menunggu TV-8 dan TV-9):** klien HTTP lengkap milik OS, bukan hanya lapisan TLS-nya.

| Pilihan | Kelebihan | Kekurangan |
|---|---|---|
| **A. Klien HTTP OS** | Proxy, sertifikat perusahaan, IPv6, HTTP/2 dan pemeriksaan sertifikat ikut OS | Tiga implementasi FFI, callback dari thread asing |
| B. TLS OS di bawah klien HTTP Blood | Satu klien | `HttpStream` hanya HTTP/1.1 dan IPv4, tanpa proxy; `pkg/tls` tetap berada di graf dependensi |
| C. libcurl dibundel di semua OS | Satu perilaku | Komponen asing di Windows dan macOS tanpa kebutuhan |

| OS | Transport | Penyimpanan kunci | Yang harus dibuktikan |
|---|---|---|---|
| **Windows** | WinHTTP, mode asinkron | Credential Manager, satu entri per kunci | Aliran panjang, batal, callback setelah tutup, ukuran entri |
| **macOS** | URLSession lewat runtime Objective-C | Keychain | Delegate terlambat, izin aplikasi bertanda tangan |
| **Linux** | libcurl milik sistem, dimuat saat berjalan | Secret Service bila ada | Versi minimum, backend TLS, layanan terkunci atau tidak ada |

**Port `SecureHttp`:** buka permintaan (metode, URL, header, nama kunci), kirim badan, baca potongan, batalkan, tutup. **Redirect mati untuk setiap permintaan yang membawa kunci** (SEC-6). Permintaan tanpa kunci mengikuti paling banyak sepuluh redirect HTTPS; foto placeholder untuk `Generate` membutuhkannya. Isi kunci ditempel di dalam `platform` tepat sebelum kirim. Pemanggil hanya memegang nama kunci dan tidak pernah melihat header otorisasi.

**Semua HTTPS memakai port ini**, termasuk unduhan font, ikon dan gambar yang tidak membawa rahasia. Dengan begitu `tls`, `tls.io` dan `http` dapat dilarang dari graf dependensi rilis, dan pemeriksa build menegakkannya.

**Bertahap:** permintaan tanpa kunci dibutuhkan sejak E01 untuk gambar dari URL, lalu E04, E05 dan E07 untuk font, ikon dan placeholder. Permintaan berkunci menyusul di E08 dan E18.

**Port `SecretStore`:** simpan, baca, hapus, daftar nama. `ui.desktop` sudah memiliki lapisan Keychain untuk macOS; Windows dan Linux perlu dibuat. Umur kunci di memori: dibaca saat pertama dipakai, disimpan hanya di dalam `platform`, dan dihapus saat kunci dicabut, provider diganti, atau aplikasi ditutup. Kunci dari environment dipakai tanpa disimpan (SEC-17).

**Penyamaran** berada di satu fungsi yang dilewati log, laporan crash, transkrip dan pesan kesalahan provider. Pencocokan kunci dilakukan di dalam `platform`, sehingga isi kunci tidak perlu diberikan ke modul log. Selain itu ia mengenali bentuk kunci umum dan header otorisasi. Badan kesalahan provider hari ini masuk ke chat dan log tanpa disamarkan.

**Migrasi kunci** (MIG-3): baca dari `settings.json` lama, tulis ke penyimpanan OS, baca kembali untuk memeriksa, tampilkan hasil, lalu tanya apakah salinan teks biasa boleh dihapus. Setiap langkah dapat diulang. Migrasi kunci dan migrasi dokumen adalah dua proses terpisah.

## Tujuh keadaan gagal

| Keadaan | Yang dilakukan produk |
|---|---|
| **Penyimpanan kredensial terkunci** | Meminta OS membuka sekali. Ditolak: kunci hanya di memori sampai aplikasi ditutup, dan pengguna diberi tahu (SEC-3) |
| **Penyimpanan tidak tersedia** | Sama. Tidak pernah menulis teks biasa sebagai pengganti |
| **Koneksi dibatalkan** | Generasi naik, handle ditutup, byte berikutnya dibuang |
| **Callback datang setelah batal** | Penampung masih hidup sampai OS menutup handle. Isinya tidak diteruskan |
| **Provider tidak menjawab** | Batas sambung, lalu batas diam 240 atau 420 detik, dengan penyebab ditampilkan (AGT-8) |
| **Skrip meminta berkas di luar cakupan** | Tidak ada host function untuk itu. Ekspor di luar folder dan script node di luar folder ditolak dengan pesan |
| **Importer menerima berkas rusak atau terlalu besar** | Ditolak sebelum alokasi, atau `worker` dihentikan. Dokumen terbuka tidak berubah |

## Masukan tak tepercaya

- **Satu objek batas** diteruskan ke setiap parser: byte masuk, byte hasil dekompresi, rasio, node, kedalaman, piksel, waktu.
- **Arsip:** nama entri dicocokkan dengan pola, bukan dibersihkan. Dekompresi berhenti pada batas aktual, bukan yang dinyatakan.
- **Gambar:** dimensi diperiksa dari header sebelum dekode.
- **Font** diurai di proses `app` karena layout membutuhkannya. Ini sisa risiko: font rusak yang memicu bug dapat menutup aplikasi. Pembaca font ikut fuzzing, dan font yang menjatuhkan aplikasi dilewati pada pembukaan berikutnya.
- **Fuzzing** (SEC-9) memakai korpus tersimpan dan berjalan pada setiap kandidat rilis. Temuan menjadi tes tetap.

## Izin dan akses berkas

| Pelaku | Boleh | Tidak boleh |
|---|---|---|
| Pengguna lewat dialog | Berkas mana pun yang dipilih | – |
| Skrip `Export` | Folder dokumen, nama baru atau berkas buatannya sendiri | Dokumen terbuka, luar folder, menimpa berkas lain (EXP-15) |
| Script node dan shader | Aset di folder dokumen | Luar folder tanpa izin |
| Agen CLI | Folder dokumen kecuali dokumen terbuka, baca folder skill | Lainnya tanpa jawaban pengguna |
| Klien MCP | Tool publik | Berkas di luar `open_document` dan ekspor skrip |

Pemeriksaan jalur dilakukan setelah symlink dan junction diselesaikan, oleh satu fungsi di `runtime`.

**Hak akses data** (SEC-13): di macOS dan Linux berkas dibuat dengan mode 0600. Di Windows, Blood mengabaikan mode. Folder bawaan di `%LOCALAPPDATA%` sudah milik pengguna. Folder yang dipilih lewat `NALARUPA_DATA` membutuhkan pengaturan ACL lewat `platform.windows`.

## Arsitektur UI

```mermaid
flowchart TD
    HO["Host jendela OS"] --> LP["Loop Runner milik app"]
    LP --> ON["Ubah state UI"]
    ON --> CM["Kirim perintah"]
    CM --> ED["Editor"]
    ED --> PJ["Proyeksi terbaru"]
    PJ --> LP
    LP --> DW["Gambar ulang bagian yang berubah"]
    DW --> CV["Kanvas: ubin"]
    DW --> OV["Overlay: handle, garis bantu, kursor agen"]
    DW --> PN["Panel: Layers, Inspector, Agent"]
    RD["Renderer"] --> LP
```

| Pasangan | Batasnya |
|---|---|
| **UI layout dan layout dokumen** | Dua mesin berbeda. Panel ditata oleh UI standar. Isi dokumen ditata oleh `layout` |
| **Render UI dan render dokumen** | UI digambar host. Dokumen datang sebagai ubin |
| **Interaksi dan mutasi** | Pointer diubah menjadi koordinat dokumen lalu dikirim. Aturan snap, ambang dan seleksi berada di `editor` |
| **State UI dan state dokumen** | UI menyimpan kamera, fokus, panel, dan teks yang belum dikirim. Tidak ada salinan node |

- **Siklus jendela.** Aplikasi memakai `ui.app.Runner`, bukan `ui.app.run`, karena hanya yang pertama memberi akses ke jendela, unggah gambar dan pencegahan tutup.
- **Input kanvas.** Satu node input menerima pointer, tombol, roda dan teks. Tekan menangkap pointer sampai dilepas.
- **Pintasan** berupa tabel data dari [daftar parity](../prd-native-blood/parity-matrix.md#daftar-pintasan). Bidang teks yang fokus menahan semuanya kecuali Ctrl+S, Ctrl+Shift+S, Ctrl+Enter dan Ctrl+L (UIX-12).
- **Daftar panjang** divirtualkan: UI hanya meminta baris yang terlihat dari proyeksi layer.
- **Dialog OS** bersifat modal dan menahan loop di Windows. Editor, agen dan autosave tetap berjalan.
- **Fokus** memiliki satu pemilik per jendela. Membuka dialog atau panel menyimpan fokus lama dan mengembalikannya saat ditutup. Urutan Tab mengikuti urutan tampil. Kanvas adalah satu pemberhentian Tab (UIX-25).
- **Mode perekaman layar** (UIX-33) diuji di TV-2: host selalu mencoba DirectComposition lebih dulu, dan pilihan untuk mematikannya tidak ditemukan.
- **Reduced motion** masuk sebagai nilai tunggal di state UI dan diteruskan ke Renderer.
- **Kemajuan** pekerjaan latar tampil dari satu daftar tugas milik `runtime`, dengan tombol batal yang sama.

## Aksesibilitas

- Setiap kontrol dibuat lewat pembungkus milik `app` yang mewajibkan nama. Pemakaian langsung widget dasar di luar pembungkus ditolak oleh pemeriksa kode.
- **Tes** membuka setiap tampilan tanpa jendela, mengambil seluruh pohon aksesibilitas, dan gagal bila ada node interaktif dengan nama kosong. Node input kanvas diperiksa tersendiri karena muncul sebagai grup biasa.
- **Tes tandingan** memasang kontrol tanpa nama dan memastikan tes itu benar-benar gagal.
- Kanvas mengekspos objek terpilih, jenis, nama dan ukurannya sebagai teks. Bentuk lebih lanjut adalah keputusan UX Designer.
- Peran yang tersedia di host hanya 14. Tab, slider, menu dan tree item tidak ada. Sampai hulu menambahkannya, padanan terdekat dipakai dan dicatat sebagai temuan TV-2.

## Kesenjangan host UI

Dibaca dari sumber `pkg/ui` v0.0.25. Belum diuji di mesin nyata.

| Kebutuhan | Windows | macOS | Linux | Rencana |
|---|---|---|---|---|
| Unggah sebagian tekstur (OKR-5) | Tidak ada, setiap unggahan menunggu GPU | Lebih murah | Tekstur baru setiap kali | Hulu, lihat [grafis](graphics-and-type.md#mengirim-piksel-ke-layar-di-windows) |
| Dialog Open dan Save (UIX-34, UIX-36) | Ada, tanpa jendela induk dan tanpa mengembalikan filter terpilih | Ada | Tidak ada | `platform.windows` untuk induk; Linux lewat portal desktop |
| Clipboard HTML dan data khusus (EDT-34, FMT-14) | Tidak ada | Tidak ada | Tidak ada | `platform.*`, panggilan OS datar |
| Pembaca layar (UIX-27) | UI Automation, tiga pola | Ada | Stub mati | TV-19, OQ-16 |
| IME (TXT-16) | Ada bila kotak kursor dilaporkan | Ada | Tidak ada | TV-19, OQ-16 |
| Tutup dari logoff | Event keluar dikirim saat sesi berakhir, tetapi logoff tidak dapat ditahan | – | – | `platform.windows`; salinan pemulihan melindungi |
| Status maximized | Tidak ada | – | – | `platform.windows` |
| Reduced motion (UIX-28) | Fungsi C tanpa binding | Tidak ada | Tidak ada | `platform.*` |
| Buka berkas dari OS (UIX-32) | Argumen perintah | Event tidak ditemukan | Argumen perintah | `platform.macos` |
| Layar penuh di monitor lain (UIX-35) | Monitor saat ini | – | – | Diterima: monitor tempat jendela berada |
| Kursor crosshair dan grab | Lima bentuk saja | sama | sama | Hulu |
| Jatuhkan berkas (FMT-18) | Belum ada | Belum ada | Belum ada | Hulu atau `platform.*` |
| Pulih setelah GPU hilang | Ada, tetapi slot eksternal dikosongkan tanpa kabar | Tidak ditemukan | Kehilangan terdeteksi; pemulihan tidak ditemukan | Renderer mengunggah ulang semua ubin |
| Argumen otomasi milik host (PLT-8) | `--headless-render` dan sejenisnya dibaca di build rilis | sama | – | Tahan argumen itu sebelum host dimulai; audit paket |

Linux dan macOS tidak menahan cutover (OQ-4). Baris Windows harus selesai atau memiliki pengecualian.

## Batas untuk keputusan UX

| ID | Pemilik keputusan | Yang dapat diandalkan UX | Batas teknis |
|---|---|---|---|
| OQ-14 | Architect, UX Designer | Aset luar folder dikenali saat dibuka, beserta daftar node pemakainya. Menyalin ke dalam dokumen atau mengizinkan per berkas sama-sama mungkin | Usulan Architect: "salin ke dalam dokumen" sebagai pilihan utama, karena izin per berkas tidak ikut saat dokumen berpindah mesin. Izin disimpan di folder data, bukan di dokumen |
| OQ-15 | UX Designer | Migrasi, pemulihan, laporan kehilangan dan rencana pengembalian semuanya berupa data yang dapat ditampilkan sebelum diterapkan | Konflik pengembalian datang sebagai daftar berjenis |
| OQ-16 | Architect, maintainer | – | Menunggu TV-19. Pilihannya: modul D-Bus sendiri, kontribusi hulu, atau rilis Linux yang menyebut keterbatasannya |
| OQ-19 | UX Designer, maintainer | Daftar slide adalah hasil hitung dari halaman, bukan data tersimpan. Usulan PM (frame teratas halaman aktif) maupun semua halaman sama-sama murah | Tab, presentasi dan PDF membaca satu fungsi yang sama (UIX-18) |

## Port platform

| Port | Isi | Windows | macOS | Linux |
|---|---|---|---|---|
| `SecureHttp` | HTTPS dengan rahasia | WinHTTP | URLSession | libcurl |
| `SecretStore` | Kunci | Credential Manager | Keychain | Secret Service |
| `Desktop` | Dialog, clipboard, notifikasi, buka berkas, posisi jendela | `ui.desktop` dan tambahan | `ui.desktop` dan tambahan | Portal desktop |
| `SystemFonts` | Folder dan konfigurasi font | Folder sistem dan pengguna | Folder Library | fontconfig dibaca sendiri |
| `Gpu` | Shader dokumen | D3D12 | Metal | Vulkan |
| `Processes` | Pohon proses, batas memori, memori bersama | Job Object | Grup proses | Grup proses |
| `FileSecurity` | Hak akses folder data | ACL | Mode | Mode |
| `CrashSink` | Alihkan stderr ke berkas saat mulai | Handle standar | Deskriptor | Deskriptor |

Setiap port memiliki pengganti di memori untuk tes. CLI merangkai hanya port yang dibutuhkannya, sehingga `render` berjalan tanpa jendela dan tanpa GPU.

## Inventaris komponen asing

**Isi setiap entri:** nama, versi, sumber, lisensi, alasan, langsung atau transitif, batas akses, platform, status persetujuan, pemilik, alternatif Blood, tanggal tinjau, cara ditautkan, dan bukti pemeriksaan.

**Yang diperkirakan ada saat cutover Windows:**

| Komponen | Cara masuk | Dasar | Alternatif Blood |
|---|---|---|---|
| Runtime C dan API Windows | Ditautkan oleh runtime Blood | DEP-2 | Tidak ada |
| Host UI standar, sekitar 14.500 baris C | Dikompilasi dari `ui` | DEP-5, OQ-2 | Host sendiri lewat ABI OS |
| `ui.desktop`, sekitar 1.400 baris C | Dikompilasi | DEP-5, OQ-2 | `platform.windows` |
| D3D12, DXGI, DirectWrite, DirectComposition, DWM, IMM32 | Ditautkan oleh host | DEP-3 | Tidak ada |
| `d3dcompiler_47.dll` | Dimuat saat shader dipakai | Batas OS, OQ-25 | Penulis bytecode di Blood |
| WinHTTP, Advapi32 | FFI di `platform.windows` | DEP-4 | Dilarang oleh kebijakan |

**Tambahan di Linux:** wayland, xcb, xkbcommon, HarfBuzz, FreeType, fontconfig, dbus-1 (pilihan), libcurl, dan `wgpu_native` yang dipakai host UI. Yang terakhir termasuk DEP-6 dan memerlukan pengecualian sebelum rilis Linux.

**Cara mendeteksi.** Tidak ada satu perkakas yang cukup, jadi gerbang membandingkan lima sumber:

| Yang dicari | Sumber |
|---|---|
| Dependensi langsung dan transitif, izin FFI | `package.lock` dan `blood pkg why` |
| Sumber C, pustaka, framework, simbol yang dinyatakan | Manifest setiap package |
| Sumber native yang benar-benar masuk | `MANIFEST.txt` dari `blood build --emit ir` |
| Pustaka dinamis, simbol impor dan ekspor | Pemeriksaan binary akhir per OS |
| Pustaka yang dimuat terlambat | Tes yang menjalankan setiap fitur sambil mencatat modul termuat |
| Proses luar | Daftar pemanggil port `Processes` |
| Callback FFI | `allow_callbacks` dan daftar `@c_fn` |
| Dependensi waktu build dan aset hasil generator | Daftar perkakas build dan hash keluaran generator |
| Jejak Go | Pencarian penanda build Go di setiap berkas paket |

**Bertahap:** E01 membuat daftarnya dan pemeriksa dependensi. Pemeriksaan binary, build ganda dan gerbang rilis dibangun di E16.

**Gerbang:** perbedaan antara daftar yang disetujui dan yang ditemukan menggagalkan build rilis (NAT-6). Pengecualian NAT-13 kedaluwarsa pada tanggal tinjaunya. Lisensi diisi tangan karena lockfile Blood tidak memuatnya, dan `THIRD_PARTY_NOTICES.md` dibuat dari inventaris yang sama (PLT-16).

## Build dan rilis

```mermaid
flowchart LR
    SRC["blood/ dan lockfile"] --> CHK["check, lint, tes,<br/>pemeriksa dependensi"]
    AST["Panduan, templat, ikon"] --> GEN["Generator konstanta"]
    GEN --> CHK
    CHK --> B1["Build rilis 1"]
    CHK --> B2["Build rilis 2"]
    B1 --> CMP{"Byte sama?"}
    B2 --> CMP
    CMP -- ya --> INV["Inventaris dan audit binary"]
    CMP -- tidak --> STOP["Berhenti, cari sebab"]
    INV --> PKG["Installer, portable, DMG, tarball"]
    PKG --> SIG["Tanda tangan, notarisasi"]
    SIG --> TST["Pasang, naik, turun, hapus di mesin bersih"]
    TST --> REL["Rilis dan bukti"]
```

| Hal | Rancangan |
|---|---|
| **Binary** | `nalarupa` (GUI, juga peran `worker`) dan `nalarupa-cli` (konsol, juga peran `worker`) |
| **Toolchain** | `0.0.25` di `workspace.blood`. Compiler dipasang manusia dari arsip dengan hash. Unduh otomatis dilarang |
| **Dependensi** | Commit dan hash di lockfile. Build rilis memakai mode offline dari cache yang sudah diisi |
| **Dapat diulang** | Compiler memiliki pengaturan untuk itu, tetapi jaminan tertulis tidak ditemukan. Karena itu dibuktikan dengan dua build |
| **CPU** | Bawaan x86-64 membutuhkan AVX2. Dipilih setelah TV-16 (OQ-23) |
| **Aset** | Tidak ada penanaman berkas di Blood. Generator menghasilkan konstanta, dan tes memastikan keluarannya masih cocok |
| **Simbol** | Build rilis tanpa simbol. Berkas simbol disimpan per rilis untuk membaca laporan crash |
| **Nama dan versi** | Satu sumber versi untuk aplikasi, CLI, MCP, installer (PLT-17) |
| **Otomasi jendela** | Package tersendiri yang hanya dirangkai build pengembangan. Audit paket memastikan tidak ada di rilis (PLT-8) |
| **Lintas kompilasi** | Hanya untuk pemeriksaan. Paket rilis dibuat di OS-nya |

## Pasang, naik dan turun versi

| Dari | Keadaan yang ditemukan | Yang dilakukan |
|---|---|---|
| **0.1.0** | Hanya zip portable. Tidak ada entri registry atau uninstaller | Migrasi folder data. Folder aplikasi lama tidak disentuh dan disebut di laporan |
| **0.2.0** | Installer per mesin di `Program Files\Nalarupa`, kunci registry `Nalarupa` | Installer baru membaca daftar berkas versi lama dan menghapusnya, termasuk pustaka yang tidak lagi dipakai |
| **Aplikasi Go** | Kunci dan folder yang sama | Sama |
| **Pratinjau Blood** | Nama dan folder data terpisah | Tidak saling menyentuh (PLT-23) |

- **Daftar berkas terpasang** ditulis installer, sehingga naik versi dan hapus bekerja dari daftar nyata, bukan nama tetap (PLT-11, PLT-12).
- **Folder data Blood** berbeda dari folder data Go. Pembukaan pertama menyalin, tidak memindahkan. Di Windows dan Linux posisi jendela berada di folder konfigurasi terpisah; di macOS, atau bila `NALARUPA_DATA` diisi, foldernya sama. Migrasi membaca keduanya (MIG-1, MIG-2).
- **Linux:** installer tetap per pengguna di `~/.local`, menolak menimpa berkas yang bukan miliknya, dan menghapus sisa pustaka versi lama (PLT-14).
- **Tool screenshot dan eval** menjadi program di `tools/`, memakai folder data sementara dan otomasi jendela pengembangan (PLT-9).
- **Migrasi** mencatat langkah yang selesai dan dapat diulang tanpa duplikat (MIG-4), lalu menampilkan laporan (MIG-5).
- **Turun versi:** installer lama dipasang di atas daftar berkas baru. Dokumen native tidak terbuka di aplikasi Go; salinan asal dan ekspor 2.19 terbuka (MIG-7).
- **macOS 13 dan 14** tidak dapat naik ke versi Blood (OQ-4). Catatan rilis menyebutnya.
