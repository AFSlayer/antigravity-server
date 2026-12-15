package patches

// Since 2.37 the mobile titlebar's back button runs a back action a screen gives it, and goes home only without one:
//
//	onClick:()=>{if(w!=null)w.onClick();else c()},"aria-label":w?.label??"Back to home",
//	dataTestId:w!=null?w.testId??"titlebar-custom-back-button":"mobile-back-to-home"
//
// mobile-back-clears-section makes the home it goes to clear the selected project, as before, and leaves a screen's own
// action alone. The pattern is the second branch of mobileBackClearsSectionRe, after its groups 1 to 5: group 6 is
// the button up to the home call, group 11 the home call's name and group 12 the rest of the button.
var mobileBackCustomPattern, mobileBackCustomNames = mobileBackCustomShape()

func mobileBackCustomShape() (string, map[string][]int) {
	b := shapeBuilder{groups: 5}
	b.open()
	b.code(`«react».createElement(«button»,{iconName:"arrow_back",onClick:()=>{if(«custom»!=null)«custom».onClick();else`)
	b.raw(`\s+`)
	b.close()
	b.code(`«home»`)
	b.raw(`\s*\(\s*\)\s*`)
	b.open()
	b.code(`},"aria-label":«custom»?.label??`)
	// Since 2.41 the label is a translated name.
	b.raw(`\s*(?:"Back to home"|[a-zA-Z0-9_$]+)\s*`)
	b.code(`,dataTestId:«custom»!=null?«custom».testId??`)
	b.raw(`\s*"[^"]*"\s*`)
	b.code(`:"mobile-back-to-home"`)
	b.raw(`(?:\s*,\s*size\s*:\s*"[^"]+")?\s*\}\s*\)`)
	b.close()
	return b.String(), b.names
}

// mobileBackCustomIsOneName says whether a match of the 2.37 form reads one name for the screen's back action in
// every place. A match of the older form has none.
func mobileBackCustomIsOneName(g [][]byte) bool {
	return g[6] == nil || sameNames(g, mobileBackCustomNames)
}
