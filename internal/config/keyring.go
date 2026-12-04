package config

import (
	"errors"

	"github.com/zalando/go-keyring"
)

// The API key's entry in the OS credential store (macOS Keychain, Linux
// Secret Service, Windows Credential Manager).
const (
	keyringService = "vibetoken"
	keyringUser    = "api_key"
)

// Key sources reported by Resolve.
const (
	SourceEnv     = "env"
	SourceKeyring = "keyring"
	SourceFile    = "file"
)

// KeyringGet returns the stored API key, or "" when there is none or no
// credential store is available.
func KeyringGet() string {
	k, err := keyring.Get(keyringService, keyringUser)
	if err != nil {
		return ""
	}
	return k
}

// KeyringSet stores the API key in the OS credential store.
func KeyringSet(key string) error { return keyring.Set(keyringService, keyringUser, key) }

// KeyringDelete removes the stored API key. A missing entry is not an error.
func KeyringDelete() error {
	if err := keyring.Delete(keyringService, keyringUser); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	return nil
}
