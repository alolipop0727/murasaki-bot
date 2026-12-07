package group

import "wa-go/internal/plugin"

func init() {
	plugin.RegisterIn("group", plugin.Meta{
		Name:        "groupinfo",
		Alias:       []string{"infogrup", "gcinfo"},
		Description: "info grup",
		Usage:       "groupinfo",
		GroupOnly:   true,
		Cooldown:    5,
	}, groupinfoHandler)
}

func groupinfoHandler(c *plugin.Ctx) error {
	members, err := c.S.GroupMembers(c.In.Chat)
	if err != nil {
		return err
	}
	admins, supers := 0, 0
	for _, m := range members {
		if m.Admin {
			admins++
		}
		if m.Super {
			supers++
		}
	}
	return tulis(c, "👥 "+c.In.Chat+"\n"+
		itoa(len(members))+" member · "+itoa(admins)+" admin · "+itoa(supers)+" superadmin")
}
