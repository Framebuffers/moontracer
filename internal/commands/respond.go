package commands

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

func respondPrivate(s *discordgo.Session, i *discordgo.InteractionCreate, components ...discordgo.MessageComponent) {
	kind := discordgo.InteractionResponseChannelMessageWithSource
	if i.Type == discordgo.InteractionMessageComponent && i.Message.Flags&discordgo.MessageFlagsEphemeral != 0 {
		kind = discordgo.InteractionResponseUpdateMessage
	}
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: kind,
		Data: &discordgo.InteractionResponseData{
			Flags:      discordgo.MessageFlagsIsComponentsV2 | discordgo.MessageFlagsEphemeral,
			Components: components,
		},
	})
	if err != nil {
		log.Printf("commands: respond failed: %v", err)
	}
}
