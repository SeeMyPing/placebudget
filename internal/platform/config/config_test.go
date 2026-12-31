package config

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestAnEmptyEnvironmentUsesTheDefaults(t *testing.T) {
	got, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Config{Role: RoleAll, HTTPAddr: ":8080"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestEveryDocumentedRoleIsAccepted(t *testing.T) {
	for _, role := range []Role{"all", "web", "worker", "migrate"} {
		got, err := Load(env(map[string]string{"APP_ROLE": string(role)}))
		if err != nil {
			t.Errorf("role %q: %v", role, err)
		}
		if got.Role != role {
			t.Errorf("got role %q, want %q", got.Role, role)
		}
	}
}

func TestAnUnknownRoleIsRefusedWithTheAcceptedValues(t *testing.T) {
	for _, role := range []string{"server", "ALL", " web"} {
		_, err := Load(env(map[string]string{"APP_ROLE": role}))
		if err == nil {
			t.Errorf("role %q was accepted", role)
			continue
		}
		for _, want := range []string{"APP_ROLE", role, "all, web, worker, migrate"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not mention %q", err, want)
			}
		}
	}
}

func TestAValidListenAddressIsKept(t *testing.T) {
	for _, addr := range []string{":80", "127.0.0.1:9000", "[::1]:9000", "localhost:0"} {
		got, err := Load(env(map[string]string{"HTTP_ADDR": addr}))
		if err != nil {
			t.Errorf("address %q: %v", addr, err)
		}
		if got.HTTPAddr != addr {
			t.Errorf("got address %q, want %q", got.HTTPAddr, addr)
		}
	}
}

func TestAnInvalidListenAddressIsRefused(t *testing.T) {
	for _, addr := range []string{"8080", "localhost", "localhost:", ":http", ":65536", ":-1"} {
		_, err := Load(env(map[string]string{"HTTP_ADDR": addr}))
		if err == nil {
			t.Errorf("address %q was accepted", addr)
		} else if !strings.Contains(err.Error(), "HTTP_ADDR") {
			t.Errorf("error %q does not name HTTP_ADDR", err)
		}
	}
}

func TestAllConfigurationErrorsAreReportedAtOnce(t *testing.T) {
	_, err := Load(env(map[string]string{"APP_ROLE": "server", "HTTP_ADDR": "8080"}))
	if err == nil {
		t.Fatal("an invalid configuration was accepted")
	}
	for _, name := range []string{"APP_ROLE", "HTTP_ADDR"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q does not name %s", err, name)
		}
	}
}

func TestEnvExampleListsEveryVariableWithItsDefault(t *testing.T) {
	documented := readEnvExample(t)

	read := map[string]bool{}
	fromExample, err := Load(func(key string) string {
		read[key] = true
		return documented[key]
	})
	if err != nil {
		t.Fatalf(".env.example is not a valid configuration: %v", err)
	}

	got, want := slices.Sorted(maps.Keys(documented)), slices.Sorted(maps.Keys(read))
	if !slices.Equal(got, want) {
		t.Errorf(".env.example documents %v, the application reads %v", got, want)
	}
	defaults, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if fromExample != defaults {
		t.Errorf(".env.example gives %+v, the defaults are %+v", fromExample, defaults)
	}
}

func readEnvExample(t *testing.T) map[string]string {
	t.Helper()
	content, err := os.ReadFile("../../../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]string{}
	for line := range strings.Lines(string(content)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			t.Fatalf(".env.example: malformed line %q", line)
		}
		values[key] = value
	}
	return values
}
