package owner

import (
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "unblock",
		Alias:       []string{"bukablokir"},
		Description: "buka blokir nomor",
		Usage:       "unblock [nomor]",
		OwnerOnly:   true,
		Cooldown:    5,
	}, unblockHandler)
}

func unblockHandler(c *plugin.Ctx) error {
	target, jid := resolveJID(c)
	if jid == "" {
		return tulis(c, "pakai: "+c.Prefix+"unblock 628xxx (atau di chat pribadi tanpa argumen)")
	}
	if err := c.S.Block(jid, false); err != nil {
		return err
	}
	return tulis(c, "✅ dibuka: "+target)
}

// resolveJID — nomor target dari argumen, atau JID chat kalau di chat pribadi.
// Balikin (label buat pesan, JID).
func resolveJID(c *plugin.Ctx) (string, string) {
	if len(c.Args) > 0 {
		num := normNum(c.Args[0])
		if !validNum(num) {
			return "", ""
		}
		return num, num + "@s.whatsapp.net"
	}
	if !c.In.IsGroup {
		return c.In.Chat, c.In.Chat
	}
	return "", ""
}
