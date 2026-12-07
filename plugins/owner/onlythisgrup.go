package owner

import (
	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "onlythisgrup",
		Alias:       []string{"lockgrup", "lockgroup"},
		Description: "kunci bot ke grup ini",
		Usage:       "onlythisgrup",
		OwnerOnly:   true,
		GroupOnly:   true,
		Cooldown:    5,
	}, onlythisgrupHandler)
}

func onlythisgrupHandler(c *plugin.Ctx) error {
	if config.Get().LockedGroup == c.In.Chat {
		if err := config.Update(func(cf *config.Config) { cf.LockedGroup = "" }); err != nil {
			return err
		}
		return tulis(c, "🔓 grup dibuka · bot aktif di semua chat lagi.")
	}
	if err := config.Update(func(cf *config.Config) { cf.LockedGroup = c.In.Chat }); err != nil {
		return err
	}
	link, err := c.S.GroupInviteLink(c.In.Chat)
	if err != nil {
		return tulis(c, "🔒 bot cuma aktif di grup ini.\nlink undangan gagal: "+err.Error())
	}
	return tulis(c, "🔒 bot cuma aktif di grup ini.\n"+link)
}
