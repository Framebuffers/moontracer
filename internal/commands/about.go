package commands

import (
	"fmt"
	"log"
	"runtime"

	"github.com/bwmarrin/discordgo"

	"github.com/framebuffers/moontracer/internal/interactions/router"
	"github.com/framebuffers/moontracer/internal/messages"
)

type aboutCommand struct{}

var aboutAccent = 0xF5D76E

func (a *aboutCommand) Data() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        messages.AboutCommandName,
		Description: messages.AboutCommandDesc,
	}
}

func (a *aboutCommand) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Flags: discordgo.MessageFlagsIsComponentsV2 | discordgo.MessageFlagsEphemeral,
			Components: []discordgo.MessageComponent{
				discordgo.Container{
					AccentColor: &aboutAccent,
					Components: []discordgo.MessageComponent{
						discordgo.TextDisplay{Content: aboutBanner},
						discordgo.TextDisplay{Content: messages.AboutCommandHelp},
						discordgo.Separator{},
						discordgo.TextDisplay{Content: aboutFooter},
						discordgo.TextDisplay{Content: aboutCredits},
						discordgo.ActionsRow{Components: []discordgo.MessageComponent{
							router.NavButton(messages.MyProfileLabel, discordgo.PrimaryButton, router.ViewMe),
							router.NavButton(messages.HelpLabel, discordgo.SecondaryButton, router.ViewHelp),
							discordgo.Button{
								Label: messages.AboutCommandGitHubLabel,
								Style: discordgo.LinkButton,
								URL:   messages.AboutCommandGitHubRepoLink,
							},
						}},
					},
				},
			},
		},
	})
	if err != nil {
		log.Printf("about: respond failed: %v", err)
	}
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
