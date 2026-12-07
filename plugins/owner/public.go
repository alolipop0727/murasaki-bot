package owner

import (
	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "public",
		Description: "mode publik",
		Usage:       "public",
		OwnerOnly:   true,
		Cooldown:    3,
	}, publicHandler)
}

func publicHandler(c *plugin.Ctx) error {
	if err := config.Update(func(cf *config.Config) { cf.SelfMode = false }); err != nil {
		return err
	}
	return tulis(c, "mode publik: semua user dilayani.")
}
