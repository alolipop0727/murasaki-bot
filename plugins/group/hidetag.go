package group

import (
	"strings"

	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "hidetag",
		Alias:       []string{"ht", "totag"},
		Description: "tag semua tanpa daftar",
		Usage:       "hidetag <teks>",
		GroupOnly:   true,
		Cooldown:    10,
	}, hidetagHandler)
}

func hidetagHandler(c *plugin.Ctx) error {
	text := strings.TrimSpace(c.Text)
	if text == "" {
		return tulis(c, "pakai: hidetag <teks>")
	}
	members, err := c.S.GroupMembers(c.In.Chat)
	if err != nil {
		return err
	}
	nums := make([]string, 0, len(members))
	for _, m := range members {
		if m.Number != "" {
			nums = append(nums, m.Number)
		}
	}
	return c.S.SendMention(c.In.Chat, text, nums)
}
