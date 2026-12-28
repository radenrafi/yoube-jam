# Yoube Jam

Jam YouTube untuk jaringan lokal. Laptop host memutar video/audio lewat **mpv + yt-dlp**
(suara lewat PipeWire → EasyEffects → speaker). Semua orang di WiFi yang sama membuka web
dari HP/desktop untuk mengatur antrian, play/pause, seek, urutan, volume, dan EQ, sambil
menonton video yang tersinkron (muted, bisa "Dengar di sini").

## Kebutuhan host
- Linux + PipeWire (`wpctl`), Easy Effects 8.x (opsional, untuk EQ)
- `mpv`, `ffmpeg`, `yt-dlp` (versi terbaru, `yt-dlp -U`), Node (dipakai yt-dlp sebagai JS runtime)
- Go 1.26+, Node 20+ untuk build

## Build & jalan
```bash
./build.sh            # build frontend + server -> bin/youbejam
./bin/youbejam        # jalankan dari terminal desktop (perlu sesi PipeWire/EasyEffects)
```
Terminal menampilkan URL LAN untuk HP dan link host. Buka `http://localhost:8765` di laptop
host → otomatis jadi host (bisa mengunci kontrol, kick, lihat QR).

Flag berguna:
| flag | default | arti |
|---|---|---|
| `-addr` | `0.0.0.0:8765` | alamat listen |
| `-video` | `false` | tampilkan jendela video mpv di host (dengan crossfade, tiap ganti lagu membuka jendela baru di workspace aktif) |
| `-max-height` | `720` | resolusi maksimum yang diambil |
| `-mpv-args` | | argumen mpv tambahan, mis. `"--fs --screen=1"` |
| `-lyrics` | `true` | ambil lirik dari [LRCLIB](https://lrclib.net) (komunitas, gratis). Host mengirim artis, judul, dan durasi lagu yang sedang diputar ke lrclib.net; `-lyrics=false` untuk mematikan (tombol lirik disembunyikan di web) |
| `-bpm` | `true` | deteksi BPM tiap lagu (butuh `ffmpeg`) agar crossfade otomatis menyamakan tempo lagu berikutnya, lalu kembali normal; ketukannya juga diselaraskan (beat sync), jadi lagu berikutnya masuk tepat di ketukan (juga saat Next ditekan). Ada tombol "Sinkron BPM" di tab Audio; `-bpm=false` mematikan deteksi |
| `-waveform` | `true` | bar posisi lagu digambar sebagai waveform dari audio asli (butuh `ffmpeg`); dibaca dari file audio yang sudah diunduh host, hasilnya disimpan di `<data>/waveform`. `-waveform=false` mematikan (bar jadi garis rata) |
| `-spectrum` | `true` | bar visualizer di bawah video: host menguraikan audio lagu yang diputar dan lagu berikutnya sekali (butuh `ffmpeg`, dari file audio yang sama dengan waveform), lalu klien menggambar 32 bar sesuai posisi lagu, jadi tetap pas saat seek dan jeda dan jalan di OS apa pun (tanpa `pw-record`). Hasil disimpan di `<data>/spectrum`. Ada tombol "Bar visualizer" per perangkat di Setelan; `-spectrum=false` mematikan |
| `-feed` | `true` | bagian "Untuk kamu" di tab Beranda: lagu pilihan dari apa yang didengar tiap perangkat. Selera dipelajari di browser (disimpan di perangkat itu saja); server hanya menerima beberapa id lagu dan channel berbobot lalu mengurutkan kandidat dari YouTube Mix lewat yt-dlp, tanpa menyimpan apa pun tentang siapa pun. `-feed=false` mematikan (tab Beranda hilang) |
| `-viz` | `true` | latar web bergerak mengikuti suara: host menangkap output audionya sendiri (`pw-record`, monitor sink default, hanya saat lagu diputar dan ada klien), menghitung 8 level frekuensi, dan mengirimnya ke klien. Ada tombol "Latar bergerak" per perangkat di tab Audio; `-viz=false` mematikan |
| `-djeq` | `true` | DJ EQ di tab Audio: slider Low/Mid/High (−26..+6 dB, 0 dB di tengah) + tombol Kill, gaya mixer DJ. Filter ffmpeg di kedua deck mpv, berubah langsung tanpa jeda, hanya memengaruhi musik (bukan suara lain di host). Setelan tetap antar lagu dan disimpan; dikunci bersama EQ. `-djeq=false` mematikan |
| `-soundboard` | `true` | tab Suara: efek suara dari [myinstants.com](https://www.myinstants.com) (trending + cari) diputar di speaker host lewat `pw-play` (atau `mpv`). Host mengunduh mp3 (maks 2 MB, disimpan di `<data>/sounds`) dan mengirim kata pencarian ke myinstants.com; tidak ada API resmi, jadi bergantung pada HTML situsnya. Host bisa mengunci tombolnya; `-soundboard=false` mematikan (tab disembunyikan) |
| `-cookies` | | file cookies YouTube (format Netscape), dipakai hanya saat YouTube menolak IP host; lihat [Cookies YouTube](#cookies-youtube) |
| `-sink` | `@DEFAULT_AUDIO_SINK@` | target `wpctl` untuk volume |
| `-eq-dir` | `~/.local/share/easyeffects/output` | folder preset EasyEffects |
| `-data` | `~/.local/share/youbejam` | lokasi `state.json` (antrian disimpan) |
| `-token` | acak | token host untuk device lain (`/?token=...`) |

## Cookies YouTube

Opsional, untuk saat YouTube menolak IP host ("Sign in to confirm you're not a bot"). Host tetap meminta sebagai tamu; baru setelah ditolak, unduhan lagu dan pencarian memakai cookies selama 30 menit, lalu kembali sebagai tamu. Kalau cookies juga ditolak, antrean ditahan seperti biasa. Cookies butuh Node (`-js-runtime`, sudah default): tanpa itu YouTube tidak memberi format audio ke akun. Tidak ada jaminan cookies selalu berhasil.

**Akun yang dipakai dengan yt-dlp bisa dibatasi atau di-ban, sementara atau permanen. Pakai akun cadangan.** Isi file ini setara dengan login ke akun itu: jangan dibagikan dan jangan ditaruh di repo.

1. Buka satu jendela incognito baru dan login ke YouTube.
2. Di tab yang sama buka `https://www.youtube.com/robots.txt`.
3. Ekspor cookies `youtube.com` dengan ekstensi "Get cookies.txt LOCALLY" (Chrome) atau "cookies.txt" (Firefox), lalu tutup jendela itu dan jangan dipakai lagi. YouTube mengganti cookies di tab yang masih terbuka, jadi cookies dari jendela biasa cepat tidak berlaku.
4. Simpan misalnya di `~/.config/youbejam/cookies.txt`, jalankan `chmod 600` pada file itu, lalu mulai server dengan `-cookies ~/.config/youbejam/cookies.txt`.

## Chat

Tab **Chat**: obrolan teks dan emoji untuk semua yang ada di room (maks 300 karakter, jeda 0,5 detik). Pesan baru muncul sebagai angka di tab dan cuplikan 3 detik. Riwayat (100 pesan terakhir) hanya di memori server: hilang saat restart dan tidak ditulis ke `state.json`. Host bisa mengunci chat, menghapus satu pesan, atau menghapus semuanya; log aktivitas hanya mencatat moderasi, bukan isi pesan.

## Vote playback

Host bisa menyalakan **Vote playback** di tab Orang (bagian Kontrol host). Saat aktif, permintaan tamu untuk putar, jeda, geser posisi, lagu berikutnya/sebelumnya, dan "putar sekarang" baru dijalankan setelah disetujui lebih dari separuh orang yang terhubung (pengaju sudah terhitung setuju). Vote berlangsung 30 detik, satu per satu, dan batal bila lagunya sudah berganti. Tombol host tetap langsung jalan. Setiap tab/perangkat dihitung satu suara.

## Jumpscare & status fokus (khusus host)
Taruh gambar `jpg`, `png`, `gif`, atau `webp` di `<data>/jumpscare` (default `~/.local/share/youbejam/jumpscare/`), lalu tekan muat ulang di tab Orang. Suara (opsional) berupa `mp3`, `m4a`, `wav`, atau `ogg` di folder yang sama. Pilih gambar dan suara (atau "Tanpa suara"), kemudian tekan ikon hantu di nama seseorang atau "Jumpscare semua" (semua selain host). Gambar tampil layar penuh 3 detik dan suaranya diputar di perangkat target (dipotong setelah 3 detik); di layar yang bentuknya beda, tepi gambar terpotong. Volume mengikuti perangkat target, mode senyap iPhone bisa membisukannya, dan browser memblokir suara kalau halaman belum pernah disentuh sejak dibuka (gambarnya tetap muncul).

Di bawah tiap nama, host melihat "Fokus di web" atau "Tidak fokus". Artinya window/tab Yoube Jam sedang aktif atau tidak, bukan jaminan orangnya menatap layar (di desktop dua monitor, window yang terlihat tapi tidak diklik dihitung tidak fokus). Jumpscare ke orang yang tidak fokus ditahan di perangkatnya sampai dia kembali, maksimal 2 menit; kalau koneksinya sempat putus (mis. HP tidur), jumpscare itu hilang.

## Development
```bash
cd server && go run ./cmd/youbejam      # backend :8765
cd web && npm run dev                    # Vite :5173, proxy /ws & /api ke :8765
cd server && go test ./...               # test backend
cd web && npm run typecheck              # cek TypeScript
```

## Struktur
- `server/internal/room` — state tunggal + logika queue/playback (satu goroutine)
- `server/internal/hub` — WebSocket clients
- `server/internal/player` — kontrol mpv via JSON IPC
- `server/internal/ytdlp` — search, channel (cari channel, daftar videonya) & metadata
- `server/internal/jumpscare` — daftar gambar dan suara jumpscare di folder host
- `server/internal/audio` — volume (wpctl) & EQ (EasyEffects CLI + preset JSON)
- `web/src` — Vue 3 + TS; `api/protocol.ts` harus sama dengan `room/types.go`

## Catatan
- mpv memutar **tanpa** JS runtime yt-dlp: dengan JS (`--js-runtimes node`) URL stream ditolak 403 saat dibuka mpv/ffmpeg. Tanpa JS pun YouTube menolak (403) sekitar satu dari empat URL secara acak, jadi host mengunduh audio lagu yang sedang diputar dan lagu berikutnya ke `<data>/audio` (yt-dlp, dicoba ulang sampai 3 kali dengan URL baru), lalu mpv memutar file itu kalau sudah ada. Kalau URL gagal dibuka, server menunggu file itu lalu memutar dari situ, baru kemudian skip. Search/metadata tetap pakai `-js-runtime`.
- "Sign in to confirm you're not a bot" / HTTP 429 berarti YouTube membatasi alamat IP host, bukan lagunya. Semua request ke YouTube berhenti dulu (5 menit, naik sampai 30 menit kalau masih ditolak), antrean ditahan, dan lagu lanjut otomatis. Kalau host pindah ke internet lain, restart server supaya langsung dicoba lagi.
- Kalau suatu saat banyak video gagal lagi: `yt-dlp -U` (YouTube sering berubah).
- EQ custom ditulis sebagai preset "Yoube Jam Custom" lalu di-load. Volume & EQ berlaku untuk semua suara di OS host. DJ EQ (low/mid/high) hanya musik: isolator lavfi di mpv (crossover 3 band 250 Hz / 2,5 kHz, 48 dB/oktaf, + limiter) yang diubah lewat `af-command`. Boost benar-benar menaikkan band-nya, Kill membisukan band sepenuhnya.
- yt-dlp melanggar ToS YouTube; dipakai untuk keperluan pribadi di LAN.
