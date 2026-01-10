package api

import (
	"encoding/json"
	"fmt"
	"time"
)

type Event struct {
	ID                    string     `json:"id"`
	Name                  string     `json:"name"`
	Slug                  string     `json:"slug"`
	Description           string     `json:"description,omitempty"`
	StartsAt              time.Time  `json:"starts_at"`
	EndsAt                *time.Time `json:"ends_at,omitempty"`
	Timezone              string     `json:"timezone,omitempty"`
	Venue                 string     `json:"venue,omitempty"`
	Address               string     `json:"address,omitempty"`
	City                  string     `json:"city,omitempty"`
	State                 string     `json:"state,omitempty"`
	Country               string     `json:"country,omitempty"`
	Capacity              int        `json:"capacity,omitempty"`
	MaxQuantity           int        `json:"max_quantity"`
	Privacy               string     `json:"privacy,omitempty"`
	ContactName           string     `json:"contact_name,omitempty"`
	ContactEmail          string     `json:"contact_email,omitempty"`
	Status                string     `json:"status"`
	IsPublished           bool       `json:"is_published"`
	IsEmailSendingEnabled bool       `json:"is_email_sending_enabled"`
	IsSendInvitationEmail bool       `json:"is_send_invitation_email"`
	IsOwner               bool       `json:"is_owner"`
	IsTeammate            bool       `json:"is_teammate"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`

	ProductsAvailableCount int    `json:"products_available_count"`
	SalesTotalCount        int    `json:"sales_total_count"`
	SalesTotalAmount       string `json:"sales_total_amount"`
}

// CreateEventRequest represents the request body for creating an event
type CreateEventRequest struct {
	Name                  string `json:"name"`
	Slug                  string `json:"slug"`
	Description           string `json:"description,omitempty"`
	StartsAt              string `json:"starts_at"` // ISO 8601 UTC
	EndsAt                string `json:"ends_at,omitempty"`
	Timezone              string `json:"timezone,omitempty"`
	Venue                 string `json:"venue,omitempty"`
	Address               string `json:"address,omitempty"`
	City                  string `json:"city,omitempty"`
	State                 string `json:"state,omitempty"`
	Country               string `json:"country,omitempty"`
	Capacity              int    `json:"capacity,omitempty"`
	MaxQuantity           int    `json:"max_quantity"`
	Privacy               string `json:"privacy,omitempty"`
	ContactName           string `json:"contact_name,omitempty"`
	ContactEmail          string `json:"contact_email,omitempty"`
	IsPublished           bool   `json:"is_published"`
	IsEmailSendingEnabled bool   `json:"is_email_sending_enabled"`
	IsSendInvitationEmail bool   `json:"is_send_invitation_email"`
}

// EventsResponse represents the wrapped events response
type EventsResponse struct {
	Events []Event `json:"events"`
}

// GetEvents fetches all events for the current user
func (c *Client) GetEvents() ([]Event, error) {
	respBody, err := c.request("GET", "/organize", nil)
	if err != nil {
		return nil, err
	}

	// Try wrapped response first: {"events": [...]}
	var wrapped EventsResponse
	if err := json.Unmarshal(respBody, &wrapped); err == nil && wrapped.Events != nil {
		return wrapped.Events, nil
	}

	// Try direct array: [...]
	var events []Event
	if err := json.Unmarshal(respBody, &events); err != nil {
		return nil, fmt.Errorf("failed to parse events response: %w", err)
	}

	return events, nil
}

// GetEvent fetches a single event by ID
func (c *Client) GetEvent(eventID string) (*Event, error) {
	respBody, err := c.request("GET", fmt.Sprintf("/organize/%s", eventID), nil)
	if err != nil {
		return nil, err
	}

	var event Event
	if err := json.Unmarshal(respBody, &event); err != nil {
		return nil, fmt.Errorf("failed to parse event response: %w", err)
	}

	return &event, nil
}

// CreateEvent creates a new event
func (c *Client) CreateEvent(req CreateEventRequest) (*Event, error) {
	respBody, err := c.request("POST", "/organize", req)
	if err != nil {
		return nil, err
	}

	var event Event
	if err := json.Unmarshal(respBody, &event); err != nil {
		return nil, fmt.Errorf("failed to parse create event response: %w", err)
	}

	return &event, nil
}

// UpdateEvent updates an existing event
func (c *Client) UpdateEvent(eventID string, updates map[string]interface{}) (*Event, error) {
	updates["id"] = eventID
	respBody, err := c.request("POST", fmt.Sprintf("/organize/%s", eventID), updates)
	if err != nil {
		return nil, err
	}

	var event Event
	if err := json.Unmarshal(respBody, &event); err != nil {
		return nil, fmt.Errorf("failed to parse update event response: %w", err)
	}

	return &event, nil
}

// DeleteEvent deletes an event
func (c *Client) DeleteEvent(eventID string) error {
	_, err := c.request("DELETE", fmt.Sprintf("/organize/%s", eventID), nil)
	return err
}
