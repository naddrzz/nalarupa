---
title: "Native Blood: traceability dan handoff"
parent_doc: prd-native-blood.md
status: final
created: "2026-12-28"
updated: "2026-12-28"
---

# Native Blood: traceability dan handoff

Lampiran [PRD Native Blood](prd-native-blood.md).

## Table of Contents

- [Kemampuan ke requirement](#kemampuan-ke-requirement)
- [Requirement per epic](#requirement-per-epic)
- [Invariant ke requirement](#invariant-ke-requirement)
- [Letak 39 bagian yang diminta](#letak-39-bagian-yang-diminta)
- [Konflik yang ditemukan](#konflik-yang-ditemukan)
- [Handoff untuk Architect](#handoff-untuk-architect)
- [Handoff untuk UX Designer](#handoff-untuk-ux-designer)
- [Handoff untuk Product Owner](#handoff-untuk-product-owner)

## Kemampuan ke requirement

Setiap requirement dimiliki tepat satu kemampuan. Epic dan OKR tiap kemampuan ada di [Capabilities Matrix](prd-native-blood.md#capabilities-matrix).

| ID | Kemampuan | Requirement | Jumlah |
|---|---|---|---|
| CAP-1 | Desktop shell native: jendela, Home, templat, notifikasi | UIX-1, UIX-2, UIX-3, UIX-5, UIX-6, UIX-7, UIX-22, UIX-23, UIX-29 sampai UIX-31, UIX-33, UIX-34, UIX-36, QLT-3 | 15 |
| CAP-2 | Document engine dan model native | DOC-1 sampai DOC-4, DOC-6 sampai DOC-10, DOC-15 sampai DOC-19, UIX-37, QLT-10, QLT-11, QLT-26 sampai QLT-28 | 20 |
| CAP-3 | Format `.nala` native | NLA-1 sampai NLA-3, NLA-6, NLA-7, NLA-9 sampai NLA-17, NLA-19 sampai NLA-21 | 17 |
| CAP-4 | Kompatibilitas `.nala` 2.19 dan `.pen` | NLA-4, NLA-5, NLA-26, NLA-8, NLA-25, FMT-5 sampai FMT-7, FMT-27, QLT-4 | 10 |
| CAP-5 | Keamanan pekerjaan: simpan, autosave, pemulihan | DOC-11, DOC-13, DOC-14, DOC-20, NLA-18, UIX-4, MIG-8 sampai MIG-12, QLT-5, QLT-21 sampai QLT-23 | 15 |
| CAP-6 | Kanvas tak terbatas dan navigasi | UIX-8, UIX-9, QLT-2, QLT-32 | 4 |
| CAP-7 | Manipulasi langsung: seleksi, transformasi, struktur | EDT-10 sampai EDT-29, EDT-35, EDT-37 sampai EDT-43, UIX-10 sampai UIX-12, QLT-1, QLT-8 | 33 |
| CAP-8 | Riwayat transaksional dan edit bersamaan | DOC-5, DOC-12, EDT-1 sampai EDT-9, AGT-39, AGT-40, QLT-14, QLT-19 | 15 |
| CAP-9 | Penyuntingan vektor | EDT-30, EDT-31, EDT-36 | 3 |
| CAP-10 | Layout engine | LAY-1 sampai LAY-14 | 14 |
| CAP-11 | Komponen, instance, varian dan library | CMP-1 sampai CMP-7, CMP-18, CMP-11, CMP-12, CMP-14, CMP-15, CMP-17, NLA-22 | 14 |
| CAP-12 | Variabel, tema dan shared style | CMP-8 sampai CMP-10, CMP-19, CMP-13, CMP-16, NLA-23, NLA-24 | 8 |
| CAP-13 | Rendering vektor, komposit dan filter | GFX-1 sampai GFX-14, GFX-19 sampai GFX-25, QLT-15 | 22 |
| CAP-14 | Shader dan GPU | GFX-15 sampai GFX-18, QLT-13 | 5 |
| CAP-15 | Tipografi dan font | TXT-1 sampai TXT-15, TXT-17 sampai TXT-21, UIX-38, QLT-9, QLT-17 | 23 |
| CAP-16 | Layers dan Inspector | UIX-13 sampai UIX-17 | 5 |
| CAP-17 | Slide dan presentasi | UIX-18 sampai UIX-20, UIX-35 | 4 |
| CAP-18 | Eksekusi JavaScript | SCR-1 sampai SCR-19, SCR-23 sampai SCR-26 | 23 |
| CAP-19 | Script node | SCR-20 sampai SCR-22, SEC-10 | 4 |
| CAP-20 | Orkestrasi agen desain | AGT-12 sampai AGT-20, AGT-35, AGT-41, UIX-21, QLT-7, QLT-20 | 14 |
| CAP-21 | Provider, model dan login | AGT-1 sampai AGT-11, AGT-43 | 12 |
| CAP-22 | Konteks, skill dan lampiran | AGT-21 sampai AGT-26, AGT-42, SEC-16 | 8 |
| CAP-23 | Sesi, izin dan pemakaian | AGT-27 sampai AGT-34, SEC-11 | 9 |
| CAP-24 | AI Pen dan isian generatif | AGT-36 sampai AGT-38 | 3 |
| CAP-25 | MCP server | MCP-1 sampai MCP-13, MCP-15 sampai MCP-17, FMT-23 | 17 |
| CAP-26 | Referensi web dan anotasi browser | BRW-1 sampai BRW-11, MCP-14 | 12 |
| CAP-27 | Audit desain, aksesibilitas dan TypeSafe | DQA-1 sampai DQA-7 | 7 |
| CAP-28 | Eval agen dan tool screenshot | DQA-8, PLT-9 | 2 |
| CAP-29 | Ekspor raster, SVG, PDF dan HTML | EXP-1 sampai EXP-18, APP-14, QLT-6, QLT-16, QLT-18 | 22 |
| CAP-30 | Impor lintas format lewat adapter | FMT-1 sampai FMT-4, FMT-8 sampai FMT-13, FMT-15, FMT-17, FMT-19, FMT-20, FMT-22, FMT-24 | 16 |
| CAP-31 | Clipboard antar dokumen dan aplikasi | EDT-32 sampai EDT-34, FMT-14, FMT-16, FMT-18, FMT-21, FMT-25, FMT-26, SEC-8, SEC-9, SEC-19 | 12 |
| CAP-32 | CLI dan otomasi | APP-1, PLT-4 sampai PLT-7, PLT-19 sampai PLT-22 | 9 |
| CAP-33 | Aksesibilitas, input dan IME | TXT-16, UIX-24 sampai UIX-28, QLT-25 | 7 |
| CAP-34 | Application core: tugas, pembatalan, konfigurasi, diagnostik | APP-2 sampai APP-13, QLT-12, QLT-29, QLT-24 | 15 |
| CAP-35 | Kredensial, jaringan dan izin | SEC-1 sampai SEC-7, SEC-12, SEC-13, SEC-17, SEC-18 | 11 |
| CAP-36 | Paket, installer dan penandatanganan | PLT-1 sampai PLT-3, PLT-23, PLT-8, PLT-10 sampai PLT-18, UIX-32, QLT-30, QLT-31 | 17 |
| CAP-37 | Migrasi data pengguna dan rollback | MIG-1 sampai MIG-7, MIG-13 | 8 |
| CAP-38 | Tata kelola native Blood dan dependensi | NAT-1 sampai NAT-14, SEC-14, SEC-15 | 16 |
| | **Total** | | **471** |

## Requirement per epic

Requirement yang dimiliki lebih dari satu epic dihitung di setiap epic, sehingga jumlah kolom melebihi total katalog.

| Epic | Parity (P) | Baru wajib (B) | Bertahap (T) | Jumlah |
|---|---|---|---|---|
| E01: Lihat dokumen lama di aplikasi native | 43 | 12 | 0 | 55 |
| E02: Edit langsung di kanvas | 55 | 4 | 5 | 64 |
| E03: Siklus hidup dokumen yang aman | 17 | 16 | 0 | 33 |
| E04: Teks dan font yang setia | 15 | 5 | 3 | 23 |
| E05: Efek visual dan shader | 10 | 4 | 3 | 17 |
| E06: Komponen, variabel dan library | 12 | 4 | 5 | 21 |
| E07: Skrip desain | 28 | 3 | 0 | 31 |
| E08: Agen desain di kanvas | 33 | 7 | 1 | 41 |
| E09: Penjaga mutu desain | 9 | 0 | 0 | 9 |
| E10: MCP untuk klien eksternal | 14 | 3 | 1 | 18 |
| E11: Referensi web | 9 | 3 | 0 | 12 |
| E12: Ekspor | 15 | 9 | 2 | 26 |
| E13: Slide dan presentasi | 2 | 2 | 1 | 5 |
| E14: Format .nala native | 0 | 34 | 3 | 37 |
| E15: Impor lintas format | 0 | 0 | 14 | 14 |
| E16: Pasang dan pindah | 14 | 20 | 2 | 36 |
| E17: Tempel dan jatuhkan dari aplikasi lain | 6 | 4 | 0 | 10 |
| E18: Provider dan kunci milik pengguna | 13 | 8 | 2 | 23 |
| **Katalog tanpa pengulangan** | **294** | **135** | **42** | **471** |

## Invariant ke requirement

| Invariant | Requirement yang menegakkannya | Cara memeriksa |
|---|---|---|
| Tanpa Go (INV-1) | NAT-2, NAT-3 | Audit paket dan build di mesin bersih |
| Logika produk Blood (INV-2) | NAT-1, NAT-8 sampai NAT-13 | Audit sumber dan inventaris |
| Komponen asing terbuka (INV-3) | NAT-5, NAT-6, NAT-13, PLT-16 | Build gagal bila ada komponen tak terdaftar |
| Engine bebas format (INV-4) | FMT-1, FMT-24, QLT-27 | Pemeriksaan arah dependensi modul |
| Sumber terlindungi (INV-5) | FMT-3, NLA-5, DOC-20 | Hash berkas sumber sebelum dan sesudah |
| Dokumen lama terbuka (INV-6) | FMT-5, FMT-27, NLA-4 | Korpus diferensial |
| Tidak ada kehilangan diam-diam (INV-7) | FMT-2, FMT-7, FMT-25, NLA-11, NLA-20, NLA-25, CMP-12, TXT-17, EXP-13 | Injeksi kehilangan |
| Kontrak MCP (INV-8) | MCP-1 sampai MCP-7, MCP-13 | Golden skema |
| Edit pengguna menang (INV-9) | EDT-6, EDT-8, EDT-9, AGT-39, AGT-40, SCR-12, DQA-7 | Eksplorasi urutan |
| Dokumen tanpa rahasia (INV-10) | SEC-18 | Pemindaian berkas hasil simpan |
| Transport teraudit (INV-11) | SEC-1, SEC-6 | Audit dependensi dan uji jaringan |
| UI thread bebas (INV-12) | EXP-11, QLT-5, QLT-6, QLT-7 | Pengukuran jeda UI |
| Kontrol bernama (INV-13) | UIX-24, QLT-25 | Audit aksesibilitas |
| Bukti parity (INV-14) | QLT-31; syarat CUT-1 | Laporan parity |
| Masukan tak tepercaya (INV-15) | APP-13, FMT-21, SEC-8, SEC-9, BRW-3, BRW-7 | Fuzzing dan injeksi |
| Satu gerbang edit (INV-16) | APP-1, EDT-7, SCR-12, SCR-13 | Tes jalur perintah |
| Acuan Go utuh (INV-17) | Syarat CUT-13 | Tinjauan PR |
| Repository publik bersih (INV-18) | Aturan `AGENTS.md` (OQ-7) | Tinjauan PR |
| Lantai cutover (INV-19) | QLT-1, QLT-4, QLT-12, QLT-21 | Laporan kandidat rilis |

## Letak 39 bagian yang diminta

Template resmi BMad untuk PRD Initiative memiliki sembilan bagian. Permintaan Anda dipetakan ke sana dan ke empat lampiran.

| No. | Bagian | Lokasi |
|---|---|---|
| 1–4 | Executive Summary, Product Vision, Problem Statement, Migration Rationale | [Problem and users](prd-native-blood.md#problem-and-users) |
| 5 | Product Goals | [OKRs](prd-native-blood.md#okrs), objective O1 sampai O3 |
| 6 | Non-Goals | [Scope and non-goals](prd-native-blood.md#scope-and-non-goals) |
| 7 | Target Users | [Pengguna](prd-native-blood.md#pengguna) |
| 8 | User Journeys | [Journeys](prd-native-blood.md#journeys) |
| 9 | Existing Product Capabilities | [Parity matrix](parity-matrix.md#parity-matrix) |
| 10 | Future Product Capabilities | [Diminta tetapi belum ada](parity-matrix.md#diminta-tetapi-belum-ada-di-aplikasi-go), kelas B dan T di katalog |
| 11 | Functional Requirements | [Katalog requirement](requirements.md) |
| 12 | Non-Functional Requirements | [QLT](requirements.md#persyaratan-mutu-terukur-qlt) |
| 13 | Native Blood Requirements | [NAT](requirements.md#native-blood-nat) |
| 14 | Document Model Requirements | [DOC](requirements.md#document-engine-doc), [CMP](requirements.md#komponen-variabel-dan-library-cmp) |
| 15 | Native .nala Requirements | [NLA](requirements.md#format-nala-native-nla) |
| 16 | Multi-Format Interoperability | [FMT dan matriks format](requirements.md#interoperabilitas-format-fmt) |
| 17 | Editor Engine Requirements | [EDT](requirements.md#editor-engine-edt), [LAY](requirements.md#layout-engine-lay) |
| 18 | Graphics Engine Requirements | [GFX](requirements.md#graphics-engine-gfx), [TXT](requirements.md#typography-engine-txt), [EXP](requirements.md#export-engine-exp) |
| 19 | Agentic Engine Requirements | [AGT](requirements.md#agent-engine-agt), [MCP](requirements.md#mcp-server-mcp), [BRW](requirements.md#browser-dan-referensi-web-brw), [DQA](requirements.md#penjaga-mutu-desain-dqa) |
| 20 | Script Engine Requirements | [SCR](requirements.md#script-engine-scr) |
| 21 | UX Requirements | [UIX](requirements.md#ux-desktop-uix) |
| 22 | Platform Requirements | [PLT](requirements.md#platform-distribusi-dan-tooling-plt), [APP](requirements.md#application-core-app) |
| 23 | Security and Privacy | [SEC](requirements.md#keamanan-dan-privasi-sec) |
| 24 | Compatibility Requirements | [FMT](requirements.md#interoperabilitas-format-fmt), [MCP](requirements.md#mcp-server-mcp), [SCR](requirements.md#script-engine-scr) |
| 25 | Parity Matrix | [Parity matrix](parity-matrix.md#parity-matrix) |
| 26 | Data Migration and Recovery | [MIG](requirements.md#migrasi-data-dan-pemulihan-mig) |
| 27 | Success Metrics dan OKR | [OKRs](prd-native-blood.md#okrs) |
| 28 | Product Invariants | [Invariants](prd-native-blood.md#invariants) |
| 29 | Dependencies | [Dependensi](validation-and-cutover.md#dependensi) |
| 30 | Risks and Mitigations | [Risiko](prd-native-blood.md#risiko) |
| 31 | Assumptions | [Asumsi](validation-and-cutover.md#asumsi) |
| 32 | Technical Validation Requirements | [Validasi teknis](validation-and-cutover.md#validasi-teknis) |
| 33 | Acceptance Criteria | Kolom kriteria terima di [parity matrix](parity-matrix.md#parity-matrix); "Selesai bila" di [Epic map](prd-native-blood.md#epic-map) |
| 34 | Cutover Readiness Criteria | [Syarat cutover](validation-and-cutover.md#syarat-cutover) |
| 35 | Capabilities Matrix | [Capabilities Matrix](prd-native-blood.md#capabilities-matrix) |
| 36 | Epic Map | [Epic map](prd-native-blood.md#epic-map) |
| 37 | Open Questions | [Deferred decisions and risks](prd-native-blood.md#deferred-decisions-and-risks) |
| 38 | Requirements Traceability | [Kemampuan ke requirement](#kemampuan-ke-requirement) |
| 39 | Handoff | [Architect](#handoff-untuk-architect), [UX Designer](#handoff-untuk-ux-designer), [Product Owner](#handoff-untuk-product-owner) |

## Konflik yang ditemukan

| ID | Konflik | Cara PRD ini menanganinya | Keputusan |
|---|---|---|---|
| KNF-1 | Pure Blood penuh bertabrakan dengan kebijakan rahasia (wajib TLS platform lewat FFI), runtime Windows Blood yang memanggil OS, dan UI standar yang memuat C atau Objective-C | Logika produk wajib Blood; FFI hanya di batas OS, GPU dan keamanan; host jendela UI standar diterima sebagai batas OS yang tercatat | OQ-2, disetujui |
| KNF-2 | Skrip lama memakai mode non-strict, sedangkan kandidat VM Blood yang diteliti berjalan strict | Mode non-strict tetap requirement; kelayakannya diuji TV-3 | Diperlukan hanya bila TV-3 gagal |
| KNF-3 | `AGENTS.md` melarang menyebut design tool lain, tetapi `.fig` adalah format yang diminta | Hanya ekstensi yang disebut; nama produk, pembaca pihak ketiga dan isi riset tidak disalin; kode R§ hanya menunjuk laporan di luar repository | OQ-7, disetujui; `AGENTS.md` disesuaikan |
| KNF-4 | `AGENTS.md` menyebut pohon Go sebagai aplikasi yang dirilis, tetapi rilis publik terakhir 0.2.0 (31 Oktober 2026) dibuat sebelum core Go (17 November) dan UI MyGo (24 November) masuk | Migrasi diuji dari 0.1.0, 0.2.0 dan versi Go; aplikasi Go dirilis stabil sekali sebelum cutover | OQ-18, disetujui |
| KNF-5 | Parity perilaku bertabrakan dengan keamanan data: keluar tanpa bertanya, versi berkas diturunkan, kunci teks biasa | Dicatat sebagai [perbedaan yang disengaja](parity-matrix.md#perbedaan-yang-disengaja) | Disetujui bersama PRD |
| KNF-6 | Aplikasi Go mendukung macOS 13, target standar Blood 15 | macOS 15 menjadi versi minimum; pengguna 13 dan 14 diberi tahu di catatan rilis | OQ-4, disetujui |
| KNF-7 | README menjanjikan pembaca layar di Linux, sedangkan UI standar Blood belum memilikinya | Tetap requirement parity; diuji TV-19 | OQ-16, bila TV-19 gagal |
| KNF-8 | Paket MCP standar Blood menolak batch dan menegosiasikan versi lain | Kontrak server Go dipertahankan; paket itu bukan syarat | Tidak diperlukan |
| KNF-9 | README menyebut lima tool MCP; kode memiliki 12 | Kode dipakai sebagai acuan | Tidak diperlukan |
| KNF-10 | Beberapa item yang diminta sebagai migrasi belum ada di aplikasi Go, misalnya constraints, varian dan multi-page | Digolongkan sebagai kemampuan baru | OQ-1, disetujui |
| KNF-11 | PRD Initiative BMad seharusnya tipis tanpa requirement rinci, sedangkan Anda meminta requirement atomik lengkap | PRD utama mengikuti template; requirement ada di lampiran dengan prefiks area, bukan `FR` atau `REQ` yang dicadangkan untuk epic | Tidak diperlukan |
| KNF-12 | Dokumen lama dapat merujuk skrip di luar foldernya, sedangkan isolasi skrip melarangnya | Akses ditolak secara default; cara memberi izin menunggu OQ-14 | Tidak diperlukan |

## Handoff untuk Architect

**Baca:** PRD utama, [validasi dan cutover](validation-and-cutover.md), lalu NAT, DOC, NLA, SCR, SEC dan QLT di katalog. Laporan riset ada di luar repository.

**Putuskan lebih dulu:**

1. Model dokumen native di memori (OQ-10). Keputusan ini menentukan E01 dan semua epic sesudahnya.
2. Bentuk inventaris komponen asing, dengan batas menurut OQ-2.
3. Model konkurensi: urutan edit, skrip, Stop, dan hasil yang datang terlambat (TV-17).
4. Container `.nala` dan aturan versi (OQ-9).
5. VM JavaScript (OQ-11), jalur GPU (OQ-12), transport dan kredensial per OS (OQ-13).

**Jangan:** memilih kandidat sebelum validasi teknisnya lulus, melonggarkan invariant, atau meniru struktur kode Go bila hasilnya bisa dicapai dengan cara lain. Yang dijaga adalah perilaku, bukan susunan kodenya.

**Hasil yang diharapkan:** arsitektur Initiative dengan `AD-n` yang diperiksa terhadap OKR dan invariant, serta urutan validasi teknis.

## Handoff untuk UX Designer

**Baca:** [Journeys](prd-native-blood.md#journeys), UIX, MIG, SEC dan AGT di katalog, [daftar pintasan](parity-matrix.md#daftar-pintasan), dan [perbedaan yang disengaja](parity-matrix.md#perbedaan-yang-disengaja).

**Alur baru yang belum punya acuan di aplikasi Go:**

- Menutup dengan perubahan belum tersimpan, dan tawaran pemulihan setelah crash.
- Migrasi pertama kali: pengaturan, chat, kunci API, dan laporannya.
- Aturan halaman dan slide (OQ-19), serta gaya pada sebagian teks.
- Arti "Detach": tombol di aplikasi Go melepas status komponen dari definisi, bukan melepas instance.
- Menyimpan dokumen lama ke format native, serta berkas hanya-baca karena schema lebih baru.
- Laporan kehilangan untuk impor dan ekspor.
- Mengembalikan satu giliran agen beserta konfliknya.
- Kemajuan, pembatalan dan kegagalan sebagian pada ekspor.
- Daftar izin tool dan layanan luar yang menerima data.

**Wajib dijaga:** semua pintasan, nama kontrol, keyboard penuh, kontras AA, reduced motion dan jendela 1024×640.

**Peluang perbaikan (kelas T):** gradient, gambar, shader dan efek kini diedit sebagai teks JSON; picker visual adalah peningkatan terbesar yang terlihat pengguna.

## Handoff untuk Product Owner

- **Mulai dari E01.** Epic lain tetap tipis sampai Epic Inception masing-masing.
- Setiap epic menurunkan `E0X-REQ-xx` dari katalog dan mengutip ID asalnya, sehingga cakupan dapat ditelusuri.
- E02 dan E08 adalah epic terbesar. Pecah saat Epic Inception bila satu orang tidak dapat memegangnya.
- Baris kelas T tidak dipecah menjadi story sebelum cutover, kecuali maintainer mengubah OQ-1.
- Validasi teknis yang menahan sebuah epic menjadi pekerjaan pertama epic itu.
- Issue #614, #623, #635 dan #641 ditulis untuk aplikasi Go. Periksa mana yang sudah selesai, dan pindahkan sisanya ke E08, E09 atau E18 (OQ-17).
- Rilis stabil aplikasi Go (OQ-18) harus selesai sebelum cutover. `main` hanya digerakkan maintainer.
- `initiative-go-rewrite` adalah arsip. Jangan menautkan ticket baru ke sana.
- Tahap PRD tidak membuat ticket. Pemecahan dimulai setelah arsitektur, atau lebih awal bila maintainer memintanya.
