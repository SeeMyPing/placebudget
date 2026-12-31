// Package config reads and validates the process configuration.
package config

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

// Role selects what the process does.
type Role string

const (
	RoleAll     Role = "all"
	RoleWeb     Role = "web"
	RoleWorker  Role = "worker"
	RoleMigrate Role = "migrate"
)

const (
	defaultRole     = RoleAll
	defaultHTTPAddr = ":8080"
)

// Config holds the validated configuration. Every variable it comes from is
// documented in .env.example.
type Config struct {
	Role     Role
	HTTPAddr string
}

// Load builds the configuration from getenv, usually os.Getenv. It reports every
// invalid variable at once, so that an administrator fixes them in a single pass.
func Load(getenv func(string) string) (Config, error) {
	role, roleErr := parseRole(getenv("APP_ROLE"))
	addr, addrErr := parseHTTPAddr(getenv("HTTP_ADDR"))

	if err := errors.Join(roleErr, addrErr); err != nil {
		return Config{}, fmt.Errorf("invalid configuration:\n%w", err)
	}
	return Config{Role: role, HTTPAddr: addr}, nil
}

func parseRole(value string) (Role, error) {
	switch role := Role(value); role {
	case "":
		return defaultRole, nil
	case RoleAll, RoleWeb, RoleWorker, RoleMigrate:
		return role, nil
	default:
		accepted := []string{string(RoleAll), string(RoleWeb), string(RoleWorker), string(RoleMigrate)}
		return "", fmt.Errorf("APP_ROLE: unknown role %q, expected one of: %s", value, strings.Join(accepted, ", "))
	}
}

func parseHTTPAddr(value string) (string, error) {
	if value == "" {
		return defaultHTTPAddr, nil
	}
	_, port, err := net.SplitHostPort(value)
	if err != nil {
		return "", fmt.Errorf("HTTP_ADDR: expected host:port, for example %q: %w", defaultHTTPAddr, err)
	}
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return "", fmt.Errorf("HTTP_ADDR: port %q is not a number between 0 and 65535", port)
	}
	return value, nil
}
