package rodlog

import "fmt"

type SemanticColors struct {
	Divider      string            `toml:"divider"`
	Border       string            `toml:"border"`
	Link         string            `toml:"link"`
	Subtle       string            `toml:"subtle"`
	OriginColors map[string]string `toml:"origins"`
	Error        string            `toml:"error"`
	Warning      string            `toml:"warning"`
	Success      string            `toml:"success"`
	Info         string            `toml:"info"`
	Muted        string            `toml:"muted"`
	Code         string            `toml:"code"`
	Location     string            `toml:"location"`
}

func semanticColor(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func ParseSemanticColors(input SemanticColors) (SemanticColors, error) {
	fields := []struct {
		name  string
		value *string
	}{
		{"divider", &input.Divider},
		{"border", &input.Border},
		{"link", &input.Link},
		{"subtle", &input.Subtle},
		{"error", &input.Error},
		{"warning", &input.Warning},
		{"success", &input.Success},
		{"info", &input.Info},
		{"muted", &input.Muted},
		{"code", &input.Code},
		{"location", &input.Location},
	}
	for _, field := range fields {
		if *field.value == "" {
			continue
		}
		normalized, err := ColorSGR(*field.value, false)
		if err != nil {
			return SemanticColors{}, fmt.Errorf("semantic.%s: %w", field.name, err)
		}
		*field.value = normalized
	}
	if len(input.OriginColors) > 0 {
		normalizedOrigins := make(map[string]string, len(input.OriginColors))
		for name, value := range input.OriginColors {
			if value == "" {
				continue
			}
			normalized, err := ColorSGR(value, false)
			if err != nil {
				return SemanticColors{}, fmt.Errorf("semantic.origins.%s: %w", name, err)
			}
			normalizedOrigins[name] = normalized
		}
		input.OriginColors = normalizedOrigins
	}
	return input, nil
}

// SemanticRole identifies intent independently of terminal encoding.
type SemanticRole string

const (
	RoleDivider       SemanticRole = "divider"
	RoleError         SemanticRole = "error"
	RoleWarning       SemanticRole = "warning"
	RoleSuccess       SemanticRole = "success"
	RoleInfo          SemanticRole = "info"
	RoleMuted         SemanticRole = "muted"
	RoleCode          SemanticRole = "code"
	RoleLocation      SemanticRole = "location"
	RoleLink          SemanticRole = "link"
	RoleBorder        SemanticRole = "border"
	RoleMutedLocation SemanticRole = "muted-location"
	RoleSubtle        SemanticRole = "subtle"
)

// Style resolves a semantic role using the configured theme or legacy defaults.
func (colors SemanticColors) Style(role SemanticRole) string {
	switch role {
	case RoleError:
		return semanticColor(colors.Error, "31")
	case RoleWarning:
		return semanticColor(colors.Warning, "33")
	case RoleSuccess:
		return semanticColor(colors.Success, "32")
	case RoleInfo:
		return semanticColor(colors.Info, "36")
	case RoleMuted:
		return semanticColor(colors.Muted, "2")
	case RoleCode:
		return semanticColor(colors.Code, "35")
	case RoleLocation:
		return semanticColor(colors.Location, "36")
	case RoleLink:
		return "4;" + semanticColor(colors.Link, colors.Style(RoleLocation))
	case RoleDivider:
		return semanticColor(colors.Divider, defaultDividerColor)
	case RoleBorder:
		return semanticColor(colors.Border, semanticColor(colors.Muted, "37"))
	case RoleMutedLocation:
		return semanticColor(colors.Location, "2")
	case RoleSubtle:
		return semanticColor(colors.Subtle, semanticColor(colors.Muted, "90"))
	default:
		return ""
	}
}

func semanticRuleColor(original string, colors SemanticColors) string {
	switch original {
	case "info":
		return semanticColor(colors.Info, "36")
	case "31":
		return semanticColor(colors.Error, original)
	case "33":
		return semanticColor(colors.Warning, original)
	case "32":
		return semanticColor(colors.Success, original)
	case "35":
		return semanticColor(colors.Code, original)
	case "36":
		return semanticColor(colors.Location, original)
	case "4;36":
		if colors.Location != "" {
			return "4;" + colors.Location
		}
	case "2":
		return semanticColor(colors.Muted, original)
	}
	return original
}
