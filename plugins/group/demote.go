package group

import "wa-go/internal/plugin"

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "demote",
		Alias:       []string{"cabutadmin"},
		Description: "cabut admin",
		Usage:       "demote <nomor/@tag/reply>",
		GroupOnly:   true,
		AdminOnly:   true,
		Cooldown:    3,
	}, demoteHandler)
}

func demoteHandler(c *plugin.Ctx) error {
	users := targets(c)
	if len(users) == 0 {
		return tulis(c, "tag, reply, atau tulis nomornya.")
	}
	ok, failed, err := c.S.GroupParticipants(c.In.Chat, "demote", users...)
	if err != nil {
		return err
	}
	return report(c, "demote", ok, failed)
}
