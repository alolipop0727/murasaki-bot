# wa-go

WhatsApp bot satu binary. Plugin-based, pola sama kayak botwa (`{meta, handler}`),
tapi tanpa Node, tanpa `node_modules`, tanpa runtime tambahan.

Go + [whatsmeow](https://github.com/tulir/whatsmeow). Satu file = satu command,
folder = kategori, menu dibangun sendiri dari registry — nambah fitur nggak
perlu nyentuh `menu.go`.

```
main.go                 flag: -config -pair -qr -test -list
internal/plugin/        kontrak plugin: Meta, Incoming, Ctx, Sender, registry
internal/wa/bot.go      implement Sender (upload + proto media + aksi akun)
internal/wa/handler.go  dispatcher: prefix, alias, ban, self-mode, chat-mode, admin grup, AFK, kuota, cooldown
internal/wa/login.go    sqlstore + pair/QR/Run + reject call
internal/config/        config json, Get() / Update() live
internal/limit/         kuota harian per nomor, reset 04:00 WIB
internal/state/         daftar ban + mode AFK, persist ke JSON
internal/metrics/       hit, latensi handler terakhir, read receipt
internal/sysinfo/       RAM / load / disk host dari /proc
internal/human/         format durasi, byte, tanggal, unicode bold
internal/app/           anchor uptime
plugins/<kategori>/     satu file satu command, daftar di init()
```

## fitur

- **58 command** di 5 kategori (download, media, info, owner), semua lewat registry.
- Menu otomatis: jumlah fitur, kategori, dan daftar command diambil dari plugin
  yang kedaftar. Nggak ada daftar manual yang bisa basi.
- Kuota harian per pengirim, reset jam 04:00 WIB, disimpan ke `limits.json`
  (restart nggak ngasih kuota baru). Owner bebas.
- Ban user, mode self, mode AFK — semuanya ditegakkan di dispatcher, bukan
  cuma di command.
- Auto read receipt, indikator menulis, reject panggilan masuk — bisa dimatikan
  dari chat tanpa restart.
- Caption menu dipotong otomatis ke plafon WhatsApp (1024) dengan dua tingkat
  kepadatan, jadi `.menu` selalu satu bubble foto.

## build

```sh
git clone <repo> && cd wa-go
export PATH=$PATH:/usr/local/go/bin
go build -o wa-go .
```

Butuh Go sesuai `go.mod` (sekarang 1.27). SQLite pakai driver pure-Go
(`modernc.org/sqlite`), jadi nggak perlu cgo/gcc. Cross-compile ke Linux dari
mana pun gampang.

## login

```sh
./wa-go -pair 628xxxxxxxxxx   # pairing code, masukin di WhatsApp → Perangkat tertaut
./wa-go -qr                   # QR di terminal
```

Sesi disimpan di `session.db`. Sekali login, seterusnya langsung nyambung.

## jalan

```sh
cp config.example.json config.json   # isi owners, prefix, identitas bot
./wa-go -config config.json
```

systemd:

```sh
cp wa-go.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now wa-go
journalctl -u wa-go -f
```

`Restart=always` — `.restart` dari chat cukup `os.Exit(1)`, systemd yang
nyalain lagi.

## config

`config.json`, dibaca sekali waktu start. Yang diubah lewat command owner
ditulis balik ke file ini (`config.Update`), dan langsung kepakai untuk pesan
berikutnya — nggak perlu restart.

| key | default | keterangan |
|---|---|---|
| `bot_name` | `Murasaki` | nama bot |
| `bot_version` | `0.0.1` | versi, tampil di menu |
| `owner_name` | `Owner` | nama owner di footer menu |
| `menu_photo` | `""` | URL foto menu (kosong = menu teks) |
| `menu_note` | `""` | catatan tambahan di footer menu |
| `timezone` | `Asia/Jakarta` | zona waktu buat jam, tanggal, reset |
| `user_limit` | `25` | kuota command per user per hari, `0` = tanpa limit |
| `limit_reset` | `04:00` | jam reset kuota (WIB) |
| `prefix` | `[".","!","/"]` | daftar prefix command |
| `owners` | `[]` | nomor owner, `628xxx` |
| `self_mode` | `false` | `true` = cuma owner yang dilayani |
| `chat_mode` | `all` | `all` / `group` / `private` — di mana bot aktif |
| `admin_only` | `false` | di grup, cuma admin yang dilayani |
| `locked_group` | `""` | kalau diisi, bot cuma aktif di grup itu |
| `anti_call` | `true` | tolak panggilan masuk otomatis |
| `auto_read` | `true` | centang biru otomatis |
| `send_typing` | `true` | indikator "sedang menulis" |
| `reply_on_error` | `true` | balas pesan error handler ke chat |
| `session_db` | `session.db` | file sesi WhatsApp |
| `log_level` | `INFO` | level log whatsmeow |
| `max_download_mb` | `96` | batas ukuran unduhan media |

File lain yang dibuat sendiri saat jalan:

- `session.db` — sesi WhatsApp
- `limits.json` — pemakaian kuota per nomor
- `state.json` — daftar ban + status AFK

Semuanya ditulis atomik (tmp + rename), aman dari crash di tengah tulis.

## command

### download
| command | alias | |
|---|---|---|
| `.facebook` | `fb`, `fbdl` | video Facebook (HD kalau ada) |
| `.instagram` | `ig`, `igdl` | foto/video/carousel, post & reel |
| `.tiktok` | `tt`, `tt3`, `ttdl` | video/audio/slide, opsi caption |
| `.twitter` | `tw`, `twdl`, `xdl` | video X/Twitter kualitas terbaik |

### media
| command | alias | |
|---|---|---|
| `.vo` | `viewonce`, `sekali` | kirim media sekali lihat |

### group
| command | alias | |
|---|---|---|
| `.kick` | `tendang` | keluarkan member |
| `.add` | `tambah` | tambah member |
| `.promote` | `jadiadmin` | jadikan admin |
| `.demote` | `cabutadmin` | cabut admin |
| `.mute` | `tutupgrup` | cuma admin yang bisa kirim |
| `.unmute` | `bukagrup` | semua member bisa kirim |
| `.open` | | buka grup |
| `.close` | | tutup grup |
| `.setnamegc` | `namagrup`, `setnamagrup` | ganti nama grup |
| `.setdeskgc` | `deskgrup`, `setdeskgrup` | ganti deskripsi |
| `.linkgc` | `linkgrup`, `invitelink` | link undangan grup |
| `.groupinfo` | `infogrup`, `gcinfo` | jumlah member & admin |
| `.listadmin` | `daftaradmin` | daftar admin |
| `.tagall` | `mentionall` | tag semua member |
| `.hidetag` | `ht`, `totag` | tag semua tanpa daftar |

### info
| command | alias | |
|---|---|---|
| `.menu` | `help`, `commands` | daftar command per kategori (`.menu <kategori>`) |
| `.ping` | `p` | cek bot hidup |
| `.poll` | `voting`, `tanya` | jajak pendapat, opsi dipisah `;` |
| `.uptime` | `up` | umur proses |

### owner (semua `owner_only`)

| command | alias | |
|---|---|---|
| `.ban` | `addban` | ban user dari bot |
| `.unban` | `delban` | buka ban |
| `.listban` | `banlist`, `listbanned` | daftar user dibanned |
| `.block` | `blokir` | blokir nomor WhatsApp |
| `.unblock` | `bukablokir` | buka blokir |
| `.join` | `joingrup`, `gabung` | masuk grup via link invite |
| `.leave` | `keluar` | keluar dari grup |
| `.buatgrup` | `creategroup`, `newgrup` | bikin grup: `nama \| nomor,nomor` |
| `.colongpp` | `getpp`, `pp` | ambil foto profil jadi gambar |
| `.autobio` | `setbio`, `gantibio` | ganti bio WhatsApp bot |
| `.anticall` | `antitelpon`, `antitelp` | tolak panggilan masuk `on`/`off` |
| `.botafk` | `afk`, `afkbot` | mode AFK, user lain cuma dapat alasan |
| `.self` / `.public` | | cuma owner / semua user |
| `.onlygc` | `onlygroup`, `hanyagrup` | bot cuma di grup |
| `.onlypc` | `onlyprivate`, `hanyapc` | bot cuma di chat pribadi |
| `.allchat` | `chatall`, `semuachat` | bot di grup & pribadi |
| `.onlyadmin` | `adminonly` | di grup cuma admin `on`/`off` |
| `.onlythisgrup` | `lockgrup`, `lockgroup` | kunci bot ke grup ini (toggle), balas link undangan |
| `.addowner` | `addown`, `setowner` | tambah owner |
| `.delowner` | `dedown` | hapus owner (nggak bisa habis semua) |
| `.ownerlist` | `listowner` | daftar owner |
| `.baca` | `read`, `markread` | tandai pesan ini sudah dibaca |
| `.ls` | `dir`, `listfile` | lihat isi folder + ukuran file |
| `.setthumb` | `setmedia` | atur foto menu: url / `reset` |
| `.buatsaluran` | `createsaluran`, `createnewsletter` | bikin saluran `nama\|deskripsi` |
| `.prefix` | `setprefix` | `add` / `del` / `set` / `reset` |
| `.autoread` | `autobaca` | centang biru `on`/`off` |
| `.autotyping` | `autoketik` | indikator menulis `on`/`off` |
| `.setlimitdefault` | `limitdefault` | ubah kuota harian |
| `.resetlimitdefault` | `limitreset` | balik ke 25 |
| `.ganti-namabot` | `setnamabot`, `setnamebot` | ganti `bot_name` |
| `.ganti-namaowner` | `setnamaowner`, `setownername` | ganti `owner_name` |
| `.restart` | `reboot` | restart proses |
| `.stats` | `stat`, `sys` | uptime, memori, goroutine, jumlah plugin |
| `.albumtest` | | diagnostik album 3 gambar |

## menu

`.menu` = satu bubble: foto + caption berisi kartu identitas, stats bot
(RAM, response, hit, fitur, uptime, server), stats user (limit, reset, nomor),
lalu index kategori:

```
› .menu download [4]
› .menu media [1]
› .menu info [4]
› .menu owner [28]
› .menu all
```

Baris index dibangun dari registry: kategori baru muncul sendiri beserta
jumlahnya. `.menu <kategori>` buka detail kategori itu, `.menu all` semua.

Caption WhatsApp mentok ~1024 rune, jadi ada dua tingkat:

- **detail** — `· .facebook (fb, fbdl) — unduh facebook`, dipakai kalau total
  masih di bawah plafon (misal `.menu download`).
- **padat** — `facebook`, satu command satu baris tanpa alias/deskripsi,
  dipakai otomatis waktu daftar penuh nggak muat (`.menu all`, `.menu owner`).
  Mode ini juga membuang footer dan garis penutup antar kategori demi ruang,
  jadi tetap satu bubble foto.

Kalau dua-duanya masih kelebihan, jatuh ke foto + kartu sapaan, daftar command
dikirim sebagai pesan teks terpisah. Nggak pernah dipotong server.

## nulis plugin

Satu file, satu `init()`. Nama folder = kategori.

```go
// plugins/info/halo.go
package info

func init() {
    plugin.RegisterIn("info", plugin.Meta{
        Name:        "halo",
        Alias:       []string{"hi"},
        Description: "balas halo",
        Cooldown:    3,
    }, haloHandler)
}

func haloHandler(c *plugin.Ctx) error {
    return c.S.SendText(c.In.Chat, "halo "+c.In.PushName)
}
```

Lalu blank-import paketnya di `main.go`:

```go
import _ "wa-go/plugins/info"
```

Yang boleh disentuh plugin cuma `Ctx`:

- `In` — `Chat`, `Sender`, `PushName`, `ID`, `Text`, `IsGroup`, `IsFromMe`,
  `IsOwner`, `IsAdmin`, `Timestamp`, `Mentions`, `Quoted`
- `Args`, `Text`, `Command` (alias yang diketik), `Prefix`
- `S` — `Sender`: kirim teks/gambar/video/audio/dokumen/album/view-once/poll,
  `Fetch`, `SelfJID`, `Block`, `JoinGroup`, `LeaveGroup`, `CreateGroup`,
  `ProfilePicture`, `SetBio`, `MarkRead`, `GroupInviteLink`, `CreateChannel`,
  `GroupParticipants`, `GroupMembers`, `SetGroupName`, `SetGroupDescription`,
  `SetGroupAnnounce`, `SetGroupLocked`, `SendMention`

`Meta.AdminOnly` bikin command cuma jalan kalau pengirim admin grup (owner
lolos). Gate-nya di dispatcher, bukan di handler.

Nggak ada import whatsmeow di plugin. Kalau butuh aksi akun baru, tambah method
ke interface `Sender` + implementasi di `internal/wa/bot.go` dan `testSender`
di `main.go`.

Kalau plugin butuh setelan yang bisa diubah dari chat, baca `config.Get()` di
dalam handler dan tulis lewat `config.Update(func(cf *config.Config){...})`.
Jangan simpan config di variabel global plugin — nggak akan ikut berubah.

## tes tanpa WhatsApp

```sh
./wa-go -list
./wa-go -test "tiktok https://vt.tiktok.com/xxxx nocp"
./wa-go -test "menu download"
./wa-go -test "ban 6281234567890"
```

`-test` pakai `Sender` palsu: payload cuma dicetak (`[video] 1.2 MB ...`,
`[block] 628xxx@s.whatsapp.net`), tapi unduhan media tetap HTTP beneran. Logika
plugin kebukti, koneksi WA nggak disentuh.

Saran waktu ngetes command yang nulis config/state: jalanin di direktori
terpisah dengan salinan `config.json`, biar config produksi nggak keubah.

```sh
mkdir -p /tmp/try && cp config.json /tmp/try/ && cd /tmp/try
/root/wa-go/wa-go -config config.json -test "prefix add #"
```

## catatan

- Akun WhatsApp personal men-strip tombol, list message, dan fake quoted
  message dari server. Command yang bergantung ke situ nggak ada di sini.
- `.ban` itu ban bot (user nggak dilayani), beda dari `.block` yang benar-benar
  memblokir nomor di WhatsApp.
- Nomor owner dicocokkan lewat beberapa bentuk JID (PN, LID, alt), karena
  WhatsApp sejak 2025 bisa ngirim DM pakai LID yang bukan nomor telepon.
