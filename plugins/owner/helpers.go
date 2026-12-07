// Package owner — command khusus owner: moderasi user, setelan bot, dan
// identitas. Semua handler di sini cuma jalan kalau pengirimnya owner.
package owner

import (
	"strconv"
	"strings"

	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

// digitsOnly — buang semua non-angka.
func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// normNum — nomor Indonesia ke bentuk 62xxx. "0812", "62812", "+62 812"
// semuanya keluar sama.
func normNum(raw string) string {
	n := digitsOnly(raw)
	if strings.HasPrefix(n, "0") {
		n = "62" + n[1:]
	}
	return n
}

// targetNum — nomor target dari argumen pertama.
func targetNum(c *plugin.Ctx) string {
	if len(c.Args) == 0 {
		return ""
	}
	return normNum(c.Args[0])
}

// validNum — panjang wajar nomor internasional.
func validNum(n string) bool {
	return len(n) >= 10 && len(n) <= 15
}

// isOwnerNum — nomor ada di daftar owner config.
func isOwnerNum(n string) bool {
	n = digitsOnly(n)
	for _, o := range config.Get().Owners {
		if digitsOnly(o) == n && n != "" {
			return true
		}
	}
	return false
}

func itoa(n int) string { return strconv.Itoa(n) }

// tulis — balas teks pendek, biar handler nggak perlu null-check error tiap
// baris.
func tulis(c *plugin.Ctx, text string) error {
	return c.S.SendText(c.In.Chat, text)
}
