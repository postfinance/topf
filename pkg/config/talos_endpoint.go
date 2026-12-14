// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package config

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

// validateTalosEndpoint checks that s is a Talos API endpoint in the form
// host or host:port. IPv6 addresses need brackets only with a port.
func validateTalosEndpoint(s string) error {
	host := s

	if h, port, err := net.SplitHostPort(s); err == nil {
		if _, err := strconv.ParseUint(port, 10, 16); err != nil {
			return fmt.Errorf("invalid port in %q", s)
		}

		host = h
	}

	if host == "" || strings.ContainsAny(host, "/[] ") {
		return fmt.Errorf("invalid endpoint %q: expected host or host:port", s)
	}

	return nil
}
