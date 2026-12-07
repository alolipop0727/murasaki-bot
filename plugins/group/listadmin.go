package group

import (
	"strings"

	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "listadmin",
		Alias:       []string{"daftaradmin"},
		Description: "daftar admin grup",
		Usage:       "listadmin",
		GroupOnly:   true,
		Cooldown:    5,
	}, listadminHandler)
}

func listadminHandler(c *plugin.Ctx) error {
	members, err := c.S.GroupMembers(c.In.Chat)
	if err != nil {
		return err
	}
	var b strings.Builder
	n := 0
	for _, m := range members {
		if !m.Admin {
			continue
		}
		n++
		mark := "admin"
		if m.Super {
			mark = "superadmin"
		}
		b.WriteString("👑 @" + m.Number + " · " + mark + "\n")
	}
	if n == 0 {
		return tulis(c, "nggak ada admin? aneh.")
	}
	return c.S.SendMention(c.In.Chat, strings.TrimRight(b.String(), "\n"), adminNums(members))
}

func adminNums(members []plugin.GroupMember) []string {
	var out []string
	for _, m := range members {
		if m.Admin {
			out = append(out, m.Number)
		}
	}
	return out
}
