package owner

import (
	"strconv"

	"wa-go/internal/config"
	"wa-go/internal/limit"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "setlimitdefault",
		Alias:       []string{"limitdefault"},
		Description: "set limit harian",
		Usage:       "setlimitdefault <jumlah>",
		OwnerOnly:   true,
		Cooldown:    3,
	}, setlimitHandler)
}

func setlimitHandler(c *plugin.Ctx) error {
	if len(c.Args) == 0 {
		return tulis(c, "limit harian sekarang: "+itoa(limit.Max())+"\n"+c.Prefix+"setlimitdefault <jumlah>")
	}
	n, err := strconv.Atoi(c.Args[0])
	if err != nil || n < 0 || n > 1000 {
		return tulis(c, "jumlah harus 0-1000 (0 = tanpa limit).")
	}
	if err := config.Update(func(cf *config.Config) { cf.UserLimit = n }); err != nil {
		return err
	}
	limit.SetMax(n)
	if n == 0 {
		return tulis(c, "limit harian dimatikan.")
	}
	return tulis(c, "limit harian: "+itoa(n)+" command per user.")
}
