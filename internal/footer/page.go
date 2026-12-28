package footer

import (
	"github.com/dilanka-rathnasiri/nats-tui/internal/common"
	"github.com/rivo/tview"
)

func GetPage() (*tview.Flex, common.ChangeFooterFn) {
	footerTextViews := map[footerType][]*tview.TextView{
		footerTypeHome:     createFlexWithText(homeFooterText),
		footerTypeNoneHome: createFlexWithText(nonHomeFooterText),
	}

	flex := tview.NewFlex().SetDirection(tview.FlexColumn)
	changeFooter(flex, footerTextViews, common.PageNameHome)
	changeFooterFn := common.ChangeFooterFn(func(pageName common.PageName) {
		changeFooter(flex, footerTextViews, pageName)
	})

	return flex, changeFooterFn
}
