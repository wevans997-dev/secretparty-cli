package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/wevans/secretparty-cli/internal/api"
)

// LoginModel handles the login screen
type LoginModel struct {
	emailInput    textinput.Model
	passwordInput textinput.Model
	focusIndex    int
	submitting    bool
}

// NewLoginModel creates a new login model
func NewLoginModel() LoginModel {
	emailInput := textinput.New()
	emailInput.Placeholder = "email@example.com"
	emailInput.Focus()
	emailInput.CharLimit = 100
	emailInput.Width = 40
	emailInput.PromptStyle = InputLabelStyle
	emailInput.TextStyle = InputStyle

	passwordInput := textinput.New()
	passwordInput.Placeholder = "password"
	passwordInput.EchoMode = textinput.EchoPassword
	passwordInput.EchoCharacter = '•'
	passwordInput.CharLimit = 100
	passwordInput.Width = 40
	passwordInput.PromptStyle = InputLabelStyle
	passwordInput.TextStyle = InputStyle

	return LoginModel{
		emailInput:    emailInput,
		passwordInput: passwordInput,
		focusIndex:    0,
	}
}

// Init initializes the login model
func (m LoginModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles messages for the login screen
func (m LoginModel) Update(msg tea.Msg, client *api.Client) (LoginModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "shift+tab", "up", "down":
			// Toggle focus between inputs
			if m.focusIndex == 0 {
				m.focusIndex = 1
				m.emailInput.Blur()
				m.passwordInput.Focus()
			} else {
				m.focusIndex = 0
				m.passwordInput.Blur()
				m.emailInput.Focus()
			}
			return m, nil

		case "enter":
			if m.focusIndex == 1 || (m.focusIndex == 0 && m.emailInput.Value() != "") {
				// Submit if on password or if email is filled and pressing enter
				email := strings.TrimSpace(m.emailInput.Value())
				password := m.passwordInput.Value()

				if email != "" && password != "" {
					m.submitting = true
					return m, m.authenticate(client, email, password)
				}

				// Move to password if email entered
				if m.focusIndex == 0 && email != "" {
					m.focusIndex = 1
					m.emailInput.Blur()
					m.passwordInput.Focus()
					return m, nil
				}
			}
		}
	}

	// Update the focused input
	var cmd tea.Cmd
	if m.focusIndex == 0 {
		m.emailInput, cmd = m.emailInput.Update(msg)
	} else {
		m.passwordInput, cmd = m.passwordInput.Update(msg)
	}

	return m, cmd
}

// View renders the login screen
func (m LoginModel) View() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("🔐 Login to Secret Party"))
	b.WriteString("\n\n")

	// Email field
	emailLabel := "Email"
	if m.focusIndex == 0 {
		emailLabel = "▸ " + emailLabel
	} else {
		emailLabel = "  " + emailLabel
	}
	b.WriteString(InputLabelStyle.Render(emailLabel))
	b.WriteString("\n")
	b.WriteString(m.emailInput.View())
	b.WriteString("\n\n")

	// Password field
	passwordLabel := "Password"
	if m.focusIndex == 1 {
		passwordLabel = "▸ " + passwordLabel
	} else {
		passwordLabel = "  " + passwordLabel
	}
	b.WriteString(InputLabelStyle.Render(passwordLabel))
	b.WriteString("\n")
	b.WriteString(m.passwordInput.View())
	b.WriteString("\n\n")

	if m.submitting {
		b.WriteString(SpinnerStyle.Render("Authenticating..."))
	} else {
		b.WriteString(SubtitleStyle.Render("Press Enter to login"))
	}

	return BoxStyle.Render(b.String())
}

// authenticate attempts to login
func (m LoginModel) authenticate(client *api.Client, email, password string) tea.Cmd {
	return func() tea.Msg {
		resp, err := client.Authenticate(email, password)
		if err != nil {
			return AuthErrorMsg{Err: err}
		}
		return AuthSuccessMsg{User: &resp.User, Token: resp.Token}
	}
}
