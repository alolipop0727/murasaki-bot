package owner

import (
	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "onlygc",
		Alias:       []string{"onlygroup", "hanyagrup"},
		Description: "bot cuma di grup",
		Usage:       "onlygc",
		OwnerOnly:   true,
		Cooldown:    3,
	}, onlygcHandler)
}

func onlygcHandler(c *plugin.Ctx) error {
	if err := config.Update(func(cf *config.Config) { cf.ChatMode = "group" }); err != nil {
		return err
	}
	return tulis(c, "bot cuma aktif di grup (owner tetap di mana pun).")
}
