package owner

import (
	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "allchat",
		Alias:       []string{"chatall", "semuachat"},
		Description: "bot di grup & pribadi",
		Usage:       "allchat",
		OwnerOnly:   true,
		Cooldown:    3,
	}, allchatHandler)
}

func allchatHandler(c *plugin.Ctx) error {
	if err := config.Update(func(cf *config.Config) { cf.ChatMode = "all" }); err != nil {
		return err
	}
	return tulis(c, "bot aktif di grup dan chat pribadi.")
}
