package interactions

import "github.com/bwmarrin/discordgo"

type ComponentHandler interface {
	CustomIDPrefix() string
	HandleComponents(s *discordgo.Session, i *discordgo.InteractionCreate)
}
