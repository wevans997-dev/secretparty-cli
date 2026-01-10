package tui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/wevans/secretparty-cli/internal/api"
)

// CreateEventStep represents the current step in the wizard
type CreateEventStep int

const (
	StepEventName CreateEventStep = iota
	StepEventSlug
	StepEventDescription
	StepEventDateTime
	StepEventVenue
	StepEventLocation
	StepEventCapacity
	StepEventPrivacy
	StepTicketTypeName
	StepTicketTypePrice
	StepTicketTypeQuantity
	StepTicketTypeDates
	StepAddAnotherTicket
	StepReview
	StepSubmitting
)

// CreateEventModel handles the event creation wizard
type CreateEventModel struct {
	step       CreateEventStep
	inputs     []textinput.Model
	focusIndex int

	eventName   string
	eventSlug   string
	description string
	startsAt    string
	endsAt      string
	timezone    string
	venue       string
	address     string
	city        string
	state       string
	capacity    int
	privacy     string

	ticketTypes   []TicketTypeData
	currentTicket TicketTypeData

	privacyOptions []string
	privacyCursor  int

	addAnother bool

	submitting    bool
	createdEvent  *api.Event
	validationErr string
}

// TicketTypeData holds ticket type form data
type TicketTypeData struct {
	Name           string
	Price          float64
	TotalAvailable int
	StartsAt       string
	EndsAt         string
}

// NewCreateEventModel creates a new event creation model
func NewCreateEventModel() CreateEventModel {
	inputs := make([]textinput.Model, 12)

	// Event name
	inputs[0] = textinput.New()
	inputs[0].Placeholder = "Summer Rooftop Party"
	inputs[0].Focus()
	inputs[0].CharLimit = 100
	inputs[0].Width = 50

	// Event slug
	inputs[1] = textinput.New()
	inputs[1].Placeholder = "summer-rooftop-2026"
	inputs[1].CharLimit = 50
	inputs[1].Width = 50

	// Description
	inputs[2] = textinput.New()
	inputs[2].Placeholder = "Join us for an amazing night..."
	inputs[2].CharLimit = 500
	inputs[2].Width = 60

	// Date/Time (start)
	inputs[3] = textinput.New()
	inputs[3].Placeholder = "2026-03-15 19:00"
	inputs[3].CharLimit = 20
	inputs[3].Width = 25

	inputs[4] = textinput.New()
	inputs[4].Placeholder = "2026-03-15 23:00"
	inputs[4].CharLimit = 20
	inputs[4].Width = 25

	// Venue name
	inputs[5] = textinput.New()
	inputs[5].Placeholder = "The Rooftop Lounge"
	inputs[5].CharLimit = 100
	inputs[5].Width = 50

	// Address
	inputs[6] = textinput.New()
	inputs[6].Placeholder = "123 Main St"
	inputs[6].CharLimit = 100
	inputs[6].Width = 50

	// City
	inputs[7] = textinput.New()
	inputs[7].Placeholder = "San Francisco"
	inputs[7].CharLimit = 50
	inputs[7].Width = 30

	// State
	inputs[8] = textinput.New()
	inputs[8].Placeholder = "CA"
	inputs[8].CharLimit = 2
	inputs[8].Width = 10

	// Capacity
	inputs[9] = textinput.New()
	inputs[9].Placeholder = "100"
	inputs[9].CharLimit = 5
	inputs[9].Width = 10

	// Ticket name
	inputs[10] = textinput.New()
	inputs[10].Placeholder = "General Admission"
	inputs[10].CharLimit = 50
	inputs[10].Width = 40

	// Ticket price
	inputs[11] = textinput.New()
	inputs[11].Placeholder = "25.00"
	inputs[11].CharLimit = 10
	inputs[11].Width = 15

	return CreateEventModel{
		step:           StepEventName,
		inputs:         inputs,
		focusIndex:     0,
		timezone:       "America/Los_Angeles",
		privacy:        "private",
		privacyOptions: []string{"private", "semi-private", "public"},
		privacyCursor:  0,
		ticketTypes:    []TicketTypeData{},
	}
}

func (m CreateEventModel) isTextInputStep() bool {
	switch m.step {
	case StepEventName, StepEventSlug, StepEventDescription, StepEventDateTime,
		StepEventVenue, StepEventLocation, StepEventCapacity,
		StepTicketTypeName, StepTicketTypePrice, StepTicketTypeQuantity:
		return true
	}
	return false
}

func (m CreateEventModel) Update(msg tea.Msg, client *api.Client) (CreateEventModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			return m.handleEnter(client)
		case "up":
			return m.handlePrevStep(), nil
		case "down":
			return m.handleNextStep(), nil
		case "left":
			if m.step == StepEventPrivacy {
				if m.privacyCursor > 0 {
					m.privacyCursor--
					m.privacy = m.privacyOptions[m.privacyCursor]
				}
				return m, nil
			} else if m.step == StepAddAnotherTicket {
				m.addAnother = true
				return m, nil
			}
		case "right":
			if m.step == StepEventPrivacy {
				if m.privacyCursor < len(m.privacyOptions)-1 {
					m.privacyCursor++
					m.privacy = m.privacyOptions[m.privacyCursor]
				}
				return m, nil
			} else if m.step == StepAddAnotherTicket {
				m.addAnother = false
				return m, nil
			}
		case "y":
			if m.step == StepAddAnotherTicket {
				m.addAnother = true
				return m.handleEnter(client)
			}
		case "n":
			if m.step == StepAddAnotherTicket {
				m.addAnother = false
				return m.handleEnter(client)
			}
		}
	}

	if m.isTextInputStep() {
		return m.updateInput(msg), nil
	}
	return m, nil
}

func (m CreateEventModel) handleEnter(client *api.Client) (CreateEventModel, tea.Cmd) {
	if m.step == StepReview {
		m.step = StepSubmitting
		return m, m.submitEvent(client)
	}
	return m.handleNextStep(), nil
}

func (m CreateEventModel) handlePrevStep() CreateEventModel {
	m = m.blurAllInputs()
	m.validationErr = ""

	switch m.step {
	case StepEventSlug:
		m.step = StepEventName
		m.inputs[0].Focus()
	case StepEventDescription:
		m.step = StepEventSlug
		m.inputs[1].Focus()
	case StepEventDateTime:
		if m.focusIndex == 1 {
			m.focusIndex = 0
			m.inputs[3].Focus()
		} else {
			m.step = StepEventDescription
			m.inputs[2].Focus()
		}
	case StepEventVenue:
		m.step = StepEventDateTime
		m.focusIndex = 1
		m.inputs[4].Focus()
	case StepEventLocation:
		m.step = StepEventVenue
		m.focusIndex = 0
		m.inputs[5].Focus()
	case StepEventCapacity:
		m.step = StepEventLocation
		m.focusIndex = 0
		m.inputs[6].Focus()
	case StepEventPrivacy:
		m.step = StepEventCapacity
		m.inputs[9].Focus()
	case StepTicketTypeName:
		if len(m.ticketTypes) > 0 {
			m.step = StepAddAnotherTicket
		} else {
			m.step = StepEventPrivacy
		}
	case StepTicketTypePrice:
		m.step = StepTicketTypeName
		m.inputs[10].Focus()
	case StepTicketTypeQuantity:
		m.step = StepTicketTypePrice
		m.inputs[11].Focus()
	case StepAddAnotherTicket:
		m.step = StepTicketTypeQuantity
		m.inputs[9].Focus()
	case StepReview:
		m.step = StepAddAnotherTicket
	}
	return m
}

func (m CreateEventModel) handleNextStep() CreateEventModel {
	m = m.saveCurrentStepData()
	m = m.blurAllInputs()

	switch m.step {
	case StepEventName:
		if m.inputs[0].Value() == "" {
			return m
		}
		m.step = StepEventSlug
		if m.inputs[1].Value() == "" {
			m.inputs[1].SetValue(generateSlug(m.inputs[0].Value()))
		}
		m.inputs[1].Focus()
	case StepEventSlug:
		m.step = StepEventDescription
		m.inputs[2].Focus()
	case StepEventDescription:
		m.step = StepEventDateTime
		m.focusIndex = 0
		m.inputs[3].Focus()
	case StepEventDateTime:
		if m.focusIndex == 0 {
			if m.inputs[3].Value() == "" {
				m.validationErr = "Start date is required"
				return m
			}
			startTime, err := time.ParseInLocation("2006-01-02 15:04", m.inputs[3].Value(), time.Local)
			if err != nil {
				m.validationErr = "Invalid format. Use: YYYY-MM-DD HH:MM"
				return m
			}
			if startTime.Before(time.Now()) {
				m.validationErr = "Start date must be in the future"
				return m
			}
			m.validationErr = ""
			m.focusIndex = 1
			m.inputs[3].Blur()
			m.inputs[4].Focus()
		} else {
			if m.inputs[4].Value() == "" {
				m.validationErr = "End date is required"
				return m
			}
			startTime, _ := time.ParseInLocation("2006-01-02 15:04", m.inputs[3].Value(), time.Local)
			endTime, err := time.ParseInLocation("2006-01-02 15:04", m.inputs[4].Value(), time.Local)
			if err != nil {
				m.validationErr = "Invalid format. Use: YYYY-MM-DD HH:MM"
				return m
			}
			if endTime.Before(time.Now()) {
				m.validationErr = "End date must be in the future"
				return m
			}
			if !endTime.After(startTime) {
				m.validationErr = "End date must be after start date"
				return m
			}
			m.validationErr = ""
			m.step = StepEventVenue
			m.inputs[5].Focus()
		}
	case StepEventVenue:
		m.step = StepEventLocation
		m.focusIndex = 0
		m.inputs[6].Focus()
	case StepEventLocation:
		m.step = StepEventCapacity
		m.inputs[9].Focus()
	case StepEventCapacity:
		m.step = StepEventPrivacy
	case StepEventPrivacy:
		m.step = StepTicketTypeName
		m.inputs[10].Focus()
	case StepTicketTypeName:
		if m.inputs[10].Value() == "" {
			return m
		}
		m.step = StepTicketTypePrice
		m.inputs[11].Focus()
	case StepTicketTypePrice:
		m.step = StepTicketTypeQuantity
		m.inputs[9].SetValue("")
		m.inputs[9].Placeholder = "50"
		m.inputs[9].Focus()
	case StepTicketTypeQuantity:
		qty, _ := strconv.Atoi(m.inputs[9].Value())
		if qty == 0 {
			qty = 50
		}
		m.currentTicket.Name = m.inputs[10].Value()
		price, _ := strconv.ParseFloat(m.inputs[11].Value(), 64)
		m.currentTicket.Price = price
		m.currentTicket.TotalAvailable = qty
		m.currentTicket.StartsAt = time.Now().Format(time.RFC3339)
		if m.startsAt != "" {
			if parsed, err := time.ParseInLocation("2006-01-02 15:04", m.startsAt, time.Local); err == nil {
				m.currentTicket.EndsAt = parsed.Format(time.RFC3339)
			}
		}
		m.ticketTypes = append(m.ticketTypes, m.currentTicket)
		m.currentTicket = TicketTypeData{}
		m.step = StepAddAnotherTicket
	case StepAddAnotherTicket:
		if m.addAnother {
			m.step = StepTicketTypeName
			m.inputs[10].SetValue("")
			m.inputs[11].SetValue("")
			m.inputs[10].Focus()
		} else {
			m.step = StepReview
		}
	}
	return m
}

func (m CreateEventModel) saveCurrentStepData() CreateEventModel {
	switch m.step {
	case StepEventName:
		m.eventName = m.inputs[0].Value()
	case StepEventSlug:
		m.eventSlug = m.inputs[1].Value()
		if m.eventSlug == "" {
			m.eventSlug = generateSlug(m.eventName)
		}
	case StepEventDescription:
		m.description = m.inputs[2].Value()
	case StepEventDateTime:
		m.startsAt = m.inputs[3].Value()
		m.endsAt = m.inputs[4].Value()
	case StepEventVenue:
		m.venue = m.inputs[5].Value()
	case StepEventLocation:
		m.address = m.inputs[6].Value()
		m.city = m.inputs[7].Value()
		m.state = m.inputs[8].Value()
	case StepEventCapacity:
		cap, _ := strconv.Atoi(m.inputs[9].Value())
		m.capacity = cap
	}
	return m
}

func (m CreateEventModel) blurAllInputs() CreateEventModel {
	for i := range m.inputs {
		m.inputs[i].Blur()
	}
	return m
}

// updateInput updates the currently focused input
func (m CreateEventModel) updateInput(msg tea.Msg) CreateEventModel {
	var idx int
	switch m.step {
	case StepEventName:
		idx = 0
	case StepEventSlug:
		idx = 1
	case StepEventDescription:
		idx = 2
	case StepEventDateTime:
		idx = 3 + m.focusIndex
	case StepEventVenue:
		idx = 5
	case StepEventLocation:
		idx = 6 + m.focusIndex
	case StepEventCapacity, StepTicketTypeQuantity:
		idx = 9
	case StepTicketTypeName:
		idx = 10
	case StepTicketTypePrice:
		idx = 11
	default:
		return m
	}

	var cmd tea.Cmd
	m.inputs[idx], cmd = m.inputs[idx].Update(msg)
	_ = cmd
	return m
}

// View renders the event creation wizard
func (m CreateEventModel) View() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("✨ Create New Event"))
	b.WriteString("\n\n")

	// Progress indicator
	progress := m.getProgress()
	b.WriteString(SubtitleStyle.Render(progress))
	b.WriteString("\n\n")

	switch m.step {
	case StepEventName:
		b.WriteString(InputLabelStyle.Render("Event Name"))
		b.WriteString("\n")
		b.WriteString(m.inputs[0].View())

	case StepEventSlug:
		b.WriteString(InputLabelStyle.Render("URL Slug"))
		b.WriteString("\n")
		b.WriteString(SubtitleStyle.Render("This will be in the URL: secretparty.io/e/"))
		b.WriteString("\n")
		b.WriteString(m.inputs[1].View())

	case StepEventDescription:
		b.WriteString(InputLabelStyle.Render("Description (optional)"))
		b.WriteString("\n")
		b.WriteString(m.inputs[2].View())

	case StepEventDateTime:
		b.WriteString(InputLabelStyle.Render("Start Date & Time"))
		b.WriteString("\n")
		b.WriteString(SubtitleStyle.Render("Format: YYYY-MM-DD HH:MM"))
		b.WriteString("\n")
		b.WriteString(m.inputs[3].View())
		b.WriteString("\n\n")
		b.WriteString(InputLabelStyle.Render("End Date & Time"))
		b.WriteString("\n")
		b.WriteString(m.inputs[4].View())
		if m.validationErr != "" {
			b.WriteString("\n\n")
			b.WriteString(ErrorStyle.Render("⚠ " + m.validationErr))
		}

	case StepEventVenue:
		b.WriteString(InputLabelStyle.Render("Venue Name (optional)"))
		b.WriteString("\n")
		b.WriteString(m.inputs[5].View())

	case StepEventLocation:
		b.WriteString(InputLabelStyle.Render("Location (optional)"))
		b.WriteString("\n\n")
		b.WriteString("Address: ")
		b.WriteString(m.inputs[6].View())
		b.WriteString("\n")
		b.WriteString("City: ")
		b.WriteString(m.inputs[7].View())
		b.WriteString("  State: ")
		b.WriteString(m.inputs[8].View())

	case StepEventCapacity:
		b.WriteString(InputLabelStyle.Render("Capacity (optional)"))
		b.WriteString("\n")
		b.WriteString(m.inputs[9].View())

	case StepEventPrivacy:
		b.WriteString(InputLabelStyle.Render("Privacy Level"))
		b.WriteString("\n\n")
		for i, opt := range m.privacyOptions {
			cursor := "  "
			if i == m.privacyCursor {
				cursor = "▸ "
				b.WriteString(MenuSelectedStyle.Render(cursor + opt))
			} else {
				b.WriteString(MenuItemStyle.Render(cursor + opt))
			}
			b.WriteString("  ")
		}
		b.WriteString("\n")
		b.WriteString(SubtitleStyle.Render("Use ← → to select"))

	case StepTicketTypeName:
		ticketNum := len(m.ticketTypes) + 1
		b.WriteString(InputLabelStyle.Render(fmt.Sprintf("Ticket Type #%d - Name", ticketNum)))
		b.WriteString("\n")
		b.WriteString(m.inputs[10].View())

	case StepTicketTypePrice:
		b.WriteString(InputLabelStyle.Render("Price ($)"))
		b.WriteString("\n")
		b.WriteString(m.inputs[11].View())

	case StepTicketTypeQuantity:
		b.WriteString(InputLabelStyle.Render("Quantity Available"))
		b.WriteString("\n")
		b.WriteString(m.inputs[9].View())

	case StepAddAnotherTicket:
		b.WriteString(SuccessStyle.Render(fmt.Sprintf("✓ Added ticket type: %s ($%.2f)",
			m.ticketTypes[len(m.ticketTypes)-1].Name,
			m.ticketTypes[len(m.ticketTypes)-1].Price)))
		b.WriteString("\n\n")
		b.WriteString(InputLabelStyle.Render("Add another ticket type?"))
		b.WriteString("\n\n")
		yesStyle := MenuItemStyle
		noStyle := MenuItemStyle
		if m.addAnother {
			yesStyle = MenuSelectedStyle
		} else {
			noStyle = MenuSelectedStyle
		}
		b.WriteString(yesStyle.Render("  [Y]es  "))
		b.WriteString(noStyle.Render("  [N]o  "))

	case StepReview:
		b.WriteString(InputLabelStyle.Render("Review Your Event"))
		b.WriteString("\n")
		b.WriteString(Divider)
		b.WriteString("\n\n")
		b.WriteString(fmt.Sprintf("Name: %s\n", m.eventName))
		b.WriteString(fmt.Sprintf("Slug: %s\n", m.eventSlug))
		b.WriteString(fmt.Sprintf("Date: %s\n", m.startsAt))
		if m.venue != "" {
			b.WriteString(fmt.Sprintf("Venue: %s\n", m.venue))
		}
		if m.city != "" {
			b.WriteString(fmt.Sprintf("Location: %s, %s\n", m.city, m.state))
		}
		b.WriteString(fmt.Sprintf("Privacy: %s\n", m.privacy))
		b.WriteString("\n")
		b.WriteString(InputLabelStyle.Render("Ticket Types:"))
		b.WriteString("\n")
		for _, tt := range m.ticketTypes {
			b.WriteString(fmt.Sprintf("  • %s - $%.2f (%d available)\n", tt.Name, tt.Price, tt.TotalAvailable))
		}
		b.WriteString("\n")
		b.WriteString(SuccessStyle.Render("Press Enter to create event"))

	case StepSubmitting:
		b.WriteString(SpinnerStyle.Render("Creating event..."))
	}

	if m.step != StepSubmitting {
		b.WriteString("\n\n")
		b.WriteString(HelpStyle.Render("[↑] prev • [↓/enter] next • [esc] cancel"))
	}

	return BoxStyle.Render(b.String())
}

// getProgress returns a progress string
func (m CreateEventModel) getProgress() string {
	steps := []string{"Name", "Slug", "Desc", "Date", "Venue", "Location", "Capacity", "Privacy", "Tickets", "Review"}
	stepIdx := int(m.step)
	if stepIdx >= len(steps) {
		stepIdx = len(steps) - 1
	}
	if m.step >= StepTicketTypeName && m.step <= StepAddAnotherTicket {
		stepIdx = 8
	}
	if m.step == StepReview || m.step == StepSubmitting {
		stepIdx = 9
	}

	var parts []string
	for i, s := range steps {
		if i < stepIdx {
			parts = append(parts, SuccessStyle.Render("✓ "+s))
		} else if i == stepIdx {
			parts = append(parts, TitleStyle.Render("▸ "+s))
		} else {
			parts = append(parts, SubtitleStyle.Render("○ "+s))
		}
	}
	return strings.Join(parts, " → ")
}

func (m CreateEventModel) submitEvent(client *api.Client) tea.Cmd {
	return func() tea.Msg {
		startTime, err := time.ParseInLocation("2006-01-02 15:04", m.startsAt, time.Local)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("invalid start time: %w", err)}
		}

		endTime := startTime.Add(4 * time.Hour)
		if m.endsAt != "" {
			if parsed, err := time.ParseInLocation("2006-01-02 15:04", m.endsAt, time.Local); err == nil {
				endTime = parsed
			}
		}

		req := api.CreateEventRequest{
			Name:                  m.eventName,
			Slug:                  m.eventSlug,
			Description:           m.description,
			StartsAt:              startTime.UTC().Format(time.RFC3339),
			EndsAt:                endTime.UTC().Format(time.RFC3339),
			Timezone:              m.timezone,
			Venue:                 m.venue,
			Address:               m.address,
			City:                  m.city,
			State:                 m.state,
			Country:               "US",
			Capacity:              m.capacity,
			MaxQuantity:           4,
			Privacy:               m.privacy,
			IsPublished:           false,
			IsEmailSendingEnabled: false,
			IsSendInvitationEmail: false,
		}

		// Create the event
		event, err := client.CreateEvent(req)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("failed to create event: %w", err)}
		}

		// Create ticket types
		for _, tt := range m.ticketTypes {
			productReq := api.CreateProductRequest{
				Name:           tt.Name,
				Type:           "ticket",
				Price:          tt.Price,
				TotalAvailable: tt.TotalAvailable,
				MaxQuantity:    4,
				InvitesPer:     0,
				IsVisible:      true,
				StartsAt:       tt.StartsAt,
				EndsAt:         tt.EndsAt,
			}

			_, err := client.CreateProduct(event.ID, productReq)
			if err != nil {
				// Log but don't fail - event is created
				fmt.Printf("Warning: failed to create ticket type %s: %v\n", tt.Name, err)
			}
		}

		return EventCreatedMsg{Event: event}
	}
}

// generateSlug creates a URL-friendly slug from a name
func generateSlug(name string) string {
	// Convert to lowercase
	slug := strings.ToLower(name)
	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")
	// Remove non-alphanumeric characters except hyphens
	reg := regexp.MustCompile("[^a-z0-9-]")
	slug = reg.ReplaceAllString(slug, "")
	// Remove consecutive hyphens
	reg = regexp.MustCompile("-+")
	slug = reg.ReplaceAllString(slug, "-")
	// Trim hyphens from ends
	slug = strings.Trim(slug, "-")
	return slug
}
