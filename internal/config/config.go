// Package config finds the secrets the app needs at runtime.
package config

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// KeyName is the environment variable that holds the Claude API key.
const KeyName = "ANTHROPIC_API_KEY"

// ErrNoAPIKey is returned when no key is configured. It deliberately never
// includes key material.
var ErrNoAPIKey = errors.New("ANTHROPIC_API_KEY is not set. Add it to .env.local in the project root.")

// APIKey returns the Claude API key from the process environment, falling back
// to the .env.local file in dir. A missing file is not an error.
func APIKey(dir string) (string, error) {
	if v := strings.TrimSpace(os.Getenv(KeyName)); v != "" {
		return v, nil
	}
	f, err := os.Open(filepath.Join(dir, ".env.local"))
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrNoAPIKey
	}
	if err != nil {
		return "", errors.New("could not read .env.local")
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := parseLine(sc.Text())
		if ok && k == KeyName && v != "" {
			return v, nil
		}
	}
	if sc.Err() != nil {
		return "", errors.New("could not read .env.local")
	}
	return "", ErrNoAPIKey
}

// parseLine understands KEY=value, optional "export ", surrounding spaces,
// matching single or double quotes, and # comments on their own line.
func parseLine(line string) (key, value string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
	k, v, found := strings.Cut(line, "=")
	if !found {
		return "", "", false
	}
	v = strings.TrimSpace(v)
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
		v = v[1 : len(v)-1]
	}
	return strings.TrimSpace(k), v, true
}
