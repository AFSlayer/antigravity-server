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

// Since 2.39 the panel checks the frame and the origin in two ifs, and also takes a replace-artifact-comment message
// after the same check. The origin is worked out into a name of its own, which the patch gives the opaque origin as
// before. The proxy's script puts the gateway token on add-artifact-comment messages only, so a replaced comment is
// still turned down from a sidecar page, as it was when 2.39 came. The pattern is the third branch of
// sidecarCommentOriginRe, after the second's groups.
// The new message's name ends the match, written as it is, which the search looks for first.
var sidecarComment239Pattern, sidecarComment239Names, sidecarComment239Tail = func() (string, map[string][]int, int) {
	b := shapeBuilder{groups: 7 + regexp.MustCompile(sidecarComment238Pattern).NumSubexp()}
	b.code(`«frame»?.contentWindow!=null&&«event».source===«frame».contentWindow){var «origin»=«originOf»(«frame»);if(«origin»&&«event».origin===«origin»){var «type»=«event».data?.type;`)
	tail := b.open()
	b.raw(`\s*[a-zA-Z0-9_$]+\s*=\s*[a-zA-Z0-9_$]+\s*===\s*"replace-artifact-comment"`)
	b.close()
	return b.String(), b.names, tail
}()

// Since 2.40 the panel hands the message to a function that reads add, replace and remove messages, after the same
// two checks. The pattern is the fourth branch of sidecarCommentOriginRe, after the third's groups. The frame's
// window property, the paren and brace after it and the var that opens the block are written whole, so that the
// search starts from their one place in a bundle. The proxy's script still puts the gateway token on
// add-artifact-comment messages only, so a replaced or removed comment is turned down from a sidecar page, as a
// replaced one was in 2.39.
var sidecarComment240Pattern, sidecarComment240Names = func() (string, map[string][]int) {
	b := shapeBuilder{groups: 7 + regexp.MustCompile(sidecarComment238Pattern).NumSubexp() + regexp.MustCompile(sidecarComment239Pattern).NumSubexp()}
	b.code(`«frame»?.contentWindow!=null&&«event».source===«frame»`)
	b.raw(`\.contentWindow\)\{var\s+`)
	b.code(`«origin»=«originOf»(«frame»);if(«origin»&&«event».origin===«origin»){var «message»=«read»(«event».data);if(«message»){`)
	return b.String(), b.names
}()

// acceptSidecarComment says whether a match of the 2.38, 2.39 or 2.40 form has each role one name.
func acceptSidecarComment(g [][]byte) bool {
	if g[sidecarComment240Names["frame"][0]] != nil {
		return sameNames(g, sidecarComment240Names)
	}
	if g[sidecarComment239Names["frame"][0]] != nil {
		return sameNames(g, sidecarComment239Names)
	}
	return g[1] != nil || sameNames(g, sidecarComment238Names)
}

func renderSidecarComment(g [][]byte) string {
	if first := sidecarComment240Names["frame"][0]; g[first] != nil {
		name := func(role string) string { return string(g[sidecarComment240Names[role][0]]) }
		frame, event, origin, message := name("frame"), name("event"), name("origin"), name("message")
		return frame + `?.contentWindow!=null&&` + event + `.source===` + frame + `.contentWindow){var ` + origin + `=` + event + `.origin==="null"&&!!window.__agySidecarMessageOK&&window.__agySidecarMessageOK(` + frame + `.src,` + event + `.data)?"null":` + name("originOf") + `(` + frame + `);if(` + origin + `&&` + event + `.origin===` + origin + `){var ` + message + `=` + name("read") + `(` + event + `.data);if(` + message + `){`
	}
	if first := sidecarComment239Names["frame"][0]; g[first] != nil {
		name := func(role string) string { return string(g[sidecarComment239Names[role][0]]) }
		frame, event, origin := name("frame"), name("event"), name("origin")
		return frame + `?.contentWindow!=null&&` + event + `.source===` + frame + `.contentWindow){var ` + origin + `=` + event + `.origin==="null"&&!!window.__agySidecarMessageOK&&window.__agySidecarMessageOK(` + frame + `.src,` + event + `.data)?"null":` + name("originOf") + `(` + frame + `);if(` + origin + `&&` + event + `.origin===` + origin + `){var ` + name("type") + `=` + event + `.data?.type;` + string(g[sidecarComment239Tail])
	}
	if first := sidecarComment238Names["frame"][0]; g[first] != nil {
		frame, event, origin := string(g[first]), string(g[sidecarComment238Names["event"][0]]), string(g[sidecarComment238Names["origin"][0]])
		return frame + `?.contentWindow!=null&&` + event + `.source===` + frame + `.contentWindow&&(` + frame + `=` + event + `.origin==="null"&&!!window.__agySidecarMessageOK&&window.__agySidecarMessageOK(` + frame + `.src,` + event + `.data)?"null":` + origin + `(` + frame + `))&&` + event + `.origin===` + frame + `&&` + event + `.data?.type==="add-artifact-comment"`
	}
	return string(g[1]) + string(g[3]) + `=` + string(g[4]) + `===` + string(g[5]) + `||` + string(g[4]) + `==="null"&&!!window.__agySidecarMessageOK&&window.__agySidecarMessageOK(` + string(g[2]) + `.src,` + string(g[7]) + `.data)` + string(g[6])
}
