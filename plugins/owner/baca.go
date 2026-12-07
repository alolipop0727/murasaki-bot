package owner

import (
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "baca",
		Alias:       []string{"read", "markread"},
		Description: "tandai pesan dibaca",
		Usage:       "baca",
		OwnerOnly:   true,
		Cooldown:    3,
	}, bacaHandler)
}

func bacaHandler(c *plugin.Ctx) error {
	if c.In.ID == "" {
		return tulis(c, "nggak ada pesan buat ditandai.")
	}
	if err := c.S.MarkRead(c.In.Chat, c.In.Sender, c.In.ID, c.In.Timestamp); err != nil {
		return err
	}
	return tulis(c, "📖 pesan ditandai dibaca.")
}
