package info

import (
	"wa-go/internal/app"
	"wa-go/internal/human"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("info", plugin.Meta{
		Name:        "uptime",
		Alias:       []string{"up"},
		Description: "umur bot",
		Usage:       "uptime",
	}, uptimeHandler)
}

func uptimeHandler(c *plugin.Ctx) error {
	return c.S.SendText(c.In.Chat, "⏱ "+human.Duration(app.Uptime()))
}
