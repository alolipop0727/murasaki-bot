package owner

import (
	"strings"

	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "autobio",
		Alias:       []string{"setbio", "gantibio"},
		Description: "ganti bio bot",
		Usage:       "autobio <teks>",
		OwnerOnly:   true,
		Cooldown:    5,
	}, autobioHandler)
}

func autobioHandler(c *plugin.Ctx) error {
	text := strings.TrimSpace(c.Text)
	if text == "" {
		return tulis(c, "pakai: "+c.Prefix+"autobio <teks bio>")
	}
	if err := c.S.SetBio(text); err != nil {
		return err
	}
	return tulis(c, "✅ bio bot: "+text)
}
