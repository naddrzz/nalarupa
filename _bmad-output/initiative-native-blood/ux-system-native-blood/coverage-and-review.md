---
title: "Kelir: cakupan, penilaian aplikasi sekarang dan bukti"
parent_doc: ux-system-native-blood.md
status: final
version: 1.1.0
approval: "1.1.0 disetujui maintainer, 28 Desember 2026"
created: "2026-12-28"
updated: "2026-12-28"
---

# Kelir: cakupan, penilaian aplikasi sekarang dan bukti

## Table of Contents

- [Bukti dan batasnya](#bukti-dan-batasnya)
- [Penilaian aplikasi sekarang](#penilaian-aplikasi-sekarang)
- [Perbedaan antar sumber](#perbedaan-antar-sumber)
- [Yang berubah dari aplikasi sekarang](#yang-berubah-dari-aplikasi-sekarang)
- [Cakupan UIX](#cakupan-uix)
- [Product invariants](#product-invariants)
- [Architecture Decisions terkait UX](#architecture-decisions-terkait-ux)
- [Pertanyaan yang diserahkan ke UX](#pertanyaan-yang-diserahkan-ke-ux)
- [Cakupan journey](#cakupan-journey)
- [Lima belas keadaan bersama agen](#lima-belas-keadaan-bersama-agen)
- [Cakupan area yang diminta](#cakupan-area-yang-diminta)
- [Dua belas pengalaman yang diminta](#dua-belas-pengalaman-yang-diminta)
- [Putaran kritik, 28 Desember 2026](#putaran-kritik-28-desember-2026)

## Bukti dan batasnya

| Jenis | Yang termasuk | Batas |
|---|---|---|
| **Dilihat sebagai gambar** | Enam screenshot di `docs/screenshots`; setiap mockup di folder ini | Screenshot berasal dari versi 0.1.0, bukan aplikasi sekarang |
| **Dibaca dari kode** | UI Go pada `b9f0fcd`; `pkg/ui` Blood v0.0.25, termasuk urutan Tab, UI Automation, cincin fokus dan peta tombol di Windows | Tidak dijalankan. Perilaku saat berjalan dapat berbeda |
| **Dihitung** | Kontras token; luas kanvas; letak alat dan Stop; kontras 10.862 teks di 210 keadaan mockup, terendah 4,58 : 1 | Berlaku untuk mockup, bukan aplikasi |
| **Dirender** | Mockup di Chrome pada 1024 × 640, 1440 × 900 dan 1920 × 1080, ditambah 1093 × 534 dan 960 × 460 untuk laptop kecil | Font penggantinya Open Sans, sedikit lebih lebar dari Segoe UI. Di Windows, HTML yang sama memakai Segoe UI |
| **Disimulasikan** | Keadaan agen, edit yang menunggu, pengembalian giliran; jarak warna agen untuk protanopia dan deuteranopia | Gambar diam. Tidak ada waktu nyata. Simulasi warna memakai satu model, tanpa penguji |
| **Ditinjau** | Versi 1.0.0: dua peninjau agen. Versi 1.1.0: empat reviewer agen dalam [dua putaran](#putaran-kritik-28-desember-2026), lalu dua pemeriksa acceptance: satu mencocokkan ke PRD dan arsitektur, satu membaca sebagai developer | Bukan pengguna, dan bukan manusia. **Perbaikan atas temuan acceptance, dan rincian UXD-21 sampai UXD-23, diperiksa penulis sendiri.** Ketiganya belum digambar di mockup |
| **Belum diuji** | Apa pun di Blood, di Windows, dengan pembaca layar, IME, trackpad, atau pengguna | TV-1, TV-2, TV-16, TV-19 |

Aplikasi Go yang sekarang tidak saya tangkap ulang. Membangunnya memerlukan unduhan `wgpu-native`, dan itu termasuk memasang dependency.

## Penilaian aplikasi sekarang

Bukti kode berada di `app/`.

**Sudah baik, dipertahankan:**

| Hal | Bukti |
|---|---|
| Cara memilih berlapis: klik, klik ganda, `Ctrl`+klik, dan marquee dari area kosong artboard | `canvas.go:2174` |
| Ukuran tanda di kanvas tetap pada setiap zoom; label jarak dan garis bantu terbaca | `canvas.go:1098`, `canvas.go:1180` |
| Field angka: tarik label, panah, Shift ×10, Mixed relatif, satu langkah undo | `widgets.go` (ScrubNumField) |
| Setiap kontrol bernama, dan ada tes yang menjaganya | `ui_test.go:31` |
| Agen bernama Indonesia dan punya kursor. Itu watak produk ini | `agent_layer.go:859` |
| Desain tampil selagi ditulis | `agent-live.png` |
| Gerak singkat, keluar lebih cepat dari masuk, mati saat reduced motion | `motion.go` |

**Menghambat:**

| Hal | Bukti | Dijawab di |
|---|---|---|
| Design dan Agent tidak dapat terlihat bersamaan | `app_state.go:1559` | [Rangka editor](EXPERIENCE.md#rangka-editor) |
| Tidak ada yang menyebut siapa mengubah apa. Kilasan tulisan agen sekitar 0,27 detik; Layers, Inspector dan Undo tanpa nama | `agent_layer.go:730` | [Melihat perubahan](co-editing.md#melihat-perubahan) |
| Cahaya "Generating" mewarnai desain yang sedang dinilai | `agent-live.png`, `agent_layer.go:649` | [Tanda di kanvas](DESIGN.md#tanda-di-kanvas) |
| Banyak kegagalan diam: undo, group, align, flip, rename, resize, tempel kosong | `app_state.go:711`, `canvas.go:2675` | [Dilarang di semua epic](EXPERIENCE.md#dilarang-di-semua-epic) |
| Kesalahan dari engine tampil seperti info dan hilang setelah 3,5 detik | `app_state.go:302` | [Kabar dan tugas](EXPERIENCE.md#kabar-dan-tugas) |
| `Esc` tidak membatalkan tarikan, tetapi mengosongkan seleksi | `app_state.go:1287` | [Tangga Esc](EXPERIENCE.md#siapa-menerima-tombol) |
| Panah di ujung daftar Layers menggeser objek | `layers.go:698` | Sama |
| Menutup jendela tidak menanyakan simpan | `main.go:87` | [Menutup](EXPERIENCE.md#menutup) |

**Dapat disederhanakan:**

| Hal | Bukti | Menjadi |
|---|---|---|
| Composer: sampai enam baris kontrol di lebar 280 | `agent_panel.go:2663` | Satu baris dan satu popover |
| "1×" berarti jumlah agen, "1x" berarti variasi | `agent_panel.go:2818`, `2946` | "2 agents", "3 variations" |
| Empat chip Hug dan Fill, dua baris perataan | `inspector.go:861` | Mode di dalam field, petak 3 × 3 |
| Tombol persentase zoom ternyata memaskan ke layar | `toolbar.go:113` | Menu berisi pilihan |

**Dirancang ulang:** Home (judul besar dan teks teknis "Go core, GPU-native UI" mengalahkan pekerjaan pengguna), panel agen, sistem pesan, tanda agen di kanvas, menu konteks yang hanya satu baris.

**Belum punya pengalaman sama sekali:** pemulihan, migrasi, halaman, gaya rentang teks, laporan kehilangan, hanya-baca, konflik di disk, kemajuan ekspor, pengembalian giliran, daftar izin, data keluar, dan kanvas kosong.

## Perbedaan antar sumber

| Yang berbeda | Sumber A | Sumber B | Jenis | Yang dipakai |
|---|---|---|---|---|
| Kanvas gelap atau terang | Lima screenshot: gelap `#1C1C1F` | Kode sejak `74d7b0f` dan UIX-30: putih | Screenshot usang | Terang |
| Isi bilah atas, "Rust core" | Screenshot 0.1.0 | Kode sekarang | Screenshot usang | Kode |
| Layar penuh presentasi | README menjanjikan | Kode memenuhi jendela saja | Sudah ditangani | UIX-19 dan UIX-35 |
| Kontrol ber-role tab, tree, slider | UIX-24, UIX-27 | Host punya 14 peran | Keterbatasan teknis | [Padanan](EXPERIENCE.md#peran-dan-padanannya), TV-2 |
| Reduced motion | UIX-28: hentikan animasi | `MotionPref.Reduced` tetap memudarkan | Keterbatasan teknis | `Instant` |
| Izin "Auto" | AGT-30: satu dari tiga jawaban | Kode: mengubah pengaturan semua giliran berikutnya. SEC-11: bercakupan dan dapat dicabut | Keputusan disetujui (SEC-11) | Cakupan dipilih saat menjawab |
| Jumlah agen | AGT-13: satu sampai enam | UI sekarang: satu sampai empat | Sengaja diperluas | Enam |
| Pintasan saat mengetik | UIX-12: empat saja | Stop, pindah daerah dan pindah tab perlu keyboard | Disetujui; PRD belum diselaraskan | [UXD-14](decisions-and-handoff.md#uxd-14--pintasan-baru), [UXD-21](decisions-and-handoff.md#uxd-21--pintasan-tab-dan-menggambar-lewat-keyboard) |
| Script di luar folder | SEC-10: tolak | OQ-14 membuka izin per berkas | Butuh keputusan Architect | [Blokir saja; salin diusulkan](decisions-and-handoff.md#oq-14--script-dan-shader-di-luar-folder-dokumen) |
| Tempat simpan pertama | Kode: diam-diam ke folder bawaan | UIX-36 mengatur Save As saja | Disetujui: buka dialog | [UXD-13](decisions-and-handoff.md#uxd-13--simpan-pertama) |
| Urutan slide | Tab Slides dari depan | Layers dari belakang | Sifat dua daftar | Nomor di tab Slides, dan di tooltip Layers |
| Aplikasi tetap terbuka saat masukan rusak | INV-15, CUT-4: semua invariant lulus | OQ-21: pembaca dokumen dan font di proses utama, sisa risiko diterima | **Kontradiksi, butuh keputusan sebelum cutover** | Salinan pemulihan melindungi pekerjaan |
| Arti "Detach" | CMP-6: melepas instance | Tombol Go melepas status komponen utama | Diputuskan UX | "Detach instance" dan "Turn back into a frame" |

Memperbarui screenshot README adalah pekerjaan `cmd/shots` dan tidak dilakukan di tahap ini.

## Yang berubah dari aplikasi sekarang

Perubahan yang akan dirasakan pengguna lama. Semua pintasan dan nama alat tetap, kecuali Enter saat alat gambar aktif. **Ini satu-satunya daftarnya.** Kolom terakhir menyebut apakah barisnya diusulkan masuk ke [perbedaan yang disengaja](decisions-and-handoff.md#penyelarasan-prd-yang-diusulkan) di PRD.

| Dulu | Nanti | Masuk PRD? |
|---|---|---|
| Agent di kanan, bergantian dengan Design | Agent di kiri, Design selalu di kanan | Ya |
| Zoom di bilah atas | Zoom di baris status | Ya |
| Kanvas putih murni | Kanvas putih teduh `#EEECEA` | Ya |
| Simpan pertama tanpa bertanya | Dialog Save milik OS, sudah terisi | Ya |
| Titik jingga berarti belum tersimpan | Titik yang sama, ditambah kata "Unsaved changes" di bawah nama | Ya |
| Home: judul besar, kartu templat, daftar teks | Templat di satu garis alas, delapan dokumen dengan gambar | Ya |
| Duplicate, Delete dan urutan lapisan berupa tombol di Inspector | Di menu konteks dan pintasannya | Ya |
| Layers dan Agent terlihat bersamaan | Berbagi panel kiri | Ya |
| Auto, Wrap dan Fixed untuk teks | Mode Hug dan Fixed di field W dan H | Ya |
| Ekspor memakai dokumen saat itu | Memuat edit Anda yang tertahan, bila Architect menyetujuinya | Menunggu Architect |
| Save As menjadi tombol | Save As di menu judul dan `Ctrl+Shift+S` | Ya |
| Cahaya dan sinar di frame agen | Garis putus-putus, lalu utuh | Ya |
| Pesan di kiri bawah, satu slot | Pesan di kanan bawah kanvas, sampai tiga | Ya |
| "Let it cook" | "Variations" | Ya |
| "Detach component" | "Turn back into a frame" | Ya |
| Teks antarmuka 10 sampai 12 | 12 sampai 14 | Ya |
| Pesan antrean dibuang saat Stop | Kembali menjadi draf | Menunggu Architect |
| Panah di ujung daftar Layers menggeser objek | Berhenti di ujung daftar | Ya |
| Menggambar di bawah 3 unit dokumen dianggap klik | Di bawah 4 piksel layar | Ya |
| Enter masuk ke anak, alat apa pun yang aktif | Saat alat gambar aktif, Enter menaruh bentuk (UXD-21) | Ya |
| Memilih objek memindah tab bila chat kosong | Tab tidak pernah berganti sendiri (UXD-8) | Ya |
| Kursor agen selalu di atas karya | Menepi ke judul frame saat tidak menyentuh objek (AGT-35) | Ya |
| Melepas ke kanvas kosong tanpa tanda | Mendapat tanda sasaran | Ya |

## Cakupan UIX

Kolom **Rancangan** hanya menyatakan seberapa lengkap desainnya. **Ditetapkan**: perilaku dan tampilan lengkap di tingkat sistem. **Kontrak**: aturannya di sini, rinciannya di Epic UX. **Arah**: kelas T, hanya tempat dan prinsipnya.

Kolom **Bukti** menyebut cara pembuktian menurut PRD: U tes UI, W uji Windows, TV validasi teknis. **Tidak satu pun dari ke-38 baris ini sudah terbukti**, karena belum ada kode Blood.

| ID | Kelas | Epic | Tempat | Rancangan | Bukti |
|---|---|---|---|---|---|
| UIX-1 | P | E03 | [Permukaan](EXPERIENCE.md#permukaan), [Home](mockups/home.html) | Ditetapkan | Belum: U |
| UIX-2 | P | E03 | [Home](mockups/home.html) | Ditetapkan | Belum: U |
| UIX-3 | P | E03 | [Menutup](EXPERIENCE.md#menutup) | Ditetapkan; dialog yang sama untuk ganti dokumen | Belum: U |
| UIX-4 | B | E03 | [Menutup](EXPERIENCE.md#menutup) | Ditetapkan | Belum: U, W |
| UIX-5 | P | E03 | [Sibuk](EXPERIENCE.md#sibuk) | Ditetapkan | Belum: U |
| UIX-6 | P | E01 | [Responsive](EXPERIENCE.md#responsive-and-platform) | Ditetapkan, TV-1 | Belum: W, TV-1 |
| UIX-7 | P | E01 | [Responsive](EXPERIENCE.md#responsive-and-platform), [Layout](DESIGN.md#layout--spacing) | Ditetapkan, TV-1 | Belum: W, TV-1 |
| UIX-8 | P | E01 | [Kanvas](EXPERIENCE.md#kanvas) | Ditetapkan; pinch menunggu TV-2 | Belum: U, W |
| UIX-9 | P | E01 | [Baris status](EXPERIENCE.md#baris-status) | Ditetapkan | Belum: U |
| UIX-10 | P | E02 | [Rangka editor](EXPERIENCE.md#rangka-editor) | Ditetapkan | Belum: U |
| UIX-11 | P | E02 | [Pintasan](EXPERIENCE.md#pintasan) | Ditetapkan; satu arti berubah, yaitu Enter saat alat gambar aktif (UXD-21) | Belum: U |
| UIX-12 | P | E02 | [Siapa menerima tombol](EXPERIENCE.md#siapa-menerima-tombol) | Ditetapkan; tambahan disetujui (UXD-14, UXD-21) | Belum: U |
| UIX-13 | P | E02 | [Baris](DESIGN.md#baris), [Siapa menerima tombol](EXPERIENCE.md#siapa-menerima-tombol) | Kontrak | Belum: U |
| UIX-14 | P | E02 | [Susunan Inspector](EXPERIENCE.md#susunan-inspector), [mockup](mockups/editor.html?state=manual) | Kontrak; urutan dan isi wajib di sini, rincian di E02 | Belum: U |
| UIX-15 | P | E02 | [Field dan nilai](EXPERIENCE.md#field-dan-nilai) | Ditetapkan | Belum: U |
| UIX-16 | P | E02 | [Field dan nilai](EXPERIENCE.md#field-dan-nilai) | Ditetapkan | Belum: U |
| UIX-17 | T | E02 | [Field dan nilai](EXPERIENCE.md#field-dan-nilai) | Arah: popover yang sama dengan editor teks | Belum: U |
| UIX-18 | B | E13 | [Deck](EXPERIENCE.md#deck) | Ditetapkan; isi deck diputuskan (OQ-19) | Belum: U |
| UIX-19 | P | E13 | [Presentasi](EXPERIENCE.md#presentasi) | Ditetapkan | Belum: U, W |
| UIX-20 | T | E13 | [Halaman](EXPERIENCE.md#halaman) | Arah: menambah, menghapus dan mengurutkan slide memakai cara yang sama dengan halaman | Belum: U |
| UIX-21 | P | E08 | [Menu konteks](EXPERIENCE.md#menu-konteks) | Ditetapkan; isi dasarnya perlu ada sejak E02 | Belum: U |
| UIX-22 | B | E03 | [Kabar dan tugas](EXPERIENCE.md#kabar-dan-tugas) | Ditetapkan | Belum: U |
| UIX-23 | B | E03 | [State Patterns](EXPERIENCE.md#state-patterns) | Ditetapkan untuk lima permukaan yang diminta | Belum: U |
| UIX-24 | P | E01 | [Accessibility Floor](EXPERIENCE.md#accessibility-floor) | Ditetapkan; peran menunggu TV-2 | Belum: U |
| UIX-25 | P | E02 | [Fokus](EXPERIENCE.md#fokus), [Accessibility Floor](EXPERIENCE.md#accessibility-floor) | Ditetapkan; membuat bentuk memakai [Enter](EXPERIENCE.md#pintasan) (UXD-21) | Belum: U |
| UIX-26 | P | E02 | [Colors](DESIGN.md#colors) | Ditetapkan, dihitung | Belum: U |
| UIX-27 | P | E02 | [Peran dan padanannya](EXPERIENCE.md#peran-dan-padanannya) | Kontrak, TV-2 dan TV-19 | Belum: W, TV-2, TV-19 |
| UIX-28 | P | E02 | [Gerak](DESIGN.md#gerak) | Ditetapkan | Belum: U |
| UIX-29 | P | E02 | [Responsive](EXPERIENCE.md#responsive-and-platform) | Ditetapkan, dirender pada 1024 × 640 dan dua ukuran di bawahnya | Belum: U |
| UIX-30 | P | E01 | [Colors](DESIGN.md#colors) | Ditetapkan; nilai kanvas diputuskan (UXD-2) | Belum: U |
| UIX-31 | T | E02 | [Colors](DESIGN.md#colors) | Arah: token menurut peran | Belum: U |
| UIX-32 | B | E16 | [Pola di bawah](#uix-32-dan-uix-33) | Ditetapkan | Belum: W |
| UIX-33 | P | E16 | [Pola di bawah](#uix-32-dan-uix-33) | Kontrak, TV-2 | Belum: W |
| UIX-34 | P | E03 | [Simpan](EXPERIENCE.md#simpan), [OQ-16](decisions-and-handoff.md#oq-16--kemampuan-platform-yang-belum-ada) | Ditetapkan, TV-2 | Belum: W, TV-2 |
| UIX-35 | B | E13 | [Presentasi](EXPERIENCE.md#presentasi) | Ditetapkan | Belum: W |
| UIX-36 | B | E03 | [Simpan](EXPERIENCE.md#simpan) | Ditetapkan, TV-2 | Belum: W, TV-2 |
| UIX-37 | B | E14 | [Halaman](EXPERIENCE.md#halaman) | Ditetapkan | Belum: U |
| UIX-38 | B | E14 | [Text](EXPERIENCE.md#text) | Ditetapkan | Belum: U |

### UIX-32 dan UIX-33

- **Membuka berkas dari OS** memakai aturan yang sama dengan membuka dari dalam, termasuk [banner salinan pemulihan](EXPERIENCE.md#pemulihan): dokumen kotor bertanya dulu, dan dokumen sibuk menawarkan "Stop and open". Bila aplikasi sudah berjalan, jendela yang ada maju ke depan. Berkas yang tidak ada: Home dengan pesan yang menyebut jalurnya.
- **Mode perekaman layar** adalah sakelar "Make the window visible to screen recorders" di Settings, This system, dan flag yang sama di command line. Keterangannya menyebut bahwa aplikasi perlu dibuka ulang.

## Product invariants

Yang menyangkut UX. Status menyebut apakah rancangan menghormatinya dan apa yang belum terbukti; tidak satu pun sudah diuji.

| Invariant | Yang dilakukan rancangan | Tempat | Yang masih terbuka |
|---|---|---|---|
| **INV-5** Sumber terlindungi | Membuka, memulihkan dan mengimpor tidak pernah menulis ke berkas asal. Menimpa berkas yang berubah di disk selalu ditanya | [Simpan](EXPERIENCE.md#simpan), [Pemulihan](EXPERIENCE.md#pemulihan) | TV-10 |
| **INV-6** Dokumen lama terbuka | Tidak ada pertanyaan saat membuka. Pertanyaan format baru muncul saat simpan pertama setelah E14 | [Simpan](EXPERIENCE.md#simpan) | Diuji di E01 dan E14 |
| **INV-7** Tidak ada kehilangan diam-diam | Satu laporan untuk simpan, impor, tempel; status "Saved as .pen, without 2 pages"; "couldn't be checked" bila tidak dapat dihitung | [Laporan kehilangan](EXPERIENCE.md#laporan-kehilangan), [Masalah di dokumen](EXPERIENCE.md#masalah-di-dokumen) | [Penanda kotor, salinan gambar, gaya campuran](decisions-and-handoff.md#celah-arsitektur-yang-memengaruhi-janji-ux) |
| **INV-8** Kontrak MCP | Tidak ada nama atau argumen yang berubah. Nama klien dan halaman hanya ditampilkan | [Klien luar](co-editing.md#klien-luar) | Permintaan CT-15 belum dijawab |
| **INV-9** Edit pengguna menang | Stop menerapkan edit yang menunggu; pengembalian tidak punya pilihan yang menghapus edit pengguna; teks dari layer yang dihapus menjadi layer baru | [Stop](co-editing.md#stop), [Mengembalikan](co-editing.md#mengembalikan-satu-giliran) | TV-17, dan celah pengembalian dua giliran |
| **INV-10** Dokumen tanpa rahasia | Izin, pilihan "Keep blocked", chat dan kunci tidak pernah disimpan di berkas dokumen | [Settings](EXPERIENCE.md#settings), [OQ-14](decisions-and-handoff.md#oq-14--script-dan-shader-di-luar-folder-dokumen) | – |
| **INV-11** Transport teraudit | Tidak ada UI yang menawarkan jalur lain. Kunci yang tidak dapat disimpan di OS hanya hidup di memori, dan itu disebut | [Data dari versi lama](EXPERIENCE.md#data-dari-versi-lama) | TV-8, TV-9 |
| **INV-12** UI thread bebas | Pekerjaan lama selalu tugas dengan hitungan dan Cancel; UI tidak pernah menunggu dengan jendela beku | [Kabar dan tugas](EXPERIENCE.md#kabar-dan-tugas) | TV-16 |
| **INV-13** Kontrol bernama | Setiap kontrol bernama, termasuk yang mati | [Accessibility Floor](EXPERIENCE.md#accessibility-floor) | Kanvas, dialog dan kelompok tidak dapat bernama di host 0.0.25 |
| **INV-15** Masukan tak tepercaya | Gagal membuka tidak menutup dokumen yang terbuka; berkas rusak dibuka sebagai salinan | [Berkas rusak](EXPERIENCE.md#berkas-rusak) | [Kontradiksi dengan OQ-21 dan CUT-4](decisions-and-handoff.md#celah-arsitektur-yang-memengaruhi-janji-ux) |
| **INV-16** Satu gerbang edit | Langkah agen berlaku utuh atau tidak sama sekali; pratinjau tidak pernah dianggap isi | [Keadaan satu agen](co-editing.md#keadaan-satu-agen) | TV-17 |
| **INV-18** Repository bersih | Karya contoh, ikon dan teks milik Nalarupa atau berlisensi terbuka yang tercatat | [Ikonografi](DESIGN.md#ikonografi) | – |

INV-1, INV-2, INV-3, INV-4, INV-14, INV-17 dan INV-19 tidak menyentuh pengalaman pengguna. Rancangan ini tidak memuat apa pun yang bertentangan dengannya.

## Architecture Decisions terkait UX

Status AD disalin dari arsitektur dan akan berubah saat TV selesai; yang berlaku selalu yang di arsitektur. Rancangan mengikuti semuanya; yang meminta lebih ditulis sebagai permintaan.

| AD | Yang diandalkan rancangan | Status AD, 28 Desember 2026 | Permintaan UX di atasnya |
|---|---|---|---|
| AD-5, AD-28 | UI hanya menampilkan dan memerintah; setiap perintah berakhir berlaku, menunggu atau gagal | AD-5: Provisional (TV-17); AD-28: Approved | Alasan terstruktur (CT-2) |
| AD-6 | Satu langkah agen adalah satu langkah undo, dengan asal dan label | Approved | Label tampil di Undo (CT-2) |
| AD-7 | Edit menunggu selama skrip, paling lama 30 detik; ikut salinan pemulihan | Provisional (TV-3, TV-17) | Daftar edit; Undo dan Redo atasnya; ekspor dan salin memuat edit itu |
| AD-8 | Agen bawaan terikat pada halaman awal gilirannya; klien luar pada halaman saat panggilannya dimulai | Approved | Antrean mengingat halaman; halaman klien yang tetap |
| AD-9 | Rentang gaya; mengganti isi teks menghapus gaya campurannya | Approved | Kehilangan gaya lewat API lama ikut dilaporkan |
| AD-10, AD-11 | Stop membatalkan seluruh giliran dalam 5 detik, bukan satu agen | AD-10: Approved; AD-11: Provisional (TV-8, TV-17) | – |
| AD-12, AD-13 | Format native, dan berkas hanya-baca karena fitur wajib asing | AD-12: Pending (TV-10); AD-13: Approved | Arti "Save a copy…" dari berkas itu |
| AD-14 | Salinan 2 detik setelah perubahan, paling lambat 10 detik | Pending (TV-10) | Salinan bertahan sampai disimpan atau dibuang |
| AD-17, AD-19 | Kanvas berubin dengan tanda di atasnya; satu daftar untuk slide, presentasi dan PDF | AD-17: Approved; kesetaraan dibuktikan TV-4; AD-19: Pending (TV-1, TV-2, TV-16) | Kotak pratinjau per agen; slide yang tidak berubah |
| AD-21 | Menyunting teks memakai tata letak yang sama dengan hasil akhir | Pending (TV-6, TV-7) | Rentang bertahan saat fokus pindah |
| AD-23, AD-24 | Keadaan agen, giliran, ledger dan rencana pengembalian | AD-23: Approved; AD-24: Provisional (TV-17) | Kueri perubahan per giliran |
| AD-25 | Klien luar tanpa state koneksi | Approved | Nama klien (CT-15) |
| AD-26 | Kunci di penyimpanan OS, atau di memori | Pending (TV-8, TV-9) | – |
| AD-27 | Jendela anotasi dan ambil halaman | Pending (TV-14) | – |
| AD-29 | Host UI standar; yang kosong diisi hulu atau OS | Pending (TV-1, TV-2, TV-19) | [Batas host](decisions-and-handoff.md#batas-host) |
| AD-33 | Tanpa telemetri; laporan crash lokal yang disalin pengguna sendiri | Approved | – |
| AD-34 | Font sistem, tanpa berkas font tambahan | Provisional (TV-1, TV-15); baseline CPU dipilih setelah TV-16 (OQ-23) | – |

## Pertanyaan yang diserahkan ke UX

| ID | Status | Yang sudah tetap | Yang belum |
|---|---|---|---|
| OQ-14 | **Menunggu Architect** | Berkas di luar folder diblokir dan disebut (SEC-10) | Salin saja, atau juga izin per berkas |
| OQ-15 | **Diputuskan UX, disetujui** | Migrasi, pemulihan, laporan, pengembalian beserta konflik | Bukti: TV-10, TV-17, dan celah arsitektur |
| OQ-16 | **Pola diputuskan; rilis menunggu TV-19** | Cara menyebut kemampuan yang kosong | Apakah Linux boleh dirilis tanpanya: Architect dan maintainer |
| OQ-19 | **Diputuskan maintainer** | Deck adalah frame teratas yang tampil di halaman yang terbuka | – |
| OQ-26 | **Cara menampilkan diputuskan; penerimaan menunggu acuan E04** | Pembanding dikelompokkan menurut sebab | Belum ada perbedaan yang diterima |

**Sembilan alur yang diserahkan PRD** semuanya punya tempat: menutup dan pemulihan ([Menutup](EXPERIENCE.md#menutup), [Pemulihan](EXPERIENCE.md#pemulihan)); migrasi pertama ([Data dari versi lama](EXPERIENCE.md#data-dari-versi-lama)); halaman, slide dan gaya rentang ([Deck](EXPERIENCE.md#deck), [Text](EXPERIENCE.md#text)); arti "Detach" ([Susunan Inspector](EXPERIENCE.md#susunan-inspector)); simpan ke format native dan hanya-baca ([Simpan](EXPERIENCE.md#simpan)); laporan kehilangan ([Laporan kehilangan](EXPERIENCE.md#laporan-kehilangan)); pengembalian giliran ([Mengembalikan](co-editing.md#mengembalikan-satu-giliran)); ekspor ([Kabar dan tugas](EXPERIENCE.md#kabar-dan-tugas)); izin dan layanan luar ([Izin](co-editing.md#izin), [Settings](EXPERIENCE.md#settings)).

## Cakupan journey

Semua ditulis langkah demi langkah di [Key Flows](EXPERIENCE.md#key-flows), termasuk jalur gagal.

| Journey | Jalur gagal yang ditulis | Pemulihan | Mockup |
|---|---|---|---|
| UJ-1 Pindah | Terputus; kunci tidak dapat disimpan; berkas hilang | Dilanjutkan; kunci di memori; kembali ke versi lama | [Migrasi](mockups/home.html?state=migrate), [laporan](mockups/home.html?state=report), [format](mockups/editor.html?state=firstsave) |
| UJ-2 Brief ke desain | Skrip gagal; provider diam atau putus; layer dihapus agen | Dicoba lagi; draf kembali; undo langkah agen; kembalikan giliran | [Hidup](mockups/editor.html?state=live), [selesai](mockups/editor.html?state=done), [kembalikan](mockups/editor.html?state=revert) |
| UJ-3 Menyunting sendiri | Hapus di dalam instance; aksara tanpa font | Sembunyikan; pengganti disebut | [Manual](mockups/editor.html?state=manual), [rentang teks](mockups/editor.html?state=richtext) |
| UJ-4 Terminal | `open_document` ditolak atau mengganti dokumen; klien mencoba lagi setelah Stop; ekspor gagal sebagian | Alasan di kedua sisi; jalan pulang di pesannya | [Menunggu](mockups/editor.html?state=held) |
| UJ-5 Berhenti mendadak | Berkas dibuka langsung dari Explorer; salinan rusak; tidak ada salinan | Banner; yang terbaca dibuka | [Pemulihan](mockups/home.html?state=recovery), [salinan dibuka](mockups/editor.html?state=recovered), [banner](mockups/editor.html?state=newercopy) |
| UJ-6 Berkas `.fig` (T) | Sebagian tidak terbaca; dibatalkan | Yang terbaca dibuka; dokumen lama tetap | Pola [laporan kehilangan](mockups/editor.html?state=loss) |
| UJ-7 Presentasi | Font melarang; halaman tanpa slide | Peringatan; "Present “Deck”" | [Slides](mockups/editor.html?state=slides), [presentasi](mockups/present.html) |

## Lima belas keadaan bersama agen

| Keadaan yang diminta | Tempat | Mockup |
|---|---|---|
| Agen berpikir | [Keadaan satu agen](co-editing.md#keadaan-satu-agen) | [Buka](mockups/editor.html?state=thinking) |
| Agen menulis script | Sama | [Buka](mockups/editor.html?state=live) |
| Live preview tampil | Sama | [Buka](mockups/editor.html?state=live) |
| Agen mengubah beberapa bagian | Sama | [Buka](mockups/editor.html?state=changes) |
| Beberapa agen bersamaan | [Beberapa agen](co-editing.md#beberapa-agen) | [Buka](mockups/editor.html?state=multi) |
| Pengguna mengedit saat agen bekerja | [Anda mengedit](co-editing.md#anda-mengedit-saat-agen-bekerja) | [Buka](mockups/editor.html?state=live) |
| Edit objek menunggu | Sama | [Buka](mockups/editor.html?state=held), [daftarnya](mockups/editor.html?state=waitlist) |
| Mengetik ketika yang lain tertahan | Sama, dan [Text](EXPERIENCE.md#text) | – |
| Stop | [Stop](co-editing.md#stop) | [Buka](mockups/editor.html?state=stopped) |
| Script gagal, pratinjau batal | [Keadaan satu agen](co-editing.md#keadaan-satu-agen) | [Buka](mockups/editor.html?state=failed) |
| Selesai | [Hasil giliran](co-editing.md#hasil-giliran) | [Buka](mockups/editor.html?state=done) |
| Selesai, sebagian gagal | Sama | [Buka](mockups/editor.html?state=partial) |
| Mengembalikan satu giliran | [Mengembalikan](co-editing.md#mengembalikan-satu-giliran) | [Buka](mockups/editor.html?state=revert) |
| Perubahan pengguna bergantung pada agen | Sama, tabel konflik | [Buka](mockups/editor.html?state=revert) |
| Agen di halaman lain | [Agen di tempat lain](co-editing.md#agen-di-tempat-lain) | [Buka](mockups/editor.html?state=otherpage) |

## Cakupan area yang diminta

| Area | Tempat |
|---|---|
| Home, onboarding, dokumen terbaru | [Permukaan](EXPERIENCE.md#permukaan), [State Patterns](EXPERIENCE.md#state-patterns) |
| Jendela dan ruang kerja | [Rangka editor](EXPERIENCE.md#rangka-editor), [Responsive](EXPERIENCE.md#responsive-and-platform) |
| Kanvas, seleksi, transformasi, snapping | [Kanvas](EXPERIENCE.md#kanvas), [Tanda di kanvas](DESIGN.md#tanda-di-kanvas) |
| Layers dan hierarki | [Baris](DESIGN.md#baris), [Isi yang besar](EXPERIENCE.md#isi-yang-besar), [Menu konteks](EXPERIENCE.md#menu-konteks) |
| Inspector | [Susunan Inspector](EXPERIENCE.md#susunan-inspector), [Field dan nilai](EXPERIENCE.md#field-dan-nilai) |
| Halaman | [Halaman](EXPERIENCE.md#halaman) |
| Komponen, instance, style, variabel | [Masalah di dokumen](EXPERIENCE.md#masalah-di-dokumen), UJ-3; panelnya kelas T |
| Teks dan rich text | [Text](EXPERIENCE.md#text) |
| Aset | [Masalah di dokumen](EXPERIENCE.md#masalah-di-dokumen), [OQ-14](decisions-and-handoff.md#oq-14--script-dan-shader-di-luar-folder-dokumen) |
| Agen, multi-agen, pratinjau | [co-editing.md](co-editing.md) |
| Izin, kunci, provider | [Izin](co-editing.md#izin), [Settings](EXPERIENCE.md#settings) |
| Referensi browser, konteks kanvas | [Tempat setiap kemampuan](EXPERIENCE.md#tempat-setiap-kemampuan) |
| Audit dan mutu | [Hasil giliran](co-editing.md#hasil-giliran) |
| Slide dan presentasi | [Pages, Slides and Presenting](EXPERIENCE.md#pages-slides-and-presenting) |
| Siklus `.nala`, migrasi, ekspor, laporan kehilangan, pemulihan | [Document Safety](EXPERIENCE.md#document-safety), [Laporan kehilangan](EXPERIENCE.md#laporan-kehilangan) |
| Undo, redo, pengembalian giliran | [Undo dengan dua penulis](co-editing.md#undo-dengan-dua-penulis) |
| Notifikasi dan tugas | [Kabar dan tugas](EXPERIENCE.md#kabar-dan-tugas) |
| Keyboard, fokus, IME, aksesibilitas | [Interaction Primitives](EXPERIENCE.md#interaction-primitives), [Accessibility Floor](EXPERIENCE.md#accessibility-floor) |

## Dua belas pengalaman yang diminta

Penilaian saya sendiri atas rancangan, bukan hasil uji.

| Pengalaman | Yang mendukung | Yang masih meragukan |
|---|---|---|
| 1. Memulai tanpa tutorial | Templat, composer siap, petunjuk di kanvas kosong | Apakah pengguna baru mengerti "frame" |
| 2. Cepat untuk yang berpengalaman | Semua pintasan lama, `F6`, field dua arah | Latensi nyata, TV-16 |
| 3. Kanvas sebagai pusat | Panel gelap tenang, tanpa sapuan warna. Kanvas 4% lebih luas daripada aplikasi sekarang di 1024, 3 sampai 4% lebih sempit di 1440 dan 1920 | Baris status memakan 28 piksel tinggi |
| 4. Panel mendalam tanpa boros | Seksi kosong hanya judul, satu popover setelan | Inspector tetap menggulir di 640 |
| 5. Agen sebagai rekan | Nama, alasan, satu kalimat arah desain | Bergantung pada mutu jawaban model |
| 6. Tahu yang berubah, pratinjau, tersimpan | Putus-putus dan utuh, kartu hasil, status berupa kata | Permintaan kontrak CT-2 dan CT-14 |
| 7. Kendali | Satu Stop, undo bernama, pengembalian giliran | Tidak dapat menghentikan satu agen saja |
| 8. Tidak kehilangan pekerjaan | Pemulihan dari Home dan dari berkasnya, laporan sebelum menulis, semua pertanyaan sebelum agen berhenti | [Sembilan celah arsitektur](decisions-and-handoff.md#celah-arsitektur-yang-memengaruhi-janji-ux) |
| 9. Umpan balik operasi lama | Baris status, hitungan, Cancel sejak awal | – |
| 10. Konsisten | Satu saluran per jenis kabar, daftar komponen tertutup | Disiplin 18 epic |
| 11. Terasa native | Dialog, font dan bingkai OS | Belum pernah berjalan di Windows |
| 12. Watak sendiri | Bilah, alas, kawung, netral hangat, dan Home yang memakai alas sebagai panggung. Arahnya dipilih maintainer dari tiga | Belum dilihat pengguna |

## Putaran kritik, 28 Desember 2026

Versi 1.0.0 diperlakukan sebagai draf pertama. Tiga reviewer yang tidak ikut merancang memeriksanya secara terpisah: satu sebagai pemakai harian, satu tentang kepercayaan dan data, satu tentang host native dan aksesibilitas. Penilaian diri saya dicabut dari bahan mereka. Saya memeriksa sendiri dengan mengukur mockup dan membaca kode. Setelah perbaikan, putaran kedua yang juga terakhir: dua reviewer memeriksa ulang temuannya, dan satu reviewer yang belum pernah melihatnya menilai keseluruhan.

**Temuan yang paling mengubah rancangan:**

| Temuan | Sebelum (1.0.0) | Sesudah (1.1.0) | Bukti |
|---|---|---|---|
| Ekspor mengabaikan edit yang menunggu | Klien dapat menerima harga lama, padahal field sudah menampilkan yang baru | Ekspor, presentasi dan salin memuat edit itu, tanpa menunda | Arsitektur: ekspor tetap berjalan selama skrip |
| Salinan pemulihan tidak terlihat bila berkas dibuka dari Explorer | Hanya Home yang menawarkannya | Banner di dokumennya sendiri | UIX-32 melewati Home |
| Menutup `.pen` yang tidak memuat semuanya | "Save" tampak aman, dua halaman hilang | Dialog menyebut halamannya dan menawarkan `.nala` | Dialog lama tidak diulang |
| Undo membuang edit yang menunggu | Tidak ada jalan kembali | Redo mengembalikannya | Kontrak lama menulis "dibuang" |
| Mengetik di layer yang dihapus agen | Huruf berikutnya menjalankan pintasan alat | Kotak ketik tetap terbuka, lalu teksnya menjadi layer baru | Aturan fokus lama |
| Alat di bilah atas bergeser | 104 piksel, menurut status simpan | 0 | Diukur di mockup |
| Stop bergeser | 142 piksel, menurut keadaan agen | 0 | Diukur di mockup |
| Opacity, "Between", ubah isi teks hilang dari Inspector | Tidak tergambar, padahal ada hari ini | Ada, di layar pertama pada 1024 × 640 | `app/inspector.go`, UIX-15 |
| Laptop 1366 × 768 pada 125% kehilangan Inspector | Panel menutup karena tinggi | Panel menutup karena lebar saja | 1093 × 534 titik |
| 30 halaman menghapus pohon Layers | Daftar halaman 840 piksel | Lima baris, lalu menggulir | Dirender |
| Kartu izin tergulung atau terpotong | Judul hilang, "Allow once" tertinggal | Menempel di atas composer; perintah panjang harus dibuka dulu | Dirender dengan perintah 9 baris |
| Keadaan "terpilih" tidak sampai ke pembaca layar Windows | Tidak disebut | Ditulis di nama; teks yang tidak terbaca masuk batas host sebagai penahan rilis | `win/uia_win.c` di Blood v0.0.25 |
| Home generik, bidang hitam di 1920 | Bilah sisi dan enam dokumen terlihat | Templat di satu garis alas, delapan dokumen terlihat di ketiga ukuran | Dirender |

**Perbaikan lain:** bayangan edit yang menunggu kini menampilkan objeknya; "Show changes" hanya menandai objek terluar; chip seleksi di composer; koneksi yang diam dibedakan dari berpikir; "Continue" menggantikan "Try again" bila sudah ada langkah yang selesai; tangga `Esc` mendahulukan kontrol yang berfokus; Delete di Layers kembali ke perilaku sekarang; kontrol mati menjelaskan sebabnya; batas objek bertanda turun dari 60 ke 30 karena batas goresan host; tepi pilihan segmented; "Open" pada halaman diganti centang; panel kanan 240 di semua ukuran, sehingga kanvas bertambah 24 piksel pada 1440 dan 1920.

**Putaran kedua menemukan masalah yang lahir dari perbaikan pertama.** Semuanya diperbaiki di versi ini:

| Masalah baru | Sebabnya | Sesudah |
|---|---|---|
| Kartu izin dapat menerima ketikan yang sedang berjalan | Ia menggantikan composer di jendela pendek | Satu baris dengan "Answer"; yang muncul sendiri tidak pernah mengambil fokus |
| Delete setelah mengklik pratinjau menghapus layer lain | Seleksi lama dibiarkan | Klik itu mengosongkan seleksi |
| Dialog `.pen` menyembunyikan perubahan biasa | Hanya halaman yang disebut | Keduanya disebut, dengan "Save .pen only" |
| Teks dari layer yang dihapus masih dapat hilang saat menutup | Kotaknya tidak punya tempat menyimpan | Menjadi layer baru, termasuk saat simpan dan menutup |
| Banner salinan hilang setelah berkas lama disimpan lagi | Dibandingkan menurut jam | Tetap ada sampai salinannya disimpan atau dibuang |
| Copy yang terlambat menimpa salinan lain | Ikut menunggu seperti Save | Langsung, dari salinan yang memuat edit Anda |
| `F6` lalu Enter menyembunyikan panel, bukan Stop | Tombol panel berada lebih kiri | `F6` mendarat di Stop selama agen bekerja |
| Agen yang diam menutupi karya | Kursornya tinggal di objek terakhir | Menepi ke judul frame |
| Edit yang menunggu tidak punya aturan seleksi | Tidak ditulis | Bayangan adalah objeknya |
| Nilai hanya-baca tidak terbaca | Memakai warna kontrol mati | Keadaan "hanya-baca" sendiri |
| Menu, tooltip, kotak centang dan tombol kecil tidak pernah digambar | Lembar komponen tidak lengkap | Ditambah, bersama empat keadaan editor |

Perbaikan putaran kedua dibaca ulang oleh dua pemeriksa acceptance sebelum finalisasi. Temuan terberat mereka: izin kedua dapat ikut disetujui oleh klik ganda, satuan "satu edit" untuk Undo belum ditetapkan, beberapa permintaan ke Architect tertulis seolah sudah disetujui, dan waktunya berbeda antar dokumen. Semuanya diperbaiki.

**Kritik yang tidak saya ikuti, atau hanya sebagian:**

| Kritik | Keputusan | Alasan |
|---|---|---|
| Tambah pencarian layer dan warna seleksi sekarang | Diterima sebagai kelas T, setelah E02 ([UXD-23](decisions-and-handoff.md#uxd-23--mencari-layer-dan-warna-seleksi)) | Berguna, tetapi tidak ada di PRD, jadi tidak menahan cutover |
| Mengetik huruf di pohon Layers untuk mencari | Tidak | Huruf di sana memilih alat, dan itu parity |
| Tahan tombol untuk melihat "sebelum" | Tidak; diganti nilai lama dan baru di daftar | Menggambar dokumen lama membutuhkan kemampuan yang tidak ada di arsitektur |
| "Keep only this" per agen | Diganti "Select" per agen | Memilih lalu Delete sudah cukup, tanpa konsep baru |
| Alas jingga pada segmented | Tidak; memakai garis tepi | Inspector memuat sampai empat segmented, dan alas akan kehilangan arti "yang aktif" |
| Hapus tanda bilah dari daftar agen | Tidak | Di sana warna dan nama harus dapat dicocokkan dengan kanvas |
| Sembunyikan kepala panel selama izin terbuka | Hanya bila jendela pendek | Pada 1440 × 900 keduanya muat |
| Tulis nomor slide di setiap baris Layers | Tidak; di tab Slides dan tooltip | Nomor akan muncul juga di halaman yang bukan deck |
| Perbesar handle di kanvas menjadi 24 | Tidak; 18 | Sasaran yang lebih besar menutupi benda kecil, dan nilainya dapat diketik |
| Beri tepi pada kotak mode di field | Tidak | Teksnya sudah 8,9 : 1, dan tepi di setiap field mengembalikan keramaian yang dihilangkan garis alas |

**Yang sengaja dipertahankan**, sebagian besar disebut kuat oleh reviewer: garis putus-putus berarti belum di dokumen; nila untuk pengguna dan nama di setiap warna agen; status berupa kata; pengembalian yang tidak pernah menghapus pekerjaan pengguna; kartu izin tanpa tombol utama; `Esc` tidak pernah menghentikan agen; tidak ada sapuan warna di atas karya; susunan Kelir dan kanvas teduh.
