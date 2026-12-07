package group

import (
	"strings"

	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "tagall",
		Alias:       []string{"mentionall"},
		Description: "tag semua member",
		Usage:       "tagall [teks]",
		GroupOnly:   true,
		Cooldown:    10,
	}, tagallHandler)
}

func tagallHandler(c *plugin.Ctx) error {
	members, err := c.S.GroupMembers(c.In.Chat)
	if err != nil {
		return err
	}
	if len(members) == 0 {
		return tulis(c, "member kosong.")
	}
	head := strings.TrimSpace(c.Text)
	if head == "" {
		head = "📣 tag all"
	}
	var b strings.Builder
	b.WriteString(head + "\n")
	nums := make([]string, 0, len(members))
	for _, m := range members {
		if m.Number == "" {
			continue
		}
		nums = append(nums, m.Number)
		b.WriteString("@" + m.Number + "\n")
	}
	return c.S.SendMention(c.In.Chat, strings.TrimRight(b.String(), "\n"), nums)
}
