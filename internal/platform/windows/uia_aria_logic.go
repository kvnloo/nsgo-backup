package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

// uiaAriaProperties formats ARIA's aria-current and aria-invalid as browsers
// expose them in UI Automation's AriaProperties (name=value pairs separated by
// ";"), or "" when neither is set.
func uiaAriaProperties(current driver.AccessibilityCurrent, invalid bool) string {
	tok := current.String()
	switch {
	case tok != "" && invalid:
		return "current=" + tok + ";invalid=true"
	case tok != "":
		return "current=" + tok
	case invalid:
		return "invalid=true"
	default:
		return ""
	}
}
