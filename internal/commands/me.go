package commands

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"github.com/framebuffers/moontracer/internal/interactions/router"
	"github.com/framebuffers/moontracer/internal/messages"
	"github.com/framebuffers/moontracer/internal/ui"
)

type meCommand struct{}

func (m *meCommand) Data() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        messages.MeCommandName,
		Description: messages.MeCommandDesc,
	}
}

func (m *meCommand) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {
	RenderMe(s, i)
}

// RenderMe shows the player hub, from /moontracer or a nav button.
func RenderMe(s *discordgo.Session, i *discordgo.InteractionCreate) {
	respondPrivate(s, i, ui.Screen{
		Content: []discordgo.MessageComponent{
			ui.Text(fmt.Sprintf(messages.MeHubMessage, i.Member.User.ID)),
		},
		Actions: []discordgo.Button{
			router.NavButton(messages.HelpLabel, discordgo.SecondaryButton, router.ViewHelp),
			router.NavButton(messages.AboutLabel, discordgo.SecondaryButton, router.ViewAbout),
		},
	}.Build())
}
