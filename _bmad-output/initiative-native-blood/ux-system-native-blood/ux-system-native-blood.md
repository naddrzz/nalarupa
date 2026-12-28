---
title: "Sistem UX Nalarupa Native Blood"
template: ux-system
label: "System UX Design"
version: 1.1.0
status: final
approval: "1.1.0 disetujui maintainer, 28 Desember 2026"
created: "2026-12-28"
updated: "2026-12-28"
sources:
  - AGENTS.md
  - GLOSSARY.md
  - README.md
  - docs/screenshots/ (enam gambar, dilihat langsung)
  - _bmad-output/initiative-native-blood/prd-native-blood/ (lima dokumen, final)
  - _bmad-output/initiative-native-blood/arch-spine-native-blood/ (sepuluh dokumen, final)
  - _bmad-output/research-nalarupa-go-blood/research-nalarupa-go-blood.md (bagian UI)
  - app/ (b9f0fcd)
  - anomalyco/blood v0.0.25, pkg/ui (dibaca)
companions:
  - DESIGN.md
  - EXPERIENCE.md
  - co-editing.md
  - decisions-and-handoff.md
  - coverage-and-review.md
---

# Sistem UX Nalarupa Native Blood

## Table of Contents

- [Design brief and foundation](#design-brief-and-foundation): untuk siapa dan di atas apa
- [Visual identity and tokens](#visual-identity-and-tokens): arah visual dan alasannya
- [Information architecture](#information-architecture): susunan layar
- [Component and state patterns](#component-and-state-patterns): aturan yang sama di semua epic
- [Interaction and accessibility](#interaction-and-accessibility): keyboard, fokus, lantai aksesibilitas
- [Key system flows](#key-system-flows): tujuh journey
- [Artifacts and handoffs](#artifacts-and-handoffs): dokumen dan mockup
- [Open questions](#open-questions): yang masih terbuka

## Design brief and foundation

**Versi 1.1.0 disetujui maintainer pada 28 Desember 2026**, setelah [dua putaran kritik](coverage-and-review.md#putaran-kritik-28-desember-2026) atas versi 1.0.0. Yang disetujui adalah rancangannya. **Belum ada yang diuji di Blood, di Windows, atau dengan pengguna**; [status setiap keputusan](decisions-and-handoff.md#status-keputusan) ditulis terpisah. Dokumen ini adalah pintu masuk. Isinya ada di:

| Dokumen | Baca bila Anda |
|---|---|
| [DESIGN.md](DESIGN.md) | Menggambar atau menulis kode tampilan: warna, huruf, ukuran, komponen, gerak |
| [EXPERIENCE.md](EXPERIENCE.md) | Merancang perilaku: susunan, kabar, keyboard, simpan, halaman, journey |
| [co-editing.md](co-editing.md) | Mengerjakan apa pun yang disentuh agen |
| [decisions-and-handoff.md](decisions-and-handoff.md) | Menyetujui, atau menjadi Winston dan Sofia |
| [coverage-and-review.md](coverage-and-review.md) | Memeriksa apa yang berubah di putaran kritik, cakupan, bukti, dan penilaian aplikasi sekarang |

- **Bentuk:** aplikasi desktop native, satu jendela, Windows lebih dulu. Semua kontrol dijamin terjangkau mulai 1024 × 640; jendela terkecil 800 × 440.
- **Pengguna utama:** perancang yang bekerja dengan agen, menurut [PRD](../prd-native-blood/prd-native-blood.md#pengguna).
- **Hubungan dengan yang lama:** bahasa visual baru yang meneruskan jingga merek, logo, nama agen, cara memilih di kanvas, dan semua pintasan. Satu arti berubah: Enter saat alat gambar aktif.
- **Batas:** PRD dan arsitektur tidak diubah. Permintaan ke arsitektur ditulis sebagai permintaan.

## Visual identity and tokens

Nama kerjanya **Kelir**, kain layar terang dalam ruang gelap pertunjukan wayang. Antarmuka gelap, hangat dan diam; karya memegang semua cahaya dan warna. Dua tanda khas diambil dari logo: **bilah** untuk agen dan garis **alas** untuk yang aktif. Tanda milik agen selalu terbaca tanpa warna.

![Arah A](mockups/png/01-arah-a.png)

*Arah yang dipilih. Dua arah lain digambar dengan isi yang sama di [UXD-1](decisions-and-handoff.md#uxd-1--arah-ruang-kerja).*

Kontras semua teks dihitung lulus AA. Token memakai peran, sehingga arah visual dapat diganti tanpa mengubah perilaku.

## Information architecture

Niat dan struktur di kiri (Agent, Layers, Slides), karya di tengah, ketepatan di kanan (Design). **Baris status** di bawah adalah satu-satunya tempat untuk yang sedang berlangsung. Stop selalu paling kiri di sana, dan tidak pernah bergeser. Rinciannya di [EXPERIENCE.md](EXPERIENCE.md#information-architecture).

## Component and state patterns

Tiga yang paling sering dirujuk: garis putus-putus berarti belum menjadi isi dokumen; nila berarti Anda, dan warna lain selalu disertai nama agen; status dokumen selalu berupa kata. Daftar aturan yang berlaku di semua epic ada di [satu tempat](EXPERIENCE.md#dilarang-di-semua-epic).

Komponen ada di [DESIGN.md](DESIGN.md#components), perilakunya di [EXPERIENCE.md](EXPERIENCE.md#component-patterns), keadaannya di [State Patterns](EXPERIENCE.md#state-patterns).

## Interaction and accessibility

Semua pintasan parity tetap, kecuali [Enter saat alat gambar aktif](EXPERIENCE.md#pintasan). `Esc` punya satu [tangga](EXPERIENCE.md#siapa-menerima-tombol) yang berlaku di semua epic dan tidak pernah menghentikan agen. PRD mewajibkan WCAG AA untuk teks; sistem ini menambah batas AA untuk tepi kontrol, ukuran sasaran dan fokus. Peran aksesibilitas yang belum ada di host memakai [padanan](EXPERIENCE.md#peran-dan-padanannya).

## Key system flows

Tujuh journey PRD ditulis dari awal sampai akhir dengan jalur gagal: [pindah](EXPERIENCE.md#uj-1-raka-pindah-tanpa-kehilangan) (UJ-1), [brief ke desain](EXPERIENCE.md#uj-2-sari-dari-brief-ke-desain) (UJ-2), [menyunting sendiri](EXPERIENCE.md#uj-3-dewi-menyunting-sendiri) (UJ-3), [terminal](EXPERIENCE.md#uj-4-bagas-dari-terminal) (UJ-4), [berhenti mendadak](EXPERIENCE.md#uj-5-aplikasi-lina-berhenti-mendadak) (UJ-5), [berkas `.fig`](EXPERIENCE.md#uj-6-tomo-membawa-berkas-fig) (UJ-6), [presentasi](EXPERIENCE.md#uj-7-maya-mempresentasikan) (UJ-7).

## Artifacts and handoffs

Mockup dibuka langsung di browser, tanpa jaringan. Pemilih di atasnya mengganti keadaan dan ukuran jendela, serta menampilkan kanvas putih sebagai pembanding. Kontrol di dalam mockup tidak berfungsi. Bila mockup dan dokumen berbeda, dokumen yang benar.

| Mockup | Isi |
|---|---|
| [editor.html](mockups/editor.html) | 37 keadaan editor di lima ukuran, termasuk dokumen besar, enam agen dan laptop kecil |
| [home.html](mockups/home.html) | Tujuh keadaan Home, termasuk migrasi dan pemulihan |
| [present.html](mockups/present.html) | Presentasi |
| [kit.html](mockups/kit.html) | Warna, huruf, komponen dan keadaannya |
| [directions.html](mockups/directions.html?dir=b) | Arah B dan C, yang tidak dipilih di UXD-1 |
| [text-compare.html](mockups/text-compare.html) | Pembanding letak huruf untuk OQ-26, data rekaan |
| [png/](mockups/png/) | Delapan belas gambar jadi yang dirujuk dokumen |

Handoff: [Winston](decisions-and-handoff.md#handoff-untuk-winston), [Sofia](decisions-and-handoff.md#handoff-untuk-sofia).

## Open questions

Kesembilan pertanyaan rancangan untuk maintainer terjawab pada 28 Desember 2026; lihat [keputusan maintainer](decisions-and-handoff.md#keputusan-maintainer). Tidak satu pun dari yang di bawah menahan finalisasi sistem ini, karena masing-masing punya jalan sementara atau tempat yang jelas:

| ID | Pertanyaan | Pemilik | Ditinjau |
|---|---|---|---|
| – | Menyelaraskan PRD dengan [perubahan teksnya](decisions-and-handoff.md#penyelarasan-prd-yang-diusulkan) | Maintainer meminta, PM menulis | Sebelum E02 |
| – | Permintaan kontrak dari [handoff Winston](decisions-and-handoff.md#handoff-untuk-winston) | Architect | Per baris, menurut epic pertama yang membutuhkannya |
| – | [Sembilan celah arsitektur](decisions-and-handoff.md#celah-arsitektur-yang-memengaruhi-janji-ux) dari PR #662 | Architect, maintainer | Per baris; penanda "Saved" paling awal, INV-15 sebelum cutover |
| OQ-14 | Script di luar folder: salin saja | Architect | Sebelum E07 |
| OQ-16 | Rilis Linux tanpa pembaca layar atau IME | Architect, maintainer | Setelah TV-19 |
| OQ-26 | Menerima perbedaan letak huruf | Maintainer | Setelah acuan teks direkam |
