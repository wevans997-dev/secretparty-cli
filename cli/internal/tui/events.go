package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/wevans/secretparty-cli/internal/api"
)

// EventListModel handles the events list screen
type EventListModel struct {
	events []api.Event
	cursor int
}

// NewEventListModel creates a new event list model
func NewEventListModel() EventListModel {
	return EventListModel{
		events: []api.Event{},
		cursor: 0,
	}
}

// SetEvents updates the events list
func (m *EventListModel) SetEvents(events []api.Event) {
	m.events = events
	m.cursor = 0
}

// Update handles messages for the event list
func (m EventListModel) Update(msg tea.Msg) (EventListModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.events)-1 {
				m.cursor++
			}
		case "enter":
			if len(m.events) > 0 {
				return m, func() tea.Msg {
					return EventSelectedMsg{Event: m.events[m.cursor]}
				}
			}
		case "p":
			// Quick action: view purchasers
			if len(m.events) > 0 {
				return m, tea.Batch(
					func() tea.Msg {
						return EventSelectedMsg{Event: m.events[m.cursor]}
					},
					func() tea.Msg {
						return NavigateMsg{Screen: ScreenPurchasers}
					},
				)
			}
		}
	}
	return m, nil
}

// View renders the event list
func (m EventListModel) View() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("📋 Your Events"))
	b.WriteString("\n\n")

	if len(m.events) == 0 {
		b.WriteString(SubtitleStyle.Render("No events found. Create one!"))
		return b.String()
	}

	// Table header
	header := fmt.Sprintf("%-30s  %-12s  %-10s  %s", "Name", "Date", "Status", "Tickets")
	b.WriteString(TableHeaderStyle.Render(header))
	b.WriteString("\n")
	b.WriteString(Divider)
	b.WriteString("\n")

	// Events list
	for i, event := range m.events {
		cursor := "  "
		style := TableRowStyle
		if i == m.cursor {
			cursor = "▸ "
			style = TableSelectedRowStyle
		}

		date := event.StartsAt.Format("Jan 02, 2006")

		status := event.Status
		if status == "" {
			status = "draft"
		}

		name := event.Name
		if len(name) > 28 {
			name = name[:25] + "..."
		}

		row := fmt.Sprintf("%-30s  %-12s  %-10s  %d",
			name,
			date,
			status,
			event.SalesTotalCount,
		)
		b.WriteString(style.Render(cursor + row))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(HelpStyle.Render("[p] view purchasers • [enter] event details"))

	return b.String()
}
