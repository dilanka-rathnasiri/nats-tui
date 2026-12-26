package ui

import "github.com/rivo/tview"

func NewStyledForm(title string) *tview.Form {
	form := tview.NewForm()
	form.SetBorder(true).
		SetTitle(" "+title+" ").
		SetTitleColor(ColorPrimary).
		SetBorderColor(ColorBorder).
		SetBorderPadding(1, 1, 2, 2)
	form.SetLabelColor(ColorPrimary).
		SetFieldBackgroundColor(ColorBgField).
		SetFieldTextColor(ColorText).
		SetButtonBackgroundColor(ColorButtonBg).
		SetButtonTextColor(ColorButtonText)
	form.SetButtonsAlign(tview.AlignCenter)
	return form
}
