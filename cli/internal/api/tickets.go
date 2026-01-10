package api

import (
	"encoding/json"
	"fmt"
	"time"
)

// Ticket represents a purchased ticket
type Ticket struct {
	ID            string      `json:"id"`
	Code          string      `json:"code"`
	Status        string      `json:"status"` // active, refunded
	Stage         string      `json:"stage"`
	FirstName     string      `json:"first_name"`
	LastName      string      `json:"last_name"`
	Email         string      `json:"email"`
	PurchasePrice string      `json:"purchase_price"`
	ServiceFee    string      `json:"service_fee"`
	ProcessingFee string      `json:"processing_fee"`
	Total         string      `json:"total"`
	IsCheckedIn   bool        `json:"is_checked_in"`
	InvitationID  string      `json:"invitation_id"`
	ProductID     string      `json:"product_id"`
	PaymentID     string      `json:"payment_id"`
	CreatedAt     time.Time   `json:"created_at"`
	Invitation    *Invitation `json:"invitation,omitempty"`
	Product       *Product    `json:"product,omitempty"`
}

// Product represents a ticket type
type Product struct {
	ID                  string  `json:"id"`
	Type                string  `json:"type"` // ticket, add-on
	Name                string  `json:"name"`
	Description         string  `json:"description,omitempty"`
	Price               string  `json:"price"`
	MaxPrice            *string `json:"max_price,omitempty"` // for sliding scale
	StartsAt            string  `json:"starts_at"`
	EndsAt              string  `json:"ends_at"`
	TotalAvailable      int     `json:"total_available"`
	TotalClaimed        int     `json:"total_claimed"`
	MinQuantity         int     `json:"min_quantity"`
	MaxQuantity         int     `json:"max_quantity"`
	InvitesPer          int     `json:"invites_per"`
	IsVisible           bool    `json:"is_visible"`
	IsTransferAllowed   bool    `json:"is_transfer_allowed"`
	IsStandalone        bool    `json:"is_standalone"`
	RequireContactEmail bool    `json:"require_contact_email"`
	RequireContactPhone bool    `json:"require_contact_phone"`
	SurchargeEnabled    bool    `json:"surcharge_enabled"`
	SurchargeType       string  `json:"surcharge_type,omitempty"`
	SurchargeAmount     string  `json:"surcharge_amount,omitempty"`
	Status              string  `json:"status"`
	SoldOut             bool    `json:"sold_out"`
	ServiceFee          string  `json:"service_fee"`
	ProcessingFee       string  `json:"processing_fee"`
	Fees                string  `json:"fees"`
	Revenue             string  `json:"revenue"`
	TotalCost           string  `json:"total_cost"`
}

// CreateProductRequest represents the request body for creating a product
type CreateProductRequest struct {
	Name                string   `json:"name"`
	Type                string   `json:"type,omitempty"` // ticket, add-on
	Price               float64  `json:"price"`
	MaxPrice            *float64 `json:"max_price,omitempty"`
	StartsAt            string   `json:"starts_at"`
	EndsAt              string   `json:"ends_at"`
	TotalAvailable      int      `json:"total_available"`
	MaxQuantity         int      `json:"max_quantity"`
	MinQuantity         int      `json:"min_quantity,omitempty"`
	InvitesPer          int      `json:"invites_per"`
	IsVisible           bool     `json:"is_visible"`
	Description         string   `json:"description,omitempty"`
	IsTransferAllowed   bool     `json:"is_transfer_allowed,omitempty"`
	IsStandalone        bool     `json:"is_standalone,omitempty"`
	RequireContactEmail bool     `json:"require_contact_email,omitempty"`
	RequireContactPhone bool     `json:"require_contact_phone,omitempty"`
	SurchargeEnabled    bool     `json:"surcharge_enabled,omitempty"`
	SurchargeType       string   `json:"surcharge_type,omitempty"`
	SurchargeAmount     float64  `json:"surcharge_amount,omitempty"`
}

// Invitation represents an event invitation
type Invitation struct {
	ID                     string `json:"id"`
	Code                   string `json:"code"`
	Level                  int    `json:"level"`
	Stage                  string `json:"stage"` // added, sending, sent, opened, viewed, purchased, cancelled, opted-out, bounced
	Type                   string `json:"type"`  // email, facebook
	Status                 string `json:"status"`
	FirstName              string `json:"first_name"`
	LastName               string `json:"last_name"`
	Email                  string `json:"email"`
	InvitesPer             int    `json:"invites_per"`
	ViewCount              int    `json:"view_count"`
	ClaimedTicketCount     int    `json:"claimed_ticket_count"`
	PurchaseAmount         string `json:"purchase_amount"`
	CreatedInvitationCount int    `json:"created_invitation_count"`
	IsActive               bool   `json:"is_active"`
	IsWaiting              bool   `json:"is_waiting"`
}

// TicketsResponse represents the paginated tickets response
type TicketsResponse struct {
	Tickets []Ticket `json:"tickets"`
	Grid    Grid     `json:"grid"`
}

// InvitationsResponse represents the paginated invitations response
type InvitationsResponse struct {
	Invitations []Invitation `json:"invitations"`
	Grid        Grid         `json:"grid"`
}

// Grid represents pagination info
type Grid struct {
	Pages    int `json:"pages"`
	Filtered int `json:"filtered"`
	Count    int `json:"count"`
}

// GetTickets fetches tickets for an event with pagination
func (c *Client) GetTickets(eventID string, page, limit int) (*TicketsResponse, error) {
	body := map[string]interface{}{
		"filters": map[string]interface{}{},
		"page":    page,
		"limit":   limit,
	}

	respBody, err := c.request("POST", fmt.Sprintf("/organize/%s/tickets/filter", eventID), body)
	if err != nil {
		return nil, err
	}

	var resp TicketsResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse tickets response: %w", err)
	}

	return &resp, nil
}

func (c *Client) GetAllTickets(eventID string) ([]Ticket, error) {
	var allTickets []Ticket
	page := 1
	limit := 100
	totalPages := 0

	for {
		resp, err := c.GetTickets(eventID, page, limit)
		if err != nil {
			return nil, err
		}

		allTickets = append(allTickets, resp.Tickets...)

		if page == 1 {
			totalPages = resp.Grid.Pages
		}

		if page >= totalPages || len(resp.Tickets) == 0 {
			break
		}
		page++
	}

	return allTickets, nil
}

// GetInvitations fetches invitations for an event with pagination
func (c *Client) GetInvitations(eventID string, page, limit int) (*InvitationsResponse, error) {
	body := map[string]interface{}{
		"filters": map[string]interface{}{},
		"page":    page,
		"limit":   limit,
	}

	respBody, err := c.request("POST", fmt.Sprintf("/organize/%s/invitations/filter", eventID), body)
	if err != nil {
		return nil, err
	}

	var resp InvitationsResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse invitations response: %w", err)
	}

	return &resp, nil
}

func (c *Client) GetAllInvitations(eventID string) ([]Invitation, error) {
	var allInvitations []Invitation
	page := 1
	limit := 100
	totalPages := 0

	for {
		resp, err := c.GetInvitations(eventID, page, limit)
		if err != nil {
			return nil, err
		}

		allInvitations = append(allInvitations, resp.Invitations...)

		if page == 1 {
			totalPages = resp.Grid.Pages
		}

		if page >= totalPages || len(resp.Invitations) == 0 {
			break
		}
		page++
	}

	return allInvitations, nil
}

// GetPurchasers returns only invitations that have purchased tickets
func (c *Client) GetPurchasers(eventID string) ([]Invitation, error) {
	allInvitations, err := c.GetAllInvitations(eventID)
	if err != nil {
		return nil, err
	}

	var purchasers []Invitation
	for _, inv := range allInvitations {
		if inv.ClaimedTicketCount > 0 {
			purchasers = append(purchasers, inv)
		}
	}

	return purchasers, nil
}

// CreateProduct creates a new ticket type for an event
func (c *Client) CreateProduct(eventID string, req CreateProductRequest) (*Product, error) {
	respBody, err := c.request("POST", fmt.Sprintf("/organize/%s/products", eventID), req)
	if err != nil {
		return nil, err
	}

	var product Product
	if err := json.Unmarshal(respBody, &product); err != nil {
		return nil, fmt.Errorf("failed to parse create product response: %w", err)
	}

	return &product, nil
}

type ProductsResponse struct {
	Products []Product `json:"products"`
}

func (c *Client) GetProducts(eventID string) ([]Product, error) {
	respBody, err := c.request("GET", fmt.Sprintf("/organize/%s/products", eventID), nil)
	if err != nil {
		return nil, err
	}

	var wrapped ProductsResponse
	if err := json.Unmarshal(respBody, &wrapped); err == nil && wrapped.Products != nil {
		return wrapped.Products, nil
	}

	var products []Product
	if err := json.Unmarshal(respBody, &products); err != nil {
		return nil, fmt.Errorf("failed to parse products response: %w", err)
	}

	return products, nil
}
