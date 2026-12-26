package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func ApplyTheme() {
	tview.Styles.PrimitiveBackgroundColor = tcell.ColorBlack
	tview.Styles.PrimaryTextColor = tcell.ColorWhite
	tview.Styles.SecondaryTextColor = tcell.ColorGray
}

var (
	ColorPrimary    = tcell.ColorAqua
	ColorAccent     = tcell.ColorDeepSkyBlue
	ColorSuccess    = tcell.ColorLightGreen
	ColorWarning    = tcell.ColorYellow
	ColorError      = tcell.ColorIndianRed
	ColorMuted      = tcell.ColorGray
	ColorText       = tcell.ColorWhite
	ColorBorder     = tcell.ColorDarkCyan
	ColorBgField    = tcell.ColorNavy
	ColorBgHeader   = tcell.ColorDarkSlateGray
	ColorButtonBg   = tcell.ColorDarkCyan
	ColorButtonText = tcell.ColorWhite
)

const (
	DefaultHost = "localhost"
	DefaultPort = "4222"

	HeaderHeight = 1
	FooterHeight = 1
	StatusHeight = 1

	DefaultFooterHints = "Esc: Menu  •  Tab/Shift+Tab: Navigate  •  Ctrl+C: Quit"
)
