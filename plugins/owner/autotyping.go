package owner

import (
	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "autotyping",
		Alias:       []string{"autoketik"},
		Description: "indikator mengetik",
		Usage:       "autotyping [on|off]",
		OwnerOnly:   true,
		Cooldown:    3,
	}, autotypingHandler)
}

func autotypingHandler(c *plugin.Ctx) error {
	return toggleBool(c, "send_typing", "autotyping", func(cf *config.Config) *bool { return &cf.SendTyping })
}
