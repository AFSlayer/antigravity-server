package patches

import "strconv"

// Since 2.38 the sidecar panel sets its iframe's allow list and referrer policy in a function of its own, after it has
// given the frame its URL, and still gives it no sandbox. sidecar-iframe-sandbox puts the sandbox after that call,
// before the frame is added to the page. The pattern is the second branch of sidecarIframeSandboxRe, after its groups 1
// to 3: group 4 is the creation up to that call.
var sidecarIframe238Pattern, sidecarIframe238Names = func() (string, map[string][]int) {
	b := shapeBuilder{groups: 3}
	b.open()
	b.code(`let «frame»=document.createElement("iframe");try{«setURL»(«frame»,2,«url»)}catch(«err»){«fail»(«err»);return}«allow»(«frame»,{untrusted:«untrusted»});`)
	b.close()
	return b.String(), b.names
}()

func renderSidecarIframe(g [][]byte) string {
	sandbox := `.setAttribute("sandbox",` + strconv.Quote(SidecarFrameSandbox) + `);`
	if g[4] != nil {
		return string(g[4]) + string(g[sidecarIframe238Names["frame"][0]]) + sandbox
	}
	return string(g[1]) + string(g[2]) + sandbox + string(g[3])
}

// Since 2.38 the panel takes an add-artifact-comment message when it comes from the frame and its origin is the one
// the frame was given, which a sandboxed frame's opaque origin never is. sidecar-artifact-comment-origin takes the
// opaque origin instead when the message carries the gateway token of the frame's URL, as before. The pattern is the
// second branch of sidecarCommentOriginRe, after its groups 1 to 7.
var sidecarComment238Pattern, sidecarComment238Names = func() (string, map[string][]int) {
	b := shapeBuilder{groups: 7}
	b.code(`«frame»?.contentWindow!=null&&«event».source===«frame».contentWindow&&(«frame»=«origin»(«frame»))&&«event».origin===«frame»&&«event».data?.type==="add-artifact-comment"`)
	return b.String(), b.names
}()

func renderSidecarComment(g [][]byte) string {
	if first := sidecarComment238Names["frame"][0]; g[first] != nil {
		frame, event, origin := string(g[first]), string(g[sidecarComment238Names["event"][0]]), string(g[sidecarComment238Names["origin"][0]])
		return frame + `?.contentWindow!=null&&` + event + `.source===` + frame + `.contentWindow&&(` + frame + `=` + event + `.origin==="null"&&!!window.__agySidecarMessageOK&&window.__agySidecarMessageOK(` + frame + `.src,` + event + `.data)?"null":` + origin + `(` + frame + `))&&` + event + `.origin===` + frame + `&&` + event + `.data?.type==="add-artifact-comment"`
	}
	return string(g[1]) + string(g[3]) + `=` + string(g[4]) + `===` + string(g[5]) + `||` + string(g[4]) + `==="null"&&!!window.__agySidecarMessageOK&&window.__agySidecarMessageOK(` + string(g[2]) + `.src,` + string(g[7]) + `.data)` + string(g[6])
}
