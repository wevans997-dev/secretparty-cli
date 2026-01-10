package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/wevans/secretparty-cli/internal/api"
)

const pageSize = 10

type EventDetailModel struct {
	event     *api.Event
	products  []api.Product
	attendees []api.Ticket
	loading   bool
	page      int
}

func NewEventDetailModel() EventDetailModel {
	return EventDetailModel{}
}

func (m *EventDetailModel) SetEvent(event *api.Event) {
	m.event = event
	m.page = 0
}

func (m *EventDetailModel) SetProducts(products []api.Product) {
	m.products = products
}

func (m *EventDetailModel) SetAttendees(attendees []api.Ticket) {
	sort.Slice(attendees, func(i, j int) bool {
		lastI := strings.ToLower(attendees[i].LastName)
		lastJ := strings.ToLower(attendees[j].LastName)
		if lastI != lastJ {
			return lastI < lastJ
		}
		return strings.ToLower(attendees[i].FirstName) < strings.ToLower(attendees[j].FirstName)
	})
	m.attendees = attendees
	m.loading = false
}

func (m *EventDetailModel) SetLoading(loading bool) {
	m.loading = loading
}

func (m EventDetailModel) Update(msg tea.Msg) (EventDetailModel, tea.Cmd) {
	totalPages := (len(m.attendees) + pageSize - 1) / pageSize
	if totalPages == 0 {
		totalPages = 1
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "left", "h":
			if m.page > 0 {
				m.page--
			}
		case "right", "l":
			if m.page < totalPages-1 {
				m.page++
			}
		case "e":
			if m.event != nil {
				return m, func() tea.Msg {
					return ExportAttendeesMsg{EventID: m.event.ID, EventName: m.event.Name, Attendees: m.attendees}
				}
			}
		}
	}
	return m, nil
}

func (m EventDetailModel) View() string {
	if m.event == nil {
		return SubtitleStyle.Render("No event selected")
	}

	var b strings.Builder

	b.WriteString(TitleStyle.Render("🎭 " + m.event.Name))
	b.WriteString("\n")
	b.WriteString(Divider)
	b.WriteString("\n\n")

	startDate := m.event.StartsAt.Format("Monday, January 2, 2006")
	startTime := m.event.StartsAt.Format("3:04 PM")
	endTime := ""
	if m.event.EndsAt != nil {
		endTime = m.event.EndsAt.Format("3:04 PM")
	}

	b.WriteString(InputLabelStyle.Render("📅 Date & Time"))
	b.WriteString("\n")
	if endTime != "" {
		b.WriteString(fmt.Sprintf("   %s\n   %s - %s", startDate, startTime, endTime))
	} else {
		b.WriteString(fmt.Sprintf("   %s at %s", startDate, startTime))
	}
	if m.event.Timezone != "" {
		b.WriteString(fmt.Sprintf(" (%s)", m.event.Timezone))
	}
	b.WriteString("\n\n")

	if m.event.Venue != "" {
		b.WriteString(InputLabelStyle.Render("📍 Location"))
		b.WriteString("\n")
		b.WriteString(fmt.Sprintf("   %s", m.event.Venue))
		if m.event.City != "" || m.event.State != "" {
			b.WriteString(fmt.Sprintf("\n   %s, %s", m.event.City, m.event.State))
		}
		b.WriteString("\n\n")
	}

	b.WriteString(InputLabelStyle.Render("🎟️ Ticket Sales"))
	b.WriteString("\n")
	if len(m.products) > 0 {
		totalSold := 0
		for _, p := range m.products {
			totalSold += p.TotalClaimed

			available := p.TotalAvailable - p.TotalClaimed
			statusIcon := "🟢"
			if available == 0 {
				statusIcon = "🔴"
			} else if available < 5 {
				statusIcon = "🟡"
			}

			priceDisplay := p.Price
			if p.MaxPrice != nil && *p.MaxPrice != "" && *p.MaxPrice != p.Price {
				priceDisplay = fmt.Sprintf("%s-%s", p.Price, *p.MaxPrice)
			}

			b.WriteString(fmt.Sprintf("   %s %-20s  $%-12s  %d/%d sold\n",
				statusIcon,
				truncate(p.Name, 20),
				priceDisplay,
				p.TotalClaimed,
				p.TotalAvailable,
			))
		}

		totalRevenue := 0.0
		for _, t := range m.attendees {
			if t.Status != "refunded" {
				var price float64
				fmt.Sscanf(t.PurchasePrice, "%f", &price)
				totalRevenue += price
			}
		}

		b.WriteString(fmt.Sprintf("\n   %s  %d tickets sold  •  $%.2f revenue\n",
			SuccessStyle.Render("TOTAL:"),
			totalSold,
			totalRevenue,
		))
	} else {
		b.WriteString("   No ticket types configured\n")
	}
	b.WriteString("\n")

	b.WriteString(InputLabelStyle.Render(fmt.Sprintf("👥 Attendees (%d)", len(m.attendees))))
	b.WriteString("\n")

	if m.loading {
		b.WriteString("   Loading attendees...\n")
	} else if len(m.attendees) == 0 {
		b.WriteString("   No attendees yet\n")
	} else {
		header := fmt.Sprintf("   %-18s  %-18s  %-30s  %s", "First", "Last", "Email", "Ticket")
		b.WriteString(SubtitleStyle.Render(header))
		b.WriteString("\n")

		totalPages := (len(m.attendees) + pageSize - 1) / pageSize
		startIdx := m.page * pageSize
		endIdx := startIdx + pageSize
		if endIdx > len(m.attendees) {
			endIdx = len(m.attendees)
		}

		for i := startIdx; i < endIdx; i++ {
			a := m.attendees[i]
			ticketName := ""
			if a.Product != nil {
				ticketName = a.Product.Name
			}

			statusPrefix := "   "
			if a.Status == "refunded" {
				statusPrefix = " ✗ "
			}

			row := fmt.Sprintf("%s%-18s  %-18s  %-30s  %s",
				statusPrefix,
				truncate(a.FirstName, 18),
				truncate(a.LastName, 18),
				truncate(a.Email, 30),
				truncate(ticketName, 15),
			)
			b.WriteString(row)
			b.WriteString("\n")
		}

		if totalPages > 1 {
			b.WriteString(fmt.Sprintf("\n   Page %d of %d", m.page+1, totalPages))
		}
	}

	b.WriteString("\n")
	b.WriteString(HelpStyle.Render("[e] export CSV • [←→] page • [esc] back"))

	return b.String()
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

type ExportAttendeesMsg struct {
	EventID   string
	EventName string
	Attendees []api.Ticket
}
