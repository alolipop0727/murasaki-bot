// Package group — command grup: kelola member, setelan grup, tag.
package group

import (
	"strconv"
	"strings"

	"wa-go/internal/plugin"
)

func itoa(n int) string { return strconv.Itoa(n) }

func tulis(c *plugin.Ctx, text string) error { return c.S.SendText(c.In.Chat, text) }

// targets — nomor target dari argumen, mention, atau pesan yang di-reply,
// sudah dinormalisasi dan tanpa duplikat.
func targets(c *plugin.Ctx) []string {
	seen := map[string]bool{}
	var out []string
	add := func(raw string) {
		n := normNum(raw)
		if n == "" || seen[n] {
			return
		}
		seen[n] = true
		out = append(out, n)
	}
	for _, a := range c.Args {
		add(a)
	}
	for _, m := range c.In.Mentions {
		add(m)
	}
	add(c.In.Quoted)
	return out
}

func normNum(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	n := b.String()
	if strings.HasPrefix(n, "0") {
		n = "62" + n[1:]
	}
	return n
}

// report — ringkasan hasil aksi grup dalam satu pesan.
func report(c *plugin.Ctx, action string, ok, failed []string) error {
	var b strings.Builder
	b.WriteString("✅ " + action + " " + itoa(len(ok)))
	if len(ok) > 0 {
		b.WriteString(": " + strings.Join(ok, ", "))
	}
	if len(failed) > 0 {
		b.WriteString("\n❌ gagal: " + strings.Join(failed, ", "))
	}
	return tulis(c, b.String())
}
