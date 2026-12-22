package domain

import (
	"fmt"
	"strings"
)

// normalizeDecimal validates a non-negative base-10 decimal and removes
// insignificant trailing fractional zeroes. Exponents and signs are rejected.
func normalizeDecimal(value string, allowZero bool) (string, error) {
	if value == "" || len(value) > 128 {
		return "", fmt.Errorf("decimal must contain 1 to 128 characters")
	}
	if strings.TrimSpace(value) != value {
		return "", fmt.Errorf("decimal must not contain surrounding whitespace")
	}

	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return "", fmt.Errorf("invalid decimal %q", value)
	}
	if len(parts[0]) > 1 && parts[0][0] == '0' {
		return "", fmt.Errorf("decimal must not contain leading zeroes")
	}
	for _, r := range parts[0] {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("invalid decimal %q", value)
		}
	}
	if len(parts) == 2 {
		if parts[1] == "" {
			return "", fmt.Errorf("decimal fraction must not be empty")
		}
		for _, r := range parts[1] {
			if r < '0' || r > '9' {
				return "", fmt.Errorf("invalid decimal %q", value)
			}
		}
	}

	integer := parts[0]
	fraction := ""
	if len(parts) == 2 {
		fraction = strings.TrimRight(parts[1], "0")
	}
	normalized := integer
	if fraction != "" {
		normalized += "." + fraction
	}
	if !allowZero && integer == "0" && fraction == "" {
		return "", fmt.Errorf("decimal must be greater than zero")
	}
	return normalized, nil
}
