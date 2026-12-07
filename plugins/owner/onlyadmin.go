package owner

import (
	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "onlyadmin",
		Alias:       []string{"adminonly"},
		Description: "di grup cuma admin",
		Usage:       "onlyadmin [on|off]",
		OwnerOnly:   true,
		Cooldown:    3,
	}, onlyadminHandler)
}

func onlyadminHandler(c *plugin.Ctx) error {
	return toggleBool(c, "admin_only", "onlyadmin", func(cf *config.Config) *bool { return &cf.AdminOnly })
}
