package patches

import "regexp"

// The sidecar panel gives its iframe its URL with a function of Google's that also sets a sandbox, one that lets the
// frame keep its own origin. sidecar-iframe-sandbox puts in a sandbox without it, but up to 2.37 it does so before
// that function, which replaces it, so the frames have always had Google's sandbox. Their pages have an opaque origin
// all the same: the proxy serves each with a sandbox policy of its own, without allow-same-origin. The patch's sandbox
// is for a page the proxy did not give one.
//
// 2.38 sets the URL first, and the patch's sandbox would hold for the first time, allowing what Google's does not and
// the proxy's policy does, such as dialogs and downloads. 2.38 is left as the frames have always run:
// sidecar-iframe-sandbox steps aside where the frame is given Google's sandbox with its URL.
var sidecarFrameSandboxedByGoogleRe = regexp.MustCompile(`document\.createElement\("iframe"\)\s*;\s*try\s*\{\s*[a-zA-Z0-9_$]+\(\s*[a-zA-Z0-9_$]+\s*,\s*2\s*,`)

// sidecarFrameSandboxedByGoogle says whether the bundle gives the sidecar's frame its URL, and Google's sandbox with
// it, as soon as it is created.
func sidecarFrameSandboxedByGoogle(b []byte) bool {
	return regexpMatch(sidecarFrameSandboxedByGoogleRe, b)
}

// Since 2.38 the panel takes an add-artifact-comment message when it comes from the frame and its origin is the one
// the frame was given, which the opaque origin the proxy's policy gives the page never is. sidecar-artifact-comment-origin
// takes the opaque origin instead when the message carries the gateway token of the frame's URL, as before. The
// pattern is the second branch of sidecarCommentOriginRe, after its groups 1 to 7.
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
