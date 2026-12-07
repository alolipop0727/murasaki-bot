package owner

import (
	"strings"

	"wa-go/internal/plugin"
	"wa-go/internal/state"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "listban",
		Alias:       []string{"banlist", "listbanned"},
		Description: "daftar user dibanned",
		Usage:       "listban",
		OwnerOnly:   true,
		Cooldown:    3,
	}, listbanHandler)
}

func listbanHandler(c *plugin.Ctx) error {
	list := state.BanList()
	if len(list) == 0 {
		return tulis(c, "daftar ban kosong.")
	}
	var b strings.Builder
	b.WriteString("🚫 *banned* · " + itoa(len(list)) + "\n")
	for i, n := range list {
		b.WriteString(itoa(i+1) + ". " + n + "\n")
	}
	return tulis(c, strings.TrimRight(b.String(), "\n"))
}
