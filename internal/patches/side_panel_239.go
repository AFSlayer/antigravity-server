package patches

// Since 2.39 the side panel keeps tabs mounted: its body draws every kept tab and the selected one, each in a div that
// is hidden unless it is selected, and draws the empty view only when there is none. The selected tab is drawn while
// the panel is closed, as before, so side-panel-closed-file-viewer wraps the tabs in window.__agyPaneTab, which draws
// a file or artifact only once the panel has opened. Every tab is wrapped, so that a kept tab is not drawn again when
// it is selected, and a tab that is not selected is handed to the helper as open, since the helper takes its tab out of
// the address when the panel closes, which only the selected tab may do. A kept file tab that is not selected is
// therefore drawn while the panel is closed, and one selected while the panel is closed leaves the address as a tab
// that has just been closed would. In 2.39 only a custom view keeps tabs mounted, and a conversation's panel has none.
//
// While the helper holds a file back, it draws the empty view closed instead, as in 2.38. The tab's view and the empty
// view both keep the hook that follows the address's tab into the panel, and the empty view draws nothing while the
// panel is closed, so the hook stays while the file is held back. The pattern is the second branch of sidePanelBodyRe,
// after its groups 1 to 9.
var sidePanelBody239 = func() (s struct {
	pattern    string
	names      map[string][]int
	view, rest int
}) {
	b := shapeBuilder{groups: 9}
	b.code(`"data-side-panel-body":!0},«tabs».map(«t»=>«React».createElement("div",{key:«t».mountKey,hidden:!«t».isSelected,className:«t».isSelected?"h-full w-full":"hidden h-full w-full"},`)
	b.raw(`\s*`)
	s.view = b.open()
	b.code(`«React».createElement(«view»,{panelScope:«scope»,tabId:«t».id,tab:«t».tab,isActive:«t».isSelected`)
	// Since 2.41 the tab is also handed a way to hear that it was selected again.
	b.raw(`(?:\s*`)
	b.code(`,subscribeTabReselect:«reselect»`)
	b.raw(`)?\s*`)
	b.code(`})`)
	b.close()
	s.rest = b.open()
	b.raw(`\s*`)
	b.code(`)),!«selected»&&«tabs».length===0&&«React».createElement(«empty»,{panelScope:«scope»,isPaneOpen:«open»})`)
	b.close()
	s.pattern, s.names = b.String(), b.names
	return s
}()

func renderSidePanelBody239(g [][]byte) string {
	name := func(role string) string { return string(g[sidePanelBody239.names[role][0]]) }
	whole := string(g[0])
	view, rest := string(g[sidePanelBody239.view]), string(g[sidePanelBody239.rest])
	head := whole[:len(whole)-len(view)-len(rest)]
	t, react := name("t"), name("React")
	return head + `(window.__agyPaneTab?` + react + `.createElement(window.__agyPaneTab,{R:` + react + `,treeId:` + name("scope") +
		`,tab:` + t + `.tab,open:!` + t + `.isSelected||` + name("open") + `,idle:` + react + `.createElement(` + name("empty") + `,{panelScope:` + name("scope") +
		`,isPaneOpen:!1})},` + view + `):` + view + `)` + rest
}
