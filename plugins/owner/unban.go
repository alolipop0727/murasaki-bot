package owner

import (
	"wa-go/internal/plugin"
	"wa-go/internal/state"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "unban",
		Alias:       []string{"delban"},
		Description: "buka ban user",
		Usage:       "unban <nomor>",
		OwnerOnly:   true,
		Cooldown:    3,
	}, unbanHandler)
}

func unbanHandler(c *plugin.Ctx) error {
	num := targetNum(c)
	if !validNum(num) {
		return tulis(c, "pakai: "+c.Prefix+"unban 628xxx")
	}
	if !state.Unban(num) {
		return tulis(c, num+" nggak ada di daftar ban.")
	}
	return tulis(c, "✅ "+num+" di-unban · sisa "+itoa(len(state.BanList())))
}
