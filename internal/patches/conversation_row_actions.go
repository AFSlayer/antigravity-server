package patches

import (
	"regexp"
	"strings"
)

// The row's actions are hidden for touch input, and mobile-conversation-row-actions shows them there instead. Since
// 2.38 the same condition also hides them on a row whose machine is offline, written after the touch input's flag. The
// touch input's flag shows the actions, as before, and what follows it in the condition still hides them.
func renderConversationRowActions(g [][]byte, _ Options) string {
	hidden := conditionSplit.Split(string(g[3]), -1)
	if len(hidden) == 1 {
		return expandGroups(mobileConversationRowActionsReplace, g)
	}
	return `className:` + string(g[1]) + `("` + string(g[2]) + strings.Join(hidden[1:], "||") + `?"hidden":(` + hidden[0] + `||` + string(g[4]) +
		`||` + touchDevice + `)?"opacity-100":"` + string(g[5]) + `")`
}

var conditionSplit = regexp.MustCompile(`\s*\|\|\s*`)

// touchDevice is what the mobile patches take for a phone or a tablet.
const touchDevice = `Boolean(window.innerWidth<=768||(window.matchMedia&&window.matchMedia("(pointer:coarse)").matches))`

const mobileConversationRowActionsReplace = `className:${1}("${2}(${3}||${4}||` + touchDevice + `)?"opacity-100":"${5}")`
