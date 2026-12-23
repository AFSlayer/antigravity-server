package patches

import "regexp"

// Since 2.43 the bundle's WebSocket client also pings when the page comes back, gets the focus or goes online, so that a
// socket that died meanwhile is found out before anything asks for it. Both pings go through one function, which sends
// the ping and sets the timer for its answer. websocket-liveness-probe-relax gives a slow link 30s to answer, but a page
// that has just come back would then sit on a dead socket for as long, so the ping sent on coming back keeps the
// bundle's wait. At most that costs a slow link one reconnection, after which its pings wait 30s again. A page that
// comes back while a ping is still waiting sends no other, so that one keeps its 30s.
//
// The function is not told which ping it sends, but the client tells: on coming back it first clears the timer, which
// leaves probeTimer unset, and otherwise the function is called by that timer. The wait is worked out before the new
// timer is stored, so it reads the old one.
//
// The pattern is the second branch of websocketLivenessProbeRe, after its groups 1 to 3.
const websocketLivenessProbe243 = `("ping send failed"\s*\)\s*;\s*return\s*\}\s*if\s*\(\s*![a-zA-Z0-9_$]+\(\s*[a-zA-Z0-9_$]+\s*,\s*[a-zA-Z0-9_$]+\s*\)\s*\)\s*\{\s*var\s+[a-zA-Z0-9_$]+\s*=\s*[a-zA-Z0-9_$]+\.inboundFrameSeq\s*;\s*([a-zA-Z0-9_$]+)\.probeTimer\s*=\s*setTimeout\(\s*\(\s*\)\s*=>\s*\{[\s\S]{0,400}?no frames for \d+ms and ping unanswered; closing socket[\s\S]{0,60}?\}\s*,\s*)(\d+(?:E\d+)?)(\s*\)\s*\}\s*\})`

var websocketLivenessProbeRe = regexp.MustCompile(
	`(type:\s*"ping"\s*\}\s*\)\s*\)\s*;\s*var\s+[a-zA-Z0-9_$]+\s*=\s*[a-zA-Z0-9_$]+\.inboundFrameSeq\s*;\s*[a-zA-Z0-9_$]+\.probeTimer\s*=\s*setTimeout\(\s*\(\s*\)\s*=>\s*\{[\s\S]{0,400}?no frames for \d+ms and ping unanswered; closing socket[\s\S]{0,200}?\}\s*,\s*)(\d+(?:E\d+)?)(\)\s*\}\s*else\s+[a-zA-Z0-9_$]+\s*\(\s*[a-zA-Z0-9_$]+\s*\)\s*\}\s*,\s*\d+(?:E\d+)?\s*\)\s*\})` +
		`|` + websocketLivenessProbe243)

const websocketLivenessProbeReplace = `${1}Math.max(3E4,${2})${3}`

func renderWebsocketLivenessProbe(g [][]byte) string {
	if g[4] == nil {
		return expandGroups(websocketLivenessProbeReplace, g)
	}
	return expandGroups(`${4}${5}.probeTimer===void 0?${6}:Math.max(3E4,${6})${7}`, g)
}
