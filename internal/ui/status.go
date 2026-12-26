package ui

import (
	"fmt"

	"github.com/rivo/tview"
)

type StatusBanner struct {
	View *tview.TextView
}

func NewStatusBanner() *StatusBanner {
	view := tview.NewTextView().
		SetDynamicColors(true).
		SetText("")
	return &StatusBanner{View: view}
}

func (b *StatusBanner) SetInfo(msg string) {
	b.View.SetText(fmt.Sprintf("[aqua]ℹ %s[-]", tview.Escape(msg)))
}

func (b *StatusBanner) SetSuccess(msg string) {
	b.View.SetText(fmt.Sprintf("[lightgreen]✓ %s[-]", tview.Escape(msg)))
}

func (b *StatusBanner) SetWarning(msg string) {
	b.View.SetText(fmt.Sprintf("[yellow]⚠ %s[-]", tview.Escape(msg)))
}

func (b *StatusBanner) SetError(msg string) {
	b.View.SetText(fmt.Sprintf("[indianred]✗ %s[-]", tview.Escape(msg)))
}

func (b *StatusBanner) Clear() {
	b.View.SetText("")
}
