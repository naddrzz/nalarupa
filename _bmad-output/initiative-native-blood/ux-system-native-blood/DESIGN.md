---
name: Kelir
description: Sistem visual Nalarupa. Ruang gelap hangat yang tenang, satu layar terang, dan tanda yang selalu menyebut siapa yang bekerja.
status: final
version: 1.1.0
approval: "1.1.0 disetujui maintainer, 28 Desember 2026"
updated: "2026-12-28"
sources:
  - ../prd-native-blood/requirements.md
  - ../arch-spine-native-blood/security-and-platform.md
  - app/theme.go, app/widgets.go, app/motion.go (b9f0fcd)
  - app/assets/brand/nalarupa.svg
colors:
  stage: '#0E0C0A'
  panel: '#181513'
  well: '#24201E'
  raised: '#292523'
  hover: '#322E2B'
  hover-raised: '#443E3A'
  button-raised: '#3A3531'
  press: '#211D1B'
  line: '#2E2A28'
  line-strong: '#746F6C'
  ink: '#EEECEA'
  ink-2: '#B8B5B2'
  ink-3: '#9A9692'
  ink-off: '#6B6865'
  canvas: '#EEECEA'
  canvas-line: '#C0BDBA'
  canvas-ink: '#4C4742'
  you: '#2B5FE0'
  you-lift: '#82A9FA'
  you-tint: '#182950'
  act: '#FC6B33'
  act-hover: '#FE8350'
  act-press: '#E55828'
  act-ink: '#1B110C'
  ok: '#67CD87'
  warn: '#EBB34B'
  warn-tint: '#3B2706'
  danger: '#FB7475'
  danger-tint: '#421616'
  guide: '#DD2A1A'
  on-mark: '#FFFFFF'
  agent-1: '#068076'
  agent-1-lift: '#4CD7C8'
  agent-2: '#37830F'
  agent-2-lift: '#97D083'
  agent-3: '#067BA0'
  agent-3-lift: '#54CFF5'
  agent-4: '#CE2D87'
  agent-4-lift: '#F99DC6'
  agent-5: '#8E6E02'
  agent-5-lift: '#DEB95C'
  agent-6: '#9D4BD7'
  agent-6-lift: '#D3A9F9'
typography:
  display: { fontFamily: system-ui, fontSize: 28px, fontWeight: '600', lineHeight: 34px }
  title: { fontFamily: system-ui, fontSize: 20px, fontWeight: '600', lineHeight: 26px }
  heading: { fontFamily: system-ui, fontSize: 16px, fontWeight: '600', lineHeight: 22px }
  reading: { fontFamily: system-ui, fontSize: 14px, fontWeight: '400', lineHeight: 21px }
  control: { fontFamily: system-ui, fontSize: 13px, fontWeight: '400', lineHeight: 18px }
  small: { fontFamily: system-ui, fontSize: 12px, fontWeight: '400', lineHeight: 16px }
  code: { fontFamily: monospace, fontSize: 12px, fontWeight: '400', lineHeight: 18px }
rounded:
  tick: 3px
  control: 5px
  pop: 8px
  dialog: 12px
spacing:
  '1': 4px
  '2': 8px
  '3': 12px
  '4': 16px
  '5': 20px
  '6': 24px
  '8': 32px
  row: 28px
  control: 28px
  control-dialog: 32px
  top-bar: 44px
  status-line: 28px
  dock-left: 312px
  dock-left-compact: 264px
  dock-right: 240px
  stop-width: 80px
components:
  button-primary: { background: '{colors.act}', hover: '{colors.act-hover}', press: '{colors.act-press}', color: '{colors.act-ink}', radius: '{rounded.control}', height: '{spacing.control}' }
  button: { background: '{colors.raised}', hover: '{colors.hover}', press: '{colors.press}', color: '{colors.ink}', radius: '{rounded.control}', height: '{spacing.control}' }
  button-on-raised: { background: '{colors.button-raised}', hover: '{colors.hover-raised}', color: '{colors.ink}', radius: '{rounded.control}' }
  button-on-question: { background: '{colors.raised}', edge: '{colors.ink-3}', hover: '{colors.hover}', color: '{colors.ink}', radius: '{rounded.control}' }
  button-quiet: { hover: '{colors.hover}', color: '{colors.ink-2}', radius: '{rounded.control}' }
  button-stop: { background: '{colors.raised}', hover: '{colors.danger-tint}', color: '{colors.danger}', radius: '{rounded.control}', height: 24px, width: '{spacing.stop-width}' }
  button-small: { height: 24px, font: '{typography.small}', padding: 8px }
  tooltip: { background: '{colors.button-raised}', color: '{colors.ink}', radius: '{rounded.control}', font: '{typography.small}' }
  checkbox: { size: 16px, edge: '{colors.line-strong}', chosen: '{colors.you-lift}', mark: '{colors.stage}', radius: '{rounded.tick}' }
  choice: { size: 16px, edge: '{colors.line-strong}', chosen: '{colors.you-lift}' }
  chip: { background: '{colors.hover}', color: '{colors.ink-2}', radius: '{rounded.tick}', height: 22px, font: '{typography.small}' }
  progress: { track: '{colors.well}', fill: '{colors.ink-2}', width: 72px, height: 4px }
  switch: { width: 32px, height: 18px, edge: '{colors.line-strong}', chosen: '{colors.you-lift}' }
  field-read-only: { color: '{colors.ink-2}' }
  button-danger: { hover: '{colors.danger-tint}', color: '{colors.danger}', radius: '{rounded.control}' }
  icon-button: { size: '{spacing.control}', hover: '{colors.hover}', color: '{colors.ink-2}', radius: '{rounded.control}' }
  base-bar: { height: 3px, background: '{colors.act}' }
  field: { background: '{colors.well}', edge: '{colors.line-strong}', hover: '{colors.hover}', edge-hover: '{colors.ink-3}', color: '{colors.ink}', radius: '{rounded.control}', height: '{spacing.control}' }
  field-mode: { background: '{colors.hover}', color: '{colors.ink-2}', radius: '{rounded.tick}', height: 24px }
  segmented: { background: '{colors.well}', chosen: '{colors.hover}', chosen-edge: '{colors.line-strong}', radius: '{rounded.control}' }
  field-waiting: { edge: '{colors.you-lift}' }
  field-error: { edge: '{colors.danger}' }
  row: { height: '{spacing.row}', hover: '{colors.press}', selected: '{colors.you-tint}', edge: '{colors.you-lift}' }
  menu: { background: '{colors.raised}', hover: '{colors.hover}', radius: '{rounded.pop}' }
  popover: { background: '{colors.raised}', radius: '{rounded.pop}', padding: '{spacing.3}' }
  composer: { background: '{colors.well}', radius: '{rounded.pop}', font: '{typography.reading}' }
  banner: { background: '{colors.raised}', question: '{colors.warn-tint}', edge: '{colors.line}', height: 36px }
  document-card: { empty: '{colors.well}', radius: '{rounded.control}' }
  template: { edge: '{colors.ink-3}', lit: '{colors.canvas}', base: '{colors.line-strong}', chosen: '{colors.act}' }
  dialog: { background: '{colors.panel}', radius: '{rounded.dialog}' }
  notice: { background: '{colors.raised}', radius: '{rounded.pop}' }
  question: { background: '{colors.warn-tint}', icon: '{colors.warn}', radius: '{rounded.pop}' }
  brief: { background: '{colors.raised}', radius: '{rounded.pop}', font: '{typography.reading}' }
  turn-result: { background: '{colors.raised}', radius: '{rounded.pop}' }
  selection: { edge: '{colors.you}', halo: '{colors.on-mark}' }
  size-badge: { background: '{colors.you}', color: '{colors.on-mark}', radius: '{rounded.tick}', font: '{typography.small}' }
  agent-plate: { background: '{colors.agent-1}', color: '{colors.on-mark}', radius: '{rounded.tick}', font: '{typography.small}' }
  focus-ring: { color: '{colors.you-lift}', width: 2px, offset: 1px }
---

# Kelir: sistem visual Nalarupa

Yang disetujui, yang menunggu, dan yang belum terbukti: [status keputusan](decisions-and-handoff.md#status-keputusan). Belum ada kode Blood dan belum ada uji di Windows. Perilaku ada di [EXPERIENCE.md](EXPERIENCE.md). Bila mockup berbeda dari dokumen ini, dokumen ini yang benar.

## Brand & Style

Dalam pertunjukan wayang, *kelir* adalah kain putih yang diterangi lampu, dan semua yang lain sengaja dibuat gelap. Itu alasan tema gelap dengan kanvas terang di Nalarupa: **satu layar terang untuk karya, dan ruang gelap yang tidak ikut bicara.** Nama ini hanya dipakai tim. Pengguna tidak pernah melihatnya.

Tiga aturan menurunkan semua keputusan lain:

1. **Karya memegang cahaya dan warna.** Antarmuka tidak pernah mewarnai, menutup atau mengilapkan desain pengguna.
2. **Setiap tanda menyebut pemiliknya.** Nila berarti Anda. Warna lain selalu disertai nama agen.
3. **Satu tempat untuk "sekarang".** Yang sedang berjalan atau menunggu ada di baris status bawah, bukan tersebar. Tempatnya tidak bergeser: Stop, alat dan zoom selalu berada di titik yang sama.

**Dua tanda khas**, keduanya dari logo yang sudah ada (gunungan yang menjadi mata pena, dengan alas di bawahnya):

| Tanda | Bentuk | Arti, dan hanya itu |
|---|---|---|
| **Bilah** | Siluet gunungan bercelah, 16 × 18 | Agen yang sedang bekerja: kursor di kanvas, daftar agen, langkah yang berjalan, dan baris status. Di pesan cukup nama berwarna, supaya tandanya tidak menjadi hiasan |
| **Alas** | Garis `{components.base-bar.height}` warna `{colors.act}` di bawah benda | Yang sedang dipilih: tab aktif, alat aktif, dan templat yang ditunjuk di Home |

Komponen memakai bunga **kawung**: terisi untuk komponen utama, garis untuk instance. Bentuk itu sudah ada di logo dan terbaca tanpa warna.

![Arah A, layar kerja utama](mockups/png/01-arah-a.png)

*Agen menggambar "Reservation" sementara pengguna menyunting "Lead". Percakapan, kanvas dan Inspector terlihat bersamaan.*

**Home memakai gagasan yang sama.** Empat templat digambar dengan satu skala dan berdiri di satu garis alas, seperti layar di panggung. Yang ditunjuk menyala. Jadi pengguna melihat perbandingan ukuran yang sebenarnya, bukan empat ikon.

![Home](mockups/png/17-home.png)

*Home pada 1440 × 900. Kedelapan dokumen terbaru terlihat tanpa menggulir pada ketiga ukuran jendela.*

**Bukan ini:** kemilau, sinar atau gradien untuk menandai AI; ikon bintang; panel kaca; emoji; kartu di dalam kartu; pola batik sebagai hiasan latar.

## Colors

Netral memakai satu hue hangat (55° di OKLCH) dengan chroma di bawah 0,009. Cukup hangat untuk serasi dengan jingga merek, cukup netral untuk tidak menggeser penilaian warna. Rasio di bawah dihitung dengan rumus WCAG 2 dan dapat dilihat di [lembar komponen](mockups/kit.html).

**Permukaan, dari belakang ke depan:**

| Token | Dipakai untuk | Jangan untuk |
|---|---|---|
| `stage` | Latar Home, sela di luar panel, kotak kode | Panel |
| `panel` | Bilah atas, panel, baris status, dialog | Kontrol |
| `well` | Isi field, composer, segmented | Latar panel |
| `raised` | Tombol, kartu brief, hasil giliran, menu, pesan | Bertumpuk di atas `raised` lain |
| `hover`, `press` | Keadaan pointer dan tekan | Permukaan diam |
| `line` | Pemisah antar seksi | Batas field: pakai `line-strong` |

**Teks:** `ink` 15,4 : 1 untuk isi, `ink-2` 8,9 : 1 untuk keterangan, `ink-3` 6,2 : 1 di `panel` dan 5,2 : 1 di `raised` untuk satuan dan waktu. `ink-off` 3,3 : 1 hanya untuk kontrol mati, tidak pernah untuk informasi.

**Makna.** Daftar ini tertutup. Warna baru memerlukan perubahan dokumen ini.

| Keluarga | Artinya | Di kanvas | Di panel |
|---|---|---|---|
| **Nila** | Anda: seleksi, fokus, edit Anda yang menunggu, sasaran lepas | `you` | `you-lift`, `you-tint` |
| **Jingga** | Aksi utama, pilihan aktif, dan titik kecil "belum tersimpan" | Tidak dipakai | `act`, tidak pernah untuk teks |
| **Agen 1 sampai 6** | Satu agen dalam satu chat, selalu bersama namanya | `agent-n` | `agent-n-lift` |
| **Kuning** | Butuh jawaban Anda sekarang | Tidak dipakai | `warn`, `warn-tint` |
| **Merah** | Gagal, atau akan menghilangkan pekerjaan | `guide` hanya untuk garis bantu | `danger`, `danger-tint` |
| **Hijau** | Hasil pemeriksaan yang baik, di daftar laporan saja | Tidak dipakai | `ok` |

```mermaid
flowchart TD
    A{Siapa pemilik tanda ini?} -- pengguna --> B[nila]
    A -- agen --> C[warna agen itu, dengan nama]
    A -- bukan siapa pun --> D{Butuh jawaban sekarang?}
    D -- ya --> E[warn]
    D -- tidak --> F{Gagal, atau menghapus pekerjaan?}
    F -- ya --> G[danger]
    F -- tidak --> H{Aksi utama di permukaan ini?}
    H -- ya --> I[act, satu saja]
    H -- tidak --> J[ink, ink-2 atau ink-3]
```

- **Agen tidak pernah nila atau jingga.** Di aplikasi sekarang, agen Langit berwarna biru yang mirip seleksi pengguna. Keenam warna baru berjarak 36° atau lebih dari nila di OKLCH, dan tidak memakai jingga atau merah.
- **Warna agen dibagikan menurut urutan kedatangan di chat**, bukan menurut nama. Label putih di atas keenamnya berasio 4,75 : 1 atau lebih.
- **Urutannya disusun untuk buta warna.** Pada simulasi protanopia dan deuteranopia, nila dan tiga agen pertama selalu berjarak 27 ΔE atau lebih. Agen keempat sampai keenam dapat menyerupai yang lain, bahkan nila. Karena itu nama dan bentuk wajib: tanda milik agen selalu membawa bilah atau label bernama, tanda milik Anda tidak pernah berbilah.
- **Warna tidak pernah sendirian.** Agen selalu punya nama, kesalahan selalu punya ikon dan kalimat, status simpan selalu berupa kata.
- **Permukaan berwarna hanya untuk pertanyaan.** `warn-tint` dipakai kartu izin, tawaran pemulihan, dan banner yang meminta tindakan. Di Home paling lebar 920; banner selebar jendela. Keterangan biasa memakai `raised`.
- **Keadaan yang hampir selalu ada tidak berteriak.** "Unsaved changes" berlaku hampir sepanjang hari kerja, jadi teksnya `ink-2` dengan titik jingga 6. Merah tersisa untuk simpan yang gagal dan salinan pengaman yang gagal.

**Kanvas.** `{colors.canvas}` adalah putih teduh, dipilih maintainer di [UXD-2](decisions-and-handoff.md#uxd-2--warna-kanvas). Frame putih terlihat tepinya, dan luminansnya 84% dari putih murni. Satu nilai untuk semua orang, tanpa pilihan di Settings. Di atasnya: `you` 4,7 : 1, `canvas-ink` 7,8 : 1, garis bantu dan keenam agen 4,0 : 1 atau lebih. Warna ini bukan isi dokumen dan tidak pernah ikut ekspor.

**Tema terang** (UIX-31) adalah kelas T. Token di sini sudah bernama menurut peran, jadi tema terang berarti satu set nilai baru, bukan komponen baru.

## Typography

**Satu keluarga: font antarmuka milik sistem.** Segoe UI Variable di Windows, SF Pro di macOS, font sistem di Linux. Alasannya: tajam di setiap skala, mencakup aksara pengguna, langsung ada, dan inilah yang dimuat host UI tanpa berkas tambahan. Karakter Nalarupa datang dari bilah, alas dan komposisi, bukan dari font yang harus dibawa.

| Peran | Ukuran / tinggi baris | Bobot | Dipakai untuk |
|---|---|---|---|
| `display` | 28 / 34 | 600 | Kalimat pembuka di Home. Satu per layar |
| `title` | 20 / 26 | 600 | Judul halaman migrasi dan laporan |
| `heading` | 16 / 22 | 600 | Judul dialog |
| `reading` | 14 / 21 | 400 | Percakapan, brief, dokumentasi di aplikasi |
| `control` | 13 / 18 | 400, 500, 600 | Semua kontrol, baris dan nilai. Ini ukuran dasar |
| `small` | 12 / 16 | 400 | Satuan, waktu, keterangan. Ukuran terkecil |
| `code` | 12 / 18 | 400 | JSON, skrip, jalur, warna heksadesimal |

- **Tidak ada teks di bawah 12.** Aplikasi sekarang memakai 11 dan 10.
- Bobot 600 untuk judul seksi, 500 untuk tombol dan nama, 400 untuk sisanya. Tebal tidak pernah berubah saat hover.
- Kalimat biasa, bukan Huruf Besar Tiap Kata, dan tidak ada label kapital.
- Bacaan panjang paling lebar 65 karakter. Nama dipotong di akhir, jalur berkas dipotong di tengah, angka tidak pernah dipotong. Teks yang dipotong selalu punya tooltip berisi teks penuh.
- Angka yang berubah memakai digit selebar sama. Host 0.0.25 hanya mendokumentasikan `tabular_digits` dan `letter_spacing` untuk Android. Karena itu rancangan ini **tidak memakai letter spacing** di antarmuka, dan digit Segoe UI di Windows diperiksa di TV-2.

## Layout & Spacing

Kelipatan 4. Jarak di dalam kelompok 8, antar kelompok 12, tepi panel 12, tepi dialog 20.

| Jendela | Panel kiri | Panel kanan | Kanvas bebas | Aplikasi sekarang |
|---|---|---|---|---|
| 1024 × 640 | 264 | 240 | 520 × 568 | 476 × 596 |
| 1440 × 900 | 312 | 240 | 888 × 828 | 892 × 856 |
| 1920 × 1080 | 312 | 240 | 1368 × 1008 | 1372 × 1036 |

- Batasnya satu: di bawah lebar 1280 panel kiri memakai ukuran ringkas. Panel kanan selalu 240, karena isinya terbukti muat di sana.
- **Bilah atas mengikuti kolom di bawahnya.** Blok identitas (Home, nama, status simpan) selebar panel kiri bawaan dan tidak ikut memanjang. Alat mulai tepat di tepi kanvas. Nama atau status yang panjang dipotong di dalam bloknya, jadi alat tidak pernah bergeser.
- Panel kiri dapat ditarik 240 sampai 420, panel kanan 240 sampai 360. Kanvas tidak pernah lebih sempit dari 360: bila tarikan melewatinya, tarikan berhenti. Saat jendela mengecil, lihat [Responsive](EXPERIENCE.md#responsive-and-platform).
- Satuan adalah titik logis. Garis dan alas dibulatkan ke piksel perangkat: `max(1, round(lebar × skala))`, supaya tajam di 125% dan 150%.
- Baris dan kontrol 28. Sasaran klik paling kecil 24 × 24, termasuk mode di dalam field dan petak perataan (25 × 30). Sakelar 32 × 18 memakai seluruh barisnya sebagai sasaran. Pengecualiannya handle di kanvas: 8 terlihat, 18 dapat ditekan, karena sasaran yang lebih besar menutupi benda kecil, dan nilainya selalu dapat diketik di Inspector. Tombol di bilah saling bersentuhan, jadi tooltip tidak berkedip di sela-selanya.
- **Kepadatan disengaja.** Inspector menampilkan komponen, posisi, ukuran, rotasi, radius, opacity, layout, fill dan judul Stroke tanpa menggulir pada tinggi 640. Panel kanan tidak punya baris judul, karena hanya berisi satu hal. Yang jarang dipakai muncul lewat tombol tambah di judul seksi.

## Elevation & Depth

Kedalaman punya dua cara, tidak pernah bersamaan:

| Lapisan | Cara | Nilai |
|---|---|---|
| Panel ke kanvas, seksi ke seksi | Garis | 1, `line` |
| Menu, popover, pesan | Cincin dan bayangan | Cincin putih 9%, bayangan hitam: blur 24, turun 8, alpha 0,36 |
| Dialog | Cincin, bayangan, tirai | Bayangan: blur 48, turun 16, alpha 0,48. Tirai hitam hangat 56% |

Tidak ada blur latar. Host hanya menyediakannya di macOS, dan tidak ada isi di balik panel yang perlu terlihat.

## Shapes

- `tick` 3 untuk swatch, badge dan label agen. `control` 5 untuk kontrol. `pop` 8 untuk kartu, menu dan pesan. `dialog` 12.
- Radius bersarang dihitung: radius dalam = radius luar − jarak. Contoh: tombol di dalam menu beradius 8 dengan tepi 4 memakai 4.
- Panel, baris daftar dan baris status tidak membulat. Bentuk pil tidak dipakai kecuali sakelar.

### Ikonografi

- Satu set garis: Lucide yang sudah ada di `app/assets/icons`, grid 24, digambar 16 dengan garis 1,75, warna `ink-2`. Di baris daftar 14.
- Ikon buatan sendiri hanya untuk konsep Nalarupa: bilah, kawung terisi, kawung garis, dan petak perataan.
- Ikon tanpa teks hanya untuk alat dan aksi yang berulang, dan selalu punya nama aksesibilitas serta tooltip berisi pintasannya. Aksi yang jarang ditulis dengan kata.
- Satu konsep, satu ikon. Jam berarti "menunggu". Jam mundur berarti "salinan pemulihan". Perisai berarti "minta izin".

## Components

Lihat semuanya sekaligus di [lembar komponen](mockups/kit.html) ([gambar](mockups/png/15-komponen.png)). Perilakunya ada di [EXPERIENCE.md#component-patterns](EXPERIENCE.md#component-patterns).

### Tombol

Untuk aksi. Pindah tempat memakai baris atau tab, bukan tombol. Varian: `button-primary`, `button`, `button-quiet`, `button-danger`, `button-stop`, `icon-button`. **Tidak ada varian lain.**

| Varian | Kapan | Contoh |
|---|---|---|
| `button-primary` | Satu aksi yang paling mungkin diinginkan di dialog atau halaman itu. Paling banyak satu | "Save" di dialog, "Open copy" di Home |
| `button` | Bawaan, termasuk Save di bilah atas dan aksi di banner serta pesan | "Go to main", "Cancel" |
| `button-quiet` | Pendamping yang boleh terlewat | "Show changes", "Show in folder" |
| `button-danger` | Langsung menghilangkan pekerjaan yang tidak dapat di-undo | "Don't save", "Discard copy" di dialog konfirmasinya. "Discard copy…" yang membuka dialog itu memakai `button-quiet` |
| `button-stop` | Hanya untuk Stop: ikon persegi dan kata, 80 × 24. Lebarnya tetap untuk "Stop", "Stop all" dan "Stopping…" (`ink-3`, karena itu kabar, bukan kontrol mati), supaya letaknya dapat dihafal | "Stop", "Stop all" |

- **Ukuran kecil** (24, teks 12) hanya di dalam kartu, baris panel, pesan, banner dan baris status. Di bilah atas, dialog dan Home selalu 28 atau 32.
- Di atas `raised`, tombol memakai `button-on-raised`. Tanpa itu tombolnya tidak terlihat.
- Di atas `warn-tint`, tombol memakai `button-on-question`: isi `raised` dengan garis tepi `ink-3`, karena beda isinya sendiri hanya 1,07 : 1.
- **Kartu izin tidak punya tombol utama.** "Deny" dan "Allow once" setara, supaya warna tidak mendorong jawaban.
- Tombol yang menghilangkan pekerjaan berada di sisi kiri dialog, jauh dari aksi utama.
- Benar: `Don't save` (danger, kiri) … `Cancel`, `Save` (utama). Salah: `Cancel`, `Save`, `Don't save` berjajar dengan bobot sama.

### Field

Isi `well` dan **satu garis alas** di bawah, bukan kotak penuh. Kotak penuh menggambar empat garis untuk setiap field, dan Inspector memuat belasan field sekaligus. Garis alas berasio 3,3 : 1 terhadap isi field dan 3,7 : 1 terhadap panel.

| Keadaan | Tampilan |
|---|---|
| Diam, hover | Alas 1, lalu isi menjadi `hover` dan alas menjadi `ink-3`, supaya kontrasnya tetap di atas 3 : 1 |
| Mengedit | Cincin fokus menggantikan alas |
| Campuran | Teks "Mixed" warna `ink-3` |
| Terikat variabel | Nama variabel menggantikan nilainya, swatch bulat untuk warna. Nilainya tampil saat field diedit, dan ada di nama aksesibilitas |
| Menunggu agen | Nilai baru tampil penuh, alas putus-putus `you-lift` tebal 2, ikon jam |
| Tidak diterima | Alas `danger` tebal 2, kalimat di bawahnya, nilai lama disebut |
| Mati | Tanpa isi, teks `ink-off` |
| Hanya-baca | Tanpa isi dan tanpa alas, teks `ink-2`, supaya nilainya tetap terbaca. Semua kontrol lain di panel itu mati |

Satu huruf atau ikon di kiri adalah gagang geser angka. Di kanan ada satu dari dua hal, dan keduanya tampak berbeda:

- **Satuan** ("100%", "12") hanya keterangan: teks `ink-3`.
- **Mode** ("Fixed", "Hug", "Fill", "Packed") adalah pilihan: kotak kecil `field-mode` yang membuka menu.

Bila angkanya lebih dari lima huruf, kata modenya menyusut menjadi panah 24. Angkanya tidak pernah dipotong.

### Tab, segmented, sakelar

- **Tab** mengganti isi panel. Aktif ditandai alas. Dipakai untuk Agent, Layers, Slides.
- **Segmented** memilih satu dari 2 sampai 6 nilai pendek. Yang terpilih mendapat isi `hover` **dan garis tepi `line-strong`**, karena beda isinya sendiri hanya 1,2 : 1. Lebih dari 6: pakai menu.
- **Yang menyala memakai `you-lift`**, karena itu pilihan Anda. Jingga hanya untuk aksi dan alas. Ini berlaku juga untuk petak perataan.
- **Sakelar** untuk nyala atau mati yang langsung berlaku. **Kotak centang** untuk pilihan yang baru berlaku setelah tombol ditekan.

### Baris

| Keadaan | Tampilan |
|---|---|
| Hover | `press`, ikon mata muncul |
| Terpilih | `you-tint` dan garis kiri 2 `you-lift`. Hover, tekan dan fokus tidak mengganti isinya |
| Fokus keyboard | Bingkai 2 `you-lift` **di sisi dalam** baris, supaya tidak terpotong tepi panel |
| Halaman yang terbuka | Isi `raised`, nama 500, tanda centang di kanan |
| Tersembunyi | Teks `ink-3`, ikon mata tercoret tetap terlihat. Bukan `ink-off`, karena barisnya tetap dapat dipakai |
| Sasaran lepas | Di antara baris: garis 2 di tepi. Masuk ke dalam: bingkai **putus-putus** 2 `you-lift` di sisi dalam. Putus-putus karena belum terjadi, dan supaya berbeda dari fokus |

Warna baris berganti seketika, tanpa transisi.

### Bagian kecil yang dipakai bersama

| Bagian | Tampilan |
|---|---|
| Baris langkah di percakapan | Tinggi paling kecil 24. Ikon 16 di kiri: centang bila selesai, bilah bila berjalan, tanda seru bila gagal. Teks `ink-2`, yang berjalan `ink`, yang gagal `danger`. Durasi `small` `ink-3` rata kanan |
| Baris agen | Baris 28: bilah, nama 500 `ink`, keadaan `ink-2`, waktu `ink-3` rata kanan |
| Permintaan izin satu baris (jendela pendek) | Tinggi 36, isi `warn-tint`, perisai `warn`, "Bayu needs your answer", tombol kecil "Answer" |
| Chip di composer | `chip`, ikon 16 di kiri. Yang dapat dilepas punya silang 16 di dalam sasaran 24 |
| Kemajuan | Bilah `progress` di sebelah hitungannya. Bila sempit, bilahnya hilang dan hitungannya tinggal |
| Kartu slide | Nomor `small` di kiri, gambar menurut rasio framenya dengan radius `tick`, nama di bawah. Terpilih: `you-tint` dan cincin `you-lift` |
| Bilah presentasi | `menu` selebar isinya, 20 dari tepi bawah: sebelumnya, "1 / 12", berikutnya, Full screen, Exit |
| Pilihan satu dari beberapa di dialog | Kartu `well` beradius `pop` dengan `choice`; yang terpilih `you-tint` |

### Tanda di kanvas

![Edit pengguna menunggu, pratinjau agen berjalan](mockups/png/05-edit-menunggu.png)

*Kiri atas: edit Anda yang menunggu. Bawah: pratinjau Candra. Inspector dan baris status menyebut hal yang sama.*

| Tanda | Bentuk | Tebal |
|---|---|---|
| Seleksi Anda | Garis `you` dengan hairline putih di luarnya, supaya terbaca di atas karya gelap | 1,5 + 1 |
| Rentang teks saat fokus di Inspector | Garis bawah `you` 2,5 dengan sisi 1,5 dan hairline putih | 2,5 |
| Kursor agen | Bilah 20 × 24 tanpa alas, diputar, tepi putih. Label nama di kanan bawahnya | – |
| Agen yang diam | Label dengan bilah 9 × 12, di baris judul frame terakhir yang disentuhnya, rata kanan | – |
| Agen di luar pandangan | Label 26 dengan bilah 12 × 16 yang menunjuk arahnya, di tepi kanvas | – |
| Handle | Persegi putih 8, tepi `you`. Handle tengah hilang bila sisi di layar kurang dari 40 | 1 |
| Edit Anda yang menunggu | **Gambar objeknya di posisi baru**, dibingkai putus-putus `you` dan putih, label "Waiting for Candra". Gambar di tempat lama tinggal 30% | 1,5 |
| Pratinjau agen | Putus-putus warna agen dan putih bergantian | 1,5 |
| Pratinjau agen: akan dihapus | Bingkai putus-putus yang sama di tempat objek itu, label "Removing" | 1,5 |
| Baru disimpan agen | Garis utuh warna agen dengan hairline putih, hilang setelah 0,9 detik | 1,5 + 1 |
| Lihat perubahan, milik agen | Garis yang sama, menetap, dengan bilah kecil di luar sudut kiri atas. **Hanya objek terluar**; anaknya ditandai saat barisnya di daftar ditunjuk | 1,5 + 1 |
| Tepi setiap frame teratas | Garis `canvas-line` | 1 |
| Lihat perubahan, sudah Anda ubah | Garis `you`, tanpa bilah, label "You edited this" | 1,5 + 1 |
| Garis bantu | `guide` | 1 |

**Aturan bentuk: putus-putus berarti belum menjadi isi dokumen. Garis utuh berarti sudah.** Aturan ini berlaku untuk pengguna dan agen. Pola putus-putus: 5 warna, 4 putih. Putihnya bagian dari pola, bukan garis di belakangnya, supaya tetap terbaca putus-putus di atas karya gelap.

- **Agen yang diam tidak berdiri di atas karya.** Kursor bernama selalu ada selama agen bekerja (AGT-35), tetapi hanya berada di atas karya selama ia menyentuh objek. Saat berpikir, memeriksa, menunggu, atau butuh jawaban, ia menepi menjadi label berbilah di baris judul frame. Provider yang diam dapat menahannya beberapa menit, tepat saat Anda ingin menilai hasilnya.
- **Satu-satunya yang dipudarkan** adalah tempat lama dari edit yang menunggu, dan objek yang Anda hapus selama menunggu. Tanpa itu satu objek tampak menjadi dua.
- **Tidak ada sapuan warna di atas karya.** Aplikasi sekarang menutup seluruh frame dengan cahaya ungu dan jingga selama agen bekerja, tepat saat pengguna ingin menilai warnanya.
- Label agen: tinggi 20, satu per agen, bukan tombol. Yang menempel di tepi kanvas dapat ditekan, jadi tingginya 26. Label pindah sisi di dekat tepi kanvas. Mulai empat agen, label hanya memuat nama, kecuali yang butuh jawaban. Bila dua label masih bertabrakan, yang belakangan digeser ke bawah.
- Paling banyak **30** objek bertanda sekaligus. Di atas itu, satu kotak gabungan dengan jumlah, misalnya "143 layers". Sebabnya batas host: 256 goresan per kanvas, dan satu kotak putus-putus dua warna memakai delapan. Tanda agen digambar di kanvasnya sendiri, supaya seleksi dan tepi frame tidak ikut kehabisan.

### Dialog, pesan, banner

- **Dialog** 440 sampai 540, pengaturan 720 sampai 800. Judul berupa pertanyaan atau pernyataan lengkap. Satu lapis saja.
- **Pesan** 344 di kanan bawah kanvas, paling banyak tiga. Bilah "Showing changes" di tengah bawah, supaya nama frame tidak tertutup.
- **Banner** satu baris di bawah bilah atas, untuk keadaan dokumen yang menetap.

### Keadaan interaksi

| Keadaan | Aturan |
|---|---|
| Hover | Permukaan naik satu tingkat. Bukan garis, bukan perbesaran |
| Tekan | `press`, dan teks tombol utama tetap |
| Fokus keyboard | Cincin 2 `you-lift`, jarak 1. **Sementara, pada tombol:** cincin bawaan host, putih 1,5, sampai host dapat mengaturnya ([batas host](decisions-and-handoff.md#batas-host)). Di baris dan field: di sisi dalam, sudah dapat dibuat. Di kanvas: garis 2 `you` di sisi dalam tepi kanvas |
| Mati | Warna `ink-off`, bukan transparansi. Hanya untuk kontrol yang tidak dapat dipakai, tidak pernah untuk kabar. Kontrolnya tetap dapat difokus, dan [menyebut alasannya](EXPERIENCE.md#fokus) |
| Sibuk | Label berganti menjadi kata kerja berjalan, misalnya "Saving…". Lebar tombol tetap |

### Gerak

Gerak menjawab "dari mana ini datang" atau "apakah tekanan saya diterima". Di luar itu tidak ada gerak.

| Token | Masuk / keluar | Kurva | Dipakai untuk |
|---|---|---|---|
| `tint` | 120 / 120 ms | ease-out | Warna tombol dan field |
| `pop` | 150 / 110 ms | keluar cepat | Menu dan popover, dari titik pemicunya, skala 0,97 |
| `sheet` | 200 / 140 ms | keluar cepat | Dialog dan tirainya bersama, pesan |
| `camera` | 220 ms | masuk dan keluar halus | Zoom ke seluruh isi, pergi ke agen |
| `agent` | 240 ms | masuk dan keluar halus | Bilah berpindah |
| `kept` | tahan 900 ms, pudar 200 ms | linear | Garis "baru disimpan" |
| `insert` | 180 ms | keluar cepat | Layer baru buatan agen muncul: naik 6 dan memudar masuk (GFX-24). Semua layer dalam satu langkah bersama, tanpa bergiliran |

- **Aksi dari keyboard tidak beranimasi.** Hasilnya tampil di frame berikutnya.
- Sorotan menu dan daftar tidak beranimasi.
- Bilah agen yang diam benar-benar diam. Tidak ada ayunan, denyut, jejak atau riak.
- Pegas host dipakai tanpa pantulan, dengan durasi di atas.
- **Reduced motion** mematikan semuanya, termasuk pudar (UIX-28). Di host berarti `MotionPref.Instant`, bukan `Reduced`, karena `Reduced` tetap menjalankan pudar dan gulir. Bilah langsung berada di tempat baru, dan garis "baru disimpan" tampil 1,5 detik lalu hilang.

### Mewujudkan di host Blood

Dibaca dari `pkg/ui` v0.0.25, belum dijalankan. Kemampuan yang kosong ada di [batas host](decisions-and-handoff.md#batas-host).

| Rancangan | Cara di host |
|---|---|
| Warna hover dan tekan | `Style.hover_bg`, `pressed_bg` |
| Garis alas field dan tab | Persegi tersendiri. `border_w` hanya seragam di empat sisi |
| Bayangan | `shadow_blur`, `shadow_dy`, `shadow_alpha`. Hitam saja |
| Cincin fokus | Bawaan host: 1,5 pt warna teks 80%, 3,5 di luar kontrol, dan terpotong daerah gulir. Untuk baris dan field: garis tepi sendiri lewat `pressed_border`, yang juga menyala saat ditekan |
| Fokus dan tekan | Host mengecat kontrol yang berfokus dengan `pressed_bg`. Baris terpilih karena itu mengisi `pressed_bg` dan `hover_bg` dengan `you-tint` |
| Bobot | `FACE_REGULAR`, `FACE_MEDIUM`, `FACE_SEMIBOLD`, `FACE_MONO` |
| Teks terpotong | `EllipsisEnd` dan `EllipsisMiddle`, hanya di tata letak `ui.tokens`. Nama aksesibilitas selalu memuat teks penuh |
| Putus-putus | `dash_period` di `ui.canvas`. Kanvas host hanya punya garis, jadi satu kotak adalah empat garis |
| Ikon SVG | Digambar rasterizer sendiri per skala, atau goresan kanvas |

## Do's and Don'ts

| Lakukan | Jangan |
|---|---|
| Rujuk token menurut peran: `{colors.ink-2}` | Menulis heksadesimal di kode tampilan |
| Satu `button-primary` per permukaan | Dua tombol jingga berdampingan |
| Tulis keadaan sebagai kata: "Unsaved changes" | Mengandalkan titik berwarna |
| Beri nama agen di sebelah warnanya | Titik warna tanpa nama |
| Garis putus-putus untuk yang belum menjadi isi dokumen | Sapuan warna di atas karya |
| Tempat tetap untuk Stop, alat dan zoom | Teks yang panjangnya berubah di sebelah kiri tombol |
| `raised` untuk kartu di atas `panel` | Kartu di dalam kartu |
| Biarkan ruang kosong di panel | Mengisi panel kosong dengan ilustrasi atau daftar pintasan |
| Cincin fokus terlihat di setiap kontrol | Menghapus cincin karena "mengganggu" |
| Uji di 1024 × 640 lebih dulu, dengan nama panjang dan 30 halaman | Merancang di 1920 dengan isi yang rapi |
