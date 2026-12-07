package owner

import (
	"strings"

	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "setthumb",
		Alias:       []string{"setmedia"},
		Description: "atur foto menu",
		Usage:       "setthumb [url|reset]",
		OwnerOnly:   true,
		Cooldown:    3,
	}, setthumbHandler)
}

func setthumbHandler(c *plugin.Ctx) error {
	cur := config.Get().MenuPhoto
	arg := strings.TrimSpace(c.Text)
	if arg == "" {
		if cur == "" {
			return tulis(c, "foto menu: (kosong, menu teks)\n"+c.Prefix+"setthumb <url>")
		}
		return tulis(c, "foto menu:\n"+cur+"\n\n"+c.Prefix+"setthumb <url> · reset")
	}
	if arg == "reset" {
		if err := config.Update(func(cf *config.Config) { cf.MenuPhoto = "" }); err != nil {
			return err
		}
		return tulis(c, "foto menu dihapus · menu jadi teks.")
	}
	if !strings.HasPrefix(arg, "http://") && !strings.HasPrefix(arg, "https://") {
		return tulis(c, "url harus mulai http(s)://")
	}
	if err := config.Update(func(cf *config.Config) { cf.MenuPhoto = arg }); err != nil {
		return err
	}
	return tulis(c, "✅ foto menu diganti.")
}
