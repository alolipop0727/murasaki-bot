// Package info — command info: menu, ping, uptime, poll.
package info

import (
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	_ "time/tzdata" // database zona waktu ikut binary, biar WIB nggak bergantung host

	"wa-go/internal/app"
	"wa-go/internal/config"
	"wa-go/internal/human"
	"wa-go/internal/limit"
	"wa-go/internal/metrics"
	"wa-go/internal/plugin"
	"wa-go/internal/sysinfo"
)

func init() {
	plugin.RegisterIn("info", plugin.Meta{
		Name:        "menu",
		Alias:       []string{"help", "commands"},
		Description: "daftar command",
		Usage:       "menu [kategori|all]",
		Example:     "menu download",
	}, menuHandler)
}

// potongan kotak menu. ⌏ ⌎ ⌍ ⌌ = crop mark, ┉ garis, ┋ dinding kiri.
const (
	boxTL = "⌏"
	boxTR = "⌎"
	boxBL = "⌍"
	boxBR = "⌌"
	boxV  = "┋"
	boxH  = "┉"
	boxW  = 14
)

func boxTop() string    { return boxTL + strings.Repeat(boxH, boxW) + boxTR }
func boxBottom() string { return boxBL + strings.Repeat(boxH, boxW) + boxBR }
func boxClose() string  { return boxV + strings.Repeat(boxH, boxW) + boxBR }

func boxLine(s string) string {
	if s == "" {
		return boxV
	}
	return boxV + " " + s
}

// catRank — urutan tampil kategori. Yang nggak kesebut masuk paling bawah,
// urut abjad.
var catRank = map[string]int{
	"download": 0,
	"media":    1,
	"group":    2,
	"info":     3,
	"tools":    4,
	"owner":    5,
}

var catIcon = map[string]string{
	"download": "⤓",
	"media":    "🎞",
	"group":    "👥",
	"info":     "❖",
	"tools":    "🛠",
	"owner":    "👑",
}

// cache foto menu — sekali unduh per URL, dipakai terus sampai proses mati.
var (
	photoMu sync.Mutex
	photos  = map[string][]byte{}
)

// captionSafe — plafon keras caption media WhatsApp 1024 rune. Potong dikit
// buat jaga-jaga biar nggak ditolak server.
const captionSafe = 1010

func menuHandler(c *plugin.Ctx) error {
	cfg := config.Get()

	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	now := time.Now().In(loc)

	name := strings.TrimSpace(c.In.PushName)
	if name == "" {
		name = "kak"
	}

	filter, showAll := "", false
	if len(c.Args) > 0 {
		filter = strings.ToLower(c.Args[0])
		if filter == "all" || filter == "semua" {
			filter, showAll = "", true
		}
	}

	head := menuHead(c, cfg, now, name)
	body, err := menuBody(c, cfg, filter, showAll, false)
	if err != nil {
		return err
	}
	// kalau daftar kepanjangan, ulang versi padat (nama command doang) biar
	// tetap satu bubble. Detail per kategori tetap ada di `.menu <kategori>`.
	if len([]rune(head+"\n"+body)) > captionSafe {
		if compact, cerr := menuBody(c, cfg, filter, showAll, true); cerr == nil {
			body = compact
		}
	}
	full := head + "\n" + body

	if url := strings.TrimSpace(cfg.MenuPhoto); url != "" {
		if data := menuPhoto(c, url); len(data) > 0 {
			// satu bubble kalau caption masih di bawah plafon
			if len([]rune(full)) <= captionSafe {
				return c.S.SendImage(c.In.Chat, data, "image/jpeg", full)
			}
			if err := c.S.SendImage(c.In.Chat, data, "image/jpeg", head); err != nil {
				return err
			}
			return c.S.SendText(c.In.Chat, body)
		}
	}
	return c.S.SendText(c.In.Chat, full)
}

// menuHead — kartu identitas + stats bot + stats user, semua dalam satu kotak
// biar bisa nempel sebagai caption foto tanpa kepotong.
func menuHead(c *plugin.Ctx, cfg *config.Config, now time.Time, name string) string {
	salam, emoji := greeting(now.Hour())

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	srv := sysinfo.Read()
	st := limit.Peek(c.In.Sender, c.In.IsOwner)

	lines := []string{
		boxTop(),
		boxLine(human.UniBold(botLabel(cfg))),
		boxLine(salam + ", " + name + " " + emoji),
		boxLine(human.DateShortID(now) + " · " + now.Format("15:04") + " " + now.Format("MST")),
		boxClose(),

		boxLine(fmt.Sprintf("⚙ up %s · ram %s · resp %s",
			human.Duration(app.Uptime()), human.Bytes(int64(m.HeapAlloc)), latensi())),
		boxLine(fmt.Sprintf("⚙ %d fitur · hit %d · srv %s",
			len(plugin.All()), metrics.Hits(), serverLine(srv))),
		boxClose(),

		boxLine("👤 " + name + " · " + orKosong(c.In.Sender, "-")),
		boxLine(fmt.Sprintf("limit %s · reset %s (%s)", limitLine(st), countdown(time.Until(st.ResetAt)), cfg.LimitReset)),
		boxBottom(),
	}
	return strings.Join(lines, "\n")
}

// greeting — pembagian waktu orang Indonesia, bukan 00-12 / 12-24.
func greeting(h int) (string, string) {
	switch {
	case h >= 4 && h < 11:
		return "Selamat pagi", "🌅"
	case h >= 11 && h < 15:
		return "Selamat siang", "☀️"
	case h >= 15 && h < 18:
		return "Selamat sore", "🌇"
	}
	return "Selamat malam", "🌙"
}

func menuBody(c *plugin.Ctx, cfg *config.Config, filter string, showAll, compact bool) (string, error) {
	all := plugin.All()

	byCat := map[string][]*plugin.Plugin{}
	var cats []string
	for _, p := range all {
		if filter != "" && !strings.Contains(strings.ToLower(p.Meta.Category), filter) {
			continue
		}
		if _, seen := byCat[p.Meta.Category]; !seen {
			cats = append(cats, p.Meta.Category)
		}
		byCat[p.Meta.Category] = append(byCat[p.Meta.Category], p)
	}
	if len(cats) == 0 {
		return "", fmt.Errorf("kategori %q kosong", filter)
	}
	sort.Slice(cats, func(i, j int) bool {
		ri, oki := catRank[cats[i]]
		rj, okj := catRank[cats[j]]
		if oki != okj {
			return oki
		}
		if oki && ri != rj {
			return ri < rj
		}
		return cats[i] < cats[j]
	})

	// index utama: satu baris per kategori, jumlahnya dari registry. Nambah
	// plugin = barisnya muncul sendiri, nggak ada yang diedit manual.
	if filter == "" && !showAll {
		lines := []string{boxTop()}
		for _, cat := range cats {
			lines = append(lines, boxLine(fmt.Sprintf("› %smenu %s [%d]", c.Prefix, cat, len(byCat[cat]))))
		}
		lines = append(lines,
			boxLine(fmt.Sprintf("› %smenu all", c.Prefix)),
			boxBottom(),
		)
		return strings.Join(lines, "\n"), nil
	}

	lines := []string{boxTop()}
	if filter != "" {
		lines = append(lines, boxLine("filter *"+filter+"*"))
	}

	for _, cat := range cats {
		icon := catIcon[cat]
		if icon == "" {
			icon = "✧"
		}
		if compact {
			// mode padat: header kategori minimal, tanpa hitungan (angkanya
			// udah ada di index) demi ruang caption.
			lines = append(lines, boxLine(icon+" "+strings.ToUpper(cat)))
		} else {
			lines = append(lines, boxLine(fmt.Sprintf("%s *%s* · %d", icon, strings.ToUpper(cat), len(byCat[cat]))))
		}
		if compact {
			// satu command satu baris, nama doang. Alias + deskripsi bikin
			// daftar nggak muat di caption; detailnya tetap ada di
			// `.menu <kategori>`.
			for _, p := range byCat[cat] {
				// tanpa "· ": 43 command × 2 rune itu yang bikin lewat plafon
				lines = append(lines, boxLine(p.Meta.Name))
			}
		} else {
			for _, p := range byCat[cat] {
				row := "· " + c.Prefix + p.Meta.Name
				if len(p.Meta.Alias) > 0 {
					row += " (" + strings.Join(p.Meta.Alias, ", ") + ")"
				}
				if p.Meta.OwnerOnly {
					row += " 🔒"
				}
				if p.Meta.Description != "" {
					row += " — " + p.Meta.Description
				}
				lines = append(lines, boxLine(row))
			}
		}
		if !compact {
			lines = append(lines, boxClose())
		}
	}

	if compact {
		// nggak ada footer: index di `.menu` yang jelasin navigasi, dan tiap
		// rune di sini diperebutin sama daftar command.
		lines = append(lines, boxBottom())
	} else {
		lines = append(lines,
			boxLine("🔒 owner · "+orKosong(cfg.OwnerName, "Owner")),
			boxLine("› "+c.Prefix+"menu [kategori] / "+c.Prefix+"menu all"),
			boxBottom(),
		)
	}

	return strings.Join(lines, "\n"), nil
}

func botLabel(cfg *config.Config) string {
	name := strings.TrimSpace(cfg.BotName)
	ver := strings.TrimSpace(cfg.BotVersion)
	if ver == "" || strings.Contains(name, "v"+ver) {
		return name
	}
	return name + " v" + ver
}

func field(key, val string) string {
	return fmt.Sprintf("%-9s: %s", key, val)
}

func latensi() string {
	d := metrics.Latency()
	if d <= 0 {
		return "—"
	}
	return fmt.Sprintf("%d ms", d.Milliseconds())
}

func serverLine(s sysinfo.Server) string {
	return fmt.Sprintf("%.1f/%.1fG · ld %.2f · dk %d%%",
		float64(s.MemUsed)/(1<<30), float64(s.MemTotal)/(1<<30),
		s.Load1, s.DiskPct())
}

func limitLine(st limit.State) string {
	if st.Exempt || st.Max <= 0 {
		return "∞"
	}
	return fmt.Sprintf("%d/%d", st.Used, st.Max)
}

// countdown — sisa waktu tanpa detik; buat hitungan jam nggak perlu presisi.
func countdown(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	d = d.Truncate(time.Minute)
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	switch {
	case h >= 24:
		return fmt.Sprintf("%dd %dh", h/24, h%24)
	case h > 0:
		return fmt.Sprintf("%dh %dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}

// menuPhoto — unduh foto menu sekali, simpan di memori. Gagal = string kosong,
// menu tetap jalan sebagai teks.
func menuPhoto(c *plugin.Ctx, url string) []byte {
	photoMu.Lock()
	data, ok := photos[url]
	photoMu.Unlock()
	if ok {
		return data
	}
	data, err := c.S.Fetch(url)
	if err != nil || len(data) == 0 {
		return nil
	}
	photoMu.Lock()
	photos[url] = data
	photoMu.Unlock()
	return data
}

func orKosong(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}
