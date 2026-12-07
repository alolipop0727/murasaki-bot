package group

import "wa-go/internal/plugin"

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "promote",
		Alias:       []string{"jadiadmin"},
		Description: "jadikan admin",
		Usage:       "promote <nomor/@tag/reply>",
		GroupOnly:   true,
		AdminOnly:   true,
		Cooldown:    3,
	}, promoteHandler)
}

func promoteHandler(c *plugin.Ctx) error {
	users := targets(c)
	if len(users) == 0 {
		return tulis(c, "tag, reply, atau tulis nomornya.")
	}
	ok, failed, err := c.S.GroupParticipants(c.In.Chat, "promote", users...)
	if err != nil {
		return err
	}
	return report(c, "promote", ok, failed)
}
