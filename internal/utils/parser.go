package utils

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ParseMilliliters parses various water amount formats
func ParseMilliliters(s string) (int, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, ",", "")

	// Handle liters (0.5l, 1l, 2.5l)
	if strings.HasSuffix(s, "l") && !strings.HasSuffix(s, "ml") {
		s = strings.TrimSuffix(s, "l")
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return int(f * 1000), nil
		}
	}

	// Remove ml suffix
	s = strings.TrimSuffix(s, "ml")

	// Try integer
	if i, err := strconv.Atoi(s); err == nil && i > 0 {
		return i, nil
	}

	// Try float
	if f, err := strconv.ParseFloat(s, 64); err == nil && f > 0 {
		return int(f), nil
	}

	return 0, fmt.Errorf("cannot parse: %s", s)
}

// ExtractPhoneNumber extracts phone number from WhatsApp format
func ExtractPhoneNumber(from string) string {
	from = strings.TrimSpace(from)

	// Already clean
	if regexp.MustCompile(`^\d+$`).MatchString(from) {
		return from
	}

	// Extract digits only
	re := regexp.MustCompile(`\d+`)
	digits := re.FindAllString(from, -1)
	if len(digits) > 0 {
		return strings.Join(digits, "")
	}

	return from
}

// BuildProgressBar creates a visual progress bar
func BuildProgressBar(percentage int) string {
	if percentage < 0 {
		percentage = 0
	}
	if percentage > 100 {
		percentage = 100
	}

	filled := percentage / 10
	empty := 10 - filled

	return strings.Repeat("🟦", filled) + strings.Repeat("⬜", empty)
}

// CalculatePercentage safely calculates percentage
func CalculatePercentage(current, goal int) int {
	if goal <= 0 {
		return 0
	}
	pct := (current * 100) / goal
	if pct > 100 {
		pct = 100
	}
	return pct
}

// IsNumeric checks if string represents a number
func IsNumeric(s string) bool {
	s = strings.TrimSuffix(strings.ToLower(s), "ml")
	s = strings.TrimSuffix(s, "l")
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}