package owner

import (
	"strings"

	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "anticall",
		Alias:       []string{"antitelpon", "antitelp"},
		Description: "tolak panggilan masuk",
		Usage:       "anticall [on|off]",
		OwnerOnly:   true,
		Cooldown:    3,
	}, anticallHandler)
}

func anticallHandler(c *plugin.Ctx) error {
	arg := ""
	if len(c.Args) > 0 {
		arg = strings.ToLower(c.Args[0])
	}
	switch arg {
	case "":
		status := "off"
		if config.Get().AntiCall {
			status = "on"
		}
		return tulis(c, "anticall: "+status+"\n"+c.Prefix+"anticall on / off")
	case "on", "off":
		want := arg == "on"
		if err := config.Update(func(cf *config.Config) { cf.AntiCall = want }); err != nil {
			return err
		}
		return tulis(c, "anticall "+arg)
	}
	return tulis(c, "pakai: "+c.Prefix+"anticall on / off")
}
