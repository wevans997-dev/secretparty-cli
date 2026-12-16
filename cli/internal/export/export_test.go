package export

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wevans/secretparty-cli/internal/api"
)

// fake behaves like the real API: 10 records a page whatever the limit, and the
// number of pages only on page 1. It fails the test on any other request.
type fake struct {
	t           *testing.T
	tickets     int
	claimed     int // total reported for tickets, if different
	failTickets int // how many ticket requests fail first
	failStatus  int
	noContacts  bool
	requests    int
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.requests++
	if r.Header.Get("x-access-token") != "test-token" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	switch r.Method + " " + r.URL.Path {
	case "GET /organize":
		fmt.Fprint(w, `{"events":[{"id":"own1","name":"Mine","is_owner":true},{"id":"team1","name":"Theirs","is_owner":false,"is_teammate":true}]}`)
	case "GET /organize/own1":
		fmt.Fprint(w, `{"id":"own1","surprise":"kept"}`)
	case "GET /organize/own1/products":
		fmt.Fprint(w, `{"products":[{"id":"p1"}],"message":"Success"}`)
	case "GET /organize/own1/my-contacts":
		if f.noContacts {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		fmt.Fprint(w, `{"contacts":[]}`)
	case "POST /organize/own1/tickets/filter":
		if f.failTickets > 0 {
			f.failTickets--
			w.WriteHeader(f.failStatus)
			return
		}
		claimed := f.tickets
		if f.claimed != 0 {
			claimed = f.claimed
		}
		f.page(w, r, "tickets", f.tickets, claimed)
	case "POST /organize/own1/invitations/filter":
		f.page(w, r, "invitations", 0, 0)
	default:
		f.t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *fake) page(w http.ResponseWriter, r *http.Request, kind string, total, claimed int) {
	var body struct{ Page int }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		f.t.Error(err)
	}
	items := []string{}
	for i := (body.Page - 1) * 10; i < body.Page*10 && i < total; i++ {
		items = append(items, fmt.Sprintf(`{"id":"t%d","email":"guest%d@example.com","phone":null,"unknown_field":%d,"invitation":{"code":"c%d"}}`, i, i, i, i))
	}
	pages := 0
	if body.Page == 1 {
		pages = (total + 9) / 10
	}
	fmt.Fprintf(w, `{"%s":[%s],"grid":{"pages":%d,"filtered":%d,"count":%d}}`, kind, strings.Join(items, ","), pages, claimed, claimed)
}

func run(t *testing.T, f *fake, dir, token string) (string, error) {
	t.Helper()
	f.t = t
	server := httptest.NewServer(f)
	defer server.Close()
	reader := api.NewReader(api.NewClientAt(server.URL, token))
	reader.Pause, reader.RetryWait = 0, 0
	var log bytes.Buffer
	err := Run(reader, Options{Dir: dir, Log: &log})
	return log.String(), err
}

func TestExportsEveryPageAndKeepsUnknownFields(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	log, err := run(t, &fake{tickets: 35}, dir, "test-token")
	if err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join(dir, "own1", "tickets.json"))
	if err != nil {
		t.Fatal(err)
	}
	var tickets []map[string]interface{}
	if err := json.Unmarshal(raw, &tickets); err != nil {
		t.Fatal(err)
	}
	if len(tickets) != 35 || tickets[34]["unknown_field"] != float64(34) {
		t.Errorf("got %d tickets, last one %v", len(tickets), tickets[len(tickets)-1])
	}

	var m Manifest
	raw, _ = os.ReadFile(filepath.Join(dir, "own1", "manifest.json"))
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	fields := m.Fields["tickets"]
	if phone, ok := fields["phone"]; !ok || phone != 0 || fields["email"] != 35 || fields["invitation.code"] != 35 {
		t.Errorf("wrong field counts: %v", fields)
	}
	if strings.Contains(log+string(raw), "example.com") {
		t.Error("guest details reached the log or manifest")
	}
	if !strings.Contains(log, "Skipped 1 events you do not own") {
		t.Errorf("log does not mention the skipped event: %s", log)
	}

	err = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && info.Mode().Perm()&0077 != 0 {
			t.Errorf("%s can be opened by others", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestMissingRecordsFailThenResume(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	log, err := run(t, &fake{tickets: 20, claimed: 35}, dir, "test-token")
	if err == nil || !strings.Contains(log, "got 20 but Secret Party says there are 35") {
		t.Fatalf("a short list was accepted: %v\n%s", err, log)
	}
	if _, err := os.Stat(filepath.Join(dir, "own1")); !os.IsNotExist(err) {
		t.Fatal("an incomplete event looks finished")
	}

	if _, err := run(t, &fake{tickets: 35}, dir, "test-token"); err != nil {
		t.Fatal(err)
	}
	again := &fake{tickets: 35}
	log, err = run(t, again, dir, "test-token")
	if err != nil || !strings.Contains(log, "already saved") || again.requests != 1 {
		t.Errorf("a finished event was fetched again: %v, %d requests\n%s", err, again.requests, log)
	}
}

func TestRetriesServerErrorsOnly(t *testing.T) {
	busy := &fake{tickets: 5, failTickets: 2, failStatus: http.StatusTooManyRequests}
	if _, err := run(t, busy, filepath.Join(t.TempDir(), "out"), "test-token"); err != nil {
		t.Errorf("gave up after a rate limit: %v", err)
	}
	refused := &fake{tickets: 5, failTickets: 1, failStatus: http.StatusForbidden}
	if _, err := run(t, refused, filepath.Join(t.TempDir(), "out"), "test-token"); err == nil {
		t.Error("retried a refused request")
	}
}

func TestExpiredLoginSaysWhatToDo(t *testing.T) {
	f := &fake{tickets: 5, failTickets: 1, failStatus: http.StatusUnauthorized}
	_, err := run(t, f, filepath.Join(t.TempDir(), "out"), "test-token")
	if err == nil || !strings.Contains(err.Error(), "sp login") {
		t.Errorf("unhelpful error: %v", err)
	}
	_, err = run(t, &fake{}, filepath.Join(t.TempDir(), "out"), "old-token")
	if err == nil || !strings.Contains(err.Error(), "sp login") {
		t.Errorf("unhelpful error on the first request: %v", err)
	}
}

func TestMissingContactsListIsAWarning(t *testing.T) {
	log, err := run(t, &fake{tickets: 1, noContacts: true}, filepath.Join(t.TempDir(), "out"), "test-token")
	if err != nil || !strings.Contains(log, "warning: past contacts were not saved") {
		t.Errorf("err %v, log %s", err, log)
	}
}

func TestRefusesGitRepositoriesAndSharedFolders(t *testing.T) {
	repo := t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, &fake{}, filepath.Join(repo, "deep", "out"), "test-token"); err == nil || !strings.Contains(err.Error(), "git repository") {
		t.Errorf("exported into a repository: %v", err)
	}

	shared := t.TempDir()
	if err := os.Chmod(shared, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, &fake{}, shared, "test-token"); err == nil || !strings.Contains(err.Error(), "chmod 700") {
		t.Errorf("exported into a shared folder: %v", err)
	}
}
