package commands

import (
	"fmt"
	"runtime"

	"github.com/bwmarrin/discordgo"

	"github.com/framebuffers/moontracer/internal/interactions/router"
	"github.com/framebuffers/moontracer/internal/messages"
	"github.com/framebuffers/moontracer/internal/ui"
)

type aboutCommand struct{}

func (a *aboutCommand) Data() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        messages.AboutCommandName,
		Description: messages.AboutCommandDesc,
	}
}

func (a *aboutCommand) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {
	RenderAbout(s, i)
}

func RenderAbout(s *discordgo.Session, i *discordgo.InteractionCreate) {
	respondPrivate(s, i, ui.Screen{
		Content: []discordgo.MessageComponent{
			ui.Text(aboutBanner),
			ui.Text(messages.AboutCommandHelp),
			discordgo.Separator{},
			ui.Text(aboutFooter),
			ui.Text(aboutCredits),
		},
		Actions: []discordgo.Button{
			router.NavButton(messages.HelpLabel, discordgo.SecondaryButton, router.ViewHelp),
			{
				Label: messages.AboutCommandGitHubLabel,
				Style: discordgo.LinkButton,
				URL:   messages.AboutCommandGitHubRepoLink,
			},
		},
		Back: router.ViewMe,
	}.Build())
}

var aboutBanner = "```" + `
*		*	*  * 		*	🌕*
	*	  *		*   *     *
┏┏ ┏━┃┏━┃┏━ ━┏┛┏━┃┏━┃┏━┛┏━┛┏━┃
┃┃┃┃ ┃┃ ┃┃ ┃ ┃ ┏┏┛┏━┃┃  ┏━┛┏┏┛
┛┛┛━━┛━━┛┛ ┛ ┛ ┛ ┛┛ ┛━━┛━━┛┛ ┛
*  ┏┏ ┃ ┃━┏┛┃ ┃┏━┃┛┃    	*
*━┛┃┃┃━┏┛ ┃ ┏━┃┏┏┛┃┃  ━┛  *
*  ┛┛┛ ┛  ┛ ┛ ┛┛ ┛┛━━┛  	*
-- dev version --
*	   *awoo*	*	*      *
	🐺        *			*    *
` +
	messages.AboutCommandBotDesc +
	"```"

var aboutFooter = fmt.Sprintf(`-# %s
-# Released under the %s license.
-# %s, go: %s, discordgo: %s`,
	messages.AboutCommandCopyright,
	messages.AboutCommandLicense,
	messages.BotVersion,
	runtime.Version(),
	discordgo.VERSION,
)

var aboutCredits = fmt.Sprintf("-# %s\n-# 🐺 %s 🌕",
	messages.AboutCommandAttributions,
	messages.AboutCommandAwoo,
)
