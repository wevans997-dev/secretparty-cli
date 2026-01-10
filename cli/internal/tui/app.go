package tui

import (
	"encoding/csv"
	"fmt"
	"os"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/wevans/secretparty-cli/internal/api"
	"github.com/wevans/secretparty-cli/internal/auth"
)

// Screen represents the current screen being displayed
type Screen int

const (
	ScreenLogin Screen = iota
	ScreenMainMenu
	ScreenEventList
	ScreenEventDetail
	ScreenPurchasers
	ScreenCreateEvent
	ScreenCreateTicketType
)

// App is the main application model
type App struct {
	screen        Screen
	width         int
	height        int
	client        *api.Client
	authStore     *auth.Store
	user          *api.User
	events        []api.Event
	selectedEvent *api.Event

	// Sub-models for each screen
	loginModel       LoginModel
	mainMenuModel    MainMenuModel
	eventListModel   EventListModel
	eventDetailModel EventDetailModel
	purchasersModel  PurchasersModel
	createEventModel CreateEventModel

	// Shared components
	spinner   spinner.Model
	loading   bool
	err       error
	statusMsg string
}

// NewApp creates a new application instance
func NewApp() *App {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = SpinnerStyle

	authStore := auth.NewStore()
	client := api.NewClient("")

	app := &App{
		screen:    ScreenLogin,
		client:    client,
		authStore: authStore,
		spinner:   s,
	}

	// Initialize sub-models
	app.loginModel = NewLoginModel()
	app.mainMenuModel = NewMainMenuModel()
	app.eventListModel = NewEventListModel()
	app.eventDetailModel = NewEventDetailModel()
	app.purchasersModel = NewPurchasersModel()
	app.createEventModel = NewCreateEventModel()

	return app
}

// Init initializes the application
func (a *App) Init() tea.Cmd {
	// Try to load existing credentials
	creds, err := a.authStore.Load()
	if err == nil && creds.Token != "" {
		a.client.SetToken(creds.Token)
		return tea.Batch(
			a.spinner.Tick,
			a.validateToken(),
		)
	}

	return tea.Batch(
		a.spinner.Tick,
		a.loginModel.Init(),
	)
}

// Update handles messages
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return a, tea.Quit
		case "q":
			// Only quit on "q" from main menu (not during text input)
			if a.screen == ScreenMainMenu {
				return a, tea.Quit
			}
		case "esc":
			// Don't handle esc on login screen
			if a.screen != ScreenLogin {
				return a.handleBack()
			}
		}

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height

	case spinner.TickMsg:
		var cmd tea.Cmd
		a.spinner, cmd = a.spinner.Update(msg)
		return a, cmd

	case AuthSuccessMsg:
		a.user = msg.User
		a.client.SetToken(msg.Token)
		a.authStore.Save(auth.Credentials{Token: msg.Token, Email: msg.User.Email})
		a.screen = ScreenMainMenu
		a.loading = false
		return a, nil

	case AuthErrorMsg:
		a.err = msg.Err
		a.loading = false
		return a, nil

	case EventsLoadedMsg:
		a.events = msg.Events
		a.loading = false
		a.eventListModel.SetEvents(msg.Events)
		return a, nil

	case EventSelectedMsg:
		a.selectedEvent = &msg.Event
		a.screen = ScreenEventDetail
		a.eventDetailModel.SetEvent(&msg.Event)
		a.eventDetailModel.SetLoading(true)
		return a, a.loadEventDetails(msg.Event.ID)

	case ProductsLoadedMsg:
		a.eventDetailModel.SetProducts(msg.Products)
		return a, nil

	case AttendeesLoadedMsg:
		a.eventDetailModel.SetAttendees(msg.Attendees)
		return a, nil

	case PurchasersLoadedMsg:
		a.purchasersModel.SetPurchasers(msg.Purchasers)
		a.loading = false
		return a, nil

	case ExportAttendeesMsg:
		return a, a.exportAttendees(msg.EventName, msg.Attendees)

	case ExportCompleteMsg:
		a.statusMsg = msg.Filename
		return a, nil

	case EventCreatedMsg:
		a.statusMsg = "Event created: " + msg.Event.Name
		a.screen = ScreenEventList
		return a, a.loadEvents()

	case ErrorMsg:
		a.err = msg.Err
		a.loading = false
		return a, nil

	case NavigateMsg:
		return a.navigate(msg.Screen)
	}

	// Delegate to current screen
	return a.updateCurrentScreen(msg)
}

// View renders the application
func (a *App) View() string {
	var content string

	// Header - use the big ASCII logo
	header := LogoStyle.Render(Logo)

	// Loading indicator
	if a.loading {
		content = a.spinner.View() + " Loading..."
	} else {
		switch a.screen {
		case ScreenLogin:
			content = a.loginModel.View()
		case ScreenMainMenu:
			content = a.mainMenuModel.View()
		case ScreenEventList:
			content = a.eventListModel.View()
		case ScreenEventDetail:
			content = a.eventDetailModel.View()
		case ScreenPurchasers:
			content = a.purchasersModel.View()
		case ScreenCreateEvent:
			content = a.createEventModel.View()
		default:
			content = "Unknown screen"
		}
	}

	// Error display
	errDisplay := ""
	if a.err != nil {
		errDisplay = "\n" + ErrorStyle.Render("Error: "+a.err.Error())
	}

	// Status message
	statusDisplay := ""
	if a.statusMsg != "" {
		statusDisplay = "\n" + SuccessStyle.Render(a.statusMsg)
	}

	// Help text
	help := HelpStyle.Render("\n[ctrl+c] quit • [esc] back • [↑↓] navigate • [enter] select")

	return header + "\n\n" + content + errDisplay + statusDisplay + help
}

// handleBack navigates back
func (a *App) handleBack() (tea.Model, tea.Cmd) {
	switch a.screen {
	case ScreenEventList, ScreenCreateEvent:
		a.screen = ScreenMainMenu
	case ScreenPurchasers, ScreenEventDetail:
		a.screen = ScreenEventList
	}
	a.err = nil
	a.statusMsg = ""
	return a, nil
}

// navigate changes screens
func (a *App) navigate(screen Screen) (tea.Model, tea.Cmd) {
	a.screen = screen
	a.err = nil
	a.statusMsg = ""

	switch screen {
	case ScreenEventList:
		a.loading = true
		return a, a.loadEvents()
	case ScreenPurchasers:
		if a.selectedEvent != nil {
			a.loading = true
			return a, a.loadPurchasers(a.selectedEvent.ID)
		}
	}

	return a, nil
}

// updateCurrentScreen delegates updates to the current screen model
func (a *App) updateCurrentScreen(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch a.screen {
	case ScreenLogin:
		a.loginModel, cmd = a.loginModel.Update(msg, a.client)
	case ScreenMainMenu:
		a.mainMenuModel, cmd = a.mainMenuModel.Update(msg)
	case ScreenEventList:
		a.eventListModel, cmd = a.eventListModel.Update(msg)
	case ScreenEventDetail:
		a.eventDetailModel, cmd = a.eventDetailModel.Update(msg)
	case ScreenPurchasers:
		a.purchasersModel, cmd = a.purchasersModel.Update(msg)
	case ScreenCreateEvent:
		a.createEventModel, cmd = a.createEventModel.Update(msg, a.client)
	}

	return a, cmd
}

// Commands

func (a *App) validateToken() tea.Cmd {
	return func() tea.Msg {
		user, err := a.client.GetCurrentUser()
		if err != nil {
			return AuthErrorMsg{Err: err}
		}
		creds, _ := a.authStore.Load()
		return AuthSuccessMsg{User: user, Token: creds.Token}
	}
}

func (a *App) loadEvents() tea.Cmd {
	return func() tea.Msg {
		events, err := a.client.GetEvents()
		if err != nil {
			return ErrorMsg{Err: err}
		}
		return EventsLoadedMsg{Events: events}
	}
}

func (a *App) loadPurchasers(eventID string) tea.Cmd {
	return func() tea.Msg {
		purchasers, err := a.client.GetPurchasers(eventID)
		if err != nil {
			return ErrorMsg{Err: err}
		}
		return PurchasersLoadedMsg{Purchasers: purchasers}
	}
}

func (a *App) loadEventDetails(eventID string) tea.Cmd {
	return tea.Batch(
		func() tea.Msg {
			products, err := a.client.GetProducts(eventID)
			if err != nil {
				return ErrorMsg{Err: err}
			}
			return ProductsLoadedMsg{Products: products}
		},
		func() tea.Msg {
			tickets, err := a.client.GetAllTickets(eventID)
			if err != nil {
				return ErrorMsg{Err: err}
			}
			return AttendeesLoadedMsg{Attendees: tickets}
		},
	)
}

func (a *App) exportAttendees(eventName string, attendees []api.Ticket) tea.Cmd {
	return func() tea.Msg {
		filename := fmt.Sprintf("attendees_%s_%s.csv",
			sanitizeFilename(eventName),
			time.Now().Format("20060102_150405"),
		)

		file, err := os.Create(filename)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("failed to create file: %w", err)}
		}
		defer file.Close()

		writer := csv.NewWriter(file)
		defer writer.Flush()

		writer.Write([]string{"First Name", "Last Name", "Email", "Ticket Type", "Status"})

		for _, a := range attendees {
			ticketType := ""
			if a.Product != nil {
				ticketType = a.Product.Name
			}
			writer.Write([]string{a.FirstName, a.LastName, a.Email, ticketType, a.Status})
		}

		return ExportCompleteMsg{Filename: fmt.Sprintf("Exported %d attendees to %s", len(attendees), filename)}
	}
}
