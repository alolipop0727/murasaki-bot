package owner

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"wa-go/internal/app"
	"wa-go/internal/human"
	"wa-go/internal/metrics"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "stats",
		Alias:       []string{"stat", "sys"},
		Description: "statistik bot",
		Usage:       "stats",
		OwnerOnly:   true,
	}, statsHandler)
}

func statsHandler(c *plugin.Ctx) error {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	var b strings.Builder
	b.WriteString("— STATS —\n")
	fmt.Fprintf(&b, "uptime    : %s\n", human.Duration(app.Uptime()))
	fmt.Fprintf(&b, "goroutine : %d\n", runtime.NumGoroutine())
	fmt.Fprintf(&b, "heap      : %s\n", human.Bytes(int64(m.HeapAlloc)))
	fmt.Fprintf(&b, "sys       : %s\n", human.Bytes(int64(m.Sys)))
	fmt.Fprintf(&b, "gc runs   : %d\n", m.NumGC)
	fmt.Fprintf(&b, "plugin    : %d\n", len(plugin.All()))
	sent, failed := metrics.Reads()
	fmt.Fprintf(&b, "autoread  : %d kirim / %d gagal\n", sent, failed)
	fmt.Fprintf(&b, "go        : %s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)

	path := os.Getenv("WA_SESSION_DB")
	if path == "" {
		path = "session.db"
	}
	if st, err := os.Stat(path); err == nil {
		fmt.Fprintf(&b, "session   : %s (%s)\n", path, human.Bytes(st.Size()))
	} else {
		fmt.Fprintf(&b, "session   : %s (belum ada)\n", path)
	}

	return c.S.SendText(c.In.Chat, strings.TrimRight(b.String(), "\n"))
}
