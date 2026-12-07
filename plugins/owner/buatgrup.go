package owner

import (
	"strings"

	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "buatgrup",
		Alias:       []string{"creategroup", "newgrup"},
		Description: "bikin grup baru",
		Usage:       "buatgrup <nama> | <nomor,nomor>",
		Example:     "buatgrup Tim | 628xxx,628yyy",
		OwnerOnly:   true,
		Cooldown:    15,
	}, buatgrupHandler)
}

func buatgrupHandler(c *plugin.Ctx) error {
	raw := strings.TrimSpace(c.Text)
	if raw == "" {
		return tulis(c, "pakai: "+c.Prefix+"buatgrup <nama> | <nomor,nomor>")
	}
	name, rest, _ := strings.Cut(raw, "|")
	name = strings.TrimSpace(name)
	var members []string
	for _, part := range strings.FieldsFunc(rest, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		if n := normNum(part); validNum(n) {
			members = append(members, n)
		}
	}
	if name == "" || len(members) == 0 {
		return tulis(c, "nama dan minimal satu nomor wajib diisi.")
	}
	jid, err := c.S.CreateGroup(name, members)
	if err != nil {
		return tulis(c, "gagal bikin grup: "+err.Error())
	}
	return tulis(c, "✅ grup dibuat: "+jid)
}
