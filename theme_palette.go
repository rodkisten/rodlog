package rodlog

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// NamedPalette maps configurable names to colors or other palette names.
type NamedPalette map[string]string

// ResolvePalette validates every entry and returns an independent SGR palette.
func ResolvePalette(input NamedPalette) (NamedPalette, error) {
	resolved := make(NamedPalette, len(input))
	active := make(map[string]bool)
	var visit func(string) (string, error)
	visit = func(name string) (string, error) {
		if value, ok := resolved[name]; ok {
			return value, nil
		}
		if active[name] {
			return "", fmt.Errorf("palette.%s: cyclic reference", name)
		}
		raw, ok := input[name]
		if !ok {
			return "", fmt.Errorf("unknown palette reference %q", name)
		}
		active[name] = true
		defer delete(active, name)
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return "", fmt.Errorf("palette.%s: empty color", name)
		}
		var value string
		var err error
		if _, ok := input[raw]; ok {
			value, err = visit(raw)
		} else {
			value, err = ColorSGR(raw, false)
		}
		if err != nil {
			return "", fmt.Errorf("palette.%s: %w", name, err)
		}
		resolved[name] = value
		return value, nil
	}
	names := make([]string, 0, len(input))
	for name := range input {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if strings.TrimSpace(name) == "" || strings.TrimSpace(name) != name {
			return nil, fmt.Errorf("invalid palette name %q", name)
		}
		if _, err := visit(name); err != nil {
			return nil, err
		}
	}
	return resolved, nil
}

// ResolveColor accepts a palette reference or a legacy literal color.
func (p NamedPalette) ResolveColor(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if resolved, ok := p[value]; ok {
		return resolved, nil
	}
	return ColorSGR(value, false)
}

// PaletteBackground converts a resolved foreground color to its background form.
// Legacy composite SGR styles remain unchanged.
func PaletteBackground(value string) string {
	if strings.HasPrefix(value, "38;") {
		return "48;" + strings.TrimPrefix(value, "38;")
	}
	switch value {
	case "30", "31", "32", "33", "34", "35", "36", "37",
		"90", "91", "92", "93", "94", "95", "96", "97":
		n, _ := strconv.Atoi(value)
		return strconv.Itoa(n + 10)
	default:
		return value
	}
}
