// Package export saves everything Secret Party holds about your events to
// private files on this computer. It never changes anything on Secret Party.
package export

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/wevans/secretparty-cli/internal/api"
)

// Options says what to export and where to
type Options struct {
	// Dir is where the files go. It is created if needed.
	Dir string
	// EventID limits the export to one event. Empty means every event you own.
	EventID string
	// Log receives progress: event names and counts, never guest details.
	Log io.Writer
}

// Manifest describes one event's saved files. It holds no guest details.
type Manifest struct {
	EventID     string    `json:"event_id"`
	ExportedAt  time.Time `json:"exported_at"`
	Products    int       `json:"products"`
	Tickets     int       `json:"tickets"`
	Invitations int       `json:"invitations"`
	// Fields counts the records that have a value in each field
	Fields   map[string]map[string]int `json:"fields"`
	Warnings []string                  `json:"warnings,omitempty"`
}

type event struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	IsOwner bool   `json:"is_owner"`
}

// Ids become part of file paths and request paths
var safeID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Run exports events one at a time. An event's folder appears only once that
// event is complete, so running again carries on with whatever is missing.
func Run(reader *api.Reader, opts Options) error {
	dir, err := prepareDir(opts.Dir)
	if err != nil {
		return err
	}

	raw, err := reader.Get("/organize")
	if err != nil {
		if api.IsUnauthorized(err) {
			return loginAgain(err)
		}
		return fmt.Errorf("could not list events: %w", err)
	}
	items, err := list(raw, "events")
	if err != nil {
		return fmt.Errorf("could not read the event list: %w", err)
	}

	var events []event
	notOwned := 0
	for _, item := range items {
		var e event
		if err := json.Unmarshal(item, &e); err != nil {
			return fmt.Errorf("could not read the event list: %w", err)
		}
		if opts.EventID != "" && e.ID != opts.EventID {
			continue
		}
		if !e.IsOwner {
			notOwned++
			continue
		}
		if !safeID.MatchString(e.ID) {
			return fmt.Errorf("unexpected event id %q", e.ID)
		}
		events = append(events, e)
	}
	if len(events) == 0 {
		if notOwned > 0 {
			return errors.New("nothing to export: you are not the owner")
		}
		return errors.New("no matching events found")
	}
	if err := writeFile(filepath.Join(dir, "events.json"), raw); err != nil {
		return err
	}

	failed := 0
	for i, e := range events {
		prefix := fmt.Sprintf("[%d/%d] %s", i+1, len(events), e.Name)
		final := filepath.Join(dir, e.ID)
		if _, err := os.Stat(filepath.Join(final, "manifest.json")); err == nil {
			fmt.Fprintf(opts.Log, "%s: already saved\n", prefix)
			continue
		}

		fmt.Fprintf(opts.Log, "%s: exporting...\n", prefix)
		m, err := exportEvent(reader, e.ID, final)
		if err != nil {
			if api.IsUnauthorized(err) {
				return loginAgain(err)
			}
			failed++
			fmt.Fprintf(opts.Log, "    FAILED: %v\n", err)
			continue
		}
		fmt.Fprintf(opts.Log, "    %d ticket types, %d tickets, %d invitations\n", m.Products, m.Tickets, m.Invitations)
		for _, w := range m.Warnings {
			fmt.Fprintf(opts.Log, "    warning: %s\n", w)
		}
	}

	if notOwned > 0 {
		fmt.Fprintf(opts.Log, "Skipped %d events you do not own.\n", notOwned)
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d events were not saved. Run this again to retry them", failed, len(events))
	}
	fmt.Fprintf(opts.Log, "Saved to %s\n", dir)
	return nil
}

func loginAgain(err error) error {
	return fmt.Errorf("%w (run `sp login`, then run this again to carry on)", err)
}

// exportEvent saves one event to a temporary folder, then renames it
func exportEvent(reader *api.Reader, id, final string) (*Manifest, error) {
	tmp := final + ".partial"
	if err := os.RemoveAll(tmp); err != nil {
		return nil, err
	}
	if err := os.Mkdir(tmp, 0700); err != nil {
		return nil, err
	}

	m := &Manifest{EventID: id, ExportedAt: time.Now().UTC(), Fields: map[string]map[string]int{}}

	details, err := reader.Get("/organize/" + id)
	if err != nil {
		return nil, fmt.Errorf("event details: %w", err)
	}
	if err := writeFile(filepath.Join(tmp, "event.json"), details); err != nil {
		return nil, err
	}

	raw, err := reader.Get("/organize/" + id + "/products")
	if err != nil {
		return nil, fmt.Errorf("ticket types: %w", err)
	}
	products, err := list(raw, "products")
	if err != nil {
		return nil, fmt.Errorf("ticket types: %w", err)
	}
	m.Products = len(products)
	if err := writeFile(filepath.Join(tmp, "products.json"), raw); err != nil {
		return nil, err
	}

	for _, kind := range []string{"tickets", "invitations"} {
		records, warning, err := allPages(reader, id, kind)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", kind, err)
		}
		if warning != "" {
			m.Warnings = append(m.Warnings, warning)
		}
		m.Fields[kind] = countFields(records)
		if kind == "tickets" {
			m.Tickets = len(records)
		} else {
			m.Invitations = len(records)
		}
		if err := writeRecords(filepath.Join(tmp, kind+".json"), records); err != nil {
			return nil, err
		}
	}

	// An extra: the same people are in the tickets and invitations, so an event
	// is still complete without it.
	contacts, err := reader.Get("/organize/" + id + "/my-contacts")
	switch {
	case api.IsUnauthorized(err):
		return nil, err
	case err != nil:
		m.Warnings = append(m.Warnings, fmt.Sprintf("past contacts were not saved: %v", err))
	default:
		if err := writeFile(filepath.Join(tmp, "my-contacts.json"), contacts); err != nil {
			return nil, err
		}
	}

	manifest, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := writeFile(filepath.Join(tmp, "manifest.json"), manifest); err != nil {
		return nil, err
	}
	return m, os.Rename(tmp, final)
}

// allPages fetches every page of a listing and checks the total against Secret
// Party's own. The API ignores "limit", and reports the number of pages on page
// 1 only.
func allPages(reader *api.Reader, eventID, kind string) ([]json.RawMessage, string, error) {
	var records []json.RawMessage
	seen := map[string]bool{}
	pages, expected, total := 1, 0, 0

	for page := 1; page <= pages; page++ {
		raw, err := reader.Page(eventID, kind, page)
		if err != nil {
			return nil, "", fmt.Errorf("page %d: %w", page, err)
		}
		if page == 1 {
			var resp struct {
				Grid *struct {
					Pages    json.RawMessage `json:"pages"`
					Filtered json.RawMessage `json:"filtered"`
					Count    json.RawMessage `json:"count"`
				} `json:"grid"`
			}
			if err := json.Unmarshal(raw, &resp); err != nil || resp.Grid == nil {
				return nil, "", errors.New("the response has no totals, so the export cannot be checked")
			}
			var errs [3]error
			pages, errs[0] = number(resp.Grid.Pages)
			expected, errs[1] = number(resp.Grid.Filtered)
			total, errs[2] = number(resp.Grid.Count)
			for _, err := range errs {
				if err != nil {
					return nil, "", errors.New("the response has no totals, so the export cannot be checked")
				}
			}
		}

		items, err := list(raw, kind)
		if err != nil {
			return nil, "", fmt.Errorf("page %d: %w", page, err)
		}
		for _, item := range items {
			var record struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(item, &record); err != nil || record.ID == "" {
				return nil, "", fmt.Errorf("page %d has a record with no id", page)
			}
			// The list can shift between pages while people are buying
			if !seen[record.ID] {
				seen[record.ID] = true
				records = append(records, item)
			}
		}
	}

	if len(records) != expected {
		return nil, "", fmt.Errorf("got %d but Secret Party says there are %d", len(records), expected)
	}
	warning := ""
	if total != expected {
		warning = fmt.Sprintf("Secret Party counts %d %s but only lists %d", total, kind, expected)
	}
	return records, warning, nil
}

// list reads an array, either bare or wrapped as {"<key>": [...]}
func list(raw json.RawMessage, key string) ([]json.RawMessage, error) {
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err == nil {
		return items, nil
	}
	var wrapped map[string]json.RawMessage
	if err := json.Unmarshal(raw, &wrapped); err != nil {
		return nil, errors.New("unexpected response")
	}
	if err := json.Unmarshal(wrapped[key], &items); err != nil || items == nil {
		return nil, fmt.Errorf("the response has no %q list", key)
	}
	return items, nil
}

func number(raw json.RawMessage) (int, error) {
	return strconv.Atoi(strings.Trim(string(raw), `"`))
}

// countFields counts non-empty values by field name, one level deep
func countFields(records []json.RawMessage) map[string]int {
	counts := map[string]int{}
	for _, record := range records {
		var fields map[string]json.RawMessage
		if json.Unmarshal(record, &fields) != nil {
			continue
		}
		for name, value := range fields {
			var nested map[string]json.RawMessage
			if json.Unmarshal(value, &nested) == nil && nested != nil {
				for inner, v := range nested {
					addField(counts, name+"."+inner, v)
				}
				continue
			}
			addField(counts, name, value)
		}
	}
	return counts
}

func addField(counts map[string]int, name string, value json.RawMessage) {
	switch string(value) {
	case "null", `""`, "[]", "{}":
		counts[name] += 0 // still shows that the field exists
	default:
		counts[name]++
	}
}

func writeRecords(path string, records []json.RawMessage) error {
	var b bytes.Buffer
	b.WriteString("[")
	for i, record := range records {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n")
		b.Write(record)
	}
	b.WriteString("\n]\n")
	return writeFile(path, b.Bytes())
}

func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0600)
}

// prepareDir creates the folder, readable only by this user. It refuses a
// folder inside a git repository, so guest details cannot be committed.
func prepareDir(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	if dir, err = filepath.EvalSymlinks(dir); err != nil {
		return "", err
	}
	for parent := dir; ; parent = filepath.Dir(parent) {
		if _, err := os.Stat(filepath.Join(parent, ".git")); err == nil {
			return "", fmt.Errorf("%s is inside a git repository. Choose a folder outside it with --out", dir)
		}
		if parent == filepath.Dir(parent) {
			break
		}
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", err
	}
	// Tightening someone's existing shared folder could break it, so ask instead
	if info.Mode().Perm()&0077 != 0 && os.PathSeparator == '/' {
		return "", fmt.Errorf("other users can open %s. Run `chmod 700` on it or choose a new folder with --out", dir)
	}
	return dir, nil
}
