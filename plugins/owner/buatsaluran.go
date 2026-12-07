package owner

import (
	"strings"

	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "buatsaluran",
		Alias:       []string{"createsaluran", "createnewsletter"},
		Description: "bikin saluran baru",
		Usage:       "buatsaluran <nama>|<deskripsi>",
		OwnerOnly:   true,
		Cooldown:    10,
	}, buatsaluranHandler)
}

func buatsaluranHandler(c *plugin.Ctx) error {
	raw := strings.TrimSpace(c.Text)
	if raw == "" {
		return tulis(c, "pakai: "+c.Prefix+"buatsaluran <nama>|<deskripsi>")
	}
	name, desc, _ := strings.Cut(raw, "|")
	name, desc = strings.TrimSpace(name), strings.TrimSpace(desc)
	if name == "" {
		return tulis(c, "nama saluran wajib diisi.")
	}
	jid, err := c.S.CreateChannel(name, desc)
	if err != nil {
		return tulis(c, "gagal bikin saluran: "+err.Error())
	}
	return tulis(c, "✅ saluran dibuat: "+jid)
}
