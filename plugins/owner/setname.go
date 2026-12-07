package owner

import (
	"strings"

	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "ganti-namabot",
		Alias:       []string{"setnamabot", "setnamebot"},
		Description: "ganti nama bot",
		Usage:       "ganti-namabot <nama>",
		OwnerOnly:   true,
		Cooldown:    5,
	}, setnameHandler)
}

func setnameHandler(c *plugin.Ctx) error {
	name := strings.TrimSpace(c.Text)
	if name == "" {
		return tulis(c, "nama bot sekarang: "+config.Get().BotName+"\n"+c.Prefix+"ganti-namabot <nama>")
	}
	if err := config.Update(func(cf *config.Config) { cf.BotName = name }); err != nil {
		return err
	}
	return tulis(c, "nama bot: "+name)
}
