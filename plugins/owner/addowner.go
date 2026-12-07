package owner

import (
	"strings"

	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

// addowner satu file buat tiga perintah (add / del / list) seperti botwa:
// handler baca c.Command yang berisi alias yang diketik.
func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "addowner",
		Alias:       []string{"addown", "setowner", "delowner", "dedown", "ownerlist", "listowner"},
		Description: "kelola owner bot",
		Usage:       "addowner <nomor>",
		Example:     "delowner 628xxx · ownerlist",
		OwnerOnly:   true,
		Cooldown:    3,
	}, addownerHandler)
}

func addownerHandler(c *plugin.Ctx) error {
	switch c.Command {
	case "ownerlist", "listowner":
		cfg := config.Get()
		var b strings.Builder
		b.WriteString("👑 owner · " + itoa(len(cfg.Owners)) + "\n")
		for i, o := range cfg.Owners {
			mark := ""
			if digitsOnly(o) == c.In.Sender {
				mark = " (kamu)"
			}
			b.WriteString(itoa(i+1) + ". " + o + mark + "\n")
		}
		return tulis(c, strings.TrimRight(b.String(), "\n"))

	case "delowner", "dedown":
		num := targetNum(c)
		if !validNum(num) {
			return tulis(c, "pakai: "+c.Prefix+"delowner 628xxx")
		}
		found := false
		err := config.Update(func(cf *config.Config) {
			kept := make([]string, 0, len(cf.Owners))
			for _, o := range cf.Owners {
				if digitsOnly(o) == num {
					found = true
					continue
				}
				kept = append(kept, o)
			}
			if len(kept) == 0 {
				found = false
				return
			}
			cf.Owners = kept
		})
		if err != nil {
			return err
		}
		if !found {
			return tulis(c, num+" nggak ada di daftar owner (atau itu owner terakhir).")
		}
		return tulis(c, "✅ "+num+" dihapus dari owner · sisa "+itoa(len(config.Get().Owners)))
	}

	// addowner / addown / setowner
	num := targetNum(c)
	if !validNum(num) {
		return tulis(c, "pakai: "+c.Prefix+"addowner 628xxx")
	}
	if isOwnerNum(num) {
		return tulis(c, num+" udah owner.")
	}
	if err := config.Update(func(cf *config.Config) {
		cf.Owners = append(append([]string(nil), cf.Owners...), num)
	}); err != nil {
		return err
	}
	return tulis(c, "✅ "+num+" jadi owner · total "+itoa(len(config.Get().Owners)))
}
