package group

import "wa-go/internal/plugin"

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "kick",
		Alias:       []string{"tendang"},
		Description: "keluarkan member",
		Usage:       "kick <nomor/@tag/reply>",
		GroupOnly:   true,
		AdminOnly:   true,
		Cooldown:    3,
	}, kickHandler)
}

func kickHandler(c *plugin.Ctx) error {
	users := targets(c)
	if len(users) == 0 {
		return tulis(c, "tag, reply, atau tulis nomornya.")
	}
	ok, failed, err := c.S.GroupParticipants(c.In.Chat, "remove", users...)
	if err != nil {
		return err
	}
	return report(c, "kick", ok, failed)
}
