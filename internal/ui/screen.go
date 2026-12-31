package ui

import (
	"slices"

	"github.com/bwmarrin/discordgo"

	"github.com/framebuffers/moontracer/internal/interactions/router"
	"github.com/framebuffers/moontracer/internal/messages"
)

const (
	ColorDefault = 0xF5D76E // moon yellow
	ColorDanger  = 0xE74C3C

	maxButtonsPerRow = 5 // Discord limit
)

// Screen describes a view, top to bottom: content, actions, nav bar.
type Screen struct {
	Color    int                          // 0 uses ColorDefault
	Content  []discordgo.MessageComponent // text, separators, images, select menus...
	Actions  []discordgo.Button           // buttons for this screen, wrapped every 5
	Back     router.ViewID                // parent view; empty disables Back
	BackArgs []string                     // e.g. a campaign ID
	Menu     []discordgo.Button           // extra nav bar buttons, up to 3
}

// Build assembles the screen into a container.
func (sc Screen) Build() discordgo.Container {
	color := sc.Color
	if color == 0 {
		color = ColorDefault
	}

	parts := slices.Clone(sc.Content)
	parts = append(parts, discordgo.Separator{})
	parts = append(parts, rows(sc.Actions)...)
	parts = append(parts, rows(sc.navBar())...)

	return discordgo.Container{AccentColor: &color, Components: parts}
}

func (sc Screen) navBar() []discordgo.Button {
	back := router.BackButton(messages.BackLabel, sc.Back, sc.BackArgs...)
	back.Style = discordgo.SecondaryButton
	back.Disabled = sc.Back == ""

	// "home" keeps this CustomID different from a Back button that also goes to ViewMe.
	home := router.NavButton(messages.HomeLabel, discordgo.SecondaryButton, router.ViewMe, "home")

	return append([]discordgo.Button{back, home}, sc.Menu...)
}

// rows splits buttons into action rows of up to 5.
func rows(buttons []discordgo.Button) []discordgo.MessageComponent {
	var out []discordgo.MessageComponent
	for chunk := range slices.Chunk(buttons, maxButtonsPerRow) {
		var row discordgo.ActionsRow
		for _, b := range chunk {
			row.Components = append(row.Components, b)
		}
		out = append(out, row)
	}
	return out
}

// Text is shorthand for a markdown text block.
func Text(content string) discordgo.TextDisplay {
	return discordgo.TextDisplay{Content: content}
}
