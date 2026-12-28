---
title: "Native Blood: validasi teknis dan cutover"
parent_doc: prd-native-blood.md
status: final
created: "2026-12-28"
updated: "2026-12-28"
---

# Native Blood: validasi teknis dan cutover

Lampiran [PRD Native Blood](prd-native-blood.md). Dokumen ini memisahkan apa yang sudah diputuskan, apa yang diasumsikan, dan apa yang harus dibuktikan sebelum dipakai.

## Table of Contents

- [Enam jenis pernyataan](#enam-jenis-pernyataan)
- [Batasan engineering](#batasan-engineering)
- [Validasi teknis](#validasi-teknis)
- [Kandidat teknologi](#kandidat-teknologi)
- [Asumsi](#asumsi)
- [Dependensi](#dependensi)
- [Syarat cutover](#syarat-cutover)
- [Pemicu rollback](#pemicu-rollback)

## Enam jenis pernyataan

| Jenis | Tempatnya | Siapa yang mengubah |
|---|---|---|
| Product requirement | [Katalog requirement](requirements.md) dan [invariant](prd-native-blood.md#invariants) | Maintainer lewat PRD |
| Batasan engineering | [Batasan engineering](#batasan-engineering) | Kebijakan repository |
| Keputusan arsitektur | Belum ada; menjadi `AD-n` di dokumen Architect | Architect |
| Asumsi teknis | [Asumsi](#asumsi) | Diganti bukti saat tersedia |
| Validasi teknis | [Validasi teknis](#validasi-teknis) | Architect dan pelaksana epic |
| Pertanyaan terbuka | [Deferred decisions](prd-native-blood.md#deferred-decisions-and-risks) | Pemilik tiap baris |

## Batasan engineering

Batasan ini berasal dari `AGENTS.md` dan keputusan maintainer. PRD tidak mengubahnya.

- Kode aplikasi baru hanya di `blood/`. `app/` dan `core-go/` beku kecuali perbaikan kritis, dan hanya dihapus di PR cutover.
- Toolchain Blood `0.0.25` dipatok. Kenaikan versi lewat PR tersendiri.
- Memasang compiler memerlukan izin maintainer. `BLOOD_TOOLCHAIN_AUTO=1` dilarang.
- Rahasia tidak melewati `tls`, `tls.io`, `http.tls` atau `std.crypto` milik Blood.
- `allow_ffi: true` hanya untuk dependensi yang disebut dan dijustifikasi di PR.
- Setiap PR menyebut pemeriksaan Windows yang tidak dapat dijalankan.
- Perubahan ke `dev` hanya lewat PR.

## Validasi teknis

**Semua status: belum dijalankan.** Hasil riset menunjukkan ketersediaan kandidat, bukan kelayakannya untuk Nalarupa. Bila sebuah validasi gagal, tindakan di kolom terakhir berlaku dan pengecualian dicatat menurut NAT-13.

| ID | Pertanyaan | Lulus bila | Untuk | Bila gagal |
|---|---|---|---|---|
| TV-1 | **Aplikasi Windows.** Apakah 0.0.25 menghasilkan jendela native yang stabil di PC maintainer? | Build bersih MSVC; jendela, input, pindah monitor beda DPI dan tutup normal lulus 20 kali berturut-turut | E01 | Tahan E01; laporkan ke upstream |
| TV-2 | **Host UI.** Apakah host UI yang dipilih mendukung input teks, IME, clipboard, dialog dan pembaca layar Windows? | Setiap fungsi terbukti di Windows; jumlah kode C dan FFI tercatat | E01, E02, E03, E04 | Tulis bagian yang kurang lewat ABI OS |
| TV-3 | **VM JavaScript.** Apakah VM Blood dapat menjalankan skrip lama? | Golden `exec` dan node lulus, termasuk global implisit, Promise, batas waktu, heap, stack dan Stop saat host berjalan | E07 | Ubah VM di hulu atau fork; pengecualian VM non-Blood hanya sementara dan tercatat |
| TV-4 | **Rasterizer.** Apakah raster Blood memenuhi golden dengan kecepatan yang layak? | Seluruh scene raster dan render golden lulus toleransi; waktu dibanding Go tercatat | E01, E05 | Port algoritme lama ke Blood |
| TV-5 | **Shader dan GPU.** Apakah shader lama tampil benar lewat D3D12, Vulkan dan Metal? | Kasus shader lulus di adapter Windows nyata; jalur perangkat lunak berfungsi; perangkat hilang dapat dipulihkan | E05 | Batasi backend; catat dependensi GPU native sementara |
| TV-6 | **Shaping.** Apakah shaping Blood sama dengan acuan? | Glyph, cluster, posisi dan batas baris sama untuk seluruh kasus teks, termasuk aksara kompleks dan bidi | E04 | Perbaiki kandidat atau port |
| TV-7 | **Raster dan data font.** Apakah variable font, TTC dan CFF dibaca benar? | Golden glyph lulus untuk tiap jenis font, termasuk data untuk subset PDF | E04, E12 | Port pembaca font lama |
| TV-8 | **Transport rahasia.** Apakah TLS platform mendukung streaming dan Stop dari Blood? | SSE panjang, sertifikat salah ditolak, Stop di bawah 5 detik, callback terlambat aman, di tiap OS | E08, E09, E18 | Pilih library teraudit lain |
| TV-9 | **Penyimpanan rahasia.** Apakah kredensial OS dapat ditulis, dibaca dan dihapus? | Berhasil di tiap OS, termasuk keadaan terkunci dan layanan tidak ada | E18 | Simpan hanya di memori (SEC-3) |
| TV-10 | **Container `.nala`.** Apakah bentuk container tahan gangguan dan berkas besar? | Penghentian paksa di setiap titik tulis meninggalkan versi utuh; aset 500 MB dibuka dalam anggaran memori | E03, E14 | Ganti bentuk container sebelum schema dibekukan |
| TV-11 | **Pembaca `.fig`.** Berapa bagian berkas utuh yang terbaca benar? | Korpus berizin: halaman, gambar, instance berskala, varian, variabel, teks campuran; hasil per node | E15 | Batasi klaim dukungan; tetap laporkan kehilangan |
| TV-12 | **Codec gambar.** Apakah PNG, JPEG, WebP dan GIF dibaca dan ditulis benar? | Korpus gambar normal dan rusak lulus; piksel sama dengan golden | E01, E12 | Port codec yang kurang |
| TV-13 | **Penulis PDF.** Apakah PDF Blood memuat vektor, transparansi, font subset dan teks yang dapat diseleksi? | Dua pembaca PDF independen menampilkan hasil dalam toleransi dan mengekstrak teks yang benar | E12 | Port penulis PDF lama |
| TV-14 | **Kendali browser.** Apakah Blood dapat mengendalikan browser terpasang dan mematikan seluruh prosesnya? | Ambil halaman, anotasi dan penghentian lulus di Windows; tidak ada proses tersisa | E11 | Persempit fitur anotasi |
| TV-15 | **Pasang dan naik versi.** Apakah installer mengganti rilis 0.1.0, 0.2.0 dan versi Go? | Naik, turun dan hapus di mesin bersih tanpa sisa dan tanpa kehilangan data | E16 | Installer baru dengan langkah pembersihan |
| TV-16 | **Harness performa.** Berapa angka aplikasi Go di PC acuan? | p50, p95 dan p99 latensi, startup, buka, simpan, memori, memori GPU dan ekspor tercatat untuk Go pada dokumen acuan: 5.000 node campuran teks, gambar, efek dan komponen dari generator ber-seed di repository | E01, E02, E03, E05 | OKR-5 dan OKR-6 tetap berstatus usulan |
| TV-17 | **Konkurensi.** Apakah model tugas Blood menjaga urutan edit, skrip, Stop dan callback terlambat? | Eksplorasi urutan tidak menemukan edit hilang, kunci mati atau hasil dari giliran lama | E01, E02, E03, E07, E08 | Sederhanakan model konkurensi di arsitektur |
| TV-18 | **Kesetiaan JSON.** Apakah pembaca JSON Blood menjaga urutan kunci, kunci ganda dan ejaan angka? | Fixture dan korpus acak tersimpan sama seperti Go | E01, E03 | Tulis codec khusus |
| TV-19 | **Desktop Linux.** Apa yang tersedia untuk AT-SPI, IME, dialog dan clipboard di X11 dan Wayland? | Daftar dukungan nyata per fungsi, dengan rencana untuk yang kosong | E02, E16 | Putuskan lewat OQ-16 |
| TV-20 | **Impor terbuka.** Berapa bagian SVG, PDF dan HTML yang dapat menjadi node yang diedit? | Korpus per format dengan persentase editable dan laporan kehilangan | E15 | Impor sebagai gambar |

**Urutan yang disarankan:** TV-1, TV-2, TV-16 dan TV-18 lebih dulu, lalu TV-4 dan TV-3. Keenamnya menentukan apakah E01 dan pilihan Pure Blood layak diteruskan.

## Kandidat teknologi

Opsi untuk dievaluasi Architect. PRD ini tidak memilih satu pun. Rincian bukti dan batasnya ada di laporan riset.

| Bidang | Kandidat | Yang perlu dibuktikan lebih dulu | Riset |
|---|---|---|---|
| VM JavaScript | BloodJS; PsychoScript Blood | Mode non-strict, pembatalan host, versi compiler | R§11.2 |
| GPU | bgpu; API GPU OS langsung | FFI transitif, pemulihan perangkat, biaya transfer piksel | R§10.1 |
| Compiler shader | bnaga; paket shader resmi Blood | GLSL lama, Blood 0.0.25 | R§10.1 |
| Shaping | bloodbuzz; layanan teks OS | Kesetaraan glyph dan cluster | R§10.2 |
| Raster font | blood-font-raster | Variable font, CFF, dependensi transitif | R§10.2 |
| Container dan kompresi | ZIP dan Zstandard Blood; JSON berversi | Batas ukuran per entri, simpan ulang, pemulihan | R§7.3 |
| TLS dan kredensial | API platform; library teraudit di Linux | Streaming, Stop, callback terlambat | R§12 |
| MCP | Paket JSON-RPC Blood; adapter sendiri | Batch dan negosiasi versi lama; paket MCP standar menolak batch | R§5.3 |

## Asumsi

| ID | Asumsi | Dasar | Diganti bukti oleh |
|---|---|---|---|
| ASM-1 | Pengguna utama adalah perancang yang bekerja dengan agen | README, GLOSSARY; disetujui 28 Desember 2026, belum dari wawancara pengguna | Umpan balik pratinjau 1 |
| ASM-2 | PC Windows maintainer mewakili perangkat pengguna | Satu-satunya mesin Windows yang tersedia | Laporan pengguna pratinjau |
| ASM-3 | Kesetaraan dengan golden Go berarti kesetaraan bagi pengguna | Tes yang ada | Uji korpus dokumen nyata |
| ASM-4 | Dokumen nyata jarang melebihi 5.000 node | Ukuran yang dipakai tes Go; belum ada data pengguna | Statistik korpus maintainer |
| ASM-5 | Komponen Blood yang dibutuhkan dapat mencapai kecepatan Go | Belum ada bukti | TV-3, TV-4, TV-16 |
| ASM-6 | Folder data rilis 0.2.0 dan aplikasi Go memakai lokasi serta bentuk yang serupa | README kedua versi menyebut folder dan `settings.json` yang sama | TV-15 |
| ASM-7 | Korpus `.fig` berizin dapat dibuat atau diperoleh | Belum ada | TV-11 |
| ASM-9 | Tujuh journey mewakili pekerjaan utama pengguna | Permintaan maintainer, README dan perilaku kode; disetujui 28 Desember 2026, belum dari wawancara pengguna | Umpan balik pratinjau |
| ASM-10 | Delapan belas epic dapat dikerjakan dan dicoba terpisah | Usulan PM; disetujui 28 Desember 2026 | Epic Inception tiap epic |
| ASM-8 | Klien MCP yang ada tetap memakai jalur `initialize` | Kontrak server Go | E10, uji klien nyata |

## Dependensi

| ID | Dependensi | Jenis | Boleh ada di rilis | Catatan |
|---|---|---|---|---|
| DEP-1 | Compiler dan library standar Blood 0.0.25 | Toolchain | Ya | Pre-1.0 |
| DEP-2 | Runtime C dan API OS | Batas OS | Ya | Di Windows, runtime Blood sendiri memanggil OS |
| DEP-3 | Driver dan API GPU | Batas perangkat | Ya | – |
| DEP-4 | TLS dan penyimpanan kredensial platform | Batas keamanan | Ya | Wajib untuk rahasia |
| DEP-5 | Host jendela C atau Objective-C dari UI standar | Kode asing | Ya, menurut OQ-2 | Dicatat sebagai komponen asing dan ditinjau tiap rilis |
| DEP-6 | Pustaka GPU native | Kode asing | Hanya dengan pengecualian | UI Linux standar memakainya |
| DEP-7 | Claude Code CLI | Proses eksternal pilihan | Tidak dibundel | Dipasang pengguna |
| DEP-8 | Browser berbasis Chromium | Proses eksternal pilihan | Tidak dibundel | Dipasang pengguna |
| DEP-9 | Provider model dan TypeSafe | Layanan pilihan | Tidak dibundel | Aplikasi tetap berguna tanpa keduanya |
| DEP-10 | Sumber font dan ikon terbuka | Layanan | Tidak dibundel | Cache lokal; perlu mode offline |
| DEP-11 | Aplikasi Go | Acuan uji | Tidak | Dibutuhkan sampai cutover |
| DEP-12 | PC Windows maintainer, Mac dan mesin Linux | Uji nyata | – | Uji Windows dijadwalkan maintainer |
| DEP-14 | Mesin build dan uji otomatis | Tooling | – | Repository belum memiliki CI. "Kandidat rilis" dan fuzzing membutuhkannya; pemiliknya E01 |
| DEP-13 | Sertifikat penandatanganan macOS dan Windows | Distribusi | – | macOS menurut `docs/release-signing.md` |

## Syarat cutover

PR cutover hanya dibuka bila semua baris terpenuhi dan buktinya tertaut di PR.

| ID | Syarat | Bukti |
|---|---|---|
| CUT-1 | Setiap requirement kelas P yang berlaku di Windows lulus uji di sana atau memiliki pengecualian tertulis, paling banyak lima | Laporan parity |
| CUT-2 | OKR-1 sampai OKR-8 berada di band Passable atau lebih baik | Laporan kandidat rilis |
| CUT-3 | Setiap requirement kelas B lulus uji di Windows atau memiliki pengecualian tertulis | Laporan traceability |
| CUT-4 | Semua invariant lulus | Laporan rilis |
| CUT-5 | TV-1 sampai TV-10, serta TV-12 sampai TV-19, lulus atau memiliki pengecualian menurut NAT-13 | Catatan keputusan |
| CUT-6 | Build rilis selesai di mesin bersih tanpa Go, dan paketnya tidak memuat Go | Log build, inventaris |
| CUT-7 | Pasang, naik versi dari 0.1.0, 0.2.0 dan versi Go, turun ke versi rollback dan hapus lulus di Windows | Catatan uji di PC maintainer |
| CUT-8 | Migrasi data dan kembali ke versi lama lulus tanpa kehilangan | Catatan uji |
| CUT-9 | Ketiga klien MCP menyelesaikan skenario acuan | Rekaman |
| CUT-10 | Pemeriksaan keamanan: rahasia, impor, browser, skrip dan FFI tanpa temuan tinggi terbuka | Laporan tinjauan |
| CUT-11 | Uji pembaca layar, keyboard dan IME lulus di Windows; keadaan macOS dan Linux tertulis | Catatan uji |
| CUT-12 | CLI, `design-eval`, tool screenshot dan README berjalan tanpa pohon Go | Log |
| CUT-13 | Rilis stabil aplikasi Go tersedia untuk diunduh sebagai versi rollback (OQ-18) | Tautan rilis |
| CUT-14 | Maintainer menyetujui cutover | Persetujuan di PR |

## Pemicu rollback

Setelah cutover, rilis ditarik dan rilis stabil aplikasi Go (OQ-18) ditawarkan kembali bila salah satu terjadi:

- Satu kasus kehilangan data dokumen yang dapat diulang (INV-7, OKR-1).
- Satu kebocoran rahasia ke dokumen, log atau jaringan (INV-10, INV-11).
- Aplikasi tidak dapat dibuka di konfigurasi Windows yang didukung dan tidak ada perbaikan dalam satu rilis berikutnya.
