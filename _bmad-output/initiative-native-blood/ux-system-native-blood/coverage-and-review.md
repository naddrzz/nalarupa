---
title: "Kelir: cakupan, penilaian aplikasi sekarang dan bukti"
parent_doc: ux-system-native-blood.md
status: final
approval: "disetujui maintainer, 28 Desember 2026"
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
- [Cakupan journey](#cakupan-journey)
- [Lima belas keadaan bersama agen](#lima-belas-keadaan-bersama-agen)
- [Cakupan area yang diminta](#cakupan-area-yang-diminta)
- [Dua belas pengalaman yang diminta](#dua-belas-pengalaman-yang-diminta)

## Bukti dan batasnya

| Jenis | Yang termasuk | Batas |
|---|---|---|
| **Dilihat sebagai gambar** | Enam screenshot di `docs/screenshots`; setiap mockup di folder ini | Screenshot berasal dari versi 0.1.0, bukan aplikasi sekarang |
| **Dibaca dari kode** | UI Go pada `b9f0fcd`; `pkg/ui` Blood v0.0.25 | Tidak dijalankan. Perilaku saat berjalan dapat berbeda |
| **Dihitung** | Kontras token; luas kanvas; kontras 5.634 teks di 109 keadaan mockup, terendah 4,58 : 1 | Berlaku untuk mockup, bukan aplikasi |
| **Dirender** | Mockup di Chrome pada 1024 × 640, 1440 × 900 dan 1920 × 1080, beberapa pada skala 150% dan 200% | Font penggantinya Open Sans, sedikit lebih lebar dari Segoe UI. Di Windows, HTML yang sama memakai Segoe UI |
| **Disimulasikan** | Keadaan agen, edit yang menunggu, pengembalian giliran; jarak warna agen untuk protanopia dan deuteranopia | Gambar diam. Tidak ada waktu nyata. Simulasi warna memakai satu model, tanpa penguji |
| **Ditinjau** | Dua peninjau agen membaca seluruh dokumen: satu terhadap PRD dan arsitektur, satu sebagai developer dan perancang. 31 temuan, semuanya diperbaiki atau dicatat sebagai permintaan | Bukan pengguna, dan bukan manusia |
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
| Pintasan saat mengetik | UIX-12: empat saja | Stop perlu keyboard | Disetujui; PRD belum diselaraskan | [UXD-14](decisions-and-handoff.md#uxd-14--pintasan-baru) |
| Script di luar folder | SEC-10: tolak | OQ-14 membuka izin per berkas | Butuh keputusan Architect | [Salin saja](decisions-and-handoff.md#oq-14--script-dan-shader-di-luar-folder-dokumen) |
| Tempat simpan pertama | Kode: diam-diam ke folder bawaan | UIX-36 mengatur Save As saja | Disetujui: buka dialog | [UXD-13](decisions-and-handoff.md#uxd-13--simpan-pertama) |
| Urutan slide | Tab Slides dari depan | Layers dari belakang | Sifat dua daftar | Nomor slide di Layers |

Memperbarui screenshot README adalah pekerjaan `cmd/shots` dan tidak dilakukan di tahap ini.

## Yang berubah dari aplikasi sekarang

Perubahan yang akan dirasakan pengguna lama. Semua pintasan dan nama alat tetap.

| Dulu | Nanti |
|---|---|
| Agent di kanan, bergantian dengan Design | Agent di kiri, Design selalu di kanan |
| Zoom di bilah atas | Zoom di baris status |
| Kanvas putih murni | Kanvas putih teduh `#EEECEA` |
| Simpan pertama tanpa bertanya | Dialog Save milik OS, sudah terisi |
| Titik jingga berarti belum tersimpan | Kata "Unsaved changes" |
| Save As menjadi tombol | Save As di menu judul dan `Ctrl+Shift+S` |
| Cahaya dan sinar di frame agen | Garis putus-putus, lalu utuh |
| Pesan di kiri bawah, satu slot | Pesan di kanan bawah kanvas, sampai tiga |
| "Let it cook" | "Variations" |
| Teks antarmuka 10 sampai 12 | 12 sampai 14 |
| Pesan antrean dibuang saat Stop | Kembali menjadi draf |
| Panah di ujung daftar Layers menggeser objek | Berhenti di ujung daftar |
| Menggambar di bawah 3 unit dokumen dianggap klik | Di bawah 4 piksel layar |

## Cakupan UIX

**Ditetapkan**: perilaku dan tampilan lengkap di tingkat sistem. **Kontrak**: aturannya di sini, rinciannya di Epic UX. **Arah**: kelas T, hanya tempat dan prinsipnya.

| ID | Kelas | Epic | Tempat | Cakupan |
|---|---|---|---|---|
| UIX-1 | P | E03 | [Permukaan](EXPERIENCE.md#permukaan), [Home](mockups/home.html) | Ditetapkan |
| UIX-2 | P | E03 | [Home](mockups/home.html) | Ditetapkan |
| UIX-3 | P | E03 | [Menutup](EXPERIENCE.md#menutup) | Ditetapkan; dialog yang sama untuk ganti dokumen |
| UIX-4 | B | E03 | [Menutup](EXPERIENCE.md#menutup) | Ditetapkan |
| UIX-5 | P | E03 | [Sibuk](EXPERIENCE.md#sibuk) | Ditetapkan |
| UIX-6 | P | E01 | [Responsive](EXPERIENCE.md#responsive-and-platform) | Ditetapkan, TV-1 |
| UIX-7 | P | E01 | [Responsive](EXPERIENCE.md#responsive-and-platform), [Layout](DESIGN.md#layout--spacing) | Ditetapkan, TV-1 |
| UIX-8 | P | E01 | [Kanvas](EXPERIENCE.md#kanvas) | Ditetapkan; pinch menunggu TV-2 |
| UIX-9 | P | E01 | [Baris status](EXPERIENCE.md#baris-status) | Ditetapkan |
| UIX-10 | P | E02 | [Rangka editor](EXPERIENCE.md#rangka-editor) | Ditetapkan |
| UIX-11 | P | E02 | [Pintasan](EXPERIENCE.md#pintasan) | Ditetapkan, tanpa perubahan |
| UIX-12 | P | E02 | [Siapa menerima tombol](EXPERIENCE.md#siapa-menerima-tombol) | Ditetapkan; dua tambahan disetujui (UXD-14) |
| UIX-13 | P | E02 | [Baris](DESIGN.md#baris), [Siapa menerima tombol](EXPERIENCE.md#siapa-menerima-tombol) | Kontrak |
| UIX-14 | P | E02 | [Field dan nilai](EXPERIENCE.md#field-dan-nilai), [mockup](mockups/editor.html?state=manual) | Kontrak; isi seksi di E02 |
| UIX-15 | P | E02 | [Field dan nilai](EXPERIENCE.md#field-dan-nilai) | Ditetapkan |
| UIX-16 | P | E02 | [Field dan nilai](EXPERIENCE.md#field-dan-nilai) | Ditetapkan |
| UIX-17 | T | E02 | [Field dan nilai](EXPERIENCE.md#field-dan-nilai) | Arah: popover yang sama dengan editor teks |
| UIX-18 | B | E13 | [Deck](EXPERIENCE.md#deck) | Ditetapkan; isi deck diputuskan (OQ-19) |
| UIX-19 | P | E13 | [Presentasi](EXPERIENCE.md#presentasi) | Ditetapkan |
| UIX-20 | T | E13 | [Halaman](EXPERIENCE.md#halaman) | Arah: cara mengurutkan sama dengan halaman |
| UIX-21 | P | E08 | [Menu konteks](EXPERIENCE.md#menu-konteks) | Ditetapkan |
| UIX-22 | B | E03 | [Kabar dan tugas](EXPERIENCE.md#kabar-dan-tugas) | Ditetapkan |
| UIX-23 | B | E03 | [State Patterns](EXPERIENCE.md#state-patterns) | Ditetapkan untuk lima permukaan yang diminta |
| UIX-24 | P | E01 | [Accessibility Floor](EXPERIENCE.md#accessibility-floor) | Ditetapkan; peran menunggu TV-2 |
| UIX-25 | P | E02 | [Accessibility Floor](EXPERIENCE.md#accessibility-floor), [Keadaan interaksi](DESIGN.md#keadaan-interaksi) | Ditetapkan |
| UIX-26 | P | E02 | [Colors](DESIGN.md#colors) | Ditetapkan, dihitung |
| UIX-27 | P | E02 | [Peran dan padanannya](EXPERIENCE.md#peran-dan-padanannya) | Kontrak, TV-2 dan TV-19 |
| UIX-28 | P | E02 | [Gerak](DESIGN.md#gerak) | Ditetapkan |
| UIX-29 | P | E02 | [Responsive](EXPERIENCE.md#responsive-and-platform) | Ditetapkan, dirender pada 1024 × 640 |
| UIX-30 | P | E01 | [Colors](DESIGN.md#colors) | Ditetapkan; nilai kanvas diputuskan (UXD-2) |
| UIX-31 | T | E02 | [Colors](DESIGN.md#colors) | Arah: token menurut peran |
| UIX-32 | B | E16 | [Pola di bawah](#uix-32-dan-uix-33) | Ditetapkan |
| UIX-33 | P | E16 | [Pola di bawah](#uix-32-dan-uix-33) | Kontrak, TV-2 |
| UIX-34 | P | E03 | [Simpan](EXPERIENCE.md#simpan), [OQ-16](decisions-and-handoff.md#oq-16--kemampuan-platform-yang-belum-ada) | Ditetapkan, TV-2 |
| UIX-35 | B | E13 | [Presentasi](EXPERIENCE.md#presentasi) | Ditetapkan |
| UIX-36 | B | E03 | [Simpan](EXPERIENCE.md#simpan) | Ditetapkan, TV-2 |
| UIX-37 | B | E14 | [Halaman](EXPERIENCE.md#halaman) | Ditetapkan |
| UIX-38 | B | E14 | [Text](EXPERIENCE.md#text) | Ditetapkan |

### UIX-32 dan UIX-33

- **Membuka berkas dari OS** memakai aturan yang sama dengan membuka dari dalam: dokumen kotor bertanya dulu, dan dokumen sibuk menawarkan "Stop and open". Bila aplikasi sudah berjalan, jendela yang ada maju ke depan. Berkas yang tidak ada: Home dengan pesan yang menyebut jalurnya.
- **Mode perekaman layar** adalah sakelar "Make the window visible to screen recorders" di Settings, This system, dan flag yang sama di command line. Keterangannya menyebut bahwa aplikasi perlu dibuka ulang.

## Cakupan journey

Semua ditulis langkah demi langkah di [Key Flows](EXPERIENCE.md#key-flows), termasuk jalur gagal.

| Journey | Jalur gagal yang ditulis | Pemulihan | Mockup |
|---|---|---|---|
| UJ-1 Pindah | Terputus; kunci tidak dapat disimpan; berkas hilang | Dilanjutkan; kunci di memori; kembali ke versi lama | [Migrasi](mockups/home.html?state=migrate), [laporan](mockups/home.html?state=report), [format](mockups/editor.html?state=firstsave) |
| UJ-2 Brief ke desain | Skrip gagal; provider putus; layer dihapus agen | Dicoba lagi; draf kembali; undo langkah agen; kembalikan giliran | [Hidup](mockups/editor.html?state=live), [selesai](mockups/editor.html?state=done), [kembalikan](mockups/editor.html?state=revert) |
| UJ-3 Menyunting sendiri | Hapus di dalam instance; aksara tanpa font | Sembunyikan; pengganti disebut | [Manual](mockups/editor.html?state=manual), [rentang teks](mockups/editor.html?state=richtext) |
| UJ-4 Terminal | `open_document` ditolak; ekspor gagal sebagian | Alasan di kedua sisi | [Menunggu](mockups/editor.html?state=held) |
| UJ-5 Berhenti mendadak | Salinan rusak; tidak ada salinan | Yang terbaca dibuka | [Pemulihan](mockups/home.html?state=recovery), [banner](mockups/editor.html?state=recovered) |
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
| Edit objek menunggu | Sama | [Buka](mockups/editor.html?state=held) |
| Mengetik ketika yang lain tertahan | Sama | – |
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
| Layers dan hierarki | [Baris](DESIGN.md#baris) |
| Inspector | [Field dan nilai](EXPERIENCE.md#field-dan-nilai) |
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
| 3. Kanvas sebagai pusat | Panel gelap tenang, tanpa sapuan warna | Pada 1024, kanvas 520 lebar |
| 4. Panel mendalam tanpa boros | Seksi kosong hanya judul, satu popover setelan | Inspector tetap menggulir di 640 |
| 5. Agen sebagai rekan | Nama, alasan, satu kalimat arah desain | Bergantung pada mutu jawaban model |
| 6. Tahu yang berubah, pratinjau, tersimpan | Putus-putus dan utuh, kartu hasil, status berupa kata | Permintaan kontrak CT-2 dan CT-14 |
| 7. Kendali | Satu Stop, undo bernama, pengembalian giliran | Tidak dapat menghentikan satu agen saja |
| 8. Tidak kehilangan pekerjaan | Pemulihan, laporan sebelum menulis, "Stop and save" | [Empat celah arsitektur](decisions-and-handoff.md#celah-arsitektur-yang-memengaruhi-janji-ux) |
| 9. Umpan balik operasi lama | Baris status, hitungan, Cancel sejak awal | – |
| 10. Konsisten | Satu saluran per jenis kabar, daftar komponen tertutup | Disiplin 18 epic |
| 11. Terasa native | Dialog, font dan bingkai OS | Belum pernah berjalan di Windows |
| 12. Watak sendiri | Bilah, alas, kawung, netral hangat. Arahnya dipilih maintainer dari tiga | Belum dilihat pengguna |
