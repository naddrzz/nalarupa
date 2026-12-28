---
title: "Native Blood: grafis, shader, tipografi dan ekspor"
parent_doc: arch-spine-native-blood.md
status: final
created: "2026-12-28"
updated: "2026-12-28"
---

# Native Blood: grafis, shader, tipografi dan ekspor

Pendamping [Architecture Spine](arch-spine-native-blood.md). Menjawab OQ-12. Aturan yang mengikat ada di AD-17 sampai AD-21 dan AD-31.

## Table of Contents

- [Jawaban singkat](#jawaban-singkat)
- [CPU, GPU atau campuran](#cpu-gpu-atau-campuran)
- [Tahap dan kontrak](#tahap-dan-kontrak)
- [Aturan piksel](#aturan-piksel)
- [Invalidasi](#invalidasi)
- [Ubin, zoom dan presentasi](#ubin-zoom-dan-presentasi)
- [Cache dan anggaran](#cache-dan-anggaran)
- [Shader dan GPU](#shader-dan-gpu)
- [Tipografi](#tipografi)
- [Codec gambar](#codec-gambar)
- [Ekspor](#ekspor)
- [Acuan yang belum ada](#acuan-yang-belum-ada)

## Jawaban singkat

Kanvas dan semua ekspor raster digambar di CPU oleh satu rasterizer Blood. GPU menampilkan ubin dan menjalankan shader dokumen. Teks dokumen ditata sekali oleh mesin sendiri, lalu dipakai layout, gambar, edit dan PDF.

Keputusan ini **provisional**. TV-4 harus menunjukkan golden lulus, dan TV-16 harus menunjukkan OKR-5 dan OKR-6 tidak dilanggar.

## CPU, GPU atau campuran

| Kriteria | **A. Raster CPU, GPU menampilkan** | B. Raster GPU | C. Campuran per lapisan |
|---|---|---|---|
| Visual fidelity | Golden lama berlaku. Tabel toleransi kecil | Tabel toleransi baru untuk hampir semua kasus | Dua himpunan toleransi |
| Determinisme | Sama di semua mesin | Berbeda menurut driver | Berbeda pada batas lapisan |
| Latensi pan | Ubin digeser, tanpa raster ulang | Sangat rendah | Rendah |
| Latensi edit | Raster area kotor, lalu unggah | Gambar ulang lapisan | Raster area kotor |
| Biaya CPU | Tinggi saat zoom | Rendah | Sedang |
| Biaya GPU | Rendah | Tinggi, terutama blur dan blend lewat tekstur antara | Sedang |
| Memori | Ubin di RAM dan VRAM | Tekstur antara di VRAM | Keduanya |
| Portabilitas driver | Hanya tekstur | Shader raster di D3D12, Vulkan dan Metal | Keduanya |
| Kompleksitas | Satu mesin gambar | Dua: GFX-17 tetap meminta jalur perangkat lunak | Tertinggi |
| Sama dengan ekspor | Menurut konstruksi | Harus dibuktikan | Harus dibuktikan |
| Biaya perawatan | Terendah | Tinggi | Tertinggi |
| CLI tanpa GPU | Ya | Perlu mesin kedua | Perlu mesin kedua |

**Alasan memilih A:**

1. Golden mengunci ciri raster CPU: supersampling 4×4, pembulatan 16-bit, dan urutan operasi (`core-go/skia/scan_path_aa.go`, `pipeline_lowp.go`).
2. GFX-17 mewajibkan jalur tanpa GPU. Memilih B berarti menulis dan merawat dua rasterizer.
3. GFX-25 terpenuhi karena kode yang sama menggambar kanvas dan ekspor.
4. Go sudah memakai pembagian ini, jadi OKR-5 membandingkan hal yang sejenis.

**Yang tidak diklaim:** bahwa CPU lebih cepat, atau bahwa Blood menyamai Go. Bila TV-16 menunjukkan zoom atau efek berat melanggar band Passable, komposit lapisan di GPU adalah kandidat pertama. Kontrak daftar gambar dibuat supaya perubahan itu tidak menyentuh tahap di atasnya.

`v.canvas` milik UI standar dibatasi 256 goresan dan 128 segitiga per kotak. Ia hanya dipakai untuk overlay seperti handle dan garis bantu, tidak pernah untuk isi dokumen.

## Tahap dan kontrak

```mermaid
flowchart LR
    D["Dokumen"] --> R["Resolusi<br/>komponen, variabel, style"]
    R --> L["Layout<br/>kotak absolut"]
    T["type<br/>TextLayout"] --> L
    L --> S["Scene<br/>pohon gambar bertipe"]
    T --> S
    A["Aset: gambar, SVG impor, ikon"] --> S
    SH["Hasil shader"] --> S
    S --> DL["Daftar gambar per ubin"]
    DL --> RA["Raster CPU"]
    RA --> UB["Ubin kanvas"]
    RA --> PX["PNG, JPEG, WebP"]
    S --> PDF["PDF"]
    S --> SVG["Berkas SVG"]
    L --> HTML["HTML dan CSS"]
```

| Tahap | Keluaran | Pemilik | Kunci invalidasi | Bukti yang ada |
|---|---|---|---|---|
| **Resolusi** | Pohon node efektif dengan jalur instance | Editor | Node, definisi, variabel, mode | Fixture layout |
| **Layout** | Kotak `f64` absolut | Editor | Ukuran, anak, teks, font | Toleransi `1e-6`, tanpa teks |
| **Scene** | Group, path, teks, gambar, efek, backdrop | Editor membuat, Renderer memiliki | Hasil dua tahap di atas, aset | Golden kanvas menilai pikselnya |
| **Daftar gambar** | Perintah datar untuk satu area | Renderer | Scene, area, skala | Tidak ada, bebas dirancang |
| **Raster** | RGBA premultiplied | Pekerja | Daftar gambar | 244 scene raster, 241 di antaranya dengan golden piksel; 269 gambar SVG ke piksel |

Go menulis markup SVG untuk setiap layer yang berubah, lalu mengurainya kembali (`core-go/render/layer.go`, `renderer.go`). Langkah itu tidak dibawa. Yang **dibawa** adalah perilaku tersembunyi di dalamnya, karena golden bergantung padanya:

- Gradient angular dan mesh digambar dulu ke raster paling besar 512 px.
- Tambahan titik warna ketika alpha gradient berubah.
- `linearBurn` dan `linearDodge` didekati dengan multiply dan screen.
- Background blur mengganti algoritme di atas empat blur per pohon.
- Angka geometri melewati bentuk desimal terpendek sebelum menjadi `f32`.

Penulis SVG tetap ada untuk ekspor, dan keluarannya diuji terhadap golden SVG. Pengurai SVG tetap ada untuk gambar SVG impor (GFX-13) dan ikon, dan menghasilkan potongan scene. Ini komponen terbesar yang harus di-port: sekitar 23.700 baris di Go.

**Lapisan scene.** Satuan cache adalah node teratas, seperti hari ini. Dokumen dengan satu frame raksasa membuat setiap edit membangun ulang seluruh lapisan. E02 mengukurnya dengan dokumen acuan. Bila perlu, frame dengan clip menjadi sublapisan tanpa mengubah kontrak.

## Aturan piksel

| Hal | Aturan |
|---|---|
| **Ruang warna** | sRGB terkode. Linear hanya di filter SVG impor yang memintanya |
| **Alpha** | Premultiplied di raster. Straight di batas UI, PNG, WebP dan impor. JPEG diratakan ke putih |
| **Coverage** | Port persis supersampling 4×4 |
| **Pembulatan** | Rumus per tempat mengikuti Go, ditulis sebagai fungsi bernama di `raster` |
| **Matematika** | Port `libm` untuk sin, cos, tan, atan2. Tanpa penggabungan kali-tambah. SIMD dan skalar bit-identik |
| **Blend, clip, mask, filter** | Grup terisolasi: filter, clip, mask, lalu komposit dengan opacity dan blend |
| **Backdrop** | Background blur membaca piksel yang sudah tergambar lewat semua grup induk |
| **Gagal alokasi** | Kegagalan terlihat sebagai error pekerjaan, bukan layer yang hilang diam-diam |

**Potongan ubin tidak boleh mengubah hasil.** Di Go, kurva dipotong pada tepi pita gambar, sehingga jumlah thread mengubah tepi halus sampai sekitar 30 level, dan golden direkam dengan 12 thread. Rasterizer Blood memiliki dua mode clip:

1. **Mode acuan** meniru potongan 12 pita. Hanya dipakai tes, untuk membuktikan port benar.
2. **Mode produk** memotong akumulasi coverage, bukan geometri. Ubin mana pun sama dengan potongan render penuh. Ini memenuhi GFX-19 menurut konstruksi.

Selisih kedua mode diukur di TV-4 dan diajukan sebagai tabel toleransi Blood untuk disetujui maintainer (QLT-15). Tidak ada toleransi yang ditetapkan sebelum hasil ukur ada.

## Invalidasi

| Perubahan | Yang dihitung ulang |
|---|---|
| Posisi satu node | Kotak node dan keturunannya, induk `fit_content`, ubin lama dan baru |
| Isi teks | `TextLayout` node itu, lalu seperti di atas |
| Definisi komponen | Semua instance yang memakainya |
| Variabel atau mode | Node yang terikat, menurut indeks pemakaian |
| Font tiba | Node yang memakai keluarga itu |
| Gambar atau shader selesai | Ubin node pemakainya |
| Kamera | Tidak ada tahap di atas daftar gambar |

Layout bertahap harus sama dengan hitung ulang penuh. Property test membandingkan keduanya setelah setiap transaksi acak (LAY-10).

**Area kotor** diperluas oleh jangkauan efek: blur, bayangan, stroke, dan setiap background blur yang membaca area itu. **Culling** memakai indeks ruang atas kotak lapisan yang sudah memuat jangkauan efek (GFX-22). **Hit test** memakai bentuk tergambar dalam ruang dokumen, tidak pernah piksel (EDT-13).

## Ubin, zoom dan presentasi

- Grid ubin tetap di ruang dokumen pada satu tingkat zoom. Ukuran awal 512 px perangkat.
- **Identitas ubin:** epoch, halaman, generasi gambar, zoom, kerapatan piksel dan posisi. Generasi gambar naik saat apa pun yang terlihat berubah, termasuk font, aset, shader, pratinjau dan draf teks, bukan hanya isi dokumen.
- **Pan:** UI menggeser ubin yang ada pada frame berikutnya. Hanya ubin baru di tepi yang diraster.
- **Zoom:** ubin tingkat lama diskalakan seketika, lalu diganti ubin tajam dari tengah ke tepi (GFX-20). Gambaran kecil seluruh halaman mengisi area yang belum ada.
- **Edit:** hanya ubin yang bersinggungan dengan area kotor. Ubin lama tetap tampil sampai semua ubin satu generasi siap, supaya gambar tidak robek.
- **Drag terus-menerus:** Renderer menyelesaikan generasi yang sedang digambar sebelum mengambil yang terbaru. Generasi di antaranya dilewati. Kanvas karena itu selalu maju.
- **Overlay** seleksi, handle dan garis bantu dikirim Editor bersama delta scene, lalu kembali ke UI bersama ubin generasi itu. UI tidak perlu mencocokkan sendiri. Perubahan seleksi tanpa perubahan gambar langsung tampil.
- **DPI:** ubin diraster pada kerapatan monitor. Pindah monitor membuat grid baru (GFX-23, UIX-7).
- **Diam:** tanpa perubahan generasi, kamera atau animasi, tidak ada pekerjaan dan tidak ada frame (QLT-29).
- **Presentasi** memakai Renderer yang sama dengan satu frame sebagai isi.

### Mengirim piksel ke layar di Windows

Host UI standar hanya menerima gambar utuh. Setiap unggahan di Windows membuat tekstur baru dan menunggu GPU kosong dua kali (`pkg/ui/win/d3d12_win.c (upload_rgba_to_tex)`, v0.0.25). Biayanya belum diukur.

| Urutan | Cara | Bila gagal |
|---|---|---|
| 1 | Satu gambar per ubin, unggah hanya ubin kotor, batasi jumlah per frame | Ukur di TV-16 |
| 2 | Kontribusi ke hulu: perbarui sebagian tekstur tanpa menunggu GPU kosong | Tunggu rilis atau langkah 3 |
| 3 | Host dengan tambalan yang dipatok, tercatat di inventaris | Arah disetujui; konfirmasi dengan hasil ukur (OQ-24) |
| 4 | Permukaan kanvas sendiri lewat ABI OS di `platform.windows` | Arah menuju band Excellent OKR-8 |

Slot gambar dibatasi 256, jadi ukuran ubin mengikuti ukuran jendela. Pada layar 4K, ubin 512 px membutuhkan sampai 54 slot untuk satu lapis.

## Cache dan anggaran

Go tidak memberi anggaran byte pada cache lapisan, dan tidak membatasi memo teks serta pipeline GPU. APP-11 meminta anggaran tertulis. Angka di bawah adalah **nilai awal untuk disetel**, bukan hasil ukur.

| Cache | Kunci | Anggaran awal | Saat penuh |
|---|---|---|---|
| Ubin CPU | Identitas ubin | Tiga kali luas viewport | Terlama tidak terlihat dibuang |
| Ubin GPU | Sama | Dua kali luas viewport | Sama |
| Scene | Lapisan | Halaman aktif | Halaman tak aktif dibuang |
| Gambar terdekode | Hash, ukuran target | 256 MiB | Terlama dibuang; gambar besar didekode mengecil |
| Outline dan posisi glyph | Font, sumbu, glyph | 64 MiB | Terlama dibuang |
| `TextLayout` | Isi, gaya, lebar, generasi font | 64 MiB | Terlama dibuang |
| Hasil shader | Sumber, uniform, ukuran, isi gambar masukan, backdrop | 128 MiB | Terlama dibuang |

**Penampung sementara** untuk blur, mask dan grup terisolasi dipinjam dari kumpulan berukuran tetap per pekerja, dan dikembalikan setelah ubin selesai. Grup yang lebih besar dari anggaran digambar dalam beberapa bagian.

**VRAM penuh:** unggahan yang ditolak membuang ubin yang tidak terlihat lalu mencoba sekali lagi. Bila tetap gagal, ukuran ubin tajam diturunkan dan pengguna tetap melihat isi.

**Tekanan memori:** ketika memori proses melewati ambang, cache dilepas dari yang paling murah dibuat ulang. Menutup dokumen melepas semua cache epoch itu (QLT-13).

## Shader dan GPU

```mermaid
flowchart LR
    G["Berkas GLSL dokumen"] --> AN["Baca anotasi input"]
    AN --> TR["Tulis ulang ke GLSL 450<br/>port aturan Go"]
    TR --> IR["Representasi antara<br/>dan validasi"]
    IR --> HL["HLSL"]
    IR --> SP["SPIR-V"]
    IR --> MS["MSL"]
    U["Uniform dan gambar masukan"] --> PK["Pengemasan std140"]
    subgraph W["worker gambar"]
        HL --> GP["Kompilasi oleh OS atau driver"]
        SP --> GP
        MS --> GP
        PK --> GP
        GP --> DR["Gambar, dibagi beberapa bagian"]
        DR --> RB["Baca balik RGBA"]
    end
    RB --> CA["Cache hasil"]
    CA --> SC["Scene"]
```

*Kompilasi berhasil hanya berarti langkah tengah lulus. Golden gambar tetap diperlukan (TV-5).*

- **Masukan yang didukung** tetap: fragment WebGL 1 dan 2, dengan anotasi warna, resolusi, waktu, mouse, SDF dan backdrop. Kesalahan menghasilkan arsir merah dan nomor barisnya di log.
- **Batas ukuran** mengikuti Go: keluaran 4.096 px, SDF 1.024 px, backdrop 2.048 px, dua piksel per unit.
- **Asinkron.** Scene memakai hasil terakhir, atau kosong bila belum ada, lalu ubin diganti saat hasil tiba. Ekspor menunggu paling lama 12 detik (EXP-10). Go menggambar shader di dalam kunci engine dengan batas 20 detik per operasi.
- **Kunci cache** memuat isi gambar masukan. Go tidak memasukkannya, sehingga gambar yang berubah tidak terlihat.

### Kandidat

| Kandidat | Murni Blood | Peran | Yang belum terbukti |
|---|---|---|---|
| **bnaga 0.1.3** | Ya, tanpa `ffi` | GLSL 450 ke HLSL, SPIR-V, MSL | Shader dokumen lama; pencegahan penggabungan kali-tambah tidak ditemukan |
| **bgpu 0.1.4** | Tidak, FFI ke driver | Perangkat D3D12, Vulkan, Metal | Pemulihan perangkat; `read_buffer` menunggu tanpa batas waktu |
| `pkg/gpu` | Ya | Kontrak dan simulator tanpa backend | Tidak menggambar |
| `pkg/shader` | Ya | Interpreter sebagian WGSL di CPU | Tanpa tekstur, matriks dan array, jadi tidak cukup untuk shader dokumen |
| API GPU OS langsung | FFI, tanpa kode asing tambahan | Pengganti bgpu | Harus ditulis sendiri |
| Compiler sendiri | Ya | Pengganti bnaga | Biaya besar |

**Batas Pure Blood di Windows.** Terjemahan GLSL ke HLSL berada di Blood. Mengubah HLSL menjadi bytecode memakai `d3dcompiler_47.dll` milik Windows. Maintainer menerimanya sebagai batas OS yang dicatat di inventaris (OQ-25).

### Siklus sumber daya GPU

```mermaid
stateDiagram-v2
    [*] --> TanpaPerangkat
    TanpaPerangkat --> Siap: adapter ditemukan
    TanpaPerangkat --> PerangkatLunak: hanya WARP atau lavapipe
    TanpaPerangkat --> TidakAda: tidak ada adapter
    Siap --> Hilang: perangkat hilang, batas waktu, worker mati
    PerangkatLunak --> Hilang
    Hilang --> TanpaPerangkat: worker dimulai ulang, jeda naik
    TidakAda --> TanpaPerangkat: dicoba lagi saat dokumen berikutnya dibuka
```

Semua sumber daya GPU milik `worker`, sehingga memulai ulang proses adalah satu-satunya cara pembersihan yang perlu benar. Dokumen tetap tergambar pada setiap keadaan, karena vektor, teks dan komposit tidak memakai GPU. **Tanpa adapter sama sekali**, isian shader menampilkan arsir kesalahan. Windows memiliki WARP; macOS dan Linux tanpa lavapipe tidak memiliki padanan yang terbukti.

## Tipografi

Lima pekerjaan dipisah supaya dapat diganti satu per satu: shaping, tata baris, raster glyph, penyematan font, dan layanan font OS.

```mermaid
flowchart LR
    ND["Node text:<br/>teks, gaya dasar, rentang"] --> IT["Pembagian run:<br/>arah, aksara, gaya, font"]
    FD["Basis data font"] --> IT
    IT --> SH["Shaping per run"]
    SH --> BR["Pemenggalan UAX 14<br/>dan pemisahan kata panjang"]
    BR --> PO["Posisi: perataan, spasi,<br/>garis dasar, urutan visual"]
    PO --> TL["TextLayout"]
    TL --> LA["Layout: ukuran"]
    TL --> RS["Raster: outline glyph"]
    TL --> PD["PDF: glyph dan subset"]
    TL --> ED["Edit: kursor, seleksi, hit test"]
    TL --> SV["SVG dan HTML: baris dan posisi"]
```

**`TextLayout`** memuat baris, run visual, ID glyph, posisi, lebar, cluster dan offset ke teks sumber. Ia dibuat sekali per isi, gaya, lebar dan generasi font. Ini menggantikan dua jalur shaping di Go yang aturannya berbeda.

| Bagian | Rancangan | Sumber |
|---|---|---|
| **Penemuan font** | Pindai folder font OS sendiri, urutan diurutkan supaya hasil tidak bergantung sistem berkas | Port, diperbaiki |
| **Pemilihan** | Keluarga, lalu regangan, gaya, bobot. Fallback: Noto, lalu basis data | Port |
| **Unduhan** | Sumber font terbuka yang sama, lewat `SecureHttp`, cache di folder data | Port |
| **Pembaca sfnt** | Tabel, TTC, sumbu variabel, outline `glyf` dan CFF | Port. Tidak ada kandidat Blood untuk outline |
| **Shaping** | bloodbuzz di balik port internal. Tanpa kode C, tetapi API publiknya mengembalikan teks dan manifestnya menyatakan `ffi` untuk ekspor Wasm. Perlu fork kecil: glyph bertipe, tanpa ekspor itu, `caps: []` | Kandidat, TV-6. Pembanding: fibrin, shaper Blood dengan API bertipe yang dipakai blood-font-raster; lisensi dan cakupannya belum diperiksa |
| **Bidi** | UAX #9 lengkap | Port. Versi di Blood tanpa isolates dan pasangan kurung |
| **Pemenggalan** | UAX #14 | Port. Tidak ada di pustaka Blood |
| **Data Unicode** | Satu versi untuk aksara, bidi, pemenggalan dan grapheme. Go memakai 15.0 untuk pemenggalan dan 16 untuk bidi | Versi dipilih saat acuan direkam dan dicatat bersamanya |
| **Raster glyph** | Outline masuk ke rasterizer vektor yang sama. Tidak ada atlas glyph, karena teks berada di ubin CPU, bukan digambar GPU | Tidak memakai blood-font-raster: ia tidak mendukung variasi dan CFF, dan tidak membuka outline |
| **Emoji** | Monokrom saat cutover. Lapisan berwarna adalah kelas T | Port |

**Ukur melawan gambar.** Hari ini keduanya berbeda di Go pada empat hal: urutan dua arah, letter spacing pada cluster terakhir, lebar cluster dengan banyak glyph, dan satuan shaping. TXT-21 meminta keduanya sama. **Aturan ukur menang** untuk lebar dan baris, karena ia menentukan kotak layout yang sudah tersimpan di dokumen pengguna. Akibatnya beberapa teks bergeser terhadap piksel Go. Daftarnya ditentukan dari acuan yang direkam, lalu diajukan ke maintainer (OQ-26).

**Konsistensi di semua permukaan.** Kanvas, ekspor, presentasi dan CLI memakai `TextLayout` yang sama dengan basis data font yang sama. Perbedaan hanya mungkin bila font berbeda, dan font yang diganti selalu dilaporkan (TXT-17).

### Edit teks dan IME

- Satu **mesin edit** di `type` mengatur kursor, seleksi, teks komposisi dan undo ketikan. Drafnya milik Editor; lihat [sesi edit teks](runtime-and-editor.md#sesi-edit-teks). Mesin yang sama dipakai node text di kanvas dan kotak pesan agen yang berbaris banyak. Komponen editor banyak baris milik UI standar tidak menggambar kursor dan tidak mendukung IME di v0.0.25.
- Di kanvas, teks digambar oleh Renderer pada posisi akhirnya selama diketik (TXT-20). UI hanya menggambar kursor, seleksi dan garis komposisi.
- UI menerima input teks dan komposisi dari host, lalu melaporkan kotak kursor supaya jendela kandidat IME tepat.

## Codec gambar

`pkg/image` milik Blood murni dan mencakup PNG, JPEG, GIF, dan WebP (dekode lossy dan lossless, encode lossless). Golden membandingkan piksel hasil dekode, bukan byte, jadi codec boleh diganti. Yang diuji TV-12:

- Ukuran GIF: Go memakai ukuran frame pertama, `pkg/image` memakai ukuran layar logis.
- Batas piksel: Go 100 juta, batas keras `pkg/image` 67 juta.
- Dekode JPEG dalam toleransi 3 level pada 5% piksel.
- Encode JPEG tanpa pengurangan warna pada kualitas 90 ke atas.
- Berkas rusak dan bom dekompresi berakhir sebagai error.

## Ekspor

```mermaid
flowchart LR
    Q["Permintaan: node, format, opsi"] --> SN["Snapshot pada revisi R"]
    SN --> PL["Rencana: berkas dan aset yang ditunggu"]
    PL --> WT["Tunggu aset, shader, script node<br/>paling lama 12 detik"]
    WT --> RN["Gambar atau tulis per berkas"]
    RN --> CM["Tulis atomik per berkas"]
    CM --> RP["Laporan: berhasil, gagal, kehilangan"]
```

- Pekerjaan memegang snapshot sendiri. Edit sesudahnya tidak mengubah hasil dan tidak tertahan (EXP-11).
- Setiap berkas berdiri sendiri. Kegagalan berkas ketiga tidak menghapus dua yang jadi (EXP-13).
- **PDF:** penulis di-port, karena `pkg/pdf` sebagai penulis hanya memecah dan menggabung halaman. Vektor dan teks dari scene, font subset dari `type`, grup berfilter diraster dengan rasterizer yang sama. Peringatan izin font ditambahkan (TXT-18).
- **HTML dan SVG** dibandingkan teks demi teks dengan golden.
- **Skala** menjepit kedua sisi dengan rasio yang sama (EXP-3).

## Acuan yang belum ada

Ditemukan saat membaca tes Go. Tanpa acuan ini, "sama dengan Go" tidak dapat dinilai.

| Celah | Keadaan di Go | Yang direkam sebelum epic |
|---|---|---|
| **Teks** | `testdata/text-cases.json` tidak dibaca tes mana pun. Skenario kanvas `text` bertanda `live` dan dilewati | Glyph, cluster, posisi, baris dan piksel dengan font yang dipatok: E04 |
| **Piksel shader** | Golden gambar tidak dibaca tes | Gambar dari adapter Windows nyata: E05 |
| **Jalur render editor** | Kanvas yang dilihat pengguna memakai jalur lain dari yang diuji golden | Frame dari aplikasi Go untuk korpus: E01 |
| **Piksel PDF** | Tes memeriksa struktur, halaman, gambar dan subset font, tetapi tidak pernah piksel | PDF Go yang diraster pembaca independen: E12 |

Cara merekam dan menyimpannya ada di [mutu dan validasi](quality-and-validation.md#menjaga-acuan-setelah-go-dihapus).
