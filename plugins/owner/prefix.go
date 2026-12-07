package owner

import (
	"strings"

	"wa-go/internal/config"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "prefix",
		Alias:       []string{"setprefix"},
		Description: "atur prefix command",
		Usage:       "prefix [add|del|set|reset] [x]",
		OwnerOnly:   true,
		Cooldown:    3,
	}, prefixHandler)
}

func prefixHandler(c *plugin.Ctx) error {
	sub := ""
	if len(c.Args) > 0 {
		sub = strings.ToLower(c.Args[0])
	}
	val := ""
	if len(c.Args) > 1 {
		val = c.Args[1]
	}

	switch sub {
	case "":
		cur := config.Get().Prefix
		return tulis(c, "prefix: "+strings.Join(cur, " ")+"\n"+
			c.Prefix+"prefix add x · del x · set x · reset")
	case "add", "del", "set":
		if !validPrefix(val) {
			return tulis(c, "prefix harus 1-3 karakter tanpa spasi.")
		}
		var res string
		err := config.Update(func(cf *config.Config) {
			list := append([]string(nil), cf.Prefix...)
			switch sub {
			case "add":
				for _, p := range list {
					if p == val {
						res = "prefix " + val + " udah ada."
						return
					}
				}
				list = append(list, val)
			case "del":
				kept := list[:0:0]
				for _, p := range list {
					if p != val {
						kept = append(kept, p)
					}
				}
				if len(kept) == len(list) {
					res = "prefix " + val + " nggak ada."
					return
				}
				if len(kept) == 0 {
					res = "prefix terakhir nggak boleh dihapus."
					return
				}
				list = kept
			case "set":
				list = []string{val}
			}
			cf.Prefix = list
		})
		if err != nil {
			return err
		}
		if res != "" {
			return tulis(c, res)
		}
		return tulis(c, "prefix: "+strings.Join(config.Get().Prefix, " "))
	case "reset":
		if err := config.Update(func(cf *config.Config) { cf.Prefix = []string{"."} }); err != nil {
			return err
		}
		return tulis(c, "prefix: .")
	}
	return tulis(c, "pakai: "+c.Prefix+"prefix [add|del|set|reset] [x]")
}

// validPrefix — 1-3 karakter, nggak boleh ada spasi kosong.
func validPrefix(s string) bool {
	r := []rune(s)
	return len(r) > 0 && len(r) <= 3 && !strings.ContainsAny(s, " \t\n")
}
