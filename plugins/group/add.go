package group

import "wa-go/internal/plugin"

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "add",
		Alias:       []string{"tambah"},
		Description: "tambah member",
		Usage:       "add <nomor>",
		GroupOnly:   true,
		AdminOnly:   true,
		Cooldown:    3,
	}, addHandler)
}

func addHandler(c *plugin.Ctx) error {
	users := targets(c)
	if len(users) == 0 {
		return tulis(c, "tulis nomornya: add 628xxx")
	}
	ok, failed, err := c.S.GroupParticipants(c.In.Chat, "add", users...)
	if err != nil {
		return err
	}
	return report(c, "add", ok, failed)
}
