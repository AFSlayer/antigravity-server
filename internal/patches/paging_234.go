package patches

// Since 2.34 the bundle's paging decides whether rows are added above from a name of its own, and the component that
// keeps the rows on screen in place finds a row drawn again by its id, keeps what it could not move above the top for
// its next move, and marks the moves it makes. These are those forms, as groups after the ones of the forms before, so
// one pattern takes either.

// The paging's update decision: whether to wait before asking for the new window, which the trim and the growth above
// are held at as before. grows is whether rows are added at the top, growsEnd whether they are at the bottom. Since
// 2.35 a window it waits for first clears what is shown of loads at the ends it does not grow, with the two names
// negated; those are written as roles of their own, which pagingTrimWaitsIsKnown holds to grows and growsEnd. The waits
// added here leave that status as it is: they ask again in a moment, and the decision clears it once it no longer
// waits for the tracker, so what is shown of a finished load stays for that moment longer. Since 2.40 a run while the
// page is hidden does not wait, with the name «hidden» negated before the check; the waits added here do not hold
// such a run either. Since 2.42 the start of the new window is read earlier, before the bundle's own hold on a trim,
// and whether it grows is a statement of its own: «start0» and «next0» are that first read where it is in the
// statement, which pagingTrimWaitsIsKnown holds to «start» and «next».
var pagingTrimWaits234 = func() (s struct {
	pattern string
	names   map[string][]int
	upTo    int
}) {
	b := shapeBuilder{groups: pagingTrimWaitsGroups}
	s.upTo = b.open()
	b.code(`var`)
	b.raw(`\s+(?:`)
	b.code(`«start0»=«next0».startIndex,`)
	b.raw(`\s*)?`)
	b.code(`«grows»=«start»<«now».startIndex;if(`)
	b.raw(`(?:\s*`)
	b.code(`!«hidden»&&`)
	b.raw(`)?\s*`)
	b.code(`«skip»(«a»,«next»,«b»))`)
	b.raw(`(?:\s*`)
	b.code(`«settle»(!«settleGrows»,!«settleGrowsEnd»),`)
	b.raw(`)?\s*`)
	b.code(`(«grows»||«growsEnd»)&&«retry»(«config»`)
	// Written whole, as the minifier does, so that the search starts from the few places that read it.
	b.raw(`\.timing\.oppositeDirectionCooldownMs\s*`)
	b.code(`||«config».timing.retryDelayMs);`)
	b.close()
	b.raw(`\s*`)
	b.code(`else{`)
	s.pattern, s.names = b.String(), b.names
	return s
}()

// pagingTrimWaitsIsKnown says whether a match of either form is the paging decision: every role one name, and in the
// 2.35 form the call that clears the loads' status negating the same two names the retry goes by.
func pagingTrimWaitsIsKnown(g [][]byte) bool {
	if !sameNames(g, pagingTrimWaits234.names) {
		return false
	}
	at := func(role string) []byte { return g[pagingTrimWaits234.names[role][0]] }
	if at("start0") != nil && (string(at("start0")) != string(at("start")) || string(at("next0")) != string(at("next"))) {
		return false
	}
	if at("settle") == nil {
		return true
	}
	return string(at("settleGrows")) == string(at("grows")) && string(at("settleGrowsEnd")) == string(at("growsEnd"))
}

// pagingTrimWaitsGroups is the number of groups in the forms before 2.34.
const pagingTrimWaitsGroups = 5

func renderPagingTrimWaits234(g [][]byte) string {
	name := func(role string) string { return string(g[pagingTrimWaits234.names[role][0]]) }
	grows := "(" + name("grows") + "||" + name("growsEnd") + ")"
	next, now, retry := name("next"), name("now"), name("retry")
	shown := ""
	if hidden := name("hidden"); hidden != "" {
		shown = "!" + hidden + "&&"
	}
	return string(g[pagingTrimWaits234.upTo]) +
		`else if(` + shown + `!` + grows + `&&` + next + `.startIndex>` + now + `.startIndex&&window.__agyDeferTrim?.())` + retry + `(250);` +
		`else if(` + shown + next + `.startIndex<` + now + `.startIndex&&window.__agyDeferGrow?.())` + retry + `(100);else{`
}

// The component's update: it finds the row to keep, by the element or else by its id, and then moves the position.
// The move is handed to the scroll tracker as before, and the component's own state for it is cleared, so what it
// would have kept for a later move is the tracker's to make up. Since 2.42 the move first adds what it kept, and does
// nothing under half a pixel; its names are roles of their own with 42 on the end, which pagingRowsKeptIsKnown holds to
// those of the find.
var pagingRowsKept234 = func() (s struct {
	pattern           string
	names             map[string][]int
	start, find, move int
}) {
	b := shapeBuilder{groups: pagingRowsKeptGroups}
	s.start = b.open()
	b.code(`componentDidUpdate(«a»,«b»,«c»){`)
	b.close()
	s.find = b.open()
	b.code(`if((«a»=this.props.viewportRef.current)&&«c»&&«c».length!==0){«label»:{«b»=this.props.getAnchorCandidates;var «d»=`)
	// Written whole, as the minifier does, so that the search starts from the one place that reads it rather than from
	// the hundreds of getBoundingClientRect calls in a bundle.
	b.raw(`\s*this\.props\.getAnchorId\s*`)
	b.code(`;for(var «f» of «c»){if(«f».element.isConnected){var «g»={anchor:«f»,element:«f».element};break «label»}if(«f».id!==null&&«d»){if(!«g»){«g»=new Map;for(var «h» of «b»()){«c»=«d»(«h»);if(«c»===null||«g».has(«c»))continue;let{width:«w»,height:«ht»}=«h».getBoundingClientRect();«w»===0&&«ht»===0||«g».set(«c»,«h»)}}if(«c»=«g».get(«f».id)){«g»={anchor:«f»,element:«c»};break «label»}}}«g»=null}`)
	b.close()
	s.move = b.open()
	b.raw(`(?:`)
	b.code(`«g»?(«f»=«g».element.getBoundingClientRect().top-«a».getBoundingClientRect().top-«g».anchor.offset,«g»=«a».scrollTop,«f»=«g»+«f»+this.clampedDelta,«h»=Math.max(0,«f»),Math.abs(«h»-«g»)>=.5&&(«a».scrollTop=«h»),«h»=«a».scrollTop,«h»!==«g»&&«marks».set(«a»,{targetTop:«h»,markedAt:performance.now()}),«f»<-.5?(this.clampedDelta=«f»-«h»,this.clampedAtScrollTop=«h»,this.listeningViewport!==«a»&&(this.listeningViewport&&this.listeningViewport.removeEventListener("scroll",this.handleViewportScroll),«a».addEventListener("scroll",this.handleViewportScroll,{passive:!0}),this.listeningViewport=«a»)):«reset»(this)):«reset»(this)`)
	b.raw(`|`)
	b.code(`«g42»?(«g42»=«g42».element.getBoundingClientRect().top-«a42».getBoundingClientRect().top-«g42».anchor.offset+this.clampedDelta,Math.abs(«g42»)<.5?«reset42»(this):(«f42»=«a42».scrollTop,«h42»=Math.max(0,«f42»+«g42»),Math.abs(«h42»-«f42»)>=.5&&(«a42».scrollTop=«h42»),«h42»=«a42».scrollTop,«h42»!==«f42»&&«marks42».set(«a42»,{targetTop:«h42»,markedAt:performance.now()}),«g42»=Math.max(0,«f42»)+«g42»,«g42»<-.5?(this.clampedDelta=«g42»-«h42»,this.clampedAtScrollTop=«h42»,this.listeningViewport!==«a42»&&(this.listeningViewport&&this.listeningViewport.removeEventListener("scroll",this.handleViewportScroll),«a42».addEventListener("scroll",this.handleViewportScroll,{passive:!0}),this.listeningViewport=«a42»)):«reset42»(this))):«reset42»(this)`)
	b.raw(`)`)
	b.close()
	b.code(`}}`)
	s.pattern, s.names = b.String(), b.names
	return s
}()

// pagingRowsKeptGroups is the number of groups in the forms before 2.34.
const pagingRowsKeptGroups = 4

// pagingRowsKeptIsKnown says whether a match is the component's update: every role one name, and in the 2.42 move
// the names of the find.
func pagingRowsKeptIsKnown(g [][]byte) bool {
	names := map[string][]int{}
	for role, at := range pagingRowsKept234.names {
		for _, i := range at {
			if g[i] != nil {
				names[role] = append(names[role], i)
			}
		}
	}
	if !sameNames(g, names) {
		return false
	}
	at := func(role string) []byte {
		if len(names[role]) == 0 {
			return nil
		}
		return g[names[role][0]]
	}
	return at("g42") == nil || string(at("g42")) == string(at("g")) && string(at("a42")) == string(at("a"))
}

func renderPagingRowsKept234(g [][]byte) string {
	name := func(role string) string { return string(g[pagingRowsKept234.names[role][0]]) }
	a, row, reset := name("a"), name("g"), name("reset")
	if reset == "" {
		reset = name("reset42")
	}
	return string(g[pagingRowsKept234.start]) +
		`window.__agyKeepRows&&window.__agyRowsDrawn?.(this.props.viewportRef.current,this.props.getAnchorCandidates);` +
		string(g[pagingRowsKept234.find]) +
		`window.__agyKeepRows?(` + row + `&&window.__agyKeepRows(` + a + `,` + row + `.element,` + row + `.anchor.offset),` + reset + `(this)):` +
		string(g[pagingRowsKept234.move]) + `}}`
}
