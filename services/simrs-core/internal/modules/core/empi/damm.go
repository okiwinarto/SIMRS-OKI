package empi

import (
	"errors"
	"fmt"
	"strings"
)

// dammTable is the order-10 totally anti-symmetric quasigroup matrix for Damm (2004).
var dammTable = [10][10]int{
	{0, 3, 1, 7, 5, 9, 8, 6, 4, 2},
	{7, 0, 9, 2, 1, 5, 4, 8, 6, 3},
	{4, 2, 0, 6, 8, 7, 1, 3, 5, 9},
	{1, 7, 5, 0, 9, 8, 3, 4, 2, 6},
	{6, 1, 2, 3, 0, 4, 5, 9, 7, 8},
	{3, 6, 7, 4, 2, 0, 9, 5, 8, 1},
	{5, 8, 6, 9, 7, 2, 0, 1, 3, 4},
	{8, 9, 4, 5, 3, 6, 2, 0, 1, 7},
	{9, 4, 3, 8, 6, 1, 7, 2, 0, 5},
	{2, 5, 8, 1, 4, 3, 6, 7, 9, 0},
}

var ErrInvalidNoRM = errors.New("format NoRM tidak valid atau check-digit Damm tidak cocok")

// ComputeDammCheckDigit calculates the Damm check digit (0..9) for an ASCII numeric payload.
func ComputeDammCheckDigit(digits string) (int, error) {
	if digits == "" {
		return 0, ErrInvalidNoRM
	}
	interim := 0
	for i := 0; i < len(digits); i++ {
		ch := digits[i]
		if ch < '0' || ch > '9' {
			return 0, ErrInvalidNoRM
		}
		interim = dammTable[interim][int(ch-'0')]
	}
	return interim, nil
}

// FormatNoRM formats a numeric sequence (1..9,999,999) into an 8-digit NoRM with trailing Damm check digit.
func FormatNoRM(seq uint64) (string, error) {
	if seq == 0 || seq > 9_999_999 {
		return "", fmt.Errorf("%w: urutan NoRM di luar batas 7 digit", ErrInvalidNoRM)
	}
	base := fmt.Sprintf("%07d", seq)
	cd, err := ComputeDammCheckDigit(base)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%d", base, cd), nil
}

// NormalizeNoRM removes hyphens and whitespace from an 8-digit NoRM string.
func NormalizeNoRM(raw string) string {
	return strings.NewReplacer("-", "", " ", "", "\t", "").Replace(strings.TrimSpace(raw))
}

// DisplayNoRM renders an 8-digit NoRM as XX-XX-XX-XC for clinical banners and wristbands.
func DisplayNoRM(raw string) string {
	norm := NormalizeNoRM(raw)
	if len(norm) != 8 {
		return strings.TrimSpace(raw)
	}
	return norm[0:2] + "-" + norm[2:4] + "-" + norm[4:6] + "-" + norm[6:8]
}

// ValidateNoRM verifies an 8-digit NoRM against the Damm check-digit invariant (catches 100% single-digit & transposition errors).
func ValidateNoRM(raw string) bool {
	norm := NormalizeNoRM(raw)
	if len(norm) != 8 {
		return false
	}
	interim := 0
	for i := 0; i < len(norm); i++ {
		ch := norm[i]
		if ch < '0' || ch > '9' {
			return false
		}
		interim = dammTable[interim][int(ch-'0')]
	}
	return interim == 0
}
