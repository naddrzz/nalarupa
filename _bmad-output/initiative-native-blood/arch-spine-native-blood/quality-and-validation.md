---
title: "Native Blood: performa, pengujian dan validasi teknis"
parent_doc: arch-spine-native-blood.md
status: final
created: "2026-12-28"
updated: "2026-12-28"
---

# Native Blood: performa, pengujian dan validasi teknis

Pendamping [Architecture Spine](arch-spine-native-blood.md). Aturan yang mengikat ada di AD-31 sampai AD-34. **Tidak ada eksperimen yang dijalankan untuk dokumen ini, dan tidak ada angka performa Blood atau Go di dalamnya.**

## Table of Contents

- [Arsitektur pengukuran](#arsitektur-pengukuran)
- [Metode benchmark](#metode-benchmark)
- [Observability](#observability)
- [Lapisan pengujian](#lapisan-pengujian)
- [Status hasil](#status-hasil)
- [Catatan bukti](#catatan-bukti)
- [Menjaga acuan setelah Go dihapus](#menjaga-acuan-setelah-go-dihapus)
- [Urutan validasi teknis](#urutan-validasi-teknis)
- [Rincian TV](#rincian-tv)
- [Kesiapan epic](#kesiapan-epic)

## Arsitektur pengukuran

Setiap angka berasal dari titik ukur yang tertanam di kode, dengan jam monotonik yang sama. Titik ukur membawa epoch, revisi dan nomor input, sehingga satu klik dapat diikuti sampai layar.

```mermaid
flowchart LR
    A["Input OS diterima"] --> B["Perintah masuk Editor"]
    B --> C["Transaksi selesai"]
    C --> D["Layout selesai"]
    D --> E["Scene dikirim"]
    E --> F["Ubin selesai"]
    F --> G["Unggah selesai"]
    G --> H["Frame ditampilkan"]
```

*Latensi interaksi OKR-5 diukur dari A sampai H. Selisih antar titik menunjukkan tahap yang lambat.*

| Ukuran | Mulai | Selesai | Dipakai oleh |
|---|---|---|---|
| **Startup dingin** | Proses dibuat OS | Home dapat menerima input | QLT-3 |
| **Sampai dapat diedit** | Perintah buka | Transaksi pertama diterima dan frame pertama tampil | OKR-6, QLT-4 |
| **Simpan** | Perintah simpan | Folder disinkron; dicatat terpisah: lama input tertahan | QLT-5 |
| **Input ke frame** | A | H | OKR-5, QLT-1 |
| **Kestabilan frame** | Selama pan atau zoom | Jumlah frame terlewat dan sebaran jaraknya | QLT-2 |
| **Layout** | Transaksi | Kotak siap, dengan jumlah node yang dihitung | QLT-10 |
| **Raster** | Daftar gambar | Ubin, dengan jumlah piksel | Diagnosis |
| **Memori proses** | – | Puncak seluruh proses Nalarupa, termasuk `worker` | OKR-6, QLT-12 |
| **Memori GPU** | – | Puncak dan setelah dokumen ditutup | QLT-13 |
| **Alokasi dan salinan** | Per skenario | Penghitung per thread milik Blood | QLT-8, QLT-32 |
| **Cache** | Per cache | Kena, luput, dibuang | APP-11 |
| **Skrip** | Permintaan | Laporan; dipecah: salin, VM, host, commit | Diagnosis |
| **Stop** | Klik Stop | Scope giliran kosong | QLT-20 |
| **Ekspor** | Permintaan | Berkas terakhir; dicatat terpisah: respons klik | QLT-6 |

**Yang sah.** Angka OKR-5 dan OKR-6 hanya berlaku bila golden visual lulus pada build dan run yang sama. `bench` menulis kedua hasil dalam satu berkas, dan pembanding menolak angka tanpa hasil visual.

## Metode benchmark

| Hal | Aturan |
|---|---|
| **Mesin acuan** | PC Windows maintainer. CPU, GPU, driver, memori, kecepatan refresh, DPI dan versi Windows dicatat otomatis |
| **Dokumen acuan** | 5.000 node campuran teks, gambar, efek dan komponen dari generator ber-seed di repository, ditambah 20.000 node, satu frame raksasa, satu dokumen penuh teks, dan satu dengan aset 500 MB |
| **Font** | Dipatok, dipasang dari folder tes |
| **Pasangan** | Go dan Blood dijalankan bergantian dengan urutan A, B, B, A, pada dokumen dan aksi yang sama |
| **Dingin dan hangat** | Dua himpunan terpisah. Dingin berarti proses baru dan cache berkas dikosongkan sejauh OS mengizinkan; caranya dicatat |
| **Ulangan** | Sampai p95 stabil: ulangan dihentikan bila rentang p95 antar putaran di bawah 5%, paling sedikit 10 putaran |
| **Dilaporkan** | p50, p95, p99, jumlah sampel, dan data mentah. Rata-rata saja tidak diterima |
| **Input** | Gestur rekaman diputar lewat jalur yang sama dengan pointer nyata |
| **Regresi** | Kandidat rilis dibanding rilis Blood sebelumnya dan baseline Go. Jumlah alokasi, salinan dan instruksi diperiksa di CI karena stabil: kenaikan apa pun harus dijelaskan di PR. Waktu hanya di mesin acuan: p95 yang memburuk lebih dari 5% menahan kandidat sampai dijelaskan. Ambang ini nilai awal, disetel setelah sebaran TV-16 diketahui |

Go diukur dari luar lewat harness, karena pohonnya beku. Titik yang tidak dapat diukur dari luar dicatat sebagai tidak tersedia, bukan diperkirakan.

**Anggaran per tahap belum ditetapkan.** Setelah TV-16 mengukur Go, total band Passable dibagi ke tahap A sampai H, dan setiap tahap menjadi milik epic-nya.

## Observability

- **Trace** adalah penampung melingkar di memori. Ditulis ke berkas hanya atas perintah pengguna atau saat crash.
- **Log** bergilir di folder data. Setiap baris: waktu, tingkat, modul, kode kejadian, ID korelasi, dan field dari daftar yang diizinkan. Isi dokumen, prompt, jalur lengkap dan kunci tidak termasuk daftar itu.
- **ID korelasi** sama dengan [identitas runtime](runtime-and-editor.md#identitas-dan-generasi), sehingga satu giliran dapat ditelusuri dari klik sampai commit.
- **Laporan crash.** Blood tidak menyediakan hook crash. Saat mulai, aplikasi mengalihkan stderr ke berkas sesi. Penutupan normal menghapusnya. Pembukaan berikutnya yang menemukan berkas berisi menawarkan laporan yang sudah disamarkan (APP-10).
- **Tanpa telemetri.** Tidak ada pengiriman otomatis dalam bentuk apa pun. Audit paket memeriksa daftar alamat keluar (QLT-24).

## Lapisan pengujian

| Lapisan | Isi | Alat | Berjalan di |
|---|---|---|---|
| **Unit** | Fungsi murni per package | `blood test` | CI |
| **Property** | Kebalikan transaksi, layout bertahap sama dengan penuh, ubin sama dengan potongan penuh, tulis lalu baca | `verify` | CI |
| **Model** | Editor, lease, Stop, antrean, penutupan | `verify`, lalu uji kesesuaian | CI |
| **Golden** | Dokumen, kotak, raster, kanvas, ekspor, `exec`, script node, aliran, clipboard, audit, skema MCP | Fixture Go | CI, Windows; dokumen dan layout juga di macOS (QLT-26) |
| **Pembaca independen** | Setiap format ekspor dibuka program yang bukan milik Nalarupa: ukuran, halaman, teks, font (EXP-18) | Alat luar, hanya di mesin tes | CI |
| **Tanpa jaringan** | Buka, edit, simpan dan ekspor dengan aset dan font yang sudah ada (QLT-23) | Port jaringan yang selalu gagal | CI |
| **Replay** | 25 rekaman perintah dan jawabannya | Fixture Go | CI |
| **Diferensial** | Go dan Blood dengan masukan sama: hit test, gestur, font, CLI, percakapan MCP | Pohon Go | CI sampai cutover |
| **Integrasi** | Editor, Renderer, `worker`, penulis berkas dengan layanan tiruan | Pengganti di memori | CI |
| **Fuzz** | Setiap parser: JSON, container, gambar, font, SVG, clipboard, SSE, HTTP, GLSL, pesan `worker` | Korpus tersimpan | CI singkat, kandidat rilis panjang |
| **Kerusakan berkas** | Potong, balik bit, hapus entri, ganti entri | Generator | CI |
| **Injeksi gangguan** | Disk penuh, izin ditolak, listrik mati di tiap langkah tulis, `worker` mati, jaringan putus di tiap byte | `SimFs`, layanan tiruan | CI |
| **Pembatalan** | Batal di setiap titik tunggu | Jadwal deterministik | CI |
| **Memori** | Kebocoran per skenario, puncak, ASan dan TSan untuk FFI | Penghitung Blood, sanitizer | CI, Windows |
| **Aksesibilitas** | Pohon setiap tampilan, nama, fokus, kontras; tes tandingan | UI tanpa jendela | CI |
| **Pembaca layar dan IME** | Daftar periksa manual | Mesin nyata | Windows, lalu macOS dan Linux |
| **E2E jendela nyata** | Alur UJ-1 sampai UJ-7, kecuali UJ-6 yang menunggu E15 | Otomasi pengembangan | Windows, Linux |
| **Installer** | Pasang, naik dari 0.1.0, 0.2.0 dan Go, turun, hapus | Mesin bersih | Windows |
| **Mutu agen** | Delapan eval brief | `design-eval` | Atas perintah, biaya provider |

**Pengganti untuk tes** adalah `layer` dari `service` yang sama: berkas di memori, jam buatan, provider rekaman, GPU tiruan, `worker` di dalam proses. Kode produk tidak bercabang untuk tes.

**Tidak semua hal cocok untuk model checking.** Raster, teks dan layout diuji dengan golden dan property. Model dipakai untuk urutan kejadian, tempat jumlah kemungkinan terlalu banyak untuk ditulis tangan.

## Status hasil

Tujuh status, dipakai sama di setiap laporan. Hanya **Passed** dan **Approved exception** yang memenuhi syarat cutover.

| Status | Arti | Yang wajib ditulis |
|---|---|---|
| **Passed** | Dijalankan dan memenuhi kriteria | Commit, OS, konfigurasi, tautan keluaran |
| **Failed** | Dijalankan dan tidak memenuhi | Sama, ditambah issue |
| **Skipped** | Sengaja tidak dijalankan pada run ini | Alasan |
| **Unsupported** | Konfigurasi ini memang tidak didukung produk | Rujukan keputusan |
| **Not tested** | Belum pernah dijalankan | – |
| **Blocked** | Tidak dapat dijalankan karena prasyarat | Prasyaratnya |
| **Approved exception** | Gagal atau berbeda, disetujui maintainer | Tautan persetujuan dan tanggal tinjau |

Run yang melewati tes karena tidak ada GPU, font atau jaringan melaporkan `Skipped`, dan laporan rilis mendaftarnya (QLT-31). Di CI, GPU yang tidak ada adalah kegagalan untuk tes yang memang membutuhkannya.

## Catatan bukti

Satu catatan per baris parity atau requirement, per OS:

| Field | Contoh isi |
|---|---|
| Requirement atau baris parity | `EDT-6`, `PAR-9` |
| Tes | Nama tes dan jenisnya |
| Status | Salah satu dari tujuh |
| Commit dan versi toolchain | Hash penuh |
| OS dan konfigurasi | Versi OS, CPU, adapter GPU, DPI, daftar font |
| Acuan | Golden mana, atau versi Go mana |
| Toleransi | Yang dipakai, dan siapa yang menyetujui |
| Keluaran | Jalur artefak dan hash |

Laporan parity dibuat dari catatan ini, tidak ditulis tangan. Requirement tanpa catatan tampil sebagai belum terbukti (INV-14). OKR-2 dihitung darinya.

## Menjaga acuan setelah Go dihapus

1. **Pindahkan, jangan buat ulang.** `core-go/testdata` disalin ke `blood/testdata/reference/` dengan daftar: jalur asal, commit, hash, alat pembuat, toleransi. Folder yang memuat nama produk lain diganti nama menurut fungsinya, misalnya `clipboard-external`, supaya INV-18 terpenuhi. Tes Blood hanya membaca salinan ini.
2. **Rekam celahnya.** Program perekam kecil dalam Go, di folder tooling repository dan di luar `app/` serta `core-go/`, memanggil package Go tanpa mengubahnya. Ia dihapus bersama pohon Go saat cutover. Yang direkam: teks, jalur render editor, shader di Windows, PDF, percakapan MCP dan performa.
3. **Patok lingkungannya.** Font, driver dan versi OS perekaman dicatat, karena hasil teks dan shader bergantung padanya.
4. **Simpan pembuatnya.** Tag Git terakhir yang memuat pohon Go dan rilis stabil Go (CUT-13) tetap dapat dibangun ulang bila acuan dipertanyakan.
5. **Ubah acuan hanya dengan keputusan.** Setelah cutover, golden baru dibuat Blood, dan perubahan golden adalah bagian PR yang ditinjau beserta gambar selisihnya.

## Urutan validasi teknis

```mermaid
flowchart TD
    TV1["TV-1 Aplikasi Windows"] --> TV2["TV-2 Host UI"]
    TV1 --> TV16["TV-16 Baseline Go dan harness"]
    TV18["TV-18 Kesetiaan JSON"] --> TV10["TV-10 Container"]
    TV2 --> TV4["TV-4 Rasterizer"]
    TV16 --> TV4
    TV12["TV-12 Codec gambar"] --> TV4
    TV1 --> TV17["TV-17 Konkurensi dan worker"]
    TV17 --> TV3["TV-3 VM JavaScript"]
    TV17 --> TV10
    TV4 --> TV5["TV-5 Shader dan GPU"]
    TV4 --> TV7["TV-7 Font"]
    TV7 --> TV6["TV-6 Shaping"]
    TV6 --> TV13["TV-13 PDF"]
    TV17 --> TV8["TV-8 Transport rahasia"]
    TV8 --> TV9["TV-9 Kredensial"]
    TV17 --> TV14["TV-14 Browser"]
    TV2 --> TV19["TV-19 Desktop Linux"]
    TV10 --> TV11["TV-11 .fig"]
    TV13 --> TV20["TV-20 Impor terbuka"]
    TV2 --> TV15["TV-15 Pasang dan naik versi"]
```

| Gelombang | Validasi | Mengapa pada saat ini | Luas dampak bila gagal | Mudah dibalik | Biaya menjalankan |
|---|---|---|---|---|---|
| **0** | TV-18, TV-1 | TV-18 tidak butuh Windows. TV-1 dapat menghentikan initiative | Semua epic | Tidak | Rendah |
| **1** | TV-16, TV-2, TV-17 | Tanpa baseline tidak ada target. Presentasi ubin dan urutan edit menentukan bentuk E01 dan E02 | E01 sampai E08 | Sulit setelah E02 | Sedang, perlu PC maintainer |
| **2** | TV-12, TV-4 bagian E01, TV-3, TV-8 bagian tanpa kunci | Dua taruhan Pure Blood terbesar. TV-3 dapat berjalan sejajar | E01, E05, E07 | TV-3 mudah karena port; TV-4 sulit | Tinggi |
| **3** | TV-10, TV-7, TV-6, TV-5, TV-4 sisanya | Menahan epic masing-masing | Satu epic | TV-10 hanya sebelum schema dibekukan | Tinggi |
| **4** | TV-8 bagian berkunci, TV-9, TV-13, TV-14 | Sama | Satu epic | Ya | Sedang |
| **5** | TV-19, TV-15, TV-11, TV-20 | Menjelang rilis, atau setelah cutover | Satu OS atau satu format | Ya | Sedang |

**Beda dengan urutan PRD.** PRD menyarankan TV-1, TV-2, TV-16 dan TV-18, lalu TV-4 dan TV-3. Dua hal berubah: TV-17 maju karena menentukan bentuk Editor, dan TV-19 tetap di akhir walau PRD mencantumkannya untuk E02, karena Linux tidak menahan cutover (OQ-4). Rilis Linux dari E02 tetap menunggunya.

**Kode percobaan.** Kode yang hanya menjawab pertanyaan dibuang. Kode port yang lulus golden boleh menjadi awal epic, lewat PR dan tinjauan biasa.

**Yang butuh PC maintainer:** TV-1, TV-2, TV-5, TV-15, TV-16, dan bagian Windows dari TV-3, TV-8, TV-9, TV-10, TV-14 dan TV-17. Sisanya dapat dijalankan di Linux setelah maintainer mengizinkan pemakaian compiler.

## Rincian TV

Kriteria lulus berasal dari [PRD](../prd-native-blood/validation-and-cutover.md#validasi-teknis) dan tidak dilonggarkan. Kolom "ditambah arsitektur" memuat pertanyaan yang muncul dari keputusan di sini. Semua status: **Not tested**.

### TV-1 — Aplikasi Windows

- **Tujuan:** membuktikan Blood 0.0.25 menghasilkan aplikasi desktop yang stabil.
- **Hipotesis:** `ui.app.Runner` dengan pekerja di luar UI thread berjalan tanpa macet.
- **Masukan dan setup:** contoh minimal dengan jendela, satu gambar, satu pekerja; MSVC Build Tools, Clang, Windows SDK; dua monitor berbeda DPI.
- **Lulus:** build bersih; jendela, input, pindah monitor dan tutup normal 20 kali berturut-turut.
- **Ditambah arsitektur:** event kosong dari thread lain membangunkan loop; pekerja tetap maju saat bilah judul ditarik; build jalan di CPU tanpa AVX2 bila dibangun umum.
- **Gagal:** crash, build tidak dapat diulang, atau pekerja berhenti.
- **Bukti:** log build, versi alat, rekaman layar, laporan crash.
- **Epic:** E01. **Alternatif:** tahan E01, laporkan ke hulu. **Mempengaruhi:** AD-29, AD-34.

### TV-2 — Host UI

- **Tujuan:** mengetahui apa yang benar-benar tersedia di host standar.
- **Hipotesis:** input teks, IME, clipboard, dialog dan pembaca layar Windows cukup, dengan tambahan kecil di `platform.windows`.
- **Masukan dan setup:** [tabel kesenjangan](security-and-platform.md#kesenjangan-host-ui) sebagai daftar uji; pembaca layar; IME Jepang dan Tionghoa.
- **Lulus:** setiap fungsi terbukti di Windows; jumlah kode C dan FFI tercatat.
- **Ditambah arsitektur:** waktu unggah ubin pada 1080p dan 4K; clipboard HTML lewat FFI; peran aksesibilitas yang hilang.
- **Gagal:** satu fungsi wajib tidak dapat dibuat tanpa menulis C.
- **Bukti:** tabel per fungsi, rekaman, angka unggah.
- **Epic:** E01 sampai E04. **Alternatif:** hulu, `platform.*`, host bertambal (OQ-24). **Mempengaruhi:** AD-19, AD-28, AD-29.

### TV-3 — VM JavaScript

- **Tujuan:** memilih VM.
- **Hipotesis:** BloodJS dengan perubahan kecil menjalankan skrip lama.
- **Masukan dan setup:** port `JsEngine`; golden `exec`, node dan aliran; korpus skrip; daftar pesan internal yang disetujui lebih dulu.
- **Lulus:** golden lulus, termasuk global implisit, Promise, batas waktu, heap, stack dan Stop saat host berjalan.
- **Ditambah arsitektur:** lisensi jelas; memori proses nyata dibanding hitungan VM; waktu mulai per panggilan.
- **Gagal:** semantik global tidak dapat dibuat benar, atau VM memicu trap pada korpus fuzz.
- **Bukti:** hasil per kasus, daftar perbedaan, perubahan yang dibutuhkan.
- **Epic:** E07. **Alternatif:** [urutan bila gagal](script-agent-mcp.md#memilih-vm). **Mempengaruhi:** AD-22.

### TV-4 — Rasterizer

- **Tujuan:** membuktikan raster CPU Blood benar dan cukup cepat.
- **Hipotesis:** port algoritme dengan SIMD Blood menyamai golden dan mendekati waktu Go.
- **Masukan dan setup:** scene raster, golden render, korpus kanvas; TV-16 untuk angka Go.
- **Lulus:** seluruh scene raster dan render golden lulus toleransi; waktu dibanding Go tercatat.
- **Dibagi dua:** *bagian E01* mencakup bentuk, fill warna dan gambar, stroke, clip, ditambah waktu; cukup untuk memulai rancangan E01. *Sisanya*, termasuk golden dari SVG, menunggu pengurai SVG di E05. TV-4 baru berstatus lulus setelah keduanya.
- **Ditambah arsitektur:** mode produk tidak bergantung ubin; selisihnya terhadap mode acuan; SIMD dan skalar bit-identik; hasil sama di dua CPU.
- **Gagal:** golden tidak tercapai, atau waktu membuat OKR-5 mustahil.
- **Bukti:** laporan per kasus, gambar selisih, profil.
- **Epic:** E01, E05. **Alternatif:** port lebih harfiah, lalu komposit lapisan di GPU. **Mempengaruhi:** AD-17, AD-18, AD-31.

### TV-5 — Shader dan GPU

- **Tujuan:** shader dokumen lama tampil benar di tiga API.
- **Hipotesis:** aturan tulis ulang Go di atas bnaga menghasilkan gambar yang sama.
- **Masukan dan setup:** kasus shader, gambar acuan yang direkam dari Go di Windows; adapter nyata, WARP, lavapipe.
- **Lulus:** kasus shader lulus di adapter Windows nyata; jalur perangkat lunak berfungsi; perangkat hilang dapat dipulihkan.
- **Ditambah arsitektur:** `worker` dimulai ulang setelah perangkat hilang; batas waktu di setiap tunggu; pemakaian compiler HLSL milik OS.
- **Gagal:** kelas shader yang dipakai dokumen lama tidak dapat diterjemahkan.
- **Bukti:** gambar per adapter, log compiler.
- **Epic:** E05. **Alternatif:** batasi backend, pengecualian sementara. **Mempengaruhi:** AD-20.

### TV-6 — Shaping

- **Tujuan:** glyph, cluster, posisi dan baris sama dengan acuan.
- **Hipotesis:** bloodbuzz bertipe ditambah bidi dan UAX #14 hasil port cukup.
- **Masukan dan setup:** acuan teks yang direkam dari Go dengan font dipatok, karena golden teks belum ada; keputusan OQ-26.
- **Lulus:** semua kasus sama, termasuk aksara kompleks dan bidi.
- **Ditambah arsitektur:** lebar ukur sama dengan lebar gambar; waktu satu baris 160.000 karakter.
- **Gagal:** kelas aksara yang didukung Go salah.
- **Bukti:** tabel per kasus dan font.
- **Epic:** E04. **Alternatif:** perbaiki kandidat atau port shaper. **Mempengaruhi:** AD-21.

### TV-7 — Raster dan data font

- **Tujuan:** variable font, TTC dan CFF terbaca benar.
- **Hipotesis:** port pembaca Go cukup untuk layar dan PDF.
- **Masukan dan setup:** satu font per jenis, termasuk CFF2, yang tidak memiliki sumber sendiri di pohon Go.
- **Lulus:** golden glyph per jenis font, termasuk data untuk subset PDF.
- **Gagal:** satu jenis yang didukung Go tidak terbaca.
- **Bukti:** gambar glyph, subset yang dibuka pembaca lain.
- **Epic:** E04, E12. **Alternatif:** port tambahan. **Mempengaruhi:** AD-21.

### TV-8 — Transport rahasia

- **Tujuan:** streaming dan Stop lewat klien OS.
- **Hipotesis:** callback dengan penampung tetap aman dari pesan terlambat.
- **Masukan dan setup:** server lokal dengan sertifikat benar dan salah; aliran satu jam; Stop acak; proxy.
- **Lulus:** SSE panjang, sertifikat salah ditolak, Stop di bawah 5 detik, callback terlambat aman, di tiap OS.
- **Dibagi dua:** *tanpa kunci* (unduh gambar, font, ikon) dibutuhkan sejak E01; *berkunci* (aliran provider) sejak E08.
- **Ditambah arsitektur:** pemeriksaan jaringan bahwa tidak ada koneksi TLS milik Blood; redirect tidak pernah membawa kunci.
- **Gagal:** satu trap atau satu byte lama masuk giliran baru.
- **Bukti:** log uji tekan, tangkapan jaringan tanpa isi rahasia.
- **Epic:** E01, E04, E08, E09, E18. **Alternatif:** library teraudit lain. **Mempengaruhi:** AD-26.

### TV-9 — Penyimpanan rahasia

- **Tujuan:** tulis, baca dan hapus kredensial.
- **Hipotesis:** panggilan OS datar cukup di Windows dan macOS.
- **Masukan dan setup:** kunci terpanjang yang nyata; layanan terkunci, ditolak dan tidak ada.
- **Lulus:** berhasil di tiap OS, termasuk keadaan terkunci dan tanpa layanan.
- **Gagal:** kunci tertulis sebagai teks biasa di mana pun.
- **Bukti:** pemindaian folder data dan log.
- **Epic:** E18. **Alternatif:** hanya di memori (SEC-3). **Mempengaruhi:** AD-26.

### TV-10 — Container `.nala`

- **Tujuan:** tahan gangguan dan berkas besar.
- **Hipotesis:** codec aliran milik sendiri menyimpan aset 500 MB dengan memori tetap.
- **Masukan dan setup:** `SimFs` dengan listrik mati di tiap langkah; penghentian paksa nyata di Windows; berkas tujuan terkunci program lain.
- **Lulus:** setiap titik henti meninggalkan versi utuh; aset 500 MB dibuka dalam anggaran memori.
- **Ditambah arsitektur:** byte deterministik; pemulihan halaman yang rusak; waktu autosave.
- **Gagal:** satu berkas rusak.
- **Bukti:** log per titik henti, grafik memori.
- **Epic:** E03, E14. **Alternatif:** ganti bentuk container sebelum schema dibekukan. **Mempengaruhi:** AD-12, AD-14.

### TV-11 — Pembaca `.fig`

- **Tujuan:** mengukur bagian berkas yang terbaca benar.
- **Hipotesis:** halaman, gambar, teks dan komponen terpetakan ke model native.
- **Masukan dan setup:** korpus berizin dengan jawaban acuan.
- **Lulus:** hasil per node tersedia untuk halaman, gambar, instance berskala, varian, variabel dan teks campuran.
- **Gagal:** struktur dasar tidak terbaca.
- **Bukti:** laporan per node.
- **Epic:** E15. **Alternatif:** batasi klaim, tetap laporkan kehilangan. **Mempengaruhi:** AD-16.

### TV-12 — Codec gambar

- **Tujuan:** PNG, JPEG, WebP dan GIF benar.
- **Hipotesis:** `pkg/image` cukup dengan penyesuaian.
- **Masukan dan setup:** korpus normal dan rusak; golden piksel.
- **Lulus:** piksel sama dengan golden; berkas rusak berakhir sebagai error.
- **Ditambah arsitektur:** ukuran GIF, batas 67 juta piksel, JPEG kualitas tinggi.
- **Gagal:** trap pada korpus rusak.
- **Bukti:** laporan per berkas.
- **Epic:** E01, E12. **Alternatif:** port codec yang kurang. **Mempengaruhi:** AD-18.

### TV-13 — Penulis PDF

- **Tujuan:** PDF dengan vektor, transparansi, font subset dan teks yang dapat diseleksi.
- **Hipotesis:** port penulis Go di atas scene baru setara.
- **Masukan dan setup:** korpus ekspor; dua pembaca PDF independen.
- **Lulus:** kedua pembaca menampilkan hasil dalam toleransi dan mengekstrak teks yang benar.
- **Gagal:** teks tidak dapat diseleksi, atau font salah.
- **Bukti:** gambar per pembaca, teks hasil ekstraksi.
- **Epic:** E12. **Alternatif:** port lebih harfiah. **Mempengaruhi:** AD-17, AD-21.

### TV-14 — Kendali browser

- **Tujuan:** mengendalikan dan mematikan browser terpasang.
- **Hipotesis:** WebSocket loopback dan Job Object cukup.
- **Masukan dan setup:** halaman uji dengan redirect, sumber daya privat dan penggantian DNS.
- **Lulus:** ambil halaman, anotasi dan penghentian lulus di Windows; tidak ada proses tersisa.
- **Ditambah arsitektur:** satu keputusan alamat berlaku di kedua mode; proxy lokal atau intersepsi.
- **Gagal:** alamat terlarang tercapai.
- **Bukti:** daftar proses, log permintaan.
- **Epic:** E11. **Alternatif:** persempit anotasi. **Mempengaruhi:** AD-27.

### TV-15 — Pasang dan naik versi

- **Tujuan:** naik, turun dan hapus tanpa sisa.
- **Hipotesis:** daftar berkas terpasang menyelesaikan sisa versi lama.
- **Masukan dan setup:** mesin bersih dengan 0.1.0, 0.2.0 dan versi Go beserta folder datanya.
- **Lulus:** tanpa sisa dan tanpa kehilangan data.
- **Gagal:** data berubah atau berkas lama tertinggal.
- **Bukti:** daftar berkas dan hash sebelum dan sesudah.
- **Epic:** E16. **Alternatif:** installer dengan langkah pembersihan. **Mempengaruhi:** AD-34.

### TV-16 — Harness performa

- **Tujuan:** angka aplikasi Go di PC acuan.
- **Hipotesis:** gestur rekaman dapat diputar pada kedua aplikasi.
- **Masukan dan setup:** [metode benchmark](#metode-benchmark); generator dokumen acuan.
- **Lulus:** p50, p95 dan p99 untuk latensi, startup, buka, simpan, memori, memori GPU dan ekspor tercatat untuk Go.
- **Ditambah arsitektur:** biaya unggah ubin host UI; biaya baseline CPU umum dibanding AVX2.
- **Gagal:** sebaran terlalu lebar untuk dibandingkan.
- **Bukti:** data mentah dan catatan mesin.
- **Epic:** E01, E02, E03, E05. **Alternatif:** OKR-5 dan OKR-6 tetap usulan. **Mempengaruhi:** AD-2, AD-18, AD-19, AD-34.

### TV-17 — Konkurensi

- **Tujuan:** urutan edit, skrip, Stop dan callback terlambat benar.
- **Hipotesis:** satu penulis dan lease menghilangkan edit hilang dan kebuntuan.
- **Masukan dan setup:** [model dan sifatnya](runtime-and-editor.md#yang-harus-dibuktikan-tv-17); `worker` nyata di Windows.
- **Lulus:** eksplorasi urutan tidak menemukan edit hilang, kunci mati atau hasil dari giliran lama.
- **Ditambah arsitektur:** `worker` mati karena trap tidak menutup aplikasi; waktu mulai `worker`; laju kirim piksel lewat pipa.
- **Gagal:** satu pelanggaran sifat, atau `worker` menutup aplikasi.
- **Bukti:** hasil eksplorasi, jejak pelanggaran, log uji tekan.
- **Epic:** E01, E02, E03, E07, E08. **Alternatif:** sederhanakan model; raster tetap di `app` dengan pengecualian. **Mempengaruhi:** AD-1, AD-2, AD-5 sampai AD-7, AD-10, AD-11, AD-24.

### TV-18 — Kesetiaan JSON

- **Tujuan:** urutan kunci, kunci ganda dan ejaan angka bertahan.
- **Hipotesis:** lexer `std.json` dengan pembaca dan penulis milik `base` cukup.
- **Masukan dan setup:** semua fixture, korpus acak, kasus batas: BOM, surrogate tunggal, angka di luar `f64`, 127 tingkat.
- **Lulus:** tersimpan sama seperti Go.
- **Ditambah arsitektur:** berkas di atas 64 MiB tetap berindentasi; penghapusan kunci meniru urutan Go; ejaan angka baru sama.
- **Gagal:** satu byte berbeda pada fixture.
- **Bukti:** laporan selisih.
- **Epic:** E01, E03. **Alternatif:** lexer sendiri. **Mempengaruhi:** AD-4, AD-13.

### TV-19 — Desktop Linux

- **Tujuan:** daftar dukungan nyata untuk AT-SPI, IME, dialog dan clipboard.
- **Hipotesis:** sebagian besar membutuhkan modul D-Bus.
- **Masukan dan setup:** X11 dan Wayland, dua lingkungan desktop.
- **Lulus:** daftar per fungsi dengan rencana untuk yang kosong.
- **Gagal:** tidak ada rencana yang dapat dirawat satu orang.
- **Bukti:** tabel per fungsi.
- **Epic:** E02, E16. **Alternatif:** OQ-16. **Mempengaruhi:** AD-29.

### TV-20 — Impor terbuka

- **Tujuan:** bagian SVG, PDF dan HTML yang dapat menjadi node.
- **Hipotesis:** pengurai SVG yang ada dapat menghasilkan node.
- **Masukan dan setup:** korpus per format.
- **Lulus:** persentase yang dapat diedit dan laporan kehilangan per format.
- **Gagal:** hasil tidak lebih berguna dari gambar.
- **Bukti:** laporan per berkas.
- **Epic:** E15. **Alternatif:** impor sebagai gambar. **Mempengaruhi:** AD-16.

## Kesiapan epic

| Epic | Yang harus lulus lebih dulu | Yang harus diputuskan lebih dulu |
|---|---|---|
| E01 | TV-18, TV-1, TV-16, TV-2, TV-12, TV-4 bagian E01, TV-17 bagian `worker`. TV-8 bagian tanpa kunci sebelum E01 selesai | Selesai: OQ-20, OQ-21, OQ-27, OQ-28 |
| E02 | TV-17 penuh. TV-19 hanya untuk rilis Linux | – |
| E03 | TV-10, TV-17 | Penempatan raster (AD-2) |
| E04 | TV-6, TV-7, acuan teks | Daftar perbedaan teks (OQ-26) |
| E05 | TV-5, TV-4 sisanya sebagai kriteria selesai, acuan shader | Selesai: OQ-25 |
| E06 | – | – |
| E07 | TV-3 | OQ-14, lisensi VM dan daftar pesan internal (OQ-22) |
| E08 | TV-8, TV-17 | OQ-15 bagian pengembalian |
| E09 | TV-8 | – |
| E10 | – | – |
| E11 | TV-14 | – |
| E12 | TV-12, TV-13 | – |
| E13 | – | OQ-19 |
| E14 | TV-10 | OQ-15 bagian migrasi dan kehilangan |
| E15 | TV-11, TV-20 | – |
| E16 | TV-15, TV-19 | OQ-16, OQ-23 |
| E17 | – | – |
| E18 | TV-8, TV-9 | – |
