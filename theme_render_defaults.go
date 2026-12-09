package rodlog

// Legacy terminal defaults are kept outside renderers.
const (
 defaultDividerColor = "90"
 defaultSeverityError = "9"
 defaultSeverityWarning = "11"
 defaultSeveritySuccess = "10"
)

func DefaultDockerColors() DockerColors {
	return DockerColors{
		BadgeBackground: "48;5;238",
		BadgeText:       "97;1",
		Done:            "32",
		Cached:          "2",
		Error:           "31",
		Separator:       "2",
	}
}

