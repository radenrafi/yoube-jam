# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users
Teman-teman yang berkumpul di satu ruangan / satu WiFi (jam, nongkrong, pesta kecil). Mereka membuka web dari HP (mayoritas, inferred) atau laptop untuk menambah lagu, mengatur urutan, dan mengontrol playback. Satu orang adalah **host**: laptop yang benar-benar memutar suara ke speaker.

## Product Purpose
Jam YouTube untuk jaringan lokal. Host memutar audio lewat mpv + yt-dlp; semua orang mengelola satu antrian bersama secara real-time dan menonton video yang tersinkron (muted, opsional "Dengar di sini"). Sukses = siapa pun bisa menambah lagu dalam beberapa detik dan musik tidak pernah berhenti.

## Positioning
Suara keluar dari satu speaker host, bukan dari tiap HP; HP adalah remote bersama plus layar video tersinkron. Kontrol volume, EQ (EasyEffects), dan crossfade dua deck mpv langsung dari web.

## Operating Context
LAN, tanpa login. Host bisa mengunci fitur (playback, antrian, volume, EQ, chat) dan mengeluarkan anggota. Gabung lewat QR / URL LAN. Dipakai sambil ngobrol, sering di ruangan redup (inferred).

## Capabilities and Constraints
- Antrian: cari (yt-dlp), tempel link, tambah / putar berikutnya, drag urutan, hapus, kosongkan, riwayat.
- Playback: play/pause/seek/next/prev, crossfade 0–12 dtk.
- Audio host: volume + mute (wpctl), EQ 10 band + preset + bypass (EasyEffects 8.x).
- Chat room: teks dan emoji, riwayat sementara, moderasi host.
- Anggota: nama, daftar, kunci host, kick, link host bertoken.
- Video klien = YouTube IFrame muted, harus tetap satu instance agar sinkron.
- Stack: Go backend, Vue 3 + TypeScript wajib, Tailwind v4.

## Brand Commitments
- Nama "Yoube Jam"; ikon kotak rose `#f43f5e` dengan segitiga play.
- Bahasa antarmuka: Indonesia.
- Visual dipin user (2026-11-18): tema **Apple Liquid Glass**, gelap saja, blur + highlight (tanpa refraksi SVG).

## Evidence on Hand
Tidak ada testimoni atau data pengguna; jangan mengarang.

## Product Principles
1. Menambah lagu harus secepat mungkin dari HP.
2. Musik tidak boleh terputus karena UI (video & sinkron tetap jalan apa pun state layar).
3. Status (siapa host, apa yang dikunci, koneksi) selalu jelas.
4. Nyaman di desktop dan mobile.
