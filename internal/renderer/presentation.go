package renderer

// Presentation is the launcher's status row. A verified ANGLE selection
// replaces the switch entirely; unverified configurations must not claim success.
type Presentation struct {
	Status                       string
	Ready, ShowSwitch, CanSwitch bool
}

func Present(mode string, verified, blocked bool) Presentation {
	if !verified {
		return Presentation{Status: "Graphics API not verified — use in-game settings"}
	}
	switch mode {
	case "ANGLE":
		return Presentation{Status: "✓  ANGLE already set", Ready: true}
	case "OpenGL":
		status := "Configured graphics API: OpenGL"
		if blocked {
			status = "OpenGL — close game first"
		}
		return Presentation{Status: status, ShowSwitch: true, CanSwitch: !blocked}
	default:
		return Presentation{Status: "Graphics API not verified — use in-game settings"}
	}
}
