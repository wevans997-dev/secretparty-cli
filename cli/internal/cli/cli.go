// Package cli holds the commands that run without the full-screen interface.
package cli

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wevans/secretparty-cli/internal/api"
	"github.com/wevans/secretparty-cli/internal/auth"
	"github.com/wevans/secretparty-cli/internal/export"
	"golang.org/x/term"
)

const usage = `Usage:
  sp                     Open the full-screen interface
  sp login               Sign in with your email and password
  sp login --token       Sign in with a token copied from your browser
  sp export --all        Save guests and tickets for every event you own
  sp export --event ID   Save one event

Export options:
  --out DIR              Where to save (default: ~/secretparty-export)
`

// Run handles a command and returns the exit code
func Run(args []string) int {
	var err error
	switch args[0] {
	case "login":
		err = login(args[1:])
	case "export":
		err = runExport(args[1:])
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command %q\n\n%s", args[0], usage)
		return 2
	}
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	return 0
}

func newFlags(name string) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	return flags
}

func parse(flags *flag.FlagSet, args []string) error {
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	return nil
}

func login(args []string) error {
	flags := newFlags("login")
	useToken := flags.Bool("token", false, "")
	if err := parse(flags, args); err != nil {
		return err
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("login needs a terminal, so that what you type stays hidden")
	}

	client := api.NewClient("")
	var creds auth.Credentials
	if *useToken {
		fmt.Println(`In a browser signed in to secretparty.io, open the console and run:
  localStorage.getItem("token")`)
		value, err := readHidden("Token: ")
		if err != nil {
			return err
		}
		creds.Token = cleanToken(value)
	} else {
		fmt.Print("Email: ")
		email, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			return err
		}
		password, err := readHidden("Password: ")
		if err != nil {
			return err
		}
		resp, err := client.Authenticate(strings.TrimSpace(email), password)
		if err != nil {
			return fmt.Errorf("%w (if you sign in with Google or Facebook, use `sp login --token`)", err)
		}
		creds = auth.Credentials{Token: resp.Token, Email: resp.User.Email}
	}
	if creds.Token == "" {
		return errors.New("no token received")
	}

	// Check it works before replacing a saved login
	client.SetToken(creds.Token)
	events, err := client.GetEvents()
	if err != nil {
		return fmt.Errorf("the login was not accepted: %w", err)
	}

	store := auth.NewStore()
	if err := store.Save(creds); err != nil {
		return fmt.Errorf("could not save the login: %w", err)
	}
	where := "your system keychain"
	if !store.IsKeyringAvailable() {
		where = "a file only your account can read"
	}
	fmt.Printf("Signed in. You have %d events. The login is saved in %s.\n", len(events), where)
	return nil
}

func readHidden(prompt string) (string, error) {
	fmt.Print(prompt)
	value, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	return string(value), err
}

// cleanToken drops the quotes a browser console puts around the value
func cleanToken(value string) string {
	return strings.Trim(strings.TrimSpace(value), `"'`)
}

func runExport(args []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	flags := newFlags("export")
	all := flags.Bool("all", false, "")
	eventID := flags.String("event", "", "")
	out := flags.String("out", filepath.Join(home, "secretparty-export"), "")
	if err := parse(flags, args); err != nil {
		return err
	}
	if *all == (*eventID != "") {
		return errors.New("choose either --all or --event ID")
	}

	// The same variable the shell scripts use
	token := os.Getenv("SP_TOKEN")
	if token == "" {
		creds, err := auth.NewStore().Load()
		if errors.Is(err, auth.ErrNotFound) {
			return errors.New("you are not signed in. Run `sp login` first")
		}
		if err != nil {
			return err
		}
		token = creds.Token
	}
	return export.Run(api.NewReader(api.NewClient(token)), export.Options{
		Dir:     *out,
		EventID: *eventID,
		Log:     os.Stdout,
	})
}
