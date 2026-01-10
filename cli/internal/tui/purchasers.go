package tui

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/wevans/secretparty-cli/internal/api"
)

// PurchasersModel handles the purchasers view
type PurchasersModel struct {
	purchasers []api.Invitation
	cursor     int
	eventName  string
	eventID    string
}

// NewPurchasersModel creates a new purchasers model
func NewPurchasersModel() PurchasersModel {
	return PurchasersModel{
		purchasers: []api.Invitation{},
		cursor:     0,
	}
}

// SetPurchasers updates the purchasers list
func (m *PurchasersModel) SetPurchasers(purchasers []api.Invitation) {
	m.purchasers = purchasers
	m.cursor = 0
}

// SetEvent sets the current event info
func (m *PurchasersModel) SetEvent(event *api.Event) {
	if event != nil {
		m.eventName = event.Name
		m.eventID = event.ID
	}
}

// Update handles messages for the purchasers view
func (m PurchasersModel) Update(msg tea.Msg) (PurchasersModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.purchasers)-1 {
				m.cursor++
			}
		case "e":
			// Export to CSV
			return m, m.exportCSV()
		}
	}
	return m, nil
}

// View renders the purchasers list
func (m PurchasersModel) View() string {
	var b strings.Builder

	title := "🎟️ Ticket Purchasers"
	if m.eventName != "" {
		title = fmt.Sprintf("🎟️ Purchasers - %s", m.eventName)
	}
	b.WriteString(TitleStyle.Render(title))
	b.WriteString("\n\n")

	if len(m.purchasers) == 0 {
		b.WriteString(SubtitleStyle.Render("No purchasers yet."))
		return b.String()
	}

	// Summary
	b.WriteString(SubtitleStyle.Render(fmt.Sprintf("Total: %d purchasers", len(m.purchasers))))
	b.WriteString("\n\n")

	// Table header
	header := fmt.Sprintf("%-20s  %-20s  %-30s  %s", "First Name", "Last Name", "Email", "Tickets")
	b.WriteString(TableHeaderStyle.Render(header))
	b.WriteString("\n")
	b.WriteString(Divider)
	b.WriteString("\n")

	// Purchasers list (show max 15 at a time)
	startIdx := 0
	if m.cursor > 10 {
		startIdx = m.cursor - 10
	}
	endIdx := startIdx + 15
	if endIdx > len(m.purchasers) {
		endIdx = len(m.purchasers)
	}

	for i := startIdx; i < endIdx; i++ {
		p := m.purchasers[i]
		cursor := "  "
		style := TableRowStyle
		if i == m.cursor {
			cursor = "▸ "
			style = TableSelectedRowStyle
		}

		// Truncate fields if too long
		firstName := p.FirstName
		if len(firstName) > 18 {
			firstName = firstName[:15] + "..."
		}
		lastName := p.LastName
		if len(lastName) > 18 {
			lastName = lastName[:15] + "..."
		}
		email := p.Email
		if len(email) > 28 {
			email = email[:25] + "..."
		}

		row := fmt.Sprintf("%-20s  %-20s  %-30s  %d",
			firstName,
			lastName,
			email,
			p.ClaimedTicketCount,
		)
		b.WriteString(style.Render(cursor + row))
		b.WriteString("\n")
	}

	// Scroll indicator
	if len(m.purchasers) > 15 {
		b.WriteString(SubtitleStyle.Render(fmt.Sprintf("\n  Showing %d-%d of %d", startIdx+1, endIdx, len(m.purchasers))))
	}

	b.WriteString("\n\n")
	b.WriteString(HelpStyle.Render("[e] export to CSV • [esc] back"))

	return b.String()
}

// exportCSV exports purchasers to a CSV file
func (m PurchasersModel) exportCSV() tea.Cmd {
	return func() tea.Msg {
		filename := fmt.Sprintf("purchasers_%s_%s.csv",
			sanitizeFilename(m.eventName),
			time.Now().Format("20060102_150405"),
		)

		file, err := os.Create(filename)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("failed to create file: %w", err)}
		}
		defer file.Close()

		writer := csv.NewWriter(file)
		defer writer.Flush()

		// Header
		if err := writer.Write([]string{"First Name", "Last Name", "Email"}); err != nil {
			return ErrorMsg{Err: fmt.Errorf("failed to write header: %w", err)}
		}

		// Data rows
		for _, p := range m.purchasers {
			row := []string{p.FirstName, p.LastName, p.Email}
			if err := writer.Write(row); err != nil {
				return ErrorMsg{Err: fmt.Errorf("failed to write row: %w", err)}
			}
		}

		return ExportCompleteMsg{Filename: fmt.Sprintf("Exported to %s (%d records)", filename, len(m.purchasers))}
	}
}

// sanitizeFilename removes unsafe characters from filename
func sanitizeFilename(name string) string {
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
		" ", "_",
	)
	return replacer.Replace(name)
}
