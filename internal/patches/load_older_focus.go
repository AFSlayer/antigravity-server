package patches

import (
	"bytes"
	"regexp"
)

// The conversation keeps a hidden "Load older messages" button above its first row for the keyboard. Focused, it shows
// itself, and since 2.35 the conversation is put at its top at once so the button can be seen.
//
// A sheet that closes hands focus back to what had it when the sheet opened. Safari gives a tapped button no focus, so
// on an iPhone that is the conversation itself, which took focus from a tap on its text, and focus handed to the
// conversation goes on to the first button inside it: this one. Closing a subagent's or a task's sheet then threw the
// reader to the top of what was loaded, 0.6 to 0.7 s after the tap that closed it, once the sheet had slid away.
//
// The button now does this only for focus a keyboard moved there, which is what :focus-visible says. Focus handed
// back by a sheet after a tap is not, and a browser that does not know the selector keeps the old behaviour.
var loadOlderFocusRe, loadOlderFocusNames = loadOlderFocusShape()

// Group 1 is what lies between the button's test id and its focus handler, which holds no braces. The handler shows
// the button and tells the conversation, and the blur handler undoes both with the same two names.
func loadOlderFocusShape() (*regexp.Regexp, map[string][]int) {
	var b shapeBuilder
	b.code(`"data-testid":"load-older-messages-button",`)
	b.raw(`\s*`)
	b.open()
	b.raw(`[^{}]{0,400}?`)
	b.close()
	b.code(`onFocus:()=>{«show»(!0);«report»(!0)},onBlur:()=>{«show»(!1);«report»(!1)}`)
	return regexp.MustCompile(b.String()), b.names
}

// loadOlderFocusIsOneButton says whether the focus and blur handlers set the same two names, which is the button the
// patch was written for.
func loadOlderFocusIsOneButton(g [][]byte) bool { return sameNames(g, loadOlderFocusNames) }

const loadOlderFocusReplace = `"data-testid":"load-older-messages-button",${1}onFocus:_agyF=>{try{if(!_agyF.currentTarget.matches(":focus-visible"))return}catch(_agyX){}${2}(!0);${3}(!0)},onBlur:()=>{${4}(!1);${5}(!1)}`

// loadOlderFocusScrolls says whether the bundle has the button and puts the conversation at its top when it is
// focused. Before 2.35 focus only showed the button, and there is nothing to keep.
func loadOlderFocusScrolls(b []byte) bool {
	return bytes.Contains(b, []byte(`"load-older-messages-button"`)) && bytes.Contains(b, []byte(`scrollTo({top:0,behavior:"instant"})`))
}
