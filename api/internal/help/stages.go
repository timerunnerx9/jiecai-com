package help

// Ordered progress stages for the help-request stepper.
// Terminal outcomes (resolved/closed/cancelled) live on status, not here.
var StageOrder = []string{
	"received",
	"callback_confirm",
	"gathering_info",
	"filed_police",
	"under_investigation",
	"follow_up",
}

var allowedStages = map[string]bool{
	"received":            true,
	"callback_confirm":    true,
	"gathering_info":      true,
	"filed_police":        true,
	"under_investigation": true,
	"follow_up":           true,
}

// TerminalStatuses are shown alongside the stepper, not inside it.
var terminalStatuses = map[string]bool{
	"resolved":  true,
	"closed":    true,
	"cancelled": true,
}

func StageIndex(stage string) int {
	for i, s := range StageOrder {
		if s == stage {
			return i
		}
	}
	return -1
}

func IsTerminalStatus(status string) bool {
	return terminalStatuses[status]
}
