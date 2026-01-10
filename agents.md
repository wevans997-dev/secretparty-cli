# Secret Party API - Reverse Engineering Notes

## Authentication

- Token-based auth via `x-access-token` header
- Token stored in browser `localStorage.getItem("token")`
- JWT format, contains user info (id, name, email, contacts)

## API Base URL

```
https://api.secretparty.io
```

## Key Endpoints

### Invitations (Organizer)

**List/Filter Invitations**
```
POST /organize/{eventId}/invitations/filter
Body: {"filters":{}, "page":1, "limit":100}
```

**Create Invitation**
```
POST /organize/{eventId}/invitations
Body: {
  "type": "email",           // required: "email" or "facebook"
  "first_name": "...",
  "last_name": "...",
  "email": "...",
  "invites_per": 0,          // how many can they invite
  "send_email": true         // false to create without sending
}
```

**Send/Resend Invitation Email**
```
POST /organize/{eventId}/invitations/{invitationId}/reset
```
Note: Changes stage from "added" to "sending"

**Update Invitation**
```
POST /organize/{eventId}/invitations/{invitationId}
Body: { ...fields to update... }
```

**Bulk Upload**
```
POST /organize/{eventId}/invitations/upload
```

**Search Contacts (for autocomplete)**
```
POST /organize/{eventId}/invitations/filter/autocomplete
Body: {"search": "name or email"}
```

**Get My Contacts (previous invitees)**
```
GET /organize/{eventId}/my-contacts
```
Returns contacts from your previous events with history

### Tickets (Organizer)

**List/Filter Tickets**
```
POST /organize/{eventId}/tickets/filter
Body: {"filters":{}, "page":1, "limit":100}
```

**Export Tickets**
```
POST /organize/{eventId}/tickets/export
```

### Products / Ticket Types (Organizer)

**Create Ticket Type**
```
POST /organize/{eventId}/products
Body: {
  "name": "Early Bird",           // required
  "price": 45.00,                 // required
  "starts_at": "2026-01-10T00:00:00.000Z",  // required
  "ends_at": "2026-01-24T00:00:00.000Z",    // required
  "total_available": 50,          // required
  "max_quantity": 1,              // required
  "invites_per": 0,               // required
  "is_visible": true,             // required
  "description": "<p>HTML</p>",   // optional
  "type": "ticket",               // optional: "ticket" or "add-on"
  "min_quantity": 0,              // optional
  "max_price": null,              // optional: for sliding scale
  "is_transfer_allowed": true,    // optional
  "is_standalone": false,         // optional: buy without invitation
  "require_contact_email": false, // optional
  "require_contact_phone": false, // optional
  "surcharge_enabled": false,     // optional
  "surcharge_type": "fixed",      // optional: "fixed" or "percent"
  "surcharge_amount": 0           // optional
}
```

**Update Ticket Type**
```
POST /organize/{eventId}/products/{productId}
Body: { ...fields to update... }
```

**Delete Ticket Type**
```
DELETE /organize/{eventId}/products/{productId}
```

**Get Change History**
```
GET /organize/{eventId}/products/{productId}/change-log
```

### Events (Organizer)

**List My Events**
```
GET /organize
```
Response: `{"events": [...]}`

Event list objects include summary fields:
- `status`: "pending", "active", etc. (NOT `is_published`)
- `sales_total_count`: number of tickets sold
- `sales_total_amount`: revenue string
- `products_available_count`: remaining ticket capacity
- `is_owner`: boolean
- `is_teammate`: boolean

**Get Event Details**
```
GET /organize/{eventId}
```

**Create Event**
```
POST /organize
Body: {
  "name": "Event Name",              // required
  "slug": "event-slug",              // required, URL-friendly
  "starts_at": "2026-01-14T03:00:00.000Z",  // required (UTC)
  "ends_at": "2026-01-14T05:00:00.000Z",    // required (UTC)
  "max_quantity": 1,                 // required
  "description": "<p>HTML</p>",      // optional
  "timezone": "America/Los_Angeles", // optional
  "venue": "Venue Name",             // optional
  "address": "123 Main St",          // optional
  "city": "San Francisco",           // optional
  "state": "CA",                     // optional
  "country": "US",                   // optional
  "capacity": 100,                   // optional
  "privacy": "private",              // "private", "semi-private", "public"
  "contact_name": "Organizer",       // optional
  "contact_email": "org@example.com",// optional
  "is_published": false,             // optional: draft mode
  "is_email_sending_enabled": false, // optional: disable all emails
  "is_send_invitation_email": false  // optional: disable invite emails
}
```

**Update Event**
```
POST /organize/{eventId}
Body: {
  "id": "{eventId}",
  ...fields to update...
}
```

**Publish Event & Enable Emails**
```
POST /organize/{eventId}
Body: {
  "id": "{eventId}",
  "is_published": true,
  "is_email_sending_enabled": true
}
```

**Delete Event**
```
DELETE /organize/{eventId}
```

### User

```
GET  /user                    # current user info
POST /authenticate            # login (body: {"email": "...", "password": "..."})
POST /register                # signup
```

### Products (Organizer)

**List Products/Ticket Types**
```
GET /organize/{eventId}/products
```
Response: `{"products": [...], "message": "Success"}`

## Data Models

### Invitation
```json
{
  "id": "Mq5drJAJN1",
  "code": "2HC4R8",              // 6-char unique code
  "level": 1,
  "stage": "added|sending|sent|opened|viewed|purchased|cancelled|opted-out|bounced",
  "type": "email",
  "status": "active",
  "first_name": "...",
  "last_name": "...",
  "email": "...",
  "invites_per": 0,
  "view_count": 0,
  "claimed_ticket_count": 0,
  "purchase_amount": "0.00",
  "created_invitation_count": 0,
  "is_active": true,
  "is_waiting": false
}
```

**Invitation Stages:**
- `added` - Created but email not sent
- `sending` - Email queued/sending
- `sent` - Email delivered
- `opened` - Email opened
- `viewed` - Invitation page viewed
- `purchased` - Ticket purchased
- `cancelled` - Invitation cancelled
- `opted-out` - User opted out
- `bounced` - Email bounced

### Ticket
```json
{
  "id": "KlRpVW0Y6X",
  "code": "59M77D",
  "status": "active|refunded",
  "stage": "sending",
  "first_name": "...",
  "last_name": "...",
  "email": "...",
  "purchase_price": "45.00",
  "service_fee": "3.38",
  "processing_fee": "3.61",
  "total": "51.99",
  "is_checked_in": false,
  "invitation_id": "...",
  "product_id": "...",
  "payment_id": "...",
  "invitation": { ... },        // nested invitation object
  "product": {                  // ticket type
    "id": "...",
    "name": "Super Early Bird",
    "type": "ticket"
  },
  "payment": {
    "stripe_charge": "ch_...",
    "payment_amount": "51.99"
  }
}
```

### Product (Ticket Type)
```json
{
  "id": "yZ5e77ANqD",
  "type": "ticket",               // "ticket" or "add-on"
  "name": "Early Bird",
  "description": null,
  "price": "50.00",
  "max_price": null,              // for sliding scale pricing
  "starts_at": "2026-01-10T00:00:00.000Z",
  "ends_at": "2026-01-24T00:00:00.000Z",
  "total_available": 10,
  "total_claimed": 0,
  "min_quantity": 0,
  "max_quantity": 1,
  "invites_per": 0,
  "is_visible": true,
  "is_transfer_allowed": true,
  "is_standalone": false,
  "require_contact_email": false,
  "require_contact_phone": false,
  "surcharge_enabled": false,
  "surcharge_amount": "0.00",
  "status": "active",
  "sold_out": false,
  "service_fee": "3.75",
  "processing_fee": "3.90",
  "fees": "7.65",
  "revenue": "50.00",
  "total_cost": "57.65"           // price + fees
}
```

## URL Patterns

- Event page: `https://www.secretparty.io/organize/{eventId}`
- Invitation link: `https://www.secretparty.io/e/{eventId}/{code}`

## Pagination

API returns:
```json
{
  "grid": {
    "pages": 120,
    "filtered": 1199,
    "count": 1199
  }
}
```

Use `page` and `limit` params to paginate.

**IMPORTANT QUIRKS:**
- The `limit` parameter is ignored by the API - it always returns 10 items per page
- The `grid.pages` field is only accurate on page 1 - subsequent pages return `pages: 0`
- When paginating, capture `grid.pages` from the first response and use that for the loop condition

## Tech Stack

- Frontend: AngularJS (legacy) + Next.js (signup flow)
- Payments: Stripe
- CDN: Cloudflare

## Workflow Examples

### Create Event Without Sending Emails
1. Create event with `is_published: false`, `is_email_sending_enabled: false`
2. Add ticket types via `/organize/{eventId}/products`
3. Add invitations with `send_email: false`
4. When ready: update event with `is_published: true`, `is_email_sending_enabled: true`
5. Send invites via `/organize/{eventId}/invitations/{id}/reset` for each

### Search and Invite from Contacts
1. Get contacts: `GET /organize/{eventId}/my-contacts`
2. Search/grep for name in response
3. Create invitation with contact's info

### Date/Time Handling
- All dates are UTC in ISO 8601 format
- Event times display in the event's timezone setting
- Example: 7pm PST = `2026-01-14T03:00:00.000Z` (UTC)
