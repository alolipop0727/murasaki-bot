package group

import (
	"strings"

	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "setnamegc",
		Alias:       []string{"namagrup", "setnamagrup"},
		Description: "ganti nama grup",
		Usage:       "setnamegc <nama>",
		GroupOnly:   true,
		AdminOnly:   true,
		Cooldown:    5,
	}, setnamegcHandler)
}

func setnamegcHandler(c *plugin.Ctx) error {
	name := strings.TrimSpace(c.Text)
	if name == "" {
		return tulis(c, "pakai: setnamegc <nama baru>")
	}
	if err := c.S.SetGroupName(c.In.Chat, name); err != nil {
		return err
	}
	return tulis(c, "✅ nama grup: "+name)
}
