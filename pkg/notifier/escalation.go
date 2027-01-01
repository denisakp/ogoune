package notifier

import "strings"

var lineBreaks = strings.NewReplacer("\r", " ", "\n", " ")

// oneLine removes line breaks from text typed by a user, so it cannot start a
// new header or a new message line.
func oneLine(s string) string {
	return lineBreaks.Replace(s)
}

// escalationBody is the shape sent to webhook and PagerDuty consumers.
func escalationBody(e *EscalationNotification) map[string]any {
	return map[string]any{
		"policy":       e.PolicyName,
		"step":         e.Step,
		"total_steps":  e.TotalSteps,
		"open_minutes": e.OpenMinutes,
	}
}
