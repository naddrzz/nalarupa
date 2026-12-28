---
title: "Native Blood: traceability arsitektur"
parent_doc: arch-spine-native-blood.md
status: final
created: "2026-12-28"
updated: "2026-12-28"
---

# Native Blood: traceability arsitektur

Pendamping [Architecture Spine](arch-spine-native-blood.md). Memetakan setiap requirement, kemampuan, invariant, OKR dan validasi PRD ke keputusan arsitektur, lalu mencatat celah dan konflik yang ditemukan.

## Table of Contents

- [Hasil pemeriksaan](#hasil-pemeriksaan)
- [Requirement ke keputusan](#requirement-ke-keputusan)
- [Kemampuan ke keputusan](#kemampuan-ke-keputusan)
- [Invariant ke keputusan](#invariant-ke-keputusan)
- [OKR ke keputusan](#okr-ke-keputusan)
- [Validasi ke keputusan](#validasi-ke-keputusan)
- [Syarat cutover ke arsitektur](#syarat-cutover-ke-arsitektur)
- [Yang dapat menahan implementasi](#yang-dapat-menahan-implementasi)
- [Konflik dan celah](#konflik-dan-celah)
- [Risiko arsitektur](#risiko-arsitektur)
- [Asumsi arsitektur](#asumsi-arsitektur)
- [Letak 39 bagian yang diminta](#letak-39-bagian-yang-diminta)

## Hasil pemeriksaan

| Yang diperiksa | Hasil |
|---|---|
| Requirement terpetakan | 471 dari 471: 403 diatur di arsitektur, 68 diserahkan ke satu epic pemilik |
| Kemampuan | 38 dari 38 |
| Invariant dengan mekanisme penegak | 19 dari 19 |
| OKR dengan titik ukur | 9 dari 9 |
| Validasi teknis dengan urutan dan kriteria | 20 dari 20 |
| Epic dengan modul dan AD | 18 dari 18 |
| Requirement yatim | Tidak ada. Setiap requirement punya aturan atau epic pemilik dengan kerangka AD |
| Dependensi melingkar antar package | Tidak ada dalam rancangan |
| Dependensi melingkar antar epic | Tidak ada, tetapi enam komponen dibutuhkan lebih awal dari epic pemiliknya; lihat [KNF-15](#konflik-dan-celah) |
| Requirement yang secara teknis belum dapat dipastikan | Yang bergantung pada TV; tidak ada yang terbukti mustahil |

"Terpetakan" berarti ada keputusan atau aturan yang mengaturnya. Itu bukan bukti bahwa requirement sudah terpenuhi.

## Requirement ke keputusan

Dua kelompok, dan keduanya bersama-sama memuat semua 471 requirement tepat satu kali.

### Diatur di arsitektur

Bagian yang ditautkan memuat aturan lintas epic untuk requirement itu.

| Requirement | AD | Bagian | Catatan |
|---|---|---|---|
| NAT-1, NAT-7 | AD-3 | [Lapisan](arch-spine-native-blood.md#lapisan-dan-arah-dependensi) |  |
| NAT-2, NAT-3, NAT-14 | AD-30, AD-34 | [Build](security-and-platform.md#build-dan-rilis) |  |
| NAT-4 | AD-29 | [UI](security-and-platform.md#arsitektur-ui) |  |
| NAT-5, NAT-6, NAT-13 | AD-30 | [Inventaris](security-and-platform.md#inventaris-komponen-asing) |  |
| NAT-8 | AD-22 | [Memilih VM](script-agent-mcp.md#memilih-vm) | TV-3 |
| NAT-9 | AD-18 | [CPU atau GPU](graphics-and-type.md#cpu-gpu-atau-campuran) | TV-4 |
| NAT-10 | AD-21 | [Tipografi](graphics-and-type.md#tipografi) | TV-6 |
| NAT-11 | AD-20 | [Shader](graphics-and-type.md#shader-dan-gpu) | TV-5, OQ-25 |
| NAT-12 | AD-17 | [Codec](graphics-and-type.md#codec-gambar), [Ekspor](graphics-and-type.md#ekspor) | TV-12, TV-13 |
| APP-1, APP-7 | AD-5, AD-28 | [Pesan](runtime-and-editor.md#pesan-dan-antrean) |  |
| APP-2, APP-14 | AD-11 | [Pembatalan](runtime-and-editor.md#pembatalan-dan-callback-terlambat) |  |
| APP-3 | AD-10 | [Identitas](runtime-and-editor.md#identitas-dan-generasi) |  |
| APP-4 | AD-11 | [Penutupan](runtime-and-editor.md#penutupan-aplikasi) |  |
| APP-5, APP-6 | AD-14 | [Tulis atomik](document-and-format.md#tulis-atomik-dan-pemulihan) |  |
| APP-8 | AD-33 | [Conventions](arch-spine-native-blood.md#consistency-conventions) |  |
| APP-9, APP-10 | AD-33 | [Observability](quality-and-validation.md#observability) |  |
| APP-11 | AD-19 | [Cache](graphics-and-type.md#cache-dan-anggaran) | Angka akhir setelah TV-16 |
| APP-12 | AD-34 | [Lingkungan](arch-spine-native-blood.md#structural-seed-and-operations) |  |
| APP-13 | AD-1, AD-2 | [Protokol worker](runtime-and-editor.md#protokol-worker) | Penuh setelah E03; sisa risiko di OQ-21 |
| DOC-1 sampai DOC-10 | AD-4 | [Model](document-and-format.md#model-dokumen-native) |  |
| DOC-11, DOC-12 | AD-6 | [Pemilik state](document-and-format.md#pemilik-state) |  |
| DOC-13, DOC-14 | AD-15 | [Aset](document-and-format.md#aset) |  |
| DOC-15 sampai DOC-17 | AD-4, AD-8 | [Arti API lama](document-and-format.md#arti-api-lama) |  |
| DOC-18 | AD-9 | [Rich text](document-and-format.md#rich-text) |  |
| DOC-19 | AD-3, AD-5 | [Lapisan](arch-spine-native-blood.md#lapisan-dan-arah-dependensi) |  |
| DOC-20 | AD-14 | [Simpan](document-and-format.md#simpan-save-as-dan-ekspor) |  |
| NLA-1, NLA-3, NLA-9 sampai NLA-16, NLA-19, NLA-20 | AD-12 | [Container](document-and-format.md#container-nala) | Schema terbit di E14 |
| NLA-21 | AD-12 | [Container](document-and-format.md#container-nala) | Dua batas: KNF-27 |
| NLA-2, NLA-6 sampai NLA-8 | AD-13 | [Versi](document-and-format.md#versi) |  |
| NLA-4, NLA-25 | AD-16 | [Adapter](document-and-format.md#adapter-format) |  |
| NLA-17 | AD-16 | [Adapter](document-and-format.md#adapter-format) | Kelas T |
| NLA-5, NLA-26 | AD-14 | [Simpan](document-and-format.md#simpan-save-as-dan-ekspor) | Dialog: UX Designer |
| NLA-18 | AD-14 | [Tulis atomik](document-and-format.md#tulis-atomik-dan-pemulihan) |  |
| NLA-22 sampai NLA-24 | AD-4 | [Hubungan](document-and-format.md#hubungan) |  |
| FMT-1, FMT-2, FMT-5 sampai FMT-7, FMT-14, FMT-16, FMT-18, FMT-21, FMT-24 sampai FMT-27 | AD-16 | [Adapter](document-and-format.md#adapter-format) |  |
| FMT-3, FMT-4, FMT-8 sampai FMT-13, FMT-15, FMT-17, FMT-19, FMT-20, FMT-22 | AD-16 | [Adapter](document-and-format.md#adapter-format) | Kelas T, E15 |
| FMT-23 | AD-16, AD-25 | [MCP](script-agent-mcp.md#mcp-server) |  |
| EDT-1 sampai EDT-9, EDT-35 | AD-6, AD-7 | [Transaksi](runtime-and-editor.md#transaksi), [Undo](runtime-and-editor.md#undo-redo-dan-penyesuaian-riwayat) |  |
| EDT-13 | AD-17 | [Invalidasi](graphics-and-type.md#invalidasi) |  |
| EDT-32, EDT-34 | AD-16 | [Adapter](document-and-format.md#adapter-format) |  |
| EDT-36 | AD-4 | [Ditunda](arch-spine-native-blood.md#explicitly-deferred-decisions) | Kelas T |
| EDT-23, EDT-37, EDT-43 | AD-28 | [Ditunda](arch-spine-native-blood.md#explicitly-deferred-decisions) | Kelas T |
| LAY-1 sampai LAY-7, LAY-9, LAY-10, LAY-14 | AD-17, AD-31 | [Invalidasi](graphics-and-type.md#invalidasi) |  |
| LAY-8 | AD-21 | [Tipografi](graphics-and-type.md#tipografi) |  |
| LAY-12, LAY-13 | AD-4 | [Ditunda](arch-spine-native-blood.md#explicitly-deferred-decisions) | Kelas T |
| CMP-1, CMP-2, CMP-4, CMP-5, CMP-8 sampai CMP-12, CMP-18, CMP-19 | AD-4 | [Hubungan](document-and-format.md#hubungan) |  |
| CMP-13 sampai CMP-17 | AD-4, AD-28 | [Ditunda](arch-spine-native-blood.md#explicitly-deferred-decisions) | Kelas T, rancangan UX Designer |
| GFX-1 sampai GFX-7, GFX-9 sampai GFX-11, GFX-13, GFX-14 | AD-17, AD-18 | [Tahap](graphics-and-type.md#tahap-dan-kontrak), [Aturan piksel](graphics-and-type.md#aturan-piksel) |  |
| GFX-8, GFX-12 | AD-17 | [Ditunda](arch-spine-native-blood.md#explicitly-deferred-decisions) | Kelas T |
| GFX-15, GFX-16, GFX-18 | AD-20 | [Shader](graphics-and-type.md#shader-dan-gpu) |  |
| GFX-17 | AD-18, AD-20 | [Siklus GPU](graphics-and-type.md#siklus-sumber-daya-gpu) | KNF-18 |
| GFX-19 sampai GFX-23 | AD-19 | [Ubin](graphics-and-type.md#ubin-zoom-dan-presentasi) |  |
| GFX-25 | AD-17 | [Tahap](graphics-and-type.md#tahap-dan-kontrak) |  |
| TXT-1 sampai TXT-4, TXT-6 sampai TXT-8, TXT-10, TXT-12 sampai TXT-14, TXT-17, TXT-18, TXT-21 | AD-21 | [Tipografi](graphics-and-type.md#tipografi) | Acuan teks: KNF-13 |
| TXT-5, TXT-9, TXT-11 | AD-21 | [Tipografi](graphics-and-type.md#tipografi) | Kelas T |
| TXT-15, TXT-16, TXT-20 | AD-21, AD-29 | [Edit teks dan IME](graphics-and-type.md#edit-teks-dan-ime), [Sesi edit teks](runtime-and-editor.md#sesi-edit-teks) |  |
| TXT-19 | AD-9, AD-21 | [Rich text](document-and-format.md#rich-text) |  |
| UIX-4 | AD-11 | [Penutupan](runtime-and-editor.md#penutupan-aplikasi) |  |
| UIX-6, UIX-7, UIX-27, UIX-28, UIX-32 sampai UIX-36 | AD-29 | [Kesenjangan host](security-and-platform.md#kesenjangan-host-ui) |  |
| UIX-8, UIX-9 | AD-19 | [Ubin](graphics-and-type.md#ubin-zoom-dan-presentasi) | Pinch belum tersedia di host |
| UIX-11, UIX-12, UIX-25 | AD-28 | [UI](security-and-platform.md#arsitektur-ui) |  |
| UIX-18, UIX-19 | AD-8, AD-28 | [Batas UX](security-and-platform.md#batas-untuk-keputusan-ux) | OQ-19 |
| UIX-17, UIX-20, UIX-31 | AD-28 | [Ditunda](arch-spine-native-blood.md#explicitly-deferred-decisions) | Kelas T |
| UIX-24 | AD-28 | [Aksesibilitas](security-and-platform.md#aksesibilitas) |  |
| UIX-37, UIX-38 | AD-8, AD-9 | [Arti API lama](document-and-format.md#arti-api-lama) | Tampilan: UX Designer |
| SCR-1 | AD-8, AD-22 | [Kontrak skrip](script-agent-mcp.md#kontrak-skrip-yang-harus-sama) |  |
| SCR-2 sampai SCR-10, SCR-19, SCR-24 | AD-22 | [Port JsEngine](script-agent-mcp.md#port-jsengine) |  |
| SCR-11 | AD-7, AD-11 | [Lease](runtime-and-editor.md#skrip-lease-dan-pratinjau) |  |
| SCR-12 sampai SCR-17, SCR-25, SCR-26 | AD-7 | [Lease](runtime-and-editor.md#skrip-lease-dan-pratinjau) |  |
| SCR-18 | AD-22, AD-31 | [Port JsEngine](script-agent-mcp.md#port-jsengine) | KNF-17 |
| SCR-20 sampai SCR-22 | AD-2, AD-22 | [Script node](script-agent-mcp.md#script-node) |  |
| SCR-23 | AD-7 | [Batas dan isolasi](script-agent-mcp.md#batas-dan-isolasi) |  |
| AGT-1 sampai AGT-4, AGT-6 sampai AGT-11 | AD-23, AD-26 | [Provider](script-agent-mcp.md#provider-dan-cli) |  |
| AGT-12, AGT-13, AGT-20, AGT-43 | AD-11, AD-23 | [Mesin agen](script-agent-mcp.md#mesin-agen) |  |
| AGT-5, AGT-17, AGT-18, AGT-21 sampai AGT-23, AGT-27, AGT-28, AGT-33, AGT-42 | AD-23 | [Skill, lampiran, konteks](script-agent-mcp.md#skill-lampiran-konteks-dan-pemakaian) |  |
| AGT-14 sampai AGT-16 | AD-24 | [Agen paralel](script-agent-mcp.md#agen-paralel) |  |
| AGT-24, AGT-25, AGT-30 sampai AGT-32, AGT-41 | AD-23 | [Izin, sesi](script-agent-mcp.md#izin-sesi-dan-konteks) |  |
| AGT-19, AGT-29, AGT-38 | AD-23 | [Skill, lampiran, konteks](script-agent-mcp.md#skill-lampiran-konteks-dan-pemakaian) | Kelas T |
| AGT-36 | AD-6 | [Undo](runtime-and-editor.md#undo-redo-dan-penyesuaian-riwayat) |  |
| AGT-37 | AD-15, AD-26 | [Aset](document-and-format.md#aset), [Rahasia](security-and-platform.md#rahasia-dan-transport) |  |
| AGT-39, AGT-40 | AD-24 | [Pengembalian](script-agent-mcp.md#mengembalikan-satu-giliran) | KNF-28 |
| MCP-1 sampai MCP-9, MCP-11 sampai MCP-13, MCP-16, MCP-17 | AD-25 | [MCP](script-agent-mcp.md#mcp-server) |  |
| MCP-15 | AD-25 | [MCP](script-agent-mcp.md#mcp-server) | Kelas T |
| MCP-14 | AD-27 | [Browser](script-agent-mcp.md#browser) |  |
| BRW-1, BRW-3, BRW-7 sampai BRW-10 | AD-27 | [Browser](script-agent-mcp.md#browser) | TV-14 |
| DQA-1, DQA-3, DQA-4, DQA-6, DQA-8 | AD-23, AD-26 | [Penjaga mutu](script-agent-mcp.md#penjaga-mutu) |  |
| DQA-7 | AD-24 | [Pengembalian](script-agent-mcp.md#mengembalikan-satu-giliran) | KNF-21 |
| EXP-1, EXP-3 sampai EXP-8 | AD-17 | [Ekspor](graphics-and-type.md#ekspor) |  |
| EXP-9, EXP-16 | AD-17 | [Ekspor](graphics-and-type.md#ekspor) | Kelas T |
| EXP-10 sampai EXP-14 | AD-11, AD-14 | [Ekspor](graphics-and-type.md#ekspor) |  |
| EXP-15 | AD-7 | [Izin dan akses berkas](security-and-platform.md#izin-dan-akses-berkas) |  |
| EXP-18 | AD-32 | [Lapisan pengujian](quality-and-validation.md#lapisan-pengujian) |  |
| PLT-1 sampai PLT-3, PLT-7, PLT-8 | AD-29 | [Kesenjangan host](security-and-platform.md#kesenjangan-host-ui) |  |
| PLT-6 | AD-33 | [Pengukuran](quality-and-validation.md#arsitektur-pengukuran) |  |
| PLT-9 sampai PLT-14, PLT-17, PLT-23 | AD-34 | [Pasang dan naik versi](security-and-platform.md#pasang-naik-dan-turun-versi), [Build](security-and-platform.md#build-dan-rilis) |  |
| PLT-15, PLT-18 | AD-34 | [Build](security-and-platform.md#build-dan-rilis) | Kelas T |
| PLT-16 | AD-30 | [Inventaris](security-and-platform.md#inventaris-komponen-asing) |  |
| SEC-1 sampai SEC-3, SEC-5, SEC-6, SEC-17 | AD-26 | [Rahasia](security-and-platform.md#rahasia-dan-transport), [Provider](script-agent-mcp.md#provider-dan-cli) |  |
| SEC-7 | AD-33 | [Observability](quality-and-validation.md#observability) |  |
| SEC-8, SEC-9, SEC-19 | AD-2, AD-16 | [Masukan tak tepercaya](security-and-platform.md#masukan-tak-tepercaya) |  |
| SEC-10 | AD-15 | [Script node](script-agent-mcp.md#script-node) | OQ-14 |
| SEC-11, SEC-16 | AD-23 | [Izin, sesi](script-agent-mcp.md#izin-sesi-dan-konteks) |  |
| SEC-13 | AD-14 | [Izin dan akses berkas](security-and-platform.md#izin-dan-akses-berkas) | KNF-25 |
| SEC-14 | AD-30 | [Inventaris](security-and-platform.md#inventaris-komponen-asing) |  |
| SEC-15 | AD-34 | [Build](security-and-platform.md#build-dan-rilis) |  |
| SEC-18 | AD-26 | [Rahasia](security-and-platform.md#rahasia-dan-transport) | Pemindaian: tes kunci umpan |
| MIG-1, MIG-2, MIG-4 sampai MIG-7 | AD-34 | [Pasang dan naik versi](security-and-platform.md#pasang-naik-dan-turun-versi) | Rinciannya di Migration Plan |
| MIG-3 | AD-26 | [Rahasia](security-and-platform.md#rahasia-dan-transport) |  |
| MIG-8 sampai MIG-10, MIG-12 | AD-14 | [Tulis atomik](document-and-format.md#tulis-atomik-dan-pemulihan) |  |
| MIG-11 | AD-15 | [Aset](document-and-format.md#aset) |  |
| MIG-13 | AD-16 | [Adapter](document-and-format.md#adapter-format) | Kelas T |
| QLT-1, QLT-2, QLT-7, QLT-8, QLT-29, QLT-32 | AD-19 | [Ubin](graphics-and-type.md#ubin-zoom-dan-presentasi) | TV-16 |
| QLT-3 | AD-33, AD-34 | [Pengukuran](quality-and-validation.md#arsitektur-pengukuran) |  |
| QLT-4, QLT-10 sampai QLT-12, QLT-28 | AD-4, AD-5 | [Alternatif model](document-and-format.md#alternatif) |  |
| QLT-5, QLT-21, QLT-22 | AD-14 | [Tulis atomik](document-and-format.md#tulis-atomik-dan-pemulihan) | TV-10 |
| QLT-6 | AD-5, AD-28 | [Ekspor](graphics-and-type.md#ekspor) |  |
| QLT-9, QLT-17 | AD-21 | [Tipografi](graphics-and-type.md#tipografi) |  |
| QLT-13 | AD-20 | [Siklus GPU](graphics-and-type.md#siklus-sumber-daya-gpu), [Cache](graphics-and-type.md#cache-dan-anggaran) |  |
| QLT-14, QLT-19 | AD-6 | [Undo](runtime-and-editor.md#undo-redo-dan-penyesuaian-riwayat) |  |
| QLT-15, QLT-16, QLT-18 | AD-32 | [Acuan](quality-and-validation.md#menjaga-acuan-setelah-go-dihapus) | KNF-24 |
| QLT-20 | AD-11 | [Pembatalan](runtime-and-editor.md#pembatalan-dan-callback-terlambat) |  |
| QLT-23 | AD-26 | [Lapisan pengujian](quality-and-validation.md#lapisan-pengujian) |  |
| QLT-24 | AD-33 | [Observability](quality-and-validation.md#observability) |  |
| QLT-25 | AD-28 | [Aksesibilitas](security-and-platform.md#aksesibilitas) |  |
| QLT-26 | AD-31 | [Aturan piksel](graphics-and-type.md#aturan-piksel), [Lapisan pengujian](quality-and-validation.md#lapisan-pengujian) |  |
| QLT-27 | AD-3 | [Lapisan pengujian](quality-and-validation.md#lapisan-pengujian) |  |
| QLT-31 | AD-32 | [Status hasil](quality-and-validation.md#status-hasil) |  |

### Diserahkan ke epic pemiliknya

PRD sudah menetapkan perilakunya, dan hanya satu epic yang membangunnya. Arsitektur sengaja tidak menambah aturan khusus. Kolom terakhir menyebut kerangka yang tetap berlaku.

| Requirement | Epic | Kerangka |
|---|---|---|
| EDT-10 sampai EDT-12, EDT-14 sampai EDT-22, EDT-24 sampai EDT-31, EDT-38 sampai EDT-42 | E02 | Gestur berjalan di `editor` (AD-28), hasilnya transaksi (AD-6) |
| EDT-33 | E06 | Tempel adalah satu transaksi (AD-6) |
| CMP-3, CMP-6, CMP-7 | E06 | Override disimpan terstruktur (AD-4) |
| LAY-11 | E09 | Hasil layout (AD-17) |
| GFX-24 | E08 | Animasi milik Renderer (AD-19) |
| UIX-1 sampai UIX-3, UIX-5, UIX-22, UIX-23 | E03 | UI adalah proyeksi (AD-28) |
| UIX-10, UIX-13 sampai UIX-16, UIX-26, UIX-29, UIX-30 | E01, E02 | UI adalah proyeksi (AD-28) |
| UIX-21 | E08 | UI adalah proyeksi (AD-28) |
| AGT-26, AGT-34, AGT-35 | E08 | UI membaca log hub (AD-23) |
| MCP-10 | E10 | Tulis atomik (AD-14) |
| BRW-2, BRW-4 sampai BRW-6, BRW-11 | E11 | Satu pengendali browser (AD-27) |
| DQA-2, DQA-5 | E09 | Audit di luar Editor (AD-23); hanya gambar yang dikirim (AD-26) |
| EXP-2, EXP-17 | E12 | Pekerjaan ekspor (AD-17) |
| PLT-4, PLT-5, PLT-19 sampai PLT-22 | E07, E10, E12, E16 | CLI merangkai modul yang sama (AD-5, AD-34) |
| SEC-4, SEC-12 | E18 | Kunci hanya dikenal lewat namanya (AD-26) |
| QLT-30 | E16 | Diukur per rilis (AD-34) |

## Kemampuan ke keputusan

| CAP | AD utama | Modul |
|---|---|---|
| CAP-1 Desktop shell | AD-28, AD-29 | `app`, `platform.*` |
| CAP-2 Document engine | AD-4 sampai AD-6, AD-8, AD-9 | `doc` |
| CAP-3 Format `.nala` | AD-12, AD-13 | `formats.nala` |
| CAP-4 Kompatibilitas 2.19 dan `.pen` | AD-4, AD-13, AD-16 | `formats.legacy`, `formats.pen` |
| CAP-5 Keamanan pekerjaan | AD-14, AD-15 | `runtime` |
| CAP-6 Kanvas | AD-19 | `runtime`, `app` |
| CAP-7 Manipulasi langsung | AD-6, AD-28 | `editor` |
| CAP-8 Riwayat dan edit bersamaan | AD-5 sampai AD-7, AD-24 | `editor`, `runtime` |
| CAP-9 Vektor | AD-17, AD-28 | `editor`, `scene` |
| CAP-10 Layout | AD-21, AD-31 | `layout` |
| CAP-11 Komponen | AD-4 | `resolve`, `doc` |
| CAP-12 Variabel dan style | AD-4 | `resolve`, `doc` |
| CAP-13 Rendering | AD-17 sampai AD-19 | `scene`, `raster` |
| CAP-14 Shader dan GPU | AD-20 | `shade`, `platform.*` |
| CAP-15 Tipografi | AD-21 | `type` |
| CAP-16 Layers dan Inspector | AD-28 | `app` |
| CAP-17 Slide dan presentasi | AD-8, AD-19 | `app`, `export.pdf` |
| CAP-18 Eksekusi JavaScript | AD-7, AD-22 | `script` |
| CAP-19 Script node | AD-2, AD-22 | `script` |
| CAP-20 Orkestrasi agen | AD-11, AD-23, AD-24 | `agent` |
| CAP-21 Provider dan login | AD-23, AD-26 | `agent`, `platform.*` |
| CAP-22 Konteks dan skill | AD-23 | `agent` |
| CAP-23 Sesi dan izin | AD-10, AD-23 | `agent` |
| CAP-24 AI Pen dan isian | AD-6, AD-15, AD-23 | `agent`, `editor` |
| CAP-25 MCP server | AD-8, AD-25 | `mcp` |
| CAP-26 Referensi web | AD-11, AD-27 | `browser` |
| CAP-27 Audit dan TypeSafe | AD-23, AD-24, AD-26 | `quality` |
| CAP-28 Eval dan screenshot | AD-23, AD-32 | `tools` |
| CAP-29 Ekspor | AD-14, AD-17 | `export.*`, `codec` |
| CAP-30 Impor | AD-2, AD-16 | `formats.*` |
| CAP-31 Clipboard | AD-6, AD-16, AD-29 | `formats.clipboard`, `platform.*` |
| CAP-32 CLI | AD-5, AD-33, AD-34 | `cli` |
| CAP-33 Aksesibilitas dan IME | AD-21, AD-28, AD-29 | `app`, `platform.*` |
| CAP-34 Application core | AD-1, AD-5, AD-10, AD-11, AD-33 | `runtime` |
| CAP-35 Kredensial dan izin | AD-14, AD-26, AD-33 | `platform.*`, `runtime` |
| CAP-36 Paket | AD-29, AD-30, AD-34 | `tools`, paket |
| CAP-37 Migrasi dan rollback | AD-16, AD-34 | `runtime`, `formats.*` |
| CAP-38 Tata kelola native | AD-3, AD-18, AD-20 sampai AD-22, AD-30 | Semua |

## Invariant ke keputusan

| Invariant | AD | Mekanisme penegak | Terlihat dilanggar lewat |
|---|---|---|---|
| Tanpa Go (INV-1) | AD-30, AD-34 | Build di mesin tanpa Go; pencarian penanda Go di paket | Build rilis gagal |
| Logika produk Blood (INV-2) | AD-3, AD-18, AD-20 sampai AD-22, AD-30 | `ffi` hanya di `platform.*` | Pemeriksa dependensi |
| Komponen asing terbuka (INV-3) | AD-30 | Lima sumber inventaris | Build rilis gagal |
| Engine bebas format (INV-4) | AD-3, AD-4, AD-16 | `doc` tidak mencapai `formats.*` | Pemeriksa dependensi |
| Sumber terlindungi (INV-5) | AD-14, AD-15, AD-16 | Adapter tidak dapat menulis; satu modul simpan dengan sidik berkas | Tes hash sumber |
| Dokumen lama terbuka (INV-6) | AD-4, AD-9, AD-13 | Codec lossless | Korpus diferensial |
| Tidak ada kehilangan diam-diam (INV-7) | AD-9, AD-14, AD-16 | Tipe hasil adapter selalu memuat laporan | Injeksi kehilangan |
| Kontrak MCP (INV-8) | AD-8, AD-25 | Golden skema dan percakapan | Tes kontrak |
| Edit pengguna menang (INV-9) | AD-5 sampai AD-7, AD-10, AD-24 | Lease dan ledger | Model TV-17 |
| Dokumen tanpa rahasia (INV-10) | AD-4, AD-12, AD-26 | Tidak ada tempat rahasia di model; pemindaian hasil simpan | Tes kunci umpan |
| Transport teraudit (INV-11) | AD-26 | `tls`, `tls.io`, `http` dilarang dari graf rilis | Pemeriksa dependensi |
| UI thread bebas (INV-12) | AD-5, AD-19, AD-20, AD-28 | UI tidak pernah menunggu | Ukur jeda UI |
| Kontrol bernama (INV-13) | AD-28, AD-29 | Pembungkus wajib nama | Audit dan tes tandingan |
| Bukti parity (INV-14) | AD-31, AD-32 | Laporan dibuat dari catatan bukti | Baris tanpa bukti |
| Masukan tak tepercaya (INV-15) | AD-1, AD-2, AD-7, AD-16, AD-27 | `worker` dan objek batas | Fuzzing |
| Satu gerbang edit (INV-16) | AD-5, AD-6 | Hanya Editor memiliki dokumen | Aturan kepemilikan compiler |
| Acuan Go utuh (INV-17) | AD-32 | Pemeriksaan bahwa `app/` dan `core-go/` tidak berubah | CI |
| Repository publik bersih (INV-18) | AD-16, AD-32 | Pencarian istilah terlarang dan asal fixture | CI |
| Lantai cutover (INV-19) | AD-32, AD-33 | Laporan kandidat rilis menghitung band | Laporan rilis |

## OKR ke keputusan

| OKR | Titik ukur | Penanggung | Penilaian saat ini |
|---|---|---|---|
| OKR-1 | Korpus buka, simpan, buka | AD-4, AD-12 sampai AD-14 | Tercapai menurut rancangan bila TV-18 dan TV-10 lulus |
| OKR-2 | Laporan parity | AD-32 | Bergantung pada jumlah pengecualian di Windows |
| OKR-3 | Golden per kandidat | AD-17, AD-18, AD-21, AD-31 | Membutuhkan tabel toleransi Blood dan acuan baru |
| OKR-4 | `design-eval` | AD-22 sampai AD-24 | Tidak terhalang rancangan |
| OKR-5 | Input ke frame | AD-5, AD-18, AD-19 | **Belum pasti.** Biaya unggah ubin dan raster tidak diketahui |
| OKR-6 | Waktu buka, puncak memori | AD-1, AD-4, AD-6 | **Belum pasti.** Tanpa salinan per edit, tetapi dengan proses kedua |
| OKR-7 | Penghentian paksa | AD-14 | Rancangan menyasar Good. Belum diukur |
| OKR-8 | Inventaris | AD-3, AD-20, AD-22, AD-30 | Passable dapat dicapai. Good bergantung TV-3 sampai TV-6 |
| OKR-9 | Korpus `.fig` | AD-16 | Setelah cutover |

## Validasi ke keputusan

| TV | AD yang menunggu | Epic |
|---|---|---|
| TV-1 | AD-19, AD-29, AD-34 | E01 |
| TV-2 | AD-19, AD-28, AD-29 | E01 sampai E04 |
| TV-3 | AD-7, AD-22 | E07 |
| TV-4 | AD-17, AD-18, AD-31 | E01, E05 |
| TV-5 | AD-20 | E05 |
| TV-6 | AD-21 | E04 |
| TV-7 | AD-21 | E04, E12 |
| TV-8 | AD-11, AD-26 | E01, E04, E08, E09, E18 |
| TV-9 | AD-26 | E18 |
| TV-10 | AD-12, AD-14 | E03, E14 |
| TV-11 | AD-16 | E15 |
| TV-12 | AD-18 | E01, E12 |
| TV-13 | AD-17, AD-21 | E12 |
| TV-14 | AD-27 | E11 |
| TV-15 | AD-34 | E16 |
| TV-16 | AD-2, AD-18, AD-19, AD-34 | E01, E02, E03, E05 |
| TV-17 | AD-1, AD-2, AD-5 sampai AD-7, AD-10, AD-11, AD-24 | E01, E02, E03, E07, E08 |
| TV-18 | AD-4, AD-13 | E01, E03 |
| TV-19 | AD-29 | E02, E16 |
| TV-20 | AD-16 | E15 |

## Syarat cutover ke arsitektur

| Syarat | Dipenuhi lewat |
|---|---|
| CUT-1, CUT-3 | Catatan bukti dan laporan parity (AD-32) |
| CUT-2 | Titik ukur di produk (AD-33) |
| CUT-4 | [Invariant ke keputusan](#invariant-ke-keputusan) |
| CUT-5 | [Urutan validasi](quality-and-validation.md#urutan-validasi-teknis), pengecualian lewat AD-30 |
| CUT-6 | Build tanpa Go dan inventaris (AD-30, AD-34) |
| CUT-7, CUT-8 | [Pasang dan naik versi](security-and-platform.md#pasang-naik-dan-turun-versi), lalu Migration Plan |
| CUT-9 | Rekaman tiga klien nyata (AD-25) |
| CUT-10 | [Batas kepercayaan](security-and-platform.md#batas-kepercayaan), fuzzing |
| CUT-11 | [Aksesibilitas](security-and-platform.md#aksesibilitas), daftar periksa manual |
| CUT-12 | `tools/` dan CLI milik Blood (AD-34) |
| CUT-13 | Tindakan maintainer; dipakai juga sebagai [acuan](quality-and-validation.md#menjaga-acuan-setelah-go-dihapus) |
| CUT-14 | Maintainer |

## Yang dapat menahan implementasi

| Penahan | Epic | Pemilik tindakan |
|---|---|---|
| CI belum dibuat (OQ-27, disetujui) | E01 | Pelaksana E01 |
| PC Windows maintainer untuk gelombang 0 dan 1 | E01 | Maintainer |
| Host UI di Windows: biaya unggah, kemampuan yang hilang | E01, E02 | Hulu Blood, atau host bertambal (OQ-24) |
| Lisensi BloodJS dan penerimaan perubahan di hulu | E07 | Pemelihara luar, OQ-22 |
| Acuan teks dan shader belum direkam | E04, E05 | Pelaksana E01 atau epic itu |
| Kandidat GPU dan shaping dikelola satu orang | E04, E05 | Port di balik batas yang sama |
| Sertifikat penandatanganan | E16 | Maintainer |
| Korpus `.fig` berizin | E15 | Maintainer |

## Konflik dan celah

Melanjutkan nomor PRD (KNF-1 sampai KNF-12). Tidak satu pun diselesaikan dengan mengubah PRD.

| ID | Temuan | Cara arsitektur menanganinya | Butuh keputusan |
|---|---|---|---|
| KNF-13 | **Golden teks tidak ada.** Beberapa requirement teks dan PAR-24 menyebut golden, tetapi `text-cases.json` tidak dibaca tes mana pun dan skenario kanvas teks dilewati | Acuan direkam dari aplikasi Go sebelum E04 (AD-32) | Tidak |
| KNF-14 | **Ukur dan gambar berbeda di Go.** TXT-21 meminta sama, parity meminta seperti Go | Satu `TextLayout` dengan aturan ukur Go | Arah disetujui, OQ-26. Daftar perbedaan menyusul |
| KNF-15 | **Urutan epic.** E01 selesai bila fixture tampil sama, tetapi teks milik E04, gradient dan ikon milik E05, resolusi komponen dan variabel milik E06 | Enam komponen dibangun lebih awal, dan kriteria E01 dibatasi. Tidak ada requirement yang dilonggarkan | Disetujui, OQ-28 |
| KNF-16 | **Golden skrip memuat pesan khas VM lama**, misalnya kedalaman 146 frame | Daftar pesan internal disetujui sebelum TV-3 dinilai | Maintainer, bagian OQ-22 |
| KNF-17 | **SCR-18 meminta hasil sama dengan seed**, sedangkan seed di Go hanya mengatur ID | Mode deterministik terpisah untuk CLI dan tes. Panggilan agen tidak berubah | Tidak |
| KNF-18 | **Shader tanpa GPU** (GFX-17). Tidak ada jalur shader CPU di Blood | WARP di Windows. OS lain tanpa adapter menampilkan arsir | Setelah TV-5 |
| KNF-19 | **CPU.** PLT-1 menyebut Windows 10 dan 11 x64, target bawaan Blood butuh AVX2 | Diukur di TV-1 dan TV-16 | Pilihan akhir setelah TV-16, OQ-23 |
| KNF-20 | **NAT-11 dan bytecode Windows.** Terjemahan di Blood, bytecode oleh DLL Windows | Dicatat di inventaris sebagai batas OS | Disetujui, OQ-25 |
| KNF-21 | **DQA-7 lebih ketat dari Go.** Go menimpa sebagian edit pengguna saat mengembalikan layar | Mengikuti PRD. Dicatat sebagai perbedaan yang disengaja | Tidak |
| KNF-22 | **PLT-8.** Host UI membaca argumen otomasi miliknya di build rilis | Argumen ditahan sebelum host dimulai, diperiksa audit paket | Tidak |
| KNF-23 | **CUT-7 dan 0.1.0.** Rilis itu tidak memiliki installer | "Naik versi" dari 0.1.0 berarti migrasi folder data | Disetujui, OQ-28 |
| KNF-24 | **Golden kanvas bergantung pada potongan 12 thread** | Mode acuan untuk tes, mode produk tanpa ketergantungan potongan, tabel toleransi | Maintainer, setelah TV-4 |
| KNF-25 | **SEC-13 di Windows.** Blood mengabaikan mode berkas | Folder pengguna bawaan, dan ACL lewat `platform.windows` untuk folder khusus | Tidak |
| KNF-26 | **Linux.** Host UI tanpa pembaca layar, IME dan dialog, sedangkan UIX-27, TXT-16 dan UIX-34 kelas P | Tidak menahan cutover Windows | OQ-16 |
| KNF-27 | **NLA-21 meminta byte sama untuk isi sama.** Versi penulis baru atau font berbeda dapat mengubah kompresi dan pratinjau | Dijamin untuk versi penulis dan font yang sama | Disetujui, OQ-28 |
| KNF-28 | **AGT-39 tidak menyebut batas waktu.** Pengembalian memerlukan catatan yang hanya ada selama dokumen terbuka | Tersedia sampai dokumen ditutup atau anggaran memori habis, dan UI mengatakannya | Disetujui, OQ-28 |

## Risiko arsitektur

Melanjutkan nomor PRD (RSK-1 sampai RSK-11).

| ID | Risiko | Dampak | Kemungkinan | Penanganan | Tanda awal |
|---|---|---|---|---|---|
| RSK-12 | Raster CPU Blood tidak mencapai OKR-5 atau OKR-6 | Cutover tertahan | Belum diketahui | TV-4 dan TV-16 di gelombang awal; komposit lapisan di GPU sebagai langkah berikut | Waktu ubin di TV-4 |
| RSK-13 | Host UI membatasi kanvas, atau hulu lambat menerima perbaikan | Latensi, kemampuan yang hilang | Sedang | Ubin, lalu hulu, lalu host bertambal atau permukaan sendiri | Angka unggah di TV-2 |
| RSK-14 | `worker` terlalu lambat dimulai atau mengirim data di Windows | APP-13 atau OKR-5 dikorbankan | Sedang | `worker` dihangatkan; pipa dulu, memori bersama bila perlu; raster boleh tetap di `app` dengan pengecualian | TV-17 |
| RSK-15 | VM JavaScript tanpa lisensi, atau perubahan ditolak hulu | E07 tertahan, OKR-8 turun | Sedang | Port, kandidat kedua, urutan bila gagal | Jawaban pemelihara |
| RSK-16 | Jumlah port besar: pengurai SVG 23.700 baris, raster 16.600, teks 7.200, PDF 3.300 | Satu maintainer kehabisan waktu | Tinggi | Port per golden, coding agent per package, pratinjau bertahap | Laju golden per minggu |
| RSK-17 | Acuan tidak direkam sebelum pohon Go dihapus | Parity tidak dapat dinilai | Rendah | Daftar acuan per epic, syarat cutover | Baris acuan kosong |
| RSK-18 | Trap di proses `app` dari layout, font atau UI | Aplikasi tertutup | Sedang | Salinan pemulihan 10 detik, fuzzing font, laporan crash | Laporan pratinjau |
| RSK-19 | Kebalikan operasi salah | Undo merusak dokumen | Rendah | Property test pada setiap operasi | Tes gagal |
| RSK-20 | Skrip atau agen lama menghapus rich text | Kehilangan yang terlihat tetapi mengganggu | Sedang | Laporan, undo, panduan agen baru di E14 | Umpan balik pratinjau |

## Asumsi arsitektur

| ID | Asumsi | Diganti bukti oleh |
|---|---|---|
| ASM-11 | Event kosong dari thread lain membangunkan loop UI di Windows | TV-1 |
| ASM-12 | Menyalin dokumen 5.000 node, untuk `worker` dan untuk salinan pemulihan, tidak terasa oleh pengguna | TV-16, TV-17 |
| ASM-13 | WARP tersedia di setiap Windows yang didukung | TV-5 |
| ASM-14 | Hulu kandidat menerima perubahan yang dibutuhkan, atau lisensinya mengizinkan fork | TV-3, TV-6 |
| ASM-15 | Memori dan waktu dokumen baru sebanding dengan jumlah node | TV-16 |
| ASM-16 | Dua build dari sumber yang sama menghasilkan byte yang sama di Windows | TV-1 |

## Letak 39 bagian yang diminta

| No. | Bagian | Lokasi |
|---|---|---|
| 1, 6 | Architecture overview, system boundaries | [Design paradigm](arch-spine-native-blood.md#design-paradigm-and-boundaries) |
| 2 | System context | [Konteks sistem](arch-spine-native-blood.md#konteks-sistem-dan-proses) |
| 3 | Architecture drivers | [Penggerak](arch-spine-native-blood.md#penggerak-arsitektur) |
| 4 | Engineering constraints | [Keputusan mengikat](arch-spine-native-blood.md#keputusan-maintainer-yang-mengikat), [sifat Blood](runtime-and-editor.md#sifat-blood-yang-membentuk-rancangan) |
| 5 | Architecture principles | [Prinsip dan wujudnya](arch-spine-native-blood.md#prinsip-dan-wujudnya), [conventions](arch-spine-native-blood.md#consistency-conventions) |
| 7, 8 | Module decomposition, dependency rules | [Lapisan](arch-spine-native-blood.md#lapisan-dan-arah-dependensi) |
| 9, 10 | Ownership, memory, concurrency | [Runtime](runtime-and-editor.md#peta-proses-dan-thread) |
| 11 | Native document model | [Model](document-and-format.md#model-dokumen-native) |
| 12 | Native `.nala` architecture | [Container](document-and-format.md#container-nala) |
| 13 | Format adapter architecture | [Adapter](document-and-format.md#adapter-format) |
| 14 | Editor engine architecture | [Transaksi](runtime-and-editor.md#transaksi) |
| 15 | Rendering architecture | [Tahap](graphics-and-type.md#tahap-dan-kontrak) |
| 16 | GPU and shader architecture | [Shader](graphics-and-type.md#shader-dan-gpu) |
| 17 | Typography architecture | [Tipografi](graphics-and-type.md#tipografi) |
| 18 | JavaScript runtime architecture | [Port JsEngine](script-agent-mcp.md#port-jsengine) |
| 19 | Agentic architecture | [Mesin agen](script-agent-mcp.md#mesin-agen) |
| 20 | MCP architecture | [MCP](script-agent-mcp.md#mcp-server) |
| 21 | Platform architecture | [Port platform](security-and-platform.md#port-platform) |
| 22 | Security architecture | [Batas kepercayaan](security-and-platform.md#batas-kepercayaan) |
| 23 | Resource and asset management | [Aset](document-and-format.md#aset), [cache](graphics-and-type.md#cache-dan-anggaran) |
| 24 | Storage and recovery | [Tulis atomik](document-and-format.md#tulis-atomik-dan-pemulihan) |
| 25 | Performance architecture | [Pengukuran](quality-and-validation.md#arsitektur-pengukuran) |
| 26 | Testing architecture | [Lapisan pengujian](quality-and-validation.md#lapisan-pengujian) |
| 27 | Build and distribution | [Build](security-and-platform.md#build-dan-rilis) |
| 28 | Dependency and FFI inventory | [Inventaris](security-and-platform.md#inventaris-komponen-asing) |
| 29 | Architecture Decision Register | [Register](decision-register.md) |
| 30 | Cross-epic contract index | [Contract index](arch-spine-native-blood.md#contract-index) |
| 31 | Technical validation sequence | [Urutan](quality-and-validation.md#urutan-validasi-teknis) |
| 32 | Architecture risk register | [Risiko](#risiko-arsitektur) |
| 33 | Requirements traceability matrix | [Requirement](#requirement-ke-keputusan) |
| 34 | Architecture-to-epic mapping | [Capability map](arch-spine-native-blood.md#capability-map) |
| 35 | Open questions | [Keputusan maintainer](open-decisions-and-handoff.md#keputusan-maintainer) |
| 36 | Handoff untuk UX Designer | [Handoff](open-decisions-and-handoff.md#handoff-untuk-ux-designer) |
| 37 | Handoff untuk Product Owner | [Handoff](open-decisions-and-handoff.md#handoff-untuk-product-owner) |
| 38 | Handoff untuk Migration Plan | [Handoff](open-decisions-and-handoff.md#handoff-untuk-migration-plan) |
| 39 | Handoff untuk Technical Evaluation | [Handoff](open-decisions-and-handoff.md#handoff-untuk-technical-evaluation) |
