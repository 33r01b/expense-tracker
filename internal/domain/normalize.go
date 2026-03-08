package domain

import "strings"

func normalizeOptionalString(v *string) *string {
	if v == nil {
		return nil
	}

	out := strings.TrimSpace(*v)
	if out == "" {
		return nil
	}

	return &out
}
