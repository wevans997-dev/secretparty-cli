package tui

import "github.com/wevans/secretparty-cli/internal/api"

// Messages for communication between components

// AuthSuccessMsg is sent when authentication succeeds
type AuthSuccessMsg struct {
	User  *api.User
	Token string
}

// AuthErrorMsg is sent when authentication fails
type AuthErrorMsg struct {
	Err error
}

// EventsLoadedMsg is sent when events are loaded
type EventsLoadedMsg struct {
	Events []api.Event
}

// EventSelectedMsg is sent when an event is selected
type EventSelectedMsg struct {
	Event api.Event
}

// PurchasersLoadedMsg is sent when purchasers are loaded
type PurchasersLoadedMsg struct {
	Purchasers []api.Invitation
}

// ExportCompleteMsg is sent when CSV export completes
type ExportCompleteMsg struct {
	Filename string
}

// EventCreatedMsg is sent when a new event is created
type EventCreatedMsg struct {
	Event *api.Event
}

// ProductCreatedMsg is sent when a ticket type is created
type ProductCreatedMsg struct {
	Product *api.Product
}

// ErrorMsg is a generic error message
type ErrorMsg struct {
	Err error
}

// NavigateMsg requests navigation to a screen
type NavigateMsg struct {
	Screen Screen
}

// LoadingMsg indicates loading state change
type LoadingMsg struct {
	Loading bool
}

type ProductsLoadedMsg struct {
	Products []api.Product
}

type AttendeesLoadedMsg struct {
	Attendees []api.Ticket
}
