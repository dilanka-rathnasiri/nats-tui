package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/rivo/tview"
)

type MessageLog struct {
	View    *tview.TextView
	title   string
	count   int
	entries []string
}

func NewMessageLog(title string) *MessageLog {
	view := tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true).
		SetWrap(true)
	view.SetBorder(true).
		SetBorderColor(ColorBorder).
		SetTitleColor(ColorPrimary).
		SetBorderPadding(0, 0, 1, 1)

	log := &MessageLog{
		View:  view,
		title: title,
	}
	log.updateTitle()
	view.SetText("[gray]No messages yet.[-]")
	return log
}

func (l *MessageLog) Append(label, msg string) {
	ts := tview.Escape("[" + time.Now().Format("15:04:05") + "]")
	escaped := tview.Escape(msg)
	var line string
	if label != "" {
		line = fmt.Sprintf("[gray]%s[-] [aqua]%s[-] %s", ts, tview.Escape(label), escaped)
	} else {
		line = fmt.Sprintf("[gray]%s[-] %s", ts, escaped)
	}
	l.entries = append(l.entries, line)
	l.count++
	l.updateTitle()
	l.View.SetText(strings.Join(l.entries, "\n"))
	l.View.ScrollToEnd()
}

func (l *MessageLog) AppendPair(reqLabel, reqMsg, repLabel, repMsg string) {
	ts := tview.Escape("[" + time.Now().Format("15:04:05") + "]")
	reqLine := fmt.Sprintf("[gray]%s[-] [yellow]%s[-] %s", ts, tview.Escape(reqLabel), tview.Escape(reqMsg))
	repLine := fmt.Sprintf("[gray]%s[-] [lightgreen]%s[-] %s", ts, tview.Escape(repLabel), tview.Escape(repMsg))
	l.entries = append(l.entries, reqLine, repLine)
	l.count++
	l.updateTitle()
	l.View.SetText(strings.Join(l.entries, "\n"))
	l.View.ScrollToEnd()
}

func (l *MessageLog) Clear() {
	l.entries = nil
	l.count = 0
	l.updateTitle()
	l.View.SetText("[gray]No messages yet.[-]")
}

func (l *MessageLog) updateTitle() {
	l.View.SetTitle(fmt.Sprintf(" %s (%d) ", l.title, l.count))
}
