package tui

import "github.com/charmbracelet/lipgloss"

// Color palette - secret/mysterious party vibe
var (
	// Primary colors
	Purple     = lipgloss.Color("#9D4EDD")
	DarkPurple = lipgloss.Color("#7B2CBF")
	Pink       = lipgloss.Color("#E040FB")
	Gold       = lipgloss.Color("#FFD700")
	Cyan       = lipgloss.Color("#00BCD4")
	DarkGray   = lipgloss.Color("#1E1E1E")
	LightGray  = lipgloss.Color("#6C757D")
	White      = lipgloss.Color("#FFFFFF")
	Green      = lipgloss.Color("#4CAF50")
	Red        = lipgloss.Color("#F44336")
)

// Styles
var (
	// Header/Logo style
	LogoStyle = lipgloss.NewStyle().
			Foreground(Purple).
			Bold(true).
			MarginBottom(1)

	// Title style
	TitleStyle = lipgloss.NewStyle().
			Foreground(Gold).
			Bold(true).
			MarginBottom(1)

	// Subtitle
	SubtitleStyle = lipgloss.NewStyle().
			Foreground(LightGray).
			Italic(true)

	// Menu item styles
	MenuItemStyle = lipgloss.NewStyle().
			Foreground(White).
			PaddingLeft(2)

	MenuSelectedStyle = lipgloss.NewStyle().
				Foreground(Gold).
				Bold(true).
				PaddingLeft(2).
				SetString("▸ ")

	// Input styles
	InputStyle = lipgloss.NewStyle().
			Foreground(Cyan).
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(Purple).
			Padding(0, 1)

	InputLabelStyle = lipgloss.NewStyle().
			Foreground(Purple).
			Bold(true).
			MarginBottom(1)

	// Box/Container styles
	BoxStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(Purple).
			Padding(1, 2)

	// Success/Error styles
	SuccessStyle = lipgloss.NewStyle().
			Foreground(Green).
			Bold(true)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(Red).
			Bold(true)

	// Help text
	HelpStyle = lipgloss.NewStyle().
			Foreground(LightGray).
			MarginTop(1)

	// Table styles
	TableHeaderStyle = lipgloss.NewStyle().
				Foreground(Gold).
				Bold(true).
				BorderStyle(lipgloss.NormalBorder()).
				BorderBottom(true).
				BorderForeground(Purple)

	TableRowStyle = lipgloss.NewStyle().
			Foreground(White)

	TableSelectedRowStyle = lipgloss.NewStyle().
				Foreground(Cyan).
				Bold(true).
				Background(lipgloss.Color("#2D2D2D"))

	// Spinner style
	SpinnerStyle = lipgloss.NewStyle().
			Foreground(Pink)
)

// ASCII Art Logo
const Logo = `
   _____ ______ _____ _____  ______ _______ 
  / ____|  ____/ ____|  __ \|  ____|__   __|
 | (___ | |__ | |    | |__) | |__     | |   
  \___ \|  __|| |    |  _  /|  __|    | |   
  ____) | |___| |____| | \ \| |____   | |   
 |_____/|______\_____|_|  \_\______|  |_|   
                                            
  ____   ___  ____  _______   __
 |  _ \ / _ \|  _ \|__   __| \ \
 | |_) | |_| | |_) |  | |     \ \
 |  __/|  _  |  _ <   | |      > >
 | |   | | | | | \ \  | |     / /
 |_|   |_| |_|_|  \_\ |_|    /_/
`

// Compact logo for smaller screens
const LogoCompact = `
╔═══════════════════════════════════════╗
║   🎭  S E C R E T   P A R T Y  🎭    ║
╚═══════════════════════════════════════╝`

// Divider
const Divider = "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
