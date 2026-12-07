package group

import "wa-go/internal/plugin"

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "close",
		Description: "tutup grup",
		Usage:       "close",
		GroupOnly:   true,
		AdminOnly:   true,
		Cooldown:    3,
	}, func(c *plugin.Ctx) error {
		if err := c.S.SetGroupAnnounce(c.In.Chat, true); err != nil {
			return err
		}
		return tulis(c, "🔒 grup ditutup.")
	})
}
