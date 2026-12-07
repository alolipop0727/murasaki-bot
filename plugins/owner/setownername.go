package owner

import (
	"strings"

	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "ganti-namaowner",
		Alias:       []string{"setnamaowner", "setownername"},
		Description: "ganti nama owner",
		Usage:       "ganti-namaowner <nama>",
		OwnerOnly:   true,
		Cooldown:    5,
	}, setownernameHandler)
}

func setownernameHandler(c *plugin.Ctx) error {
	name := strings.TrimSpace(c.Text)
	if name == "" {
		return tulis(c, "nama owner sekarang: "+config.Get().OwnerName+"\n"+c.Prefix+"ganti-namaowner <nama>")
	}
	if err := config.Update(func(cf *config.Config) { cf.OwnerName = name }); err != nil {
		return err
	}
	return tulis(c, "nama owner: "+name)
}
