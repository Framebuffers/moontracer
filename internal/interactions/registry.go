package interactions

import (
	"github.com/bwmarrin/discordgo"
	"github.com/framebuffers/moontracer/internal/commands"
	"github.com/framebuffers/moontracer/internal/interactions/router"
)

func AllComponents() []ComponentHandler {
	router.Register(router.ViewHelp, func(s *discordgo.Session, i *discordgo.InteractionCreate, _ []string) {
		commands.RenderHelp(s, i)
	})
	router.Register(router.ViewMe, func(s *discordgo.Session, i *discordgo.InteractionCreate, _ []string) {
		commands.RenderMe(s, i)
	})
	router.Register(router.ViewAbout, func(s *discordgo.Session, i *discordgo.InteractionCreate, _ []string) {
		commands.RenderAbout(s, i)
	})
	return []ComponentHandler{
		&navHandler{},
	}
}
