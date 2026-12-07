package owner

import (
	"strings"

	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "join",
		Alias:       []string{"joingrup", "gabung"},
		Description: "gabung grup via link",
		Usage:       "join <link>",
		Example:     "join https://chat.whatsapp.com/xxx",
		OwnerOnly:   true,
		Cooldown:    10,
	}, joinHandler)
}

func joinHandler(c *plugin.Ctx) error {
	link := strings.TrimSpace(c.Text)
	if link == "" {
		return tulis(c, "pakai: "+c.Prefix+"join https://chat.whatsapp.com/xxx")
	}
	if !strings.Contains(link, "chat.whatsapp.com") && !strings.Contains(link, "whatsapp.com") {
		// kode mentah juga diterima
		if len(link) < 15 {
			return tulis(c, "link undangan nggak valid.")
		}
	}
	jid, err := c.S.JoinGroup(link)
	if err != nil {
		return tulis(c, "gagal gabung: "+err.Error())
	}
	return tulis(c, "✅ gabung: "+jid)
}
