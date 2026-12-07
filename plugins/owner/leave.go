package owner

import (
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "leave",
		Alias:       []string{"keluar"},
		Description: "keluar dari grup",
		Usage:       "leave",
		GroupOnly:   true,
		OwnerOnly:   true,
		Cooldown:    5,
	}, leaveHandler)
}

func leaveHandler(c *plugin.Ctx) error {
	if err := c.S.LeaveGroup(c.In.Chat); err != nil {
		return err
	}
	return tulis(c, "👋 keluar dari grup.")
}
