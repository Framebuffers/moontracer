package interactions

import (
	"github.com/bwmarrin/discordgo"
	"github.com/framebuffers/moontracer/internal/interactions/router"
)

type navHandler struct{}

func (h *navHandler) CustomIDPrefix() string { return router.NavPrefix }

func (h *navHandler) HandleComponents(s *discordgo.Session, i *discordgo.InteractionCreate) {
	id, args, _ := router.ParseCustomID(i.MessageComponentData().CustomID)
	router.Navigate(s, i, id, args)
}
