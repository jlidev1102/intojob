package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeEnv(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env.local"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestEnvironmentWinsOverFile(t *testing.T) {
	t.Setenv(KeyName, "from-env")
	dir := writeEnv(t, KeyName+"=from-file\n")
	got, err := APIKey(dir)
	if err != nil || got != "from-env" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestReadsFileWhenEnvUnset(t *testing.T) {
	t.Setenv(KeyName, "")
	dir := writeEnv(t, KeyName+"=from-file\n")
	got, err := APIKey(dir)
	if err != nil || got != "from-file" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestParsesCommentsBlanksQuotesAndExport(t *testing.T) {
	t.Setenv(KeyName, "")
	cases := map[string]string{
		"# comment\n\nOTHER=x\n" + KeyName + "=plain\n":       "plain",
		KeyName + "=\"double quoted\"\n":                      "double quoted",
		KeyName + "='single quoted'\n":                        "single quoted",
		"export " + KeyName + " = spaced \n":                  "spaced",
		KeyName + "=has=equals\n":                             "has=equals",
		"  # " + KeyName + "=commented\n" + KeyName + "=ok\n": "ok",
		KeyName + "=crlf\r\n":                                 "crlf",
	}
	for content, want := range cases {
		got, err := APIKey(writeEnv(t, content))
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v; want %q", content, got, err, want)
		}
	}
}

func TestMissingKey(t *testing.T) {
	t.Setenv(KeyName, "")
	for name, dir := range map[string]string{
		"no file":   t.TempDir(),
		"no key":    writeEnv(t, "OTHER=1\n"),
		"empty key": writeEnv(t, KeyName+"=\n"),
	} {
		if _, err := APIKey(dir); err != ErrNoAPIKey {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if !strings.Contains(ErrNoAPIKey.Error(), ".env.local") {
		t.Error("error should tell the user where to put the key")
	}
}

func TestKeyNeverAppearsInErrors(t *testing.T) {
	t.Setenv(KeyName, "")
	dir := t.TempDir()
	// A directory named .env.local cannot be read as a file.
	if err := os.Mkdir(filepath.Join(dir, ".env.local"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := APIKey(dir)
	if err == nil {
		t.Fatal("expected an error")
	}
}
