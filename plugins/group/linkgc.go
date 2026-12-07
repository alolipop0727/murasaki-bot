package group

import "wa-go/internal/plugin"

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "linkgc",
		Alias:       []string{"linkgrup", "invitelink"},
		Description: "link undangan grup",
		Usage:       "linkgc",
		GroupOnly:   true,
		Cooldown:    5,
	}, linkgcHandler)
}

func linkgcHandler(c *plugin.Ctx) error {
	link, err := c.S.GroupInviteLink(c.In.Chat)
	if err != nil {
		return err
	}
	return tulis(c, link)
}
