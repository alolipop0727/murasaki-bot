package group

import (
	"strings"

	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "setdeskgc",
		Alias:       []string{"deskgrup", "setdeskgrup"},
		Description: "ganti deskripsi grup",
		Usage:       "setdeskgc <deskripsi>",
		GroupOnly:   true,
		AdminOnly:   true,
		Cooldown:    5,
	}, setdeskgcHandler)
}

func setdeskgcHandler(c *plugin.Ctx) error {
	desc := strings.TrimSpace(c.Text)
	if desc == "" {
		return tulis(c, "pakai: setdeskgc <deskripsi>")
	}
	if err := c.S.SetGroupDescription(c.In.Chat, desc); err != nil {
		return err
	}
	return tulis(c, "✅ deskripsi grup diganti.")
}
