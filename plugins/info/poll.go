package info

import (
	"strings"

	"wa-go/internal/plugin"
)

// poll — jajak pendapat. Ini satu-satunya UI interaktif yang masih dirender
// WhatsApp buat akun biasa: opsi diketuk, hasil realtime, semua client kebaca.
// Dipakai buat nanya pilihan ke user kalau tombol asli nggak tersedia.
func init() {
	plugin.RegisterIn("info", plugin.Meta{
		Name:        "poll",
		Alias:       []string{"voting", "tanya"},
		Description: "jajak pendapat",
		Usage:       "poll pertanyaan? opsi1; opsi2; opsi3",
		Example:     "poll makan apa? nasi; mie; roti",
	}, pollHandler)
}

func pollHandler(c *plugin.Ctx) error {
	question, raw := "", ""
	if q := strings.TrimSpace(c.Text); q != "" {
		switch {
		case strings.Contains(q, "|"):
			i := strings.Index(q, "|")
			question, raw = q[:i], q[i+1:]
		case strings.Contains(q, "?"):
			i := strings.Index(q, "?")
			question, raw = q[:i+1], q[i+1:]
		case strings.Contains(q, ";"):
			i := strings.Index(q, ";")
			question, raw = q[:i], q[i+1:]
		default:
			question = q
		}
	}
	options := splitOptions(raw)
	if len(options) < 2 {
		options = []string{"setuju", "nggak"}
	}
	question = strings.TrimSpace(question)
	if question == "" {
		question = "lanjut?"
	}
	return c.S.SendPoll(c.In.Chat, question, options)
}

// splitOptions — "nasi; mie ;roti" → [nasi, mie, roti], buang yang kosong.
func splitOptions(raw string) []string {
	parts := strings.Split(raw, ";")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}
