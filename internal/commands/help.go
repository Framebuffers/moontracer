package commands

import (
	"fmt"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/framebuffers/moontracer/internal/interactions/router"
	"github.com/framebuffers/moontracer/internal/messages"
)

type helpCommand struct{}

func (a *helpCommand) Data() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        messages.HelpCommandName,
		Description: messages.HelpCommandDescription,
	}
}

func (a *helpCommand) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {
	respondHelp(s, i, discordgo.InteractionResponseChannelMessageWithSource)
}

// RenderHelp replaces the current message with the help view (nav buttons).
func RenderHelp(s *discordgo.Session, i *discordgo.InteractionCreate) {
	respondHelp(s, i, discordgo.InteractionResponseUpdateMessage)
}

func respondHelp(s *discordgo.Session, i *discordgo.InteractionCreate, kind discordgo.InteractionResponseType) {
	var b strings.Builder
	for _, cmd := range All() {
		d := cmd.Data()
		fmt.Fprintf(&b, "**/%s** - %s\n", d.Name, d.Description)
	}
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: kind,
		Data: &discordgo.InteractionResponseData{
			Flags: discordgo.MessageFlagsIsComponentsV2,
			Components: []discordgo.MessageComponent{
				discordgo.TextDisplay{Content: b.String()},
				discordgo.ActionsRow{Components: []discordgo.MessageComponent{
					router.NavButton(messages.MyProfileLabel, discordgo.PrimaryButton, router.ViewMe),
				}},
			},
		},
	})
	if err != nil {
		log.Printf("help: respond failed: %v", err)
	}
}
