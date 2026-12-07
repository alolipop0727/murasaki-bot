package group

import "wa-go/internal/plugin"

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "unmute",
		Alias:       []string{"bukagrup"},
		Description: "semua bisa kirim",
		Usage:       "unmute",
		GroupOnly:   true,
		AdminOnly:   true,
		Cooldown:    3,
	}, func(c *plugin.Ctx) error {
		if err := c.S.SetGroupAnnounce(c.In.Chat, false); err != nil {
			return err
		}
		return tulis(c, "🔊 grup dibuka · semua member bisa kirim.")
	})
}
