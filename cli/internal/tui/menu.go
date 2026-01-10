package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// MenuItem represents a menu option
type MenuItem struct {
	Title       string
	Description string
	Screen      Screen
}

// MainMenuModel handles the main menu screen
type MainMenuModel struct {
	items  []MenuItem
	cursor int
}

// NewMainMenuModel creates a new main menu model
func NewMainMenuModel() MainMenuModel {
	return MainMenuModel{
		items: []MenuItem{
			{
				Title:       "📋 View Events",
				Description: "See all your events",
				Screen:      ScreenEventList,
			},
			{
				Title:       "✨ Create Event",
				Description: "Create a new event with ticket types",
				Screen:      ScreenCreateEvent,
			},
			{
				Title:       "🚪 Logout",
				Description: "Clear saved credentials and exit",
				Screen:      ScreenLogin,
			},
		},
		cursor: 0,
	}
}

// Update handles messages for the main menu
func (m MainMenuModel) Update(msg tea.Msg) (MainMenuModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "enter":
			return m, func() tea.Msg {
				return NavigateMsg{Screen: m.items[m.cursor].Screen}
			}
		}
	}
	return m, nil
}

// View renders the main menu
func (m MainMenuModel) View() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("🎭 Main Menu"))
	b.WriteString("\n\n")

	for i, item := range m.items {
		cursor := "  "
		style := MenuItemStyle
		if i == m.cursor {
			cursor = "▸ "
			style = MenuSelectedStyle
		}

		b.WriteString(style.Render(cursor + item.Title))
		b.WriteString("\n")
		b.WriteString(SubtitleStyle.Render("    " + item.Description))
		b.WriteString("\n\n")
	}

	return b.String()
}
