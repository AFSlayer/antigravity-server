package patches

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The hidden button as 2.36.0 writes it, with the line break the bundle puts after its test id, and the step list's
// handler that puts the conversation at its top. 2.35.0 has the same with other names.
const (
	v236LoadOlderButton = "F.createElement(ZK,{\"data-testid\":\"load-older-messages-button\",\ntype:\"button\",variant:m?\"muted\":\"custom\",size:\"custom\",icon:m?w:void 0,onFocus:()=>{n(!0);d(!0)},onBlur:()=>{n(!1);d(!1)},onKeyDown:y=>{y.key===\"Escape\"&&(y.preventDefault(),y.stopPropagation(),y.currentTarget.blur())},onClick:()=>{a&&f()}})"
	v235LoadOlderButton = "E.createElement(lJ,{\"data-testid\":\"load-older-messages-button\",\ntype:\"button\",variant:m?\"muted\":\"custom\",size:\"custom\",icon:m?v:void 0,onFocus:()=>{n(!0);d(!0)},onBlur:()=>{n(!1);d(!1)},onKeyDown:x=>{x.key===\"Escape\"&&(x.preventDefault(),x.stopPropagation(),x.currentTarget.blur())},onClick:()=>{a&&f()}})"
	v236LoadOlderScroll = "t=(0,F.useCallback)(V=>{p(V);V&&(d?.(),b.current&&b.current.scrollTop>0&&b.current.scrollTo({top:0,behavior:\"instant\"}))},[d,b]);"
	// Before 2.35 the button had no test id and focus only showed it.
	v233LoadOlderButton = "function A9c({hasOlderMessages:a,currentLength:b,totalLength:c,onFocusChange:d,onClick:f}){var [g,h]=(0,D.useState)(!1);return D.createElement(\"button\",{type:\"button\",onFocus:()=>{h(!0);d(!0)},onBlur:()=>{h(!1);d(!1)},onClick:()=>{a&&f()}})}"
)

func TestLoadOlderFocusKeyboardOnly(t *testing.T) {
	for name, button := range map[string]string{"2.36": v236LoadOlderButton, "2.35": v235LoadOlderButton} {
		got, status := applyWithStatus(t, "load-older-focus-keyboard-only", v236LoadOlderScroll+button, Options{})
		if status != StatusApplied {
			t.Fatalf("%s: %v", name, status)
		}
		want := `onFocus:_agyF=>{try{if(!_agyF.currentTarget.matches(":focus-visible"))return}catch(_agyX){}n(!0);d(!0)},onBlur:()=>{n(!1);d(!1)},onKeyDown:`
		if !strings.Contains(got, want) {
			t.Fatalf("%s: no %q in:\n%s", name, want, got)
		}
		if !strings.Contains(got, `variant:m?"muted":"custom",size:"custom",icon:m?`) {
			t.Errorf("%s: the props before the handler were not kept:\n%s", name, got)
		}
		checkSyntax(t, name, "var a,b,d,f,m,n,p,v,w,E={createElement(){}},F=E,ZK,lJ;"+got)
	}
}

// What the handler does for focus moved by a tap, by a keyboard, and in a browser that does not know :focus-visible.
func TestLoadOlderFocusHandler(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	got, status := applyWithStatus(t, "load-older-focus-keyboard-only", v236LoadOlderButton, Options{})
	if status != StatusApplied {
		t.Fatalf("status %v", status)
	}
	script := `var calls=[],props,n=v=>calls.push("show:"+v),d=v=>calls.push("report:"+v),m=!1,w=0,a=!1,f=()=>{},ZK=0;
var F={createElement:(c,p)=>{props=p}};
` + got + `;
var out={};
function run(key,ev){calls=[];ev?props.onFocus(ev):props.onBlur();out[key]=calls}
run("tap",{currentTarget:{matches:s=>false}});
run("keyboard",{currentTarget:{matches:s=>s===":focus-visible"}});
run("old browser",{currentTarget:{matches:s=>{throw new SyntaxError("unknown pseudo-class")}}});
run("blur");
console.log(JSON.stringify(out));`
	f := filepath.Join(t.TempDir(), "handler.js")
	if err := os.WriteFile(f, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(node, f).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var calls map[string][]string
	if err := json.Unmarshal(out, &calls); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	shown := []string{"show:true", "report:true"}
	for key, want := range map[string][]string{
		"tap":         {},
		"keyboard":    shown,
		"old browser": shown,
		"blur":        {"show:false", "report:false"},
	} {
		if !reflect.DeepEqual(calls[key], want) {
			t.Errorf("%s: calls %v, want %v", key, calls[key], want)
		}
	}
}

// A handler whose blur sets other names is another component's, and a bundle that jumps for it is told about.
// Before 2.35 the button's focus did not move the conversation, and there is nothing to do.
func TestLoadOlderFocusOnlyItsButton(t *testing.T) {
	other := strings.Replace(v236LoadOlderButton, `onBlur:()=>{n(!1);d(!1)}`, `onBlur:()=>{d(!1);n(!1)}`, 1)
	if other == v236LoadOlderButton {
		t.Fatal("nothing was changed")
	}
	if _, status := applyWithStatus(t, "load-older-focus-keyboard-only", v236LoadOlderScroll+other, Options{}); status != StatusMissing {
		t.Errorf("a handler with its names swapped: %v, want missing", status)
	}
	if _, status := applyWithStatus(t, "load-older-focus-keyboard-only", v233LoadOlderButton, Options{}); status != StatusNotNeeded {
		t.Errorf("2.33: %v, want not needed", status)
	}
}
