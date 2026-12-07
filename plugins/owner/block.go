package owner

import (
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "block",
		Alias:       []string{"blokir"},
		Description: "blokir nomor",
		Usage:       "block [nomor]",
		OwnerOnly:   true,
		Cooldown:    5,
	}, blockHandler)
}

func blockHandler(c *plugin.Ctx) error {
	target, jid := resolveJID(c)
	if jid == "" {
		return tulis(c, "pakai: "+c.Prefix+"block 628xxx (atau di chat pribadi tanpa argumen)")
	}
	if jid == c.S.SelfJID() {
		return tulis(c, "nggak bisa blokir nomor bot sendiri.")
	}
	if err := c.S.Block(jid, true); err != nil {
		return err
	}
	return tulis(c, "🚫 diblokir: "+target)
}
