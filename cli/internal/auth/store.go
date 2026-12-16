package auth

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/zalando/go-keyring"
)

const (
	serviceName = "secretparty-cli"
	tokenKey    = "token"
	emailKey    = "email"
)

var (
	ErrNotFound = errors.New("credentials not found")
)

// Credentials holds the stored auth info
type Credentials struct {
	Token string `json:"token"`
	Email string `json:"email"`
}

// Store handles secure credential storage
type Store struct {
	useKeyring bool
	configPath string
}

// NewStore creates a new credential store
func NewStore() *Store {
	s := &Store{
		useKeyring: true,
		configPath: getConfigPath(),
	}

	// Test if keyring is available
	if err := keyring.Set(serviceName, "test", "test"); err != nil {
		s.useKeyring = false
	} else {
		keyring.Delete(serviceName, "test")
	}

	return s
}

// Save stores credentials securely
func (s *Store) Save(creds Credentials) error {
	if s.useKeyring {
		if err := keyring.Set(serviceName, tokenKey, creds.Token); err != nil {
			return err
		}
		if err := keyring.Set(serviceName, emailKey, creds.Email); err != nil {
			return err
		}
		return nil
	}

	// Fallback to a file only this user can read
	return s.saveToFile(creds)
}

// Load retrieves stored credentials
func (s *Store) Load() (*Credentials, error) {
	if s.useKeyring {
		token, err := keyring.Get(serviceName, tokenKey)
		if err != nil {
			return nil, ErrNotFound
		}
		email, err := keyring.Get(serviceName, emailKey)
		if err != nil {
			email = ""
		}
		return &Credentials{Token: token, Email: email}, nil
	}

	return s.loadFromFile()
}

// Clear removes stored credentials
func (s *Store) Clear() error {
	if s.useKeyring {
		keyring.Delete(serviceName, tokenKey)
		keyring.Delete(serviceName, emailKey)
		return nil
	}

	return os.Remove(s.configPath)
}

// getConfigPath returns the path to the config file
func getConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".config", "secretparty", "credentials.json")
}

// saveToFile saves credentials to a file only this user can read. It is not encrypted.
func (s *Store) saveToFile(creds Credentials) error {
	dir := filepath.Dir(s.configPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	data, err := json.Marshal(creds)
	if err != nil {
		return err
	}

	if err := os.WriteFile(s.configPath, data, 0600); err != nil {
		return err
	}
	// WriteFile keeps the mode of a file that already exists
	return os.Chmod(s.configPath, 0600)
}

// loadFromFile loads credentials from file
func (s *Store) loadFromFile() (*Credentials, error) {
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var creds Credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, err
	}

	return &creds, nil
}

// IsKeyringAvailable returns true if system keyring is available
func (s *Store) IsKeyringAvailable() bool {
	return s.useKeyring
}
