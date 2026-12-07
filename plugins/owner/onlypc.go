package owner

import (
	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "onlypc",
		Alias:       []string{"onlyprivate", "hanyapc"},
		Description: "bot cuma di chat pribadi",
		Usage:       "onlypc",
		OwnerOnly:   true,
		Cooldown:    3,
	}, onlypcHandler)
}

func onlypcHandler(c *plugin.Ctx) error {
	if err := config.Update(func(cf *config.Config) { cf.ChatMode = "private" }); err != nil {
		return err
	}
	return tulis(c, "bot cuma aktif di chat pribadi (owner tetap di mana pun).")
}
