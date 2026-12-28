---
title: "Native Blood: parity matrix dan inventaris kemampuan"
parent_doc: prd-native-blood.md
status: final
created: "2026-12-28"
updated: "2026-12-28"
---

# Native Blood: parity matrix dan inventaris kemampuan

Lampiran [PRD Native Blood](prd-native-blood.md). Dokumen ini mencatat apa yang dilakukan aplikasi Go hari ini, apa yang harus dilakukan versi Blood, dan bagaimana kesetaraannya dibuktikan.

**Status semua baris: belum terbukti.** Belum ada kode Blood. Sebuah baris baru boleh berstatus terbukti setelah hasil tesnya, commit dan OS-nya dicatat (aturan bukti parity, INV-14).

## Table of Contents

- [Cara membaca](#cara-membaca)
- [Empat belas jenis parity](#empat-belas-jenis-parity)
- [Parity matrix](#parity-matrix)
- [Perbedaan yang disengaja](#perbedaan-yang-disengaja)
- [Diminta tetapi belum ada di aplikasi Go](#diminta-tetapi-belum-ada-di-aplikasi-go)
- [Kemampuan Go di luar daftar permintaan](#kemampuan-go-di-luar-daftar-permintaan)
- [Requirement parity tanpa baris sendiri](#requirement-parity-tanpa-baris-sendiri)
- [Kontrak tool MCP](#kontrak-tool-mcp)
- [Daftar pintasan](#daftar-pintasan)

## Cara membaca

- Bukti kode menunjuk commit `b9f0fcd`. Jalur tanpa awalan `app/` berada di `core-go/`. **R§n** menunjuk bagian laporan riset yang disimpan di luar repository.
- **Diferensial** berarti masukan yang sama dijalankan di aplikasi Go dan Blood lalu hasilnya dibandingkan.
- Kode requirement merujuk ke [katalog requirement](requirements.md). `TV-n` merujuk ke [validasi teknis](validation-and-cutover.md#validasi-teknis).
- **Golden** adalah hasil acuan di `core-go/testdata`. Sebagian dibuat oleh core sebelum versi Go, dan toleransinya mencatat selisih Go terhadapnya. Bila Go dan golden berbeda, golden dengan toleransinya yang berlaku; perbedaan di luar itu diputuskan maintainer.
- Kode dan tes dibaca, tidak dijalankan. Perilaku nyata di Windows, macOS dan Linux belum diperiksa untuk PRD ini.

## Empat belas jenis parity

| Jenis | Yang dibandingkan | Alat bukti |
|---|---|---|
| Functional | Setiap kemampuan kelas P tersedia | Parity matrix lengkap |
| Visual | Piksel kanvas dan ekspor | Golden raster, kanvas dan ekspor dengan toleransi per kasus |
| Semantic | Struktur dokumen, relasi komponen, variabel | Perbandingan dokumen setelah buka, edit, simpan |
| Performance | Rasio waktu dan memori terhadap Go | Harness TV-16 di PC acuan |
| Data compatibility | `.nala` 2.19, `.pen`, pengaturan, chat | Korpus dokumen dan salinan folder data |
| Behavioral | Undo, drag, konkurensi, streaming | 25 replay dan tes konkurensi |
| API | Perintah engine yang dipakai CLI dan UI | Diferensial per perintah |
| MCP | Nama, argumen, tipe, status dan kode error | Golden skema dan percakapan klien |
| Script | Semantik bahasa, host functions, laporan | Golden `exec` dan korpus skrip lama |
| UX interaction | Gestur, pintasan, seleksi | Tes UI headless dan daftar periksa manual |
| Security | Batas jaringan, izin, rahasia | Tes serangan dan audit paket |
| Platform | Fitur yang sama di tiap OS | Matriks uji per OS |
| Error handling | Pesan dan state setelah gagal | Golden kasus gagal |
| Recovery | Rollback, gagal simpan, pulih sesi | Injeksi kegagalan |

## Parity matrix

### Dokumen dan penyimpanan

| ID | Kemampuan | Perilaku Go sekarang | Yang diharapkan di Blood | Kriteria terima | Verifikasi | Batasan diketahui | Bergantung pada | Bukti |
|---|---|---|---|---|---|---|---|---|
| PAR-1 | Buka `.nala` 2.19 dan `.pen` | Satu codec JSON untuk keduanya; migrasi 2.6 ke 2.19 | Dibaca lewat adapter ke model native (DOC-1 sampai DOC-4, FMT-5, NLA-4) | Seluruh fixture terbuka dengan node, kotak dan ID yang sama | Golden, diferensial | Versi di bawah 2.6 tidak didukung | TV-18 | `doc/doc.go (Load)`, `resolve/migrate.go (Migrate)` |
| PAR-2 | Properti dan tipe asing | Properti asing dan tipe node asing bertahan | Sama (DOC-8, DOC-9) | Buka, edit, undo, simpan tanpa kehilangan field | Golden baru | Go tidak punya tes khusus | TV-18 | `doc/doc.go (mergeInto, validateNode)` |
| PAR-3 | Simpan | Temp lalu rename; urutan kunci dan ejaan angka terjaga | Sama untuk format lama (FMT-6, FMT-27, NLA-18) | Byte sama untuk fixture yang identik di Go | Golden | Go tidak memanggil fsync | TV-10, TV-18 | `doc/doc.go (Save)`, `jsonv/codec.go (MarshalPretty)` |
| PAR-4 | Save As dan aset | Menulis ulang rujukan relatif termasuk di riwayat; menyalin hanya gambar dari folder data aplikasi | Sama (MIG-11, MIG-12) | Undo setelah Save As tetap menunjuk aset yang benar | Golden | URL gambar di uniform shader tidak ditulis ulang di Go | – | `doc/relocate.go (Relocate)`, `engine/files.go (relocateHistory)` |
| PAR-5 | ID | Perbaikan deterministik lima karakter; ID input diabaikan | Sama (DOC-3 sampai DOC-5) | ID hasil sama dengan golden `ids.json` | Golden | – | – | `doc/doc.go (EnsureIDs, assignIDs)` |
| PAR-6 | Status kotor dan bersih | Undo ke simpanan terakhir menjadi bersih | Sama (DOC-11, DOC-12) | Tes riwayat lulus | Golden | – | – | `engine/history.go (cleanIfSaved)` |
| PAR-7 | Home, templat, terbaru | Empat templat; delapan dokumen terbaru di Home | Sama (UIX-1 sampai UIX-3, UIX-5, UIX-34) | Alur mulai, buka, simpan, buka ulang lulus | UI headless, jendela nyata | Save As hanya memilih folder dan selalu menulis `.nala` baru | TV-1 | `app/home.go (homeTemplates, RefreshHomeRecents)` |

### Edit, layout dan komponen

| ID | Kemampuan | Perilaku Go sekarang | Yang diharapkan di Blood | Kriteria terima | Verifikasi | Batasan diketahui | Bergantung pada | Bukti |
|---|---|---|---|---|---|---|---|---|
| PAR-8 | Undo, redo, coalesce | 100 patch balik; gabung menurut kunci, putus saat simpan | Sama (EDT-1 sampai EDT-4) | Replay riwayat lulus | Golden, replay | Riwayat tidak disimpan ke disk | – | `history/history.go (Diff)`, `engine/history.go (EditCoalesced)` |
| PAR-9 | Drag dan edit agen bersamaan | Drag satu langkah; commit agen digabung tiga arah | Sama (EDT-5, EDT-6) | Kedua perubahan ada dan dapat di-undo terpisah | Golden, model checking | Undo diabaikan selama drag | TV-17 | `engine/history.go (merge3, EndDrag)` |
| PAR-10 | Edit pengguna saat skrip berjalan | Edit menunggu; Stop membatalkan skrip lebih dulu | Sama (EDT-8) | Edit pengguna tidak hilang di setiap urutan | Golden, model checking | – | TV-17 | `engine/execute.go (CallTool)`, `engine/execute_test.go (TestARunningScriptLeavesTheEngineFreeAndStopsWithTheAgent)` |
| PAR-11 | Seleksi dan hit test | Klik memilih anak langsung frame teratas; area kosong artboard memulai marquee; bentuk tergambar | Sama (EDT-10 sampai EDT-13, EDT-38 sampai EDT-40) | Objek terpilih sama untuk titik yang sama | Diferensial | – | – | `render/hit.go (HitChain)`, `app/canvas.go (pickHitTarget)` |
| PAR-12 | Transformasi dan snapping | Move dengan snap 5 px, resize, rotate, radius, ukur jarak | Sama (EDT-14 sampai EDT-21, EDT-41, EDT-42) | Koordinat akhir sama untuk gestur rekaman | Diferensial | Resize tidak menempel ke target; rotasi hanya satu objek; Esc tidak membatalkan gestur | – | `app/canvas.go (updateMoveGesture, updateResizeGesture)`, `app/geometry.go (Snap)` |
| PAR-13 | Struktur | Group, wrap, unwrap, reparent, reorder, align | Sama (EDT-22, EDT-24 sampai EDT-27) | Posisi tergambar bergeser paling banyak 0,05 unit | Golden | Kegagalan di Go sering diam | – | `editor/structure.go (Reparent, Wrap)`, `editor/align.go (Align)` |
| PAR-14 | Pen tool | Buat, lanjut, sisip, hapus dan ubah titik; snap | Sama (EDT-30, EDT-31) | Geometri path sama untuk gestur rekaman | Golden | Tidak bisa mengedit path di dalam instance | – | `app/pen.go (PenSplit, SnapPenPoints)`, `editor/path.go (PathEdit)` |
| PAR-15 | Auto layout | Fit, fill, gap, padding, absolut; satu sumbu | Sama (LAY-1 sampai LAY-9, LAY-14) | Kotak dalam toleransi `1e-6` relatif | Golden | Tanpa wrap, grid dan constraint | TV-6 untuk teks | `layout/layout.go (Layout)`, `parity_test.go (sameBoxes)` |
| PAR-16 | Komponen dan override | Instance, rantai rujukan, override bersarang, slot | Sama (CMP-1 sampai CMP-5, CMP-18) | Fixture komponen dan rujukan melingkar lulus | Golden | Tanpa detach instance, varian dan reset override; tombol "Detach component" di Go hanya menghapus status komponen dari definisi | – | `resolve/resolve.go (expand, applyOverride)` |
| PAR-17 | Variabel, tema, library | Empat tipe; tema per subtree; library satu tingkat | Sama (CMP-8 sampai CMP-11) | Nilai resolusi sama untuk fixture variabel | Golden | Tidak ada panel variabel; library gagal tanpa pesan | – | `resolve/resolve.go (VarValue)`, `engine/files.go (loadLibs)` |
| PAR-18 | Clipboard | Antar dokumen, `.pen`, HTML eksternal, SVG, teks | Sama (EDT-32 sampai EDT-34, FMT-14, FMT-16, FMT-21, FMT-26) | Hasil tempel sama dengan golden | Golden | Jalur eksternal membuang gambar, relasi komponen, mask dan jenis boolean; di atas 100.000 node atau 64 tingkat layer sisanya dipotong tanpa pesan | – | `editor/clipboard.go (Copy, decode)`, R§8.1 |

### Grafis, teks dan ekspor

| ID | Kemampuan | Perilaku Go sekarang | Yang diharapkan di Blood | Kriteria terima | Verifikasi | Batasan diketahui | Bergantung pada | Bukti |
|---|---|---|---|---|---|---|---|---|
| PAR-19 | Raster bentuk | Seluruh kanvas diraster di CPU | Piksel setara, cara menggambar bebas (GFX-1, GFX-2, GFX-7, GFX-11) | Seluruh scene raster dan render golden lulus toleransi | Golden | Enam scene mengizinkan ±1 | TV-4 | `skia/raster_parity_test.go`, `resvg/parity_test.go` |
| PAR-20 | Gradient, mesh dan efek | Tiga gradient, mesh bicubic, shadow, blur, background blur | Sama (GFX-3, GFX-4, GFX-9) | Golden efek lulus | Golden | Background blur hilang bila opacity node di bawah 1; ekspor hanya mengaburkan isi frame yang sama | TV-4 | `svg/paint.go (EffectsOf)`, `svg/gradient.go (MeshGradient)` |
| PAR-21 | Blend mode | 17 mode per paint | Sama (GFX-10) | Golden blend lulus | Golden | `linearBurn` dan `linearDodge` hanya pendekatan di Go | TV-4 | `svg/paint.go (BlendMode)` |
| PAR-22 | Shader | GLSL WebGL ke GPU; arsir merah saat gagal | Sama (GFX-15 sampai GFX-17) | Kasus shader lulus di adapter Windows nyata | Golden, uji Windows | Shader statis; kehilangan perangkat dapat menutup aplikasi Go, belum direproduksi | TV-5 | `shader/transpile.go (Transpile)`, `shader/gpu/device.go (start)` |
| PAR-23 | Frame tajam dan repaint | Frame tajam bila perkiraannya di bawah 30 ms, selain itu pratinjau berskala; area kotor; cache tampilan | Hasil setara (GFX-19 sampai GFX-22) | Repaint berbeda paling banyak 1 level dari render penuh | Golden, pengukuran | – | TV-16 | `render/renderer.go (Sync)`, `render/seam_test.go (TestRepaintMatchesFullRender)` |
| PAR-24 | Shaping dan bungkus baris | Shaping OpenType, bidi, fallback Noto, UAX #14 | Sama (TXT-6 sampai TXT-8, TXT-12) | Glyph, cluster, posisi dan batas baris sama per kasus | Golden | Lebar teks campuran arah dapat meleset di Go; skenario teks kanvas tidak dibandingkan | TV-6 | `text/shape.go (shape)`, `text/wrap.go (Wrap)` |
| PAR-25 | Font | Font sistem dan unduhan; sumbu bobot | Sama (TXT-1 sampai TXT-4) | Font terpilih sama untuk korpus dokumen | Diferensial | Tanpa woff; emoji monokrom | TV-7 | `text/fontdb.go (loadSystemFonts)`, `text/google.go (download)` |
| PAR-26 | Ikon dan gambar | Empat keluarga ikon; PNG, JPEG, GIF, WebP dan SVG termasuk yang terkompresi gzip | Sama (GFX-5, GFX-14) | Golden ikon dan gambar lulus | Golden | Ikon diunduh saat pertama dipakai | TV-12 | `svg/assets.go (iconURL, resolveImage)` |
| PAR-27 | Ekspor raster | PNG, JPEG, WebP lossless; skala 0,05–8 | Sama (EXP-1, EXP-2, EXP-4) | PNG dan WebP tepat; JPEG dalam batas per berkas | Golden | Dua sisi dijepit terpisah di Go (lihat EXP-3) | TV-12 | `export/export.go (EncodeTree)`, `export/parity_test.go (compareFiles)` |
| PAR-28 | Ekspor PDF | Vektor, teks dapat diseleksi, font subset, 1 px = 1 pt | Sama (EXP-5, EXP-6) | Halaman, teks, font dan piksel hasil raster lulus | Golden baru | Tes Go tidak memeriksa piksel PDF | TV-13 | `pdf/svg.go (Encode)`, `pdf/subset.go (subsetFont)` |
| PAR-29 | Ekspor SVG dan HTML | SVG dengan gambar tertanam; HTML+CSS | Sama (EXP-7, EXP-8) | Angka vektor dan struktur sama dengan golden | Golden | Keluaran Tailwind identik dengan CSS biasa | – | `svg/export.go (Export)`, `html/html.go (Document)` |
| PAR-30 | Ekspor saat aset belum siap | Menunggu 12 detik di luar kunci; berkas yang sudah jadi tetap ada saat gagal | Sama, ditambah daftar hasil (EXP-10, EXP-13) | Kasus gagal di berkas ketiga melaporkan dua yang jadi | Injeksi kegagalan | Pemanggil Go bisa hanya menampilkan error | – | `export/job.go (Run)`, `engine/toolout.go (Finish)` |

### Skrip, agen dan MCP

| ID | Kemampuan | Perilaku Go sekarang | Yang diharapkan di Blood | Kriteria terima | Verifikasi | Batasan diketahui | Bergantung pada | Bukti |
|---|---|---|---|---|---|---|---|---|
| PAR-31 | Semantik `execute` | Mode non-strict, global per agen, Promise, batas 30 s dan 64 MiB | Sama di VM Blood (SCR-2 sampai SCR-11) | Golden `exec` dan korpus skrip lama lulus | Golden | Pesan internal VM bisa berbeda | TV-3 | `script/sandbox.go`, `script/js_test.go (TestEvalIsSloppyGlobalCode)` |
| PAR-32 | Transaksi dan perbaikan | Rollback, satu langkah undo, `editId` | Sama (SCR-12 sampai SCR-15) | Tes transaksi lulus | Golden | – | TV-17 | `engine/execute.go (execute)`, `script/edits.go (ApplyEdits)` |
| PAR-33 | Pratinjau langsung | Pernyataan lengkap dijalankan pada klon; ID sama dengan hasil akhir | Sama (SCR-16, SCR-17) | Replay stream lulus | Golden | – | TV-17 | `engine/streams.go (StreamUpdate)` |
| PAR-34 | Script node | 2 s, 16 MiB, 1.000 node, delapan pekerja | Sama (SCR-20 sampai SCR-22) | Golden node lulus dengan toleransi `1e-9` relatif | Golden | Jalur skrip tidak dibatasi folder di Go | TV-3 | `script/node.go (runScript)` |
| PAR-35 | Backend dan streaming | Tiga backend, tiga format, SSE, Stop | Sama (AGT-1 sampai AGT-9, AGT-11, AGT-12, AGT-20), ditambah tunggu 429 (AGT-10) | Rekaman SSE menghasilkan event dan dokumen yang sama | Rekaman lokal | Tanpa coba ulang 429 di Go | TV-8 | `model/provider.go (FromConfig)`, `model/sse.go` |
| PAR-36 | Agen paralel dan anak | Sampai enam desainer, lima anak, container terpisah | Sama (AGT-13 sampai AGT-17) | Tes isolasi giliran lulus | Golden | UI hanya menawarkan 1–4 | TV-17 | `agent/spawn.go (SpawnChildren)`, `engine/turn_isolation.go (CheckEditTarget)` |
| PAR-37 | Konteks, skill, lampiran | Pemadatan bertahap, folder skill, sepuluh gambar | Sama (AGT-21 sampai AGT-26) | Prompt terkirim sama untuk rekaman | Diferensial | – | – | `agent/context.go (EnforceContextWindow)`, `agent/skills.go (SkillDirs)` |
| PAR-38 | Sesi dan izin | Sesi v1 atomik, simpan 20 hari, kartu izin | Sama (AGT-27, AGT-28, AGT-30 sampai AGT-32, AGT-34) | Sesi Go terbuka utuh di Blood | Korpus sesi | Penghapusan 20 hari terjadi tanpa pemberitahuan | – | `agent/chats.go (snapshotChat, listChats)`, `agent/permissions.go (AskPermission)` |
| PAR-39 | AI Pen dan Generate | Path progresif; foto placeholder | Sama (AGT-36, AGT-37) | Tidak ada langkah undo tambahan dan tidak ada gambar setengah jadi di riwayat | Golden | Bukan generasi gambar nyata | – | `agent/pen.go (penDraw)`, `engine/generate.go (generate)` |
| PAR-40 | MCP | 12 tool publik, batch, port 47700–47719 | Sama (MCP-1 sampai MCP-11, MCP-16, MCP-17, PLT-20) | Skema identik; percakapan rekaman klien sama | Golden skema, uji klien nyata | Paket MCP standar Blood menolak batch | – | `engine/tools.go (ToolSpecs)`, `agent/mcp.go (serveMCP)`, R§5.3 |
| PAR-41 | Referensi web dan anotasi | Pengambilan headless dengan blokir SSRF; jendela anotasi | Sama atau lebih ketat (BRW-1 sampai BRW-11) | Tes alamat terlarang dan batas lulus | Tes serangan, uji Windows | Jendela anotasi hanya memeriksa URL pertama; token tipografi kosong | TV-14 | `browser/ssrf.go (IsAllowedIP)`, `browser/annotate.go (OpenSession)` |
| PAR-42 | Audit dan TypeSafe | Tujuh aturan aksesibilitas, empat audit desain, skor delapan dimensi | Sama (DQA-1 sampai DQA-7) | Temuan sama untuk fixture audit | Golden | TypeSafe memakai layanan luar | TV-4 | `a11y/audit.go`, `agent/audit.go`, `typesafe/questions.go` |

### Desktop, platform dan tooling

| ID | Kemampuan | Perilaku Go sekarang | Yang diharapkan di Blood | Kriteria terima | Verifikasi | Batasan diketahui | Bergantung pada | Bukti |
|---|---|---|---|---|---|---|---|---|
| PAR-43 | Navigasi kanvas | Pan lima cara; zoom 0,02–64× | Sama (UIX-8, UIX-9) | Titik di bawah pointer tetap saat zoom | UI headless, Windows | – | TV-1 | `app/app_state.go (ZoomAt)`, `app/canvas.go (handleCanvasInput)` |
| PAR-44 | Layers dan Inspector | Pohon virtual; semua bagian Inspector | Sama (UIX-13 sampai UIX-16) | Setiap properti dapat dibaca dan diubah | UI headless | Gradient, mesh, gambar, shader dan efek diedit sebagai teks JSON | – | `app/layers.go (viewLayersTab)`, `app/inspector.go (viewInspector)` |
| PAR-45 | Slides dan presentasi | Thumbnail, presentasi memenuhi jendela, navigasi, PDF deck | Presentasi dan PDF sama (UIX-19, EXP-6); urutan tab disamakan (UIX-18) | Urutan tab dan presentasi identik | UI headless, Windows | Tab menghitung frame tersembunyi yang dilewati presentasi | TV-1 | `app/present.go (viewPresent)` |
| PAR-46 | Aksesibilitas | Semua kontrol bernama; fokus; reduced motion | Sama per OS (UIX-24 sampai UIX-28) | Audit tanpa kontrol tak bernama; pembaca layar nyata membaca kontrol inti | UI headless, uji nyata | UI standar Blood belum mendukung pembaca layar dan IME Wayland di Linux | TV-2, TV-19 | `app/ui_test.go (TestUIHomeTemplatesPresentLayersAndAccessibilityAudit)`, R§2 |
| PAR-47 | Jendela | Bingkai native, posisi dipulihkan, kursor Windows | Sama (UIX-6, UIX-7) | Uji pindah monitor beda DPI lulus | Uji Windows | – | TV-1 | `app/winbounds.go (EnsureWindowInWorkArea)` |
| PAR-48 | CLI dan tooling | Tujuh perintah CLI, `design-eval`, `shots` | Sama (PLT-4, PLT-5, PLT-7 sampai PLT-9, PLT-19 sampai PLT-21, DQA-8) | Argumen dan berkas keluaran sama | Diferensial | – | – | `cmd/cli/main.go (runWith)`, `app/cmd/design-eval/main.go` |
| PAR-49 | Paket | NSIS dan portable, DMG, tarball | Sama, tanpa sisa berkas lama (PLT-10 sampai PLT-14) | Pasang, naik versi, hapus di mesin bersih | Uji per OS | Daftar hapus uninstaller memakai nama tetap; skrip build Windows tidak menyetel tag yang membuang otomasi pengembang | TV-15 | `packaging/windows/installer.nsi`, `packaging/linux/install.sh` |

## Perbedaan yang disengaja

Baris ini **bukan** parity. Menyalin perilaku Go di sini akan melanggar kebijakan atau membahayakan data pengguna.

| Perilaku Go | Yang berubah di Blood | Requirement | Alasan |
|---|---|---|---|
| Menutup jendela atau keluar tidak menanyakan perubahan yang belum tersimpan | Selalu ditanyakan | UIX-4 | Kehilangan data. `app/main.go (main)` hanya memanggil `app.Close` |
| Tidak ada autosave dan crash recovery | Ada | MIG-8 sampai MIG-10 | Kehilangan data |
| Berkas versi lebih baru dibuka tanpa peringatan dan dicap 2.19 | Versi tidak pernah diturunkan | NLA-6 sampai NLA-8 | Forward compatibility. `resolve/migrate.go (Migrate)` |
| Kunci API tersimpan sebagai teks biasa di `settings.json` | Penyimpanan kredensial OS | SEC-2, SEC-3, MIG-3 | Security requirement |
| Klien model utama tidak membatasi redirect | Redirect lintas asal dihentikan | SEC-6 | Kunci bisa ikut terkirim. `model/sse.go (httpClient)` |
| Jendela anotasi browser hanya memeriksa URL pertama | Setiap navigasi diperiksa | BRW-8 | Batas jaringan |
| Script node dapat merujuk jalur mana pun | Dibatasi ke folder dokumen | SEC-10 | Isolasi skrip. Dokumen lama yang merujuk ke luar akan memerlukan izin |
| MCP server tidak memeriksa header `Host` | Diperiksa | MCP-12 | Batas lokal. Nama, argumen dan rute tidak berubah |
| Token tipografi selalu kosong | Diisi | MCP-14 | Deskripsi tool menjanjikannya. `browser/fetch.go (extractTypographyTokens)` |
| Library gagal dimuat, kegagalan edit dan event yang terlewat tidak terlihat | Dilaporkan | CMP-12, APP-7, APP-8 | Kesalahan harus terlihat |
| Dua sisi ekspor dijepit terpisah | Rasio terjaga | EXP-3 | Gambar bisa gepeng |
| Mengubah URL provider tetap memakai kunci tersimpan | Kunci diminta lagi | SEC-5 | Kunci lama bisa terkirim ke server lain. `engine/settings.go (SaveProvider)` |
| Pesan kesalahan dari engine hilang setelah 3,5 detik | Tetap sampai ditutup | UIX-22 | Kesalahan simpan bisa terlewat. `app/app_state.go (ApplyPollResult)` |
| Tab Slides menghitung frame tersembunyi, presentasi melewatinya | Daftar disamakan | UIX-18 | Urutan membingungkan |
| Esc tidak membatalkan pindah, ubah ukuran dan rotasi; presentasi hanya memenuhi jendela; Save As tanpa pilihan nama | Diperbaiki | EDT-35, UIX-35, UIX-36 | README sudah menjanjikan layar penuh |
| Batas laju provider langsung menjadi kesalahan | Menunggu lalu mencoba lagi | AGT-10 | Run panjang tidak terbuang |
| Run berhenti di giliran ke-80 tanpa pesan; variabel hilang tidak dilaporkan; `--offline` tetap mengunduh foto placeholder | Alasan ditampilkan; variabel dilaporkan; Generate ditolak | AGT-43, CMP-19, PLT-22 | Kesalahan harus terlihat |
| Tempel di atas 100.000 node atau 64 tingkat layer dipotong tanpa pesan | Jumlah yang hilang disebut | FMT-25 | INV-7 |
| Presentasi merender sambil memegang kunci engine | Render di luar kunci | Batas UI thread (INV-12) | Konvensi repository |

## Diminta tetapi belum ada di aplikasi Go

Item berikut tercantum dalam permintaan sebagai area migrasi, tetapi pencarian kode tidak menemukannya. PRD memperlakukannya sebagai **kemampuan baru**, sehingga tidak dihitung dalam parity.

| Item | Keadaan di Go | Kelas | Requirement |
|---|---|---|---|
| Multi-page | Satu daftar anak teratas; deck = frame teratas | B | DOC-15 sampai DOC-17, UIX-37 |
| Component variants | Tidak ada | Schema B, UI T | NLA-22, CMP-15 |
| Shared styles | Tidak ada | Schema B, UI T | NLA-23, CMP-16 |
| Constraints | Tidak ada; hanya auto layout dan absolut | T | LAY-12 |
| Mask sebagai node | Hanya di dalam gambar SVG impor | T | GFX-12 |
| Rich text dalam satu node | Satu gaya per node | B | DOC-18, TXT-19, UIX-38 |
| Distribute | Tidak ada; hanya align | T | EDT-23 |
| Recovery dokumen | Tidak ada | B | MIG-8 sampai MIG-10 |
| Embedded assets dalam satu berkas | Hanya data URI dan jalur relatif | B | NLA-9 sampai NLA-13 |
| Preview thumbnail dalam berkas | Tidak ada | B | NLA-15 |
| Kemajuan dan pembatalan ekspor | Hanya pesan mulai dan selesai | B | EXP-12 |
| Tiled rendering | Pita horizontal, bukan ubin | Diserahkan ke arsitektur | GFX-19 sampai GFX-22 mengatur hasilnya |
| Font licensing awareness | Tidak ada | B | TXT-18 |
| Cost tracking untuk API | Hanya meneruskan biaya dari CLI | T | AGT-29 |
| Pembaca `.fig` utuh | Tidak ada; hanya clipboard sebagian | T | FMT-8 sampai FMT-13 |

## Kemampuan Go di luar daftar permintaan

Ditemukan di kode dan mudah terlewat. Semuanya sudah masuk katalog.

- AI Pen yang menggambar SVG bertahap menjadi path (AGT-36).
- Let it cook: variasi layout atau style berturut-turut (AGT-17).
- Isolasi layar lama saat variabel didefinisikan ulang agen (AGT-16).
- Edit pengguna di tengah drag digabung tiga arah dengan edit agen (EDT-6).
- Node `note`, `prompt`, `context` dan `browser` (DOC-1), serta slot komponen (CMP-18).
- Anotasi shader untuk warna, rentang, gambar, SDF dan backdrop (GFX-15).
- Animasi masuk layer agen dan gambaran dokumen beresolusi rendah (GFX-24, GFX-20).
- Edit titik path dengan snap ke segmen, titik tengah dan sumbu (EDT-31).
- Pemasangan konfigurasi MCP untuk tiga klien (MCP-10).
- Enam gaya panduan dan delapan topik panduan yang tertanam di aplikasi (AGT-41).
- Mode kompatibilitas perekam layar (UIX-33).
- Pembuatan ikon merek dari CLI (PLT-4).

## Requirement parity tanpa baris sendiri

Dari 294 requirement kelas P, 217 tercakup di matriks di atas. 77 sisanya diuji langsung menurut kolom Bukti di [katalog](requirements.md) dan ikut dihitung dalam OKR-2.

| Area | Requirement |
|---|---|
| Application core | APP-1 sampai APP-6, APP-12 |
| Document engine | DOC-6, DOC-7, DOC-10, DOC-13, DOC-14, DOC-19 |
| Editor | EDT-7, EDT-28, EDT-29 |
| Layout | LAY-10, LAY-11 |
| Grafis | GFX-6, GFX-13, GFX-23 sampai GFX-25 |
| Teks | TXT-10, TXT-13 sampai TXT-16 |
| UX desktop | UIX-10 sampai UIX-12, UIX-21, UIX-29, UIX-30, UIX-33 |
| Skrip | SCR-1, SCR-18, SCR-19, SCR-23 sampai SCR-26 |
| Agen | AGT-18, AGT-35, AGT-41, AGT-42 |
| Ekspor | EXP-11, EXP-15, EXP-17 |
| Platform | PLT-1 sampai PLT-3, PLT-16, PLT-17 |
| Keamanan | SEC-4, SEC-8, SEC-17 |
| Mutu terukur | QLT-1 sampai QLT-4, QLT-6 sampai QLT-10, QLT-12, QLT-14 sampai QLT-16, QLT-19, QLT-20, QLT-23 sampai QLT-26, QLT-32 |

## Kontrak tool MCP

Diambil dari `engine/tools.go (ToolSpecs)`. Tanda `?` berarti opsional. Nilai tanpa keterangan bertipe string.

| Tool | Argumen |
|---|---|
| `get_editor_state` | tidak ada |
| `read_guide` | `topic?` |
| `get_style` | `name?` |
| `open_document` | `path` |
| `execute` | `input?`, `editId?`, `edits?` (daftar `find`, `replace`, `all?`) |
| `fetch_webpage` | `url`, `viewport?` (desktop, tablet, mobile), `dark_mode?` boolean, `timeout_ms?` integer |
| `get_reference_tokens` | `reference_id?`, `include_raw_css?` boolean |
| `get_reference_layout` | `reference_id?`, `section?`, `max_depth?` integer |
| `get_reference_screenshot` | `reference_id?`, `section_index?` integer, `region?` |
| `browser_open` | `url`, `mode?` (inspect, area, off) |
| `browser_annotate` | `mode?` (inspect, area, off), `selector?`, `note?` |
| `browser_capture_selection` | `annotation_id?`, `selector?`, `include_styles?` boolean |

Tool menurut konteks: `spawn_agents` (`config`: daftar `prompt` dan `containerNodes`) untuk agen utama paralel, dan `approve` (`tool_name?`, `input?` objek, `tool_use_id?`) untuk jalur agen. README masih menyebut lima tool; kode adalah acuan.

## Daftar pintasan

Diambil dari `app/app_state.go (HandleEditorShortcut, viewEditor)`. "Ctrl" berarti Ctrl di Windows dan Linux, Cmd di macOS.

| Kelompok | Pintasan |
|---|---|
| Umum | Ctrl+S simpan, Ctrl+Shift+S Save As, Ctrl+Enter presentasi, Ctrl+L lampirkan ke chat |
| Alat | V Move, F atau A Frame, R Rectangle, O Ellipse, T Text, P Pen, H Hand, Space tangan sementara |
| Edit | Ctrl+Z, Ctrl+Shift+Z atau Ctrl+Y, Ctrl+C, Ctrl+X, Ctrl+V, Ctrl+D, Ctrl+A, Delete atau Backspace |
| Struktur | Ctrl+G group, Ctrl+Alt+G frame, Ctrl+Shift+G atau Ctrl+Backspace ungroup, Shift+A tambah auto layout, Alt+Shift+A hapus auto layout |
| Urutan | Ctrl+] naik, Ctrl+[ turun, ] ke depan, [ ke belakang |
| Align dan flip | Alt+W, A, S, D, H, V; Shift+H, Shift+V |
| Tampilan | Ctrl+0, Shift+1 semua, Shift+2 seleksi, + dan - |
| Navigasi | Enter masuk ke anak, atau mulai mengedit text dan path; Shift+Enter ke induk; Esc keluar dari pen bertahap, kembali ke Move, lalu mengosongkan seleksi |
| Saat drag | Ctrl mematikan snap, Shift mengunci sumbu, Alt menduplikasi |
| Panah | 1 unit, Shift 10 unit; di auto layout mengurutkan, Alt ke ujung; pada pen tool menggeser titik terpilih |
| Layers | Panah, Home, End, Space, Enter; Ctrl+Space menambah atau melepas seleksi |
| Edit teks di kanvas | Enter atau Esc menyimpan, Shift+Enter baris baru |
| Transkrip | Panah, PgUp, PgDn, Home, End |
| Presentasi | Panah, Space, Enter, PgUp, PgDn, Backspace, Home, End, Esc, tombol mouse |
| Composer | Enter kirim, Shift+Enter baris baru, panah, Tab dan Esc di menu skill |
| Bidang angka | Atas dan bawah, Shift ×10, tarik label, Esc batal |
