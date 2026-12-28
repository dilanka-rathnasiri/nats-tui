package footer

const (
	homeNavText  = "Esc: Home"
	arrowNavText = "↑/↓: Navigate"
	enterNavText = "Enter: Select"
	quitNavText  = "Ctrl+C: Quit"
	tabNavText   = "Tab/Shift+Tab: Navigate"
)

var homeFooterText = []string{arrowNavText, enterNavText, quitNavText}
var nonHomeFooterText = []string{homeNavText, tabNavText, enterNavText, quitNavText}
