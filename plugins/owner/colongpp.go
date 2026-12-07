package owner

import (
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "colongpp",
		Alias:       []string{"getpp", "pp"},
		Description: "ambil foto profil",
		Usage:       "colongpp [nomor]",
		OwnerOnly:   true,
		Cooldown:    8,
	}, colongppHandler)
}

func colongppHandler(c *plugin.Ctx) error {
	jid := c.In.Chat
	if len(c.Args) > 0 {
		num := normNum(c.Args[0])
		if !validNum(num) {
			return tulis(c, "nomor nggak valid.")
		}
		jid = num + "@s.whatsapp.net"
	} else if c.In.IsGroup {
		return tulis(c, "di grup, sebut nomornya: "+c.Prefix+"colongpp 628xxx")
	}
	data, err := c.S.ProfilePicture(jid)
	if err != nil {
		return tulis(c, "gagal ambil pp: "+err.Error())
	}
	return c.S.SendImage(c.In.Chat, data, "image/jpeg", "📸 "+jid)
}
