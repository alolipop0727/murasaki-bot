package owner

import (
	"wa-go/internal/config"
	"wa-go/internal/limit"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "resetlimitdefault",
		Alias:       []string{"limitreset"},
		Description: "reset limit default",
		Usage:       "resetlimitdefault",
		OwnerOnly:   true,
		Cooldown:    3,
	}, resetlimitHandler)
}

func resetlimitHandler(c *plugin.Ctx) error {
	const def = 25
	if err := config.Update(func(cf *config.Config) { cf.UserLimit = def }); err != nil {
		return err
	}
	limit.SetMax(def)
	return tulis(c, "limit harian balik ke default: "+itoa(def))
}
