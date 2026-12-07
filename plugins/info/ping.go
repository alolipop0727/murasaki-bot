package info

import (
	"fmt"

	"wa-go/internal/app"
	"wa-go/internal/human"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("info", plugin.Meta{
		Name:        "ping",
		Alias:       []string{"p"},
		Description: "cek bot hidup",
		Usage:       "ping",
	}, pingHandler)
}

func pingHandler(c *plugin.Ctx) error {
	return c.S.SendText(c.In.Chat, fmt.Sprintf("🏓 pong · %s", human.Duration(app.Uptime())))
}
