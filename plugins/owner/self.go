package owner

import (
	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "self",
		Description: "mode self",
		Usage:       "self",
		OwnerOnly:   true,
		Cooldown:    3,
	}, selfHandler)
}

func selfHandler(c *plugin.Ctx) error {
	if err := config.Update(func(cf *config.Config) { cf.SelfMode = true }); err != nil {
		return err
	}
	return tulis(c, "mode self: cuma owner yang dilayani.")
}
