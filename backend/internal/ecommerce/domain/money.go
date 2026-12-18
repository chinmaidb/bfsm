package domain

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrInvalidAmount  = errors.New("amount must not be negative")
	ErrCurrencyMismatch = errors.New("currency mismatch")
	ErrInvalidGSTRate = errors.New("GST rate must be 0, 5, 12, 18, or 28 percent")
)

// Money represents an immutable monetary value in minor units (paise for INR).
type Money struct {
	Minor    int64  `json:"minor"`
	Currency string `json:"currency"`
}

func NewMoney(minor int64, currency string) (Money, error) {
	if minor < 0 {
		return Money{}, ErrInvalidAmount
	}
	cur := strings.ToUpper(strings.TrimSpace(currency))
	if cur == "" {
		cur = "INR"
	}
	return Money{Minor: minor, Currency: cur}, nil
}

func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{Minor: m.Minor + other.Minor, Currency: m.Currency}, nil
}

func (m Money) Format() string {
	whole := m.Minor / 100
	frac := m.Minor % 100
	if frac < 0 {
		frac = -frac
	}
	sym := "₹"
	if m.Currency != "INR" && m.Currency != "" {
		sym = m.Currency + " "
	}
	return fmt.Sprintf("%s%s.%02d", sym, formatIndianGroup(whole), frac)
}

func formatIndianGroup(n int64) string {
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return sign + s
	}
	last3 := s[len(s)-3:]
	rest := s[:len(s)-3]
	var groups []string
	for len(rest) > 2 {
		groups = append([]string{rest[len(rest)-2:]}, groups...)
		rest = rest[:len(rest)-2]
	}
	if rest != "" {
		groups = append([]string{rest}, groups...)
	}
	return sign + strings.Join(groups, ",") + "," + last3
}

// GSTRateBps stores GST rate in basis points (e.g. 1800 = 18.00%).
type GSTRateBps int

func NewGSTRateBps(bps int) (GSTRateBps, error) {
	switch bps {
	case 0, 500, 1200, 1800, 2800:
		return GSTRateBps(bps), nil
	default:
		return 0, ErrInvalidGSTRate
	}
}

// ComputeLineTax splits or adds GST for a line item.
// When inclusive is true, linePriceMinor already includes GST and we extract the tax component.
// When inclusive is false, GST is added on top of linePriceMinor.
func ComputeLineTax(unitPriceMinor int64, qty int, gstRate GSTRateBps, inclusive bool) (subtotalMinor, taxMinor, totalMinor int64) {
	gross := unitPriceMinor * int64(qty)
	rate := int64(gstRate)
	if rate == 0 {
		return gross, 0, gross
	}
	if inclusive {
		// tax = gross * rate / (10000 + rate)
		tax := (gross*rate + (10000+rate)/2) / (10000 + rate)
		return gross - tax, tax, gross
	}
	tax := (gross*rate + 5000) / 10000
	return gross, tax, gross + tax
}

// SplitCGSTSGST splits intrastate GST into equal CGST and SGST minor units.
func SplitCGSTSGST(taxMinor int64) (cgstMinor, sgstMinor int64) {
	cgstMinor = taxMinor / 2
	sgstMinor = taxMinor - cgstMinor
	return cgstMinor, sgstMinor
}
