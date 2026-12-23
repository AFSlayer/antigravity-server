package patches

import (
	"bytes"
	"regexp"
)

// mobileProjectSortOrderRe finds where the projects are sorted when no order of them was saved. Since 2.43 the sort is
// also handed the ids of the conversations in order, and what it sorts by comes one place later: group 4.
var mobileProjectSortOrderRe = regexp.MustCompile(`if\(([a-zA-Z0-9_$]+)\.length===\s*0\)return\s+([a-zA-Z0-9_$]+\([a-zA-Z0-9_$]+,\s*[a-zA-Z0-9_$]+,\s*` +
	`(?:([a-zA-Z0-9_$]+),\s*[a-zA-Z0-9_$]+(?:,\s*[a-zA-Z0-9_$]+)?|[a-zA-Z0-9_$]+,\s*([a-zA-Z0-9_$]+),\s*[a-zA-Z0-9_$]+,\s*[a-zA-Z0-9_$]+)\)\.map\([a-zA-Z0-9_$]+\));`)

// Since 2.43 the ids are asked for by the sort the projects are about to be sorted by: the folders' own, the
// conversations' where no order was saved, or the last prompt's for the projects the saved order leaves out. Once
// mobile-project-sort-order has the saved order give way to the conversations' sort, the ids have to be asked for by it
// as well, or the projects would be sorted by ids in another order, or by none. The pattern runs from there to the
// condition that patch writes, so that both go by the same names. It matches the bundle's own condition too, which the
// checks of the patterns against a bundle as it is served by Antigravity need, and which sameNames turns down.
var projectSortIds = func() (s struct {
	re         *regexp.Regexp
	names      map[string][]int
	head, rest int
}) {
	var b shapeBuilder
	s.head = b.open()
	b.code(`«order»=«folder»==="last_updated"?"lastUpdated":«folder»==="last_user_prompt"?"lastPrompt":`)
	b.raw(`\s*`)
	b.close()
	s.rest = b.open()
	b.code(`«saved».length===0?«sortBy»==="last_user_prompt"?"lastPrompt":«sortBy»==="last_updated"?"lastUpdated":void 0:`)
	b.raw(`[\s\S]{1,300}?`)
	b.code(`,«ids»=(0,«React».useMemo)(()=>«order»===void 0?`)
	b.raw(`[\s\S]{1,300}?`)
	b.code(`if(«folder»==="last_updated"||«folder»==="last_user_prompt")return «sort»(«projects»,«ids»,«conversations»,«folder»,«nameOf»,«pinned»).map(«wrap»);`)
	b.raw(`\s*`)
	b.code(`if(`)
	b.raw(`\s*(?:`)
	b.code(`«sortBy»!=="custom"||`)
	b.raw(`)?\s*`)
	b.code(`«saved».length===0)return «sort»(«projects»,«ids»,«conversations»,«sortBy»,«nameOf»,«pinned»).map(«wrap»);`)
	b.close()
	s.re, s.names = regexp.MustCompile(b.String()), b.names
	return s
}()

func projectSortIdsReplace(g [][]byte) string {
	name := func(role string) string { return string(g[projectSortIds.names[role][0]]) }
	return string(g[projectSortIds.head]) + name("sortBy") + `!=="custom"||` + string(g[projectSortIds.rest])
}

// hasProjectSortIds says whether a bundle sorts projects by ids it asks for by a sort.
func hasProjectSortIds(b []byte) bool {
	return bytes.Contains(b, []byte(`==="last_user_prompt"?"lastPrompt":`))
}
