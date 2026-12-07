package owner

import (
	"strings"

	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "autoread",
		Alias:       []string{"autobaca"},
		Description: "centang biru otomatis",
		Usage:       "autoread [on|off]",
		OwnerOnly:   true,
		Cooldown:    3,
	}, autoreadHandler)
}

func autoreadHandler(c *plugin.Ctx) error {
	return toggleBool(c, "auto_read", "autoread", func(cf *config.Config) *bool { return &cf.AutoRead })
}

// toggleBool — satu jalur buat semua saklar on/off: tanpa argumen = lihat
// status, on/off = ubah dan simpan ke config.
func toggleBool(c *plugin.Ctx, label, cmd string, field func(*config.Config) *bool) error {
	arg := ""
	if len(c.Args) > 0 {
		arg = strings.ToLower(c.Args[0])
	}
	switch arg {
	case "":
		status := "off"
		if *field(config.Get()) {
			status = "on"
		}
		return tulis(c, label+": "+status+"\n"+c.Prefix+cmd+" on / off")
	case "on", "off":
		want := arg == "on"
		if err := config.Update(func(cf *config.Config) { *field(cf) = want }); err != nil {
			return err
		}
		return tulis(c, label+": "+arg)
	}
	return tulis(c, "pakai: on / off")
}
