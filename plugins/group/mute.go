package group

import "wa-go/internal/plugin"

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "mute",
		Alias:       []string{"tutupgrup"},
		Description: "cuma admin bisa kirim",
		Usage:       "mute",
		GroupOnly:   true,
		AdminOnly:   true,
		Cooldown:    3,
	}, func(c *plugin.Ctx) error {
		if err := c.S.SetGroupAnnounce(c.In.Chat, true); err != nil {
			return err
		}
		return tulis(c, "🔇 grup ditutup · cuma admin yang bisa kirim.")
	})
}
