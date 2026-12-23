package patches

import (
	"os/exec"
	"strings"
	"testing"
)

// applyOnly runs the whole patch set over body and fails when the named patch
// is reported missing, so a bundle change that moves one anchor is caught by
// name instead of by a vague output mismatch.
func applyOnly(t *testing.T, id string, body string, opts Options) string {
	t.Helper()
	out, report := Apply(MainJS, []byte(body), opts)
	for _, r := range report.Missing() {
		if r.ID == id {
			t.Fatalf("%s did not apply to:\n%s", id, body)
		}
	}
	return string(out)
}

// 2.23.0 added a search argument to the onboarding redirect.
func TestSkipOnboardingAcceptsSearchArgument(t *testing.T) {
	body := `c.hasOnboardingScreens&&e!==2&&aQ({to:"/onboarding",search:wR,replace:!0,throw:!0})}}))(J5,"manager-landing-lay`
	got := applyOnly(t, "skip-onboarding", body, Options{})
	if strings.Contains(got, `to:"/onboarding"`) {
		t.Errorf("the onboarding redirect survived:\n%s", got)
	}
}

// 2.23.0 prefixes the hidden state with can-hover:, which the patch has to
// carry through unchanged.
func TestConversationRowActionsKeepsCanHoverPrefix(t *testing.T) {
	const tail = `can-hover:opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100 group-has-[:focus-visible]:opacity-100 has-[:focus-visible]:opacity-100`
	body := `className:Xi("absolute top-0 bottom-0 -right-1 pl-6 flex items-center justify-end gap-0.5 z-10",x?"hidden":Wa?"opacity-100":"` + tail + `")`
	got := applyOnly(t, "mobile-conversation-row-actions", body, Options{MobileUX: true})
	if !strings.Contains(got, `Boolean(window.innerWidth<=768`) || !strings.Contains(got, `?"opacity-100":"`+tail+`")`) {
		t.Errorf("row actions output is wrong:\n%s", got)
	}
}

// 2.23.0 renamed the result variable and put a line break after the call.
func TestTitlebarDeleteModalAllowsLineBreakAndNewVariable(t *testing.T) {
	body := "J=f&&!!a;b=SDb({cascadeId:a,paneId:b,includeRemoveFromSplit:!1});\nreturn H.length>0||b.length>0||G.length>0||g.length>0||e?A.createElement(A.Fragment,null,A.createElement(NL,null)):null"
	got := applyOnly(t, "mobile-titlebar-delete-modal", body, Options{MobileUX: true})
	for _, want := range []string{
		`e?A.createElement(A.Fragment,null,window.__agyDeleteModal&&typeof agyShowDel!=="undefined"?A.createElement(window.__agyDeleteModal,`,
		`typeof agyDel==="function"&&a`,
		`showLoadingSpinner:agyDelSpin,isRemoteConversation:agyDelRemote}):null,A.createElement(NL,null)):null`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("titlebar output is missing %q:\n%s", want, got)
		}
	}
}

// 2.23.0 moved the accept list into a shared constant.
func TestFileUploadAcceptAllHandlesConstantReference(t *testing.T) {
	body := `A.createElement(n5a,{ref:wa,onChange:za,accept:PYb,multiple:!0}),A.createElement`
	got := applyOnly(t, "file-upload-accept-all", body, Options{})
	if want := `{ref:wa,onChange:za,accept:"*/*",multiple:!0}`; !strings.Contains(got, want) {
		t.Errorf("want %q in\n%s", want, got)
	}
}

// The constant form is only recognised next to onChange, so an unrelated file
// input that happens to look similar is left alone.
func TestFileUploadAcceptAllIgnoresUnrelatedConstantInput(t *testing.T) {
	body := `A.createElement("input",{type:"file",accept:PYb,multiple:!0})`
	if fileUploadAcceptAllRe.MatchString(body) {
		t.Errorf("the pattern matched an input without the onChange context")
	}
}

// 2.23.0 breaks the line after the comma in the 1MB size error.
func TestFileUploadStreamingFallbackAllowsLineBreak(t *testing.T) {
	body := `else{var u=vNa(m.name,m.type);if(u)if(m.size>1048576)e?.("Text file size exceeds 1MB limit"),g("validation_check_failed",` + "\n" + `Error("Text file size exceeds 1MB limit"));else try{a([q(await n(SN(m,u)))])}catch(x){q(),g("val`
	got := applyOnly(t, "file-upload-large-file-streaming-fallback", body, Options{})
	if strings.Contains(got, `Text file size exceeds 1MB limit`) {
		t.Errorf("the size error survived:\n%s", got)
	}
}

// The transport selector returns a boolean up to 2.22 and a mode string from
// 2.23. The patch has to pick the replacement that fits the shape it found.
func TestWebsocketTransportDefaultBothShapes(t *testing.T) {
	old := `function wrc(){var a=new URLSearchParams(window.location.search),b=a.get("useWebSocket");return b!==null?b==="true":a.get("wsTransport")==="2"}`
	cur := `function wrc(){var a=new URLSearchParams(window.location.search),b=a.get("useWebSocket");return b!==null?b==="true"?"explicit":"off":a.get("wsTransport")==="3"?"hub":"off"}` + "\nvar xrc=class{}"

	got := applyOnly(t, "websocket-transport-default", old, Options{})
	if want := `return b!==null?b==="true":a.get("wsTransport")!=="1"}`; !strings.Contains(got, want) {
		t.Errorf("2.22 shape: want %q in\n%s", want, got)
	}

	got = applyOnly(t, "websocket-transport-default", cur, Options{})
	want := `return b!==null?b==="true"?"explicit":"off":a.get("wsTransport")==="1"?"off":"explicit"}`
	if !strings.Contains(got, want) {
		t.Errorf("2.23 shape: want %q in\n%s", want, got)
	}
	if !strings.Contains(got, "\nvar xrc=class{}") {
		t.Errorf("the code after the function was lost:\n%s", got)
	}
}

// A selector whose two halves belong to different spellings is not something
// the patch knows how to rewrite, so it must not match.
func TestWebsocketTransportDefaultRejectsMixedShapes(t *testing.T) {
	head := `function wrc(){var a=new URLSearchParams(window.location.search),b=a.get("useWebSocket");return b!==null?b==="true"`
	for name, body := range map[string]string{
		"boolean head with hub tail": head + `:a.get("wsTransport")==="3"?"hub":"off"}`,
		"mode head with old tail":    head + `?"explicit":"off":a.get("wsTransport")==="2"}`,
	} {
		if websocketTransportDefaultRe.MatchString(body) {
			t.Errorf("%s: the pattern matched a mixed spelling", name)
		}
	}
}

// The composer's Enter handler gained a shift-key check before preventDefault.
// The patch has to keep that check and still insert the touch and IME guard
// ahead of preventDefault, for both the older and the newer handler.
func TestMobileEnterNewlineBothHandlerShapes(t *testing.T) {
	shift := `var l=k.shiftKey&&(k.metaKey||k.ctrlKey);if(k.shiftKey&&!l)return!1;`
	for name, body := range map[string]string{
		"with shift check":    `b.registerCommand(eE,k=>{if(!k)return!1;` + shift + `k.preventDefault();a(k,e);return!0},1)`,
		"without shift check": `b.registerCommand(eE,k=>{if(!k)return!1;k.preventDefault();a(k,e);return!0},1)`,
	} {
		got := applyOnly(t, "mobile-enter-newline", body, Options{MobileUX: true})
		if !strings.Contains(got, `registerCommand(eE,k=>{if(!k)return!1;`) ||
			!strings.Contains(got, `_i=k.isComposing||k.keyCode===229||`) ||
			!strings.Contains(got, `if(_i||(_t&&!k.metaKey&&!k.ctrlKey))return!1;k.preventDefault();a(k,e);return!0}`) {
			t.Errorf("%s: unexpected output:\n%s", name, got)
		}
		if strings.Contains(body, "shiftKey") != strings.Contains(got, "k.shiftKey&&!l)return!1;var _t") {
			t.Errorf("%s: the shift check was not kept in front of the guard:\n%s", name, got)
		}
	}
}

// Antigravity 2.23.0 populates localStorage["projectsOrder"] on mount with
// projectsFolderSortBy defaulted to "custom", which locks in alphabetical order
// when projects load before conversation summaries arrive. Ensure the patch
// dynamically sorts whenever projectsSortBy is not "custom" across 2.21, 2.22,
// and 2.23 bundle shapes while keeping any preceding folder-sort check intact.
func TestMobileProjectSortOrderShapes(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "2.21 four-arg helper",
			body: `var za=(0,A.useMemo)(()=>{if(I.length===0)return Fgb(sa,A,G,va).map(wj);var ha=sa.filter(ka=>!I.includes(ka));return ha},[y,I,G])`,
			want: `if(G!=="custom"||I.length===0)return Fgb(sa,A,G,va).map(wj);`,
		},
		{
			name: "2.22 five-arg helper",
			body: `var za=(0,A.useMemo)(()=>{if(P.length===0)return qJb(Ba,F,L,R,X).map(uh);var ua=P.filter(ha=>Ba.includes(ha));return ua},[a,P,L])`,
			want: `if(L!=="custom"||P.length===0)return qJb(Ba,F,L,R,X).map(uh);`,
		},
		{
			name: "2.23 with folder sort branch",
			body: `var da=(0,A.useMemo)(()=>{if(P==="last_user_prompt")return kZ(ha,D,"last_user_prompt",U).map(th);if(N.length===0)return kZ(ha,D,J,U,ea).map(th);var na=new Set(N);return na},[P,ha,N,J])`,
			want: `if(P==="last_user_prompt")return kZ(ha,D,"last_user_prompt",U).map(th);if(J!=="custom"||N.length===0)return kZ(ha,D,J,U,ea).map(th);`,
		},
	}

	for _, tc := range cases {
		got := applyOnly(t, "mobile-project-sort-order", tc.body, Options{MobileUX: true})
		if !strings.Contains(got, tc.want) {
			t.Errorf("%s: want %q in\n%s", tc.name, tc.want, got)
		}
	}
}

func TestMobileSettingsProjectsAndDeepLinks(t *testing.T) {
	gotExport := applyOnly(t, "mobile-project-settings-export", regexpFixtures["mobile-project-settings-export"], Options{MobileUX: true})
	if !strings.Contains(gotExport, `window.__agyProjectSettings=RNb;function RNb(){`) {
		t.Errorf("export patch output wrong:\n%s", gotExport)
	}

	chainedBody := `function RNb(){var a=Hm(wX),b=Hm(xX),c=Xm(),e=$t(),{logEvent:f}=aA(),[g,h]=V3("main"),k=42,{foo:l}={foo:7};return g+":"+k+":"+l}`
	gotChained := applyOnly(t, "mobile-project-settings-export", chainedBody, Options{MobileUX: true})
	if _, err := exec.LookPath("node"); err == nil {
		script := `"use strict";
globalThis.window = {};
var wX=1,xX=2,Hm=x=>x,Xm=()=>3,$t=()=>4,aA=()=>({logEvent:()=>{}});
var curTab = "subpage";
var V3 = () => [curTab, next => { curTab = next; }];
` + gotChained + `
if (typeof window.__agyProjectSettings !== "function") throw new Error("not exported");
if (window.__agyProjectSettings() !== "subpage:42:7") throw new Error("chained var broken");
if (window.__agyProjectSettingsBack !== null) throw new Error("should not retain closure when host inactive");
window.__agyProjectSettingsHost = true;
window.__agyProjectSettings();
if (typeof window.__agyProjectSettingsBack !== "function") throw new Error("expected back handler when host active");
if (window.__agyProjectSettingsBack() !== true || curTab !== "main") throw new Error("back handler did not reset tab");
`
		if out, err := exec.Command("node", "-e", script).CombinedOutput(); err != nil {
			t.Fatalf("chained strict-mode execution failed: %v\n%s", err, out)
		}
	}

	gotSettings := applyOnly(t, "mobile-settings-projects", regexpFixtures["mobile-settings-projects"], Options{MobileUX: true})
	for _, want := range []string{
		`{text:"Projects"}`,
		`{text:"Not in Project"}`,
		`window.__agyProjectSettingsHost=!!m?.startsWith("project:")`,
		`settingsScreen/navigateToProjectScreen`,
		`else if(_scr&&_scr!=="General"){a(qX(_scr));k.push(_scr)}`,
		`m?.startsWith("project:")&&window.__agyProjectSettings?A.createElement(window.__agyProjectSettings,null):n?A.createElement(gMb,null):fNb(m)`,
	} {
		if !strings.Contains(gotSettings, want) {
			t.Errorf("want %q in\n%s", want, gotSettings)
		}
	}
}

func TestBootstrapLocalUserInfoRetryShapes(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "2.21 F5b",
			body: `async function F5b(a){var b=d,c=d;try{let e=c(await b(a.lsClient.getLocalUserInfo(q(Oea,{})))),f=e.username;return{homeDirUri:vg(e.homeDirUri),username:f}}finally{b()}};`,
			want: `async function F5b(a){var b=d,c=d;try{let e;for(let _i=0;_i<3;_i++)try{e=c(await b(a.lsClient.getLocalUserInfo(q(Oea,{}))));break}catch(_e){c();if(_i===2)return{homeDirUri:vg("file:///"),username:""};await new Promise(_r=>setTimeout(_r,250*(_i+1)))}let f=e.username;return{homeDirUri:vg(e.homeDirUri),username:f}}finally{b()}};`,
		},
		{
			name: "2.22 Qtc",
			body: `async function Qtc(a){var b=d,c=d;try{let e=c(await b(a.lsClient.getLocalUserInfo(r(Kga,{})))),f=e.username;return{homeDirUri:Qe(e.homeDirUri),username:f}}finally{b()}};`,
			want: `async function Qtc(a){var b=d,c=d;try{let e;for(let _i=0;_i<3;_i++)try{e=c(await b(a.lsClient.getLocalUserInfo(r(Kga,{}))));break}catch(_e){c();if(_i===2)return{homeDirUri:Qe("file:///"),username:""};await new Promise(_r=>setTimeout(_r,250*(_i+1)))}let f=e.username;return{homeDirUri:Qe(e.homeDirUri),username:f}}finally{b()}};`,
		},
		{
			name: "2.23 Fzc",
			body: `async function Fzc(a){var b=d,c=d;try{let e=c(await b(a.lsClient.getLocalUserInfo(p(Fga,{})))),f=e.username;return{homeDirUri:Oe(e.homeDirUri),username:f}}finally{b()}};`,
			want: `async function Fzc(a){var b=d,c=d;try{let e;for(let _i=0;_i<3;_i++)try{e=c(await b(a.lsClient.getLocalUserInfo(p(Fga,{}))));break}catch(_e){c();if(_i===2)return{homeDirUri:Oe("file:///"),username:""};await new Promise(_r=>setTimeout(_r,250*(_i+1)))}let f=e.username;return{homeDirUri:Oe(e.homeDirUri),username:f}}finally{b()}};`,
		},
		{
			name: "2.28 mTc",
			body: `async function mTc(a){var b=e,c=e;try{let d=c(await b(a.lsClient.getLocalUserInfo(Vb(Mfa,{})))),f=d.username;return{homeDirUri:Df(d.homeDirUri),username:f}}finally{b()}};`,
			want: `async function mTc(a){var b=e,c=e;try{let d;for(let _i=0;_i<3;_i++)try{d=c(await b(a.lsClient.getLocalUserInfo(Vb(Mfa,{}))));break}catch(_e){c();if(_i===2)return{homeDirUri:Df("file:///"),username:""};await new Promise(_r=>setTimeout(_r,250*(_i+1)))}let f=d.username;return{homeDirUri:Df(d.homeDirUri),username:f}}finally{b()}};`,
		},
	}

	for _, tc := range cases {
		got := applyOnly(t, "bootstrap-local-user-info-retry", tc.body, Options{})
		if got != tc.want {
			t.Errorf("%s:\ngot:  %s\nwant: %s", tc.name, got, tc.want)
		}
	}

	node, err := exec.LookPath("node")
	if err != nil {
		return
	}
	patched := applyOnly(t, "bootstrap-local-user-info-retry", cases[2].body, Options{})
	script := `
const d = (x) => x;
const p = (x, y) => ({});
const Fga = {};
const Oe = (u) => "URI(" + u + ")";
const origSetTimeout = global.setTimeout;
global.setTimeout = (fn) => origSetTimeout(fn, 0);
` + patched + `
(async () => {
  let calls = 0;
  // 1) Transient failure on first attempt, success on second attempt
  let res = await Fzc({
    lsClient: {
      getLocalUserInfo: async () => {
        calls++;
        if (calls === 1) throw new Error("socket closed");
        return { homeDirUri: "file:///home/ubuntu", username: "ubuntu" };
      }
    }
  });
  if (calls !== 2 || res.homeDirUri !== "URI(file:///home/ubuntu)" || res.username !== "ubuntu") {
    throw new Error("retry case failed: " + JSON.stringify({ calls, res }));
  }

  // 2) All 3 attempts fail -> fallback returned without throwing
  calls = 0;
  res = await Fzc({
    lsClient: {
      getLocalUserInfo: async () => {
        calls++;
        throw new Error("still closed");
      }
    }
  });
  if (calls !== 3 || res.homeDirUri !== "URI(file:///)" || res.username !== "") {
    throw new Error("fallback case failed: " + JSON.stringify({ calls, res }));
  }
})();
`
	if out, err := exec.Command(node, "-e", script).CombinedOutput(); err != nil {
		t.Fatalf("patched Fzc runtime test failed: %v\n%s", err, out)
	}
}

func TestAntigravity224PatchShapes(t *testing.T) {
	t.Run("mobile-new-convo-view", func(t *testing.T) {
		v223 := `var g1b=()=>{var a=e1b(),b=f1b();return(0,A.useCallback)((c,e)=>{a(e.map(f=>({trigger:f,ran:!1})));b(c,{section:e})},[a,b])};var i1b=()=>{var a=h1b(),{q:b}=oR({strict:!1});r4("MOBILE_HOME_VIEW");return A.createElement("div",{className:"w-full h-full flex flex-col min-h-0 animate-fade-in"},A.createElement("div",{className:"flex-1 min-h-0 overflow-y-auto flex flex-col gap-6 pt-3"},A.createElement(g1b,{surface:"background"})),A.createElement("div",null))}`
		v224 := `var j8b=()=>{var a=g8b(),b=h8b();return(0,A.useCallback)((c,e)=>{a(e.map(f=>({trigger:f,ran:!1})));b(c,{section:e})},[a,b])};var k8b=()=>{var a=j8b(),{q:b}=FS({strict:!1}),c=fk().get("conciergeAgent")?.enabled??!1;s4("MOBILE_HOME_VIEW");return A.createElement("div",{className:"w-full h-full flex flex-col min-h-0 animate-fade-in"},A.createElement("div",{className:"flex-1 min-h-0 overflow-y-auto flex flex-col gap-3 pt-3"},c&&A.createElement("div",{className:"shrink-0 px-2","data-testid":"mobile-home-concierge"},A.createElement(b7b,null)),A.createElement(i8b,{surface:"background"})),A.createElement("div",null))}`

		got223 := applyOnly(t, "mobile-new-convo-view", v223, Options{MobileUX: true})
		if !strings.Contains(got223, `{section:e,replace:!0}`) ||
			!strings.Contains(got223, `var _s=oR({strict:!1}),sec=_s?.section||_s?.project,isMobileNew=`) ||
			!strings.Contains(got223, `"data-testid":"mobile-new-convo-empty"`) ||
			!strings.Contains(got223, `):A.createElement("div",{className:"flex-1 min-h-0 overflow-y-auto flex flex-col gap-6 pt-3"},A.createElement(g1b,{surface:"background"})),`) {
			t.Errorf("2.23 shape output wrong:\n%s", got223)
		}

		got224 := applyOnly(t, "mobile-new-convo-view", v224, Options{MobileUX: true})
		if !strings.Contains(got224, `{section:e,replace:!0}`) ||
			!strings.Contains(got224, `var _s=FS({strict:!1}),sec=_s?.section||_s?.project,isMobileNew=`) ||
			!strings.Contains(got224, `"data-testid":"mobile-new-convo-empty"`) ||
			!strings.Contains(got224, `):A.createElement("div",{className:"flex-1 min-h-0 overflow-y-auto flex flex-col gap-3 pt-3"},c&&A.createElement("div",{className:"shrink-0 px-2","data-testid":"mobile-home-concierge"},A.createElement(b7b,null)),A.createElement(i8b,{surface:"background"})),`) {
			t.Errorf("2.24 shape output wrong:\n%s", got224)
		}
		if node, err := exec.LookPath("node"); err == nil {
			for _, snippet := range []string{got223, got224} {
				if out, err := exec.Command(node, "-e", "function test(){"+snippet+"}").CombinedOutput(); err != nil {
					t.Fatalf("invalid JS syntax in patched mobile-new-convo-view: %v\n%s", err, out)
				}
			}
		}
	})

	t.Run("mobile-project-kebab-menu", func(t *testing.T) {
		v223 := `var F=!1,H=(0,A.useContext)(z0b),J=rK()&&H!==null,K=!0;`
		v224 := `function D7b(a){var {isOpen:b,onOpenChange:c,ariaLabel:e,sortMode:f,onSortModeChange:g,size:h="icon"}=a;a=B7b(a);return xL()||a.length===0&&!g?null:A.createElement(TM,{open:b,onOpenChange:c})}`

		got223 := applyOnly(t, "mobile-project-kebab-menu", v223, Options{MobileUX: true})
		if want := `,H=(0,A.useContext)(z0b),J=!1,`; !strings.Contains(got223, want) {
			t.Errorf("2.23 shape: want %q in\n%s", want, got223)
		}

		got224 := applyOnly(t, "mobile-project-kebab-menu", v224, Options{MobileUX: true})
		if want := `a=B7b(a);return a.length===0&&!g?null:A.createElement(TM,`; !strings.Contains(got224, want) {
			t.Errorf("2.24 shape: want %q in\n%s", want, got224)
		}
		if node, err := exec.LookPath("node"); err == nil {
			for _, snippet := range []string{got223, got224} {
				if out, err := exec.Command(node, "-e", "function test(){"+snippet+"}").CombinedOutput(); err != nil {
					t.Fatalf("invalid JS syntax in patched mobile-project-kebab-menu: %v\n%s", err, out)
				}
			}
		}
	})

	t.Run("file-upload-large-file-streaming-fallback", func(t *testing.T) {
		v224 := `if(true){}else{var u=qNa(m.name,m.type);if(u)if(m.size>1048576)e?.("Text file size exceeds 1MB limit"),g(Mf.VALIDATION_CHECK_FAILED,` + "\n" + `Error("Text file size exceeds 1MB limit"));else try{}catch(err){}}`
		got224 := applyOnly(t, "file-upload-large-file-streaming-fallback", v224, Options{})
		if want := `if(u)if(m.size>1048576){if(window.__agyUpload){if(!window.__agyHandledFiles||!window.__agyHandledFiles.has(m))window.__agyUpload([m]);return;}}else try{`; !strings.Contains(got224, want) {
			t.Errorf("2.24 shape: want %q in\n%s", want, got224)
		}
		if node, err := exec.LookPath("node"); err == nil {
			wrapped := "function test(){" + got224 + "}"
			if out, err := exec.Command(node, "-e", wrapped).CombinedOutput(); err != nil {
				t.Fatalf("invalid JS syntax in patched file-upload-large-file-streaming-fallback: %v\n%s", err, out)
			}
		}
	})
}

func TestAntigravity226PatchShapes(t *testing.T) {
	checkSyntax := func(t *testing.T, name, code string) {
		t.Helper()
		node, err := exec.LookPath("node")
		if err != nil {
			return
		}
		if out, err := exec.Command(node, "-e", "function test(){"+code+"}").CombinedOutput(); err != nil {
			t.Fatalf("invalid JS syntax in %s: %v\n%s", name, err, out)
		}
	}

	t.Run("skip-onboarding", func(t *testing.T) {
		v226 := `function x(){c.hasOnboardingScreens&&e!==2&&(Hac(),LQ({to:"/onboarding",search:Meb,replace:!0,throw:!0}))}`
		got := applyOnly(t, "skip-onboarding", v226, Options{})
		if strings.Contains(got, `to:"/onboarding"`) {
			t.Errorf("the onboarding redirect survived:\n%s", got)
		}
		checkSyntax(t, "skip-onboarding", got)
	})

	t.Run("mobile-titlebar-delete-hook", func(t *testing.T) {
		v226 := "var r=PQb(a),t=JQb(a),{handleArchive:u,handleRestore:v,handlePin:w,handleUnpin:x,isArchiveSupported:y,handleShare:B,showShareModal:D,shareUrl:C,handleCloseShareModal:E,\nonShare:G}=tZ(a??\"\");"
		got := applyOnly(t, "mobile-titlebar-delete-hook", v226, Options{MobileUX: true})
		if !strings.Contains(got, `var r=PQb(a),t=JQb(a),{handleArchive:u,handleRestore:v,handlePin:w,handleUnpin:x,isArchiveSupported:y,handleDelete:agyDel,showDeleteModal:agyShowDel,isDeleteTargetRemote:agyDelRemote,setShowDeleteModal:agySetShowDel,showLoadingSpinner:agyDelSpin,handleCloseDeleteModal:agyCloseDel,handleShare:B,showShareModal:D,shareUrl:C,handleCloseShareModal:E,onShare:G}=tZ(a??"");`) {
			t.Errorf("2.26 shape output wrong:\n%s", got)
		}
		checkSyntax(t, "mobile-titlebar-delete-hook", got)
	})

	t.Run("mobile-settings-projects", func(t *testing.T) {
		v226 := `var X_b=()=>{var a=Nk(),b=gj(),c=b.get("settingsFeature")??Pk.settingsFeature;b=!!b.get("settings")?.hideShortcuts;var {sharedNavItems:e,globalScreens:f,workspaces:g,showWorkspacesSection:h}=S_b();c=[...e.filter(p=>p!=="Account"),...f,...(b?[]:["Shortcuts"]),...(c.hideProvideFeedback?[]:["Provide Feedback"])];var k=S2a(!0);b=k.path.length;var l=b===0,m=k.path[0]??k.exiting[0],n=m?.startsWith("workspace:");return A.createElement("div",{ref:k.setHost,className:"relative h-full w-full overflow-hidden"},` + "\n" + `A.createElement(SM,{offset:-b,active:l,depth:0,footer:e.includes("Account")?A.createElement("div",{className:"flex flex-col border-t border-border p-1"},A.createElement(UWb,{showChevron:!0,className:"mx-1 px-3 py-2.5",onClick:()=>{a(Vu("Account"));k.push("Account")}})):void 0},A.createElement(V_b,{text:"Settings"}),c.map(p=>A.createElement(U_b,{key:p,text:p,label:eT(p),onClick:()=>{a(Vu(p));k.push(p)}})),h&&A.createElement(A.Fragment,null,A.createElement(V_b,{text:"Workspaces"}),g.map(p=>A.createElement(U_b,` + "\n" + `{key:p.uri,text:p.name,onClick:()=>{var r=p.uri;a(Wu({workspaceUri:r}));k.push(` + "`workspace:${r}`" + `)}})))),m&&A.createElement(SM,{offset:1-b,active:b===1,depth:1,exiting:k.exiting.includes(m),onExited:()=>{k.onExited(m)},header:A.createElement(W_b,{onBack:k.pop})},A.createElement(VWb.Provider,{value:!0},n?A.createElement(VZb,null):T_b(m))))};function Y_b(){return["Settings"]};var e0b=A.memo(function(){var a=gj(),b=!!a.get("settings")?.hideProjects,c=!!a.get("settings")?.hideShortcuts,e=Ok(Yu),f=Ok(Zu),{projectManagementFeature:g}=(0,A.useContext)(Qk),h=a.get("settingsFeature")??Pk.settingsFeature,{sharedNavItems:k,globalScreens:l,workspaces:m,showWorkspacesSection:n}=S_b(),p=Ok(wm),r=zl(g?.projectsStateProvider);return null});`
		got := applyOnly(t, "mobile-settings-projects", v226, Options{MobileUX: true})
		for _, want := range []string{
			`var {projectManagementFeature:_pm}=(0,A.useContext)(Qk),_hp=!!gj().get("settings")?.hideProjects,_ps=zl(_pm?.projectsStateProvider)`,
			`{text:"Projects"}`,
			`{text:"Not in Project"}`,
			`else if(_scr&&_scr!=="General"){a(Vu(_scr));k.push(_scr)}`,
			`m?.startsWith("project:")&&window.__agyProjectSettings?A.createElement(window.__agyProjectSettings,null):n?A.createElement(VZb,null):T_b(m)`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("2.26 shape missing %q in:\n%s", want, got)
			}
		}
		checkSyntax(t, "mobile-settings-projects", got)
	})

	t.Run("composer-upload-menu-item", func(t *testing.T) {
		v226 := `var items=[{icon:Aa=>A.createElement(Z,{name:"attach_file",size:Aa.width?Number(Aa.width):14,className:Aa.className}),label:"Files",onClick:aa}];`
		got := applyOnly(t, "composer-upload-menu-item", v226, Options{})
		if !strings.Contains(got, `label:"Upload File",onClick:()=>window.__agyTriggerUpload&&window.__agyTriggerUpload()`) {
			t.Errorf("2.26 shape output wrong:\n%s", got)
		}
		checkSyntax(t, "composer-upload-menu-item", got)
	})

	t.Run("file-upload-input-reset", func(t *testing.T) {
		v226 := `var Z7a=({onFilesSelected:a})=>{var b=(0,A.useRef)(null),c=(0,A.useCallback)(e=>{e=e.target;if(e.files&&e.files.length>0){var f=e.files;if(typeof DataTransfer!=="undefined"&&typeof FileList!=="undefined"&&e.files instanceof FileList){f=new DataTransfer;for(let g of Array.from(e.files))f.items.add(g);f=f.files}a(f);e.value=""}},[a]);return{openFileDialog:(0,A.useCallback)(()=>{b.current?.click()},[]),fileInputRef:b,handleFileChange:c}};`
		got := applyOnly(t, "file-upload-input-reset", v226, Options{})
		if !strings.Contains(got, `if(b.current)b.current.value="";b.current?.click()`) {
			t.Errorf("2.26 shape output wrong:\n%s", got)
		}
		checkSyntax(t, "file-upload-input-reset", got)
	})

	t.Run("question-modal-write-in-focus", func(t *testing.T) {
		v226 := "var props={onClick:()=>{e||\n(m(!0),a.isMultiSelect||k())},onChange:D=>{l(D.target.value)}};"
		got := applyOnly(t, "question-modal-write-in-focus", v226, Options{})
		if !strings.Contains(got, `,onFocus:()=>{e||(m(!0),a.isMultiSelect||k())},onChange:`) {
			t.Errorf("2.26 shape output wrong:\n%s", got)
		}
		checkSyntax(t, "question-modal-write-in-focus", got)
	})

	t.Run("question-modal-prevent-radio-focus-steal", func(t *testing.T) {
		v226 := `e||J===void 0||a.isMultiSelect||!document.hasFocus()||vGb(K)&&K!==E.current||G.current.get(J)?.focus();`
		got := applyOnly(t, "question-modal-prevent-radio-focus-steal", v226, Options{})
		want := `e||J===void 0||a.isMultiSelect||!document.hasFocus()||vGb(K)&&K!==E.current||document.activeElement?.getAttribute?.("data-testid")==="ask-question-writein"||(window.matchMedia&&window.matchMedia("(pointer:coarse)").matches)||G.current.get(J)?.focus();`
		if got != want {
			t.Errorf("2.26 shape:\ngot:  %s\nwant: %s", got, want)
		}
		checkSyntax(t, "question-modal-prevent-radio-focus-steal", got)
	})
}

func TestAntigravity228PatchShapes(t *testing.T) {
	checkSyntax := func(t *testing.T, name, code string) {
		t.Helper()
		node, err := exec.LookPath("node")
		if err != nil {
			return
		}
		if out, err := exec.Command(node, "-e", "function test(){"+code+"}").CombinedOutput(); err != nil {
			t.Fatalf("invalid JS syntax in %s: %v\n%s", name, err, out)
		}
	}

	t.Run("mobile-back-clears-section", func(t *testing.T) {
		v228 := `var el=A.createElement(Y1,{iconName:"arrow_back",onClick:()=>c(),"aria-label":"Back to home",dataTestId:"mobile-back-to-home",size:"icon-touch"});`
		got := applyOnly(t, "mobile-back-clears-section", v228, Options{MobileUX: true})
		if !strings.Contains(got, `onClick:()=>c({clearSection:!0,clearProject:!0}),"aria-label":"Back to home",dataTestId:"mobile-back-to-home",size:"icon-touch"})`) {
			t.Errorf("2.28 shape output wrong:\n%s", got)
		}
		checkSyntax(t, "mobile-back-clears-section", got)
	})

	t.Run("mobile-project-kebab-menu", func(t *testing.T) {
		v228 := `function suc(a){var {isOpen:b,onOpenChange:c,ariaLabel:d,sortMode:f,onSortModeChange:g,size:h="icon"}=a;a=quc(a);return WN()||a.length===0&&!g?null:A.createElement(mP,{open:b,onOpenChange:c})}`
		got := applyOnly(t, "mobile-project-kebab-menu", v228, Options{MobileUX: true})
		if want := `a=quc(a);return a.length===0&&!g?null:A.createElement(mP,`; !strings.Contains(got, want) {
			t.Errorf("2.28 shape: want %q in\n%s", want, got)
		}
		checkSyntax(t, "mobile-project-kebab-menu", got)
	})

	t.Run("mobile-project-settings-export", func(t *testing.T) {
		v228 := `function Xmb(){var a=ml(Bv),b=ml(Cv),c=Kn(),d=Qv(),{logEvent:f}=CF(),[g,h]=bT("main");return null}`
		got := applyOnly(t, "mobile-project-settings-export", v228, Options{MobileUX: true})
		if !strings.Contains(got, `window.__agyProjectSettings=Xmb;function Xmb(){`) {
			t.Errorf("2.28 shape output wrong:\n%s", got)
		}
		checkSyntax(t, "mobile-project-settings-export", got)
	})

	t.Run("mobile-settings-projects", func(t *testing.T) {
		v228 := `var glb=()=>{var a=ll(),b=yl(),{sharedNavItems:c,globalScreens:d,workspaces:f,showWorkspacesSection:g}=blb();b=[...c.filter(q=>q!=="Account"),...d,...(b.hideProvideFeedback?[]:["Provide Feedback"])];var h=Sjb(!0),k=h.path.length,l=k===0,m=h.path[0]??h.exiting[0],n=m?.startsWith("workspace:");return A.createElement("div",{ref:h.setHost,className:"relative h-full w-full overflow-hidden"},A.createElement(YR,{offset:-k,active:l,depth:0,footer:c.includes("Account")?A.createElement("div",{className:"flex flex-col border-t border-border p-1"},` + "\n" + `A.createElement(idb,{showChevron:!0,className:"mx-1 px-3 py-2.5",onClick:()=>{a(vv("Account"));h.push("Account")}})):void 0},A.createElement(elb,{text:"Settings"}),b.map(q=>A.createElement(dlb,{key:q,text:q,label:NP(q),onClick:()=>{a(vv(q));h.push(q)}})),g&&A.createElement(A.Fragment,null,A.createElement(elb,{text:"Workspaces"}),f.map(q=>A.createElement(dlb,{key:q.uri,text:q.name,onClick:()=>{var r=q.uri;a(wv({workspaceUri:r}));h.push(` + "`workspace:${r}`" + `)}})))),m&&A.createElement(YR,{offset:1-k,active:k===` + "\n" + `1,depth:1,exiting:h.exiting.includes(m),onExited:()=>{h.onExited(m)},header:A.createElement(flb,{onBack:h.pop})},A.createElement(jdb.Provider,{value:!0},n?A.createElement(pjb,null):clb(m))))};function hlb(){return["Settings"]};var ylb=A.memo(function(){var a=Gj(),b=!!a.get("settings")?.hideProjects,c=ml(yv),d=ml(zv),f=El(),g=yl(),{sharedNavItems:h,globalScreens:k,workspaces:l,showWorkspacesSection:m}=blb(),n=ml(nm),q=ql(f.projectsStateProvider);return null});`
		got := applyOnly(t, "mobile-settings-projects", v228, Options{MobileUX: true})
		for _, want := range []string{
			`var _pm=El(),_hp=!!Gj().get("settings")?.hideProjects,_ps=ql(_pm?.projectsStateProvider)`,
			`{text:"Projects"}`,
			`{text:"Not in Project"}`,
			`else if(_scr&&_scr!=="General"){a(vv(_scr));h.push(_scr)}`,
			`m?.startsWith("project:")&&window.__agyProjectSettings?A.createElement(window.__agyProjectSettings,null):n?A.createElement(pjb,null):clb(m)`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("2.28 shape missing %q in:\n%s", want, got)
			}
		}
		checkSyntax(t, "mobile-settings-projects", got)
	})

	t.Run("settings-rules-editor", func(t *testing.T) {
		v228 := `var NR=({name:a,path:b,onCopyPath:c,description:d,badge:f,disabled:g=!1,adminDisabled:h=!1,disabledReason:k,toggleTooltip:l,isLast:m=!1,onDelete:n,deleteTitle:q="Delete",onToggle:r,toggleChecked:t,toggleDisabled:u=!1,expandableContent:v,actions:w})=>{var x=w||n||r,[y,z]=(0,A.useState)(!1),B=(0,A.useRef)(null);return A.createElement("div",null,d,f,v)};`
		got := applyOnly(t, "settings-rules-editor", v228, Options{})
		for _, want := range []string{
			`_rawP=String(b||"");if(/^file:\/\//i.test(_rawP)){_rawP=_rawP.slice(7);try{_rawP=decodeURIComponent(_rawP)}catch(_){}}var _p=_rawP.replace(/\\/g,"/")`,
			`_canEdit=Boolean(_p&&q!=="Delete plugin"&&q!=="Delete agent"&&(/^(\/|~|[a-zA-Z]:\/)/.test(_p))&&!/(?:^|\/)(?:\.git|\.agy-uploads)(?:\/|$)/i.test(_p)&&!/\/(?:\.gemini|\.agents?)\/(?:(?:config|antigravity)\/)?(?:builtin|plugins|agents)(?:\/|$)/i.test(_p)&&(/\.(?:md|mdc|markdown|rules)$/i.test(_p)||/(?:^|\/)\.(?:cursor|windsurf|cline)rules$/i.test(_p)||/(?:\/|\/[^/.]+)$/.test(_p)))`,
			`if(agySavedDesc!==null)d=agySavedDesc;`,
			`var agyDoEdit=_canEdit?async()=>{`,
			`var agyExp=v?_R.createElement(_R.Fragment,null,v,agyEditorNode):agyEditorNode;v=agyExp;`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("2.28 shape missing %q in:\n%s", want, got)
			}
		}
		checkSyntax(t, "settings-rules-editor", got)
	})

	t.Run("settings-customizations-show-edit", func(t *testing.T) {
		v223 := `var el=A.createElement("div",null,A.createElement(A.Fragment,null,A.createElement(ty,{id:G,delayShow:200},"Copy Path")),!y&&n&&A.createElement(A.Fragment,null,A.createElement(tA,{variant:"ghost",size:"icon-sm",onClick:n,"aria-label":q,className:"rounded opacity-20","data-tooltip-id":H},A.createElement(W,{name:"edit_note",className:"w-4 h-4"}))));`
		got223 := applyOnly(t, "settings-customizations-show-edit", v223, Options{})
		if want := `"Copy Path")),n&&A.createElement(A.Fragment,null,A.createElement(tA,{variant:"ghost",size:"icon-sm",onClick:n,"aria-label":q`; !strings.Contains(got223, want) {
			t.Errorf("2.23 shape: want %q in\n%s", want, got223)
		}
		checkSyntax(t, "settings-customizations-show-edit-223", got223)

		v228 := `var el=A.createElement("div",null,A.createElement(A.Fragment,null,A.createElement(iA,{id:E,delayShow:200},"Copy Path")),!w&&n&&A.createElement(A.Fragment,null,A.createElement(lA,{variant:"ghost",size:"icon-sm",onClick:n,"aria-label":q,className:"rounded opacity-20","data-tooltip-id":C},A.createElement(Z,{name:"delete",className:"w-4 h-4"}))));`
		got228 := applyOnly(t, "settings-customizations-show-edit", v228, Options{})
		for _, want := range []string{
			`"Copy Path")),typeof agyDoEdit==="function"&&agyDoEdit&&A.createElement(lA,{variant:"ghost",size:"icon-sm",onClick:agyDoEdit,"aria-label":"Edit"`,
			`A.createElement(Z,{name:"edit_note",className:"w-4 h-4"})),!w&&n&&A.createElement(A.Fragment,null,A.createElement(lA,{variant:"ghost",size:"icon-sm",onClick:n,"aria-label":q`,
		} {
			if !strings.Contains(got228, want) {
				t.Errorf("2.28 shape missing %q in:\n%s", want, got228)
			}
		}
		checkSyntax(t, "settings-customizations-show-edit-228", got228)
	})

	t.Run("settings-doc-row-editor", func(t *testing.T) {
		v228 := `function V2({title:a,displayPath:b,copyPath:c,description:d,content:f,modalChildren:g,badge:h,actions:k,actionsPaddingClass:l,disabled:m=!1,MarkdownRenderer:n}){var [q,r]=(0,A.useState)(!1),t=!!d||!!f||!!g,u=d||b;return A.createElement("div",null,f,g,k)}`
		got := applyOnly(t, "settings-doc-row-editor", v228, Options{})
		for _, want := range []string{
			`_R=A,_rawP=String(c??b??"");if(/^file:\/\//i.test(_rawP)){_rawP=_rawP.slice(7);try{_rawP=decodeURIComponent(_rawP)}catch(_){}}var _p=_rawP.replace(/\\/g,"/"),_canEdit=Boolean(_p&&!m&&!g&&!l&&(/^(\/|~|[a-zA-Z]:\/)/.test(_p))&&!/(?:^|\/)(?:\.git|\.agy-uploads)(?:\/|$)/i.test(_p)&&!/\/(?:\.gemini|\.agents?)\/(?:(?:config|antigravity)\/)?(?:builtin|plugins|agents)(?:\/|$)/i.test(_p)&&(/\.(?:md|mdc|markdown|rules)$/i.test(_p)||/(?:^|\/)\.(?:cursor|windsurf|cline)rules$/i.test(_p)||/(?:\/|\/[^/.]+)$/.test(_p)))`,
			`if(!q&&agyEdit){if(_tmr.current){clearTimeout(_tmr.current);_tmr.current=null;}agySetDone(!1);agySetErr("");agySetEdit(!1);}`,
			`if(agySaved!==null){f=n&&_hadFm?agySaved:_stripFm(agySaved);d=_parseDesc(agySaved);}`,
			`if(q&&agyEdit){agySetEdit(!1);return;}`,
			`agySetTxt(typeof json.content==="string"&&(json.content.length>0||agySaved!==null)?json.content:(agySaved??f??""));agySetEdit(!0);r(!0);`,
			`fetch("/__agy/api/rules/read?path="+encodeURIComponent(_p))`,
			`fetch("/__agy/api/rules/save"`,
			`k=k?_R.createElement(_R.Fragment,null,agyEditBtn,k):agyEditBtn`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("2.28 shape missing %q in:\n%s", want, got)
			}
		}
		checkSyntax(t, "settings-doc-row-editor", got)
	})

	t.Run("composer-upload-menu-item", func(t *testing.T) {
		v228 := `var items=[{icon:qa=>A.createElement(Z,{name:"attach_file",size:qa.width?Number(qa.width):14,className:qa.className}),label:"Files",onClick:ta}];`
		got := applyOnly(t, "composer-upload-menu-item", v228, Options{})
		for _, want := range []string{
			`label:"Upload File",onClick:()=>window.__agyTriggerUpload&&window.__agyTriggerUpload()`,
			`{name:"attach_file",size:qa.width?Number(qa.width):14,className:qa.className}),label:"Files",onClick:ta}`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("2.28 shape missing %q in:\n%s", want, got)
			}
		}
		checkSyntax(t, "composer-upload-menu-item-228", got)
	})

	t.Run("file-upload-large-file-streaming-fallback", func(t *testing.T) {
		v228 := `function test(){var icb=(a,b,c,d,f=5)=>{var g=Qv(),h=async m=>{let w=c?COa:[];if(b>=f)d?.("Maximum number of attachments reached");else if(DOa.includes(m.type.toLowerCase()))if(m.size>10485760)d?.("PDF file size exceeds 10MB limit"),g(yg.VALIDATION_CHECK_FAILED,Error("PDF file size exceeds 10MB limit"));else a();else{var r=MOa(m.name,m.type);if(r)if(m.size>10485760)d?.("Document file size exceeds 10MB limit"),` + "\n" + `g(yg.VALIDATION_CHECK_FAILED,Error("Document file size exceeds 10MB limit"));else a();else{var t=POa(m.name,m.type);if(t)if(m.size>20971520)d?.("Zip file size exceeds 20MB limit"),g(yg.VALIDATION_CHECK_FAILED,Error("Zip file size exceeds 20MB limit"));else a();else{var u=IOa(m.name,m.type);if(u)if(m.size>1048576)d?.("Text file size exceeds 1MB limit"),g(yg.VALIDATION_CHECK_FAILED,` + "\n" + `Error("Text file size exceeds 1MB limit"));else a();else if(w.includes(m.type.toLowerCase()))try{a()}catch(x){}else{var v=JOa(m.name,m.type);if(v)if(m.size>20971520)d?.("Audio file size exceeds 20MB limit"),g(yg.VALIDATION_CHECK_FAILED,Error("Audio file size exceeds 20MB limit"));else a();else if(m.size>20971520)d?.("File size exceeds 20MB limit"),g(yg.VALIDATION_CHECK_FAILED,Error("File size exceeds 20MB limit"));else a()}}}}},k=async m=>{if(m.length!==0){var r=f-b;a()}};return{k}}}`
		got := applyOnly(t, "file-upload-large-file-streaming-fallback", v228, Options{})
		if count := strings.Count(got, `window.__agyUpload([m])`); count != 8 {
			t.Errorf("expected all 8 streaming fallback branches (max-slot + video + 6 size limits) to stream via __agyUpload, got %d in:\n%s", count, got)
		}
		if want := `window.__agySyncMediaState&&window.__agySyncMediaState(b,f);`; !strings.Contains(got, want) {
			t.Errorf("expected media state sync %q in:\n%s", want, got)
		}
		if want := `m=window.__agyPartitionFiles?window.__agyPartitionFiles(m,f-b,b):Array.from(m).filter(_f=>(!window.__agyHandledFiles||!window.__agyHandledFiles.has(_f))&&(!window.__agyIsFileHandled||!window.__agyIsFileHandled(_f)));if(m.length!==0){var r=f-b;`; !strings.Contains(got, want) {
			t.Errorf("expected batch entry filter %q in:\n%s", want, got)
		}
		checkSyntax(t, "file-upload-large-file-streaming-fallback-228", got)
	})

	t.Run("file-upload-accept-all", func(t *testing.T) {
		v228 := `var el=A.createElement(Msb,{ref:za,onChange:sa,multiple:!0});`
		got := applyOnly(t, "file-upload-accept-all", v228, Options{})
		if want := `{ref:za,onChange:sa,accept:"*/*",multiple:!0}`; !strings.Contains(got, want) {
			t.Errorf("2.28 shape: want %q in\n%s", want, got)
		}
		checkSyntax(t, "file-upload-accept-all", got)
	})

	t.Run("settings-restore-customizations-tab", func(t *testing.T) {
		v226 := `var g,k=h;g=l=>{if(!b)return l;l=new Map(l);l.delete("Customizations");return l};if(!c.size)return g(h);`
		got226 := applyOnly(t, "settings-restore-customizations-tab", v226, Options{})
		if want := `g=l=>l;if(!c.size)return g(h);`; !strings.Contains(got226, want) {
			t.Errorf("2.26 shape: want %q in\n%s", want, got226)
		}
		checkSyntax(t, "settings-restore-customizations-tab-226", got226)

		v228 := `var h=g,k=h;h=m=>{if(!c)return m;m=new Map(m);m.delete("Customizations");return m};if(!d.size)return h(k);`
		got228 := applyOnly(t, "settings-restore-customizations-tab", v228, Options{})
		if want := `h=m=>m;if(!d.size)return h(k);`; !strings.Contains(got228, want) {
			t.Errorf("2.28 shape: want %q in\n%s", want, got228)
		}
		checkSyntax(t, "settings-restore-customizations-tab-228", got228)
	})

	t.Run("mobile-new-conversation-button", func(t *testing.T) {
		v223 := `var cb=d==="project"?x?"New Conversation in Workspace":"New Conversation in Project":d==="environment"?"New Conversation in Workspace":void 0;let Ma=d==="environment"?[]:[],ib=void 0;var hEl=z.createElement(xRb,{item:Ha,sectionId:Oa,onAddClick:Wb=>{Wb.stopPropagation();d==="environment"&&ib?.projectId?` + "\n" + `ka(ib.projectId,ib.environmentId):ka(Oa)},newChatLabel:cb,surface:a});return z.createElement(SKa,{delay:300,timeout:200},z.createElement("div",{ref:Wa,className:"flex-1 min-h-0 h-full w-full relative"},z.createElement(aHb,{items:qb,variant:"sidebar",surface:a,subtitleContext:J,onToggleCollapseSection:ra,onToggleSectionHeader:Q,onTogglePagination:wa,customHeaderRenderer:fa,getItemProps:Da})))`
		got223 := applyOnly(t, "mobile-new-conversation-button", v223, Options{MobileUX: true})
		if !strings.Contains(got223, `id:"header-__agy_new__",label:"New Conversation"`) || !strings.Contains(got223, `ka("outside-of-project")`) {
			t.Errorf("2.23 shape output wrong:\n%s", got223)
		}
		checkSyntax(t, "mobile-new-conversation-button-223", got223)

		v228 := `var Lb=f==="project"||f==="repo";if(Lb||f==="status"||f==="location"){let Qb,kb;Lb&&(Qb=G?"New Conversation in Workspace":"New Conversation in Project",kb=Pc=>{Pc.stopPropagation();` + "\n" + `Ma(Lc)});var row=A.createElement(Muc,{onAddClick:kb,newChatLabel:Qb,surface:a})}return A.createElement(bB,{delay:300,timeout:200},A.createElement("div",{ref:Ac.sidebarBoundsRef,className:"flex-1 min-h-0 h-full w-full relative"},Za?A.createElement(Ztc,null):A.createElement(Bfc,{items:Ac.displayedFlatItems,variant:"sidebar",surface:a,subtitleContext:W,onToggleCollapseSection:Fa,onToggleSectionHeader:X,onTogglePagination:eb,customHeaderRenderer:nf,getItemProps:Ge})))`
		got228 := applyOnly(t, "mobile-new-conversation-button", v228, Options{MobileUX: true})
		if !strings.Contains(got228, `id:"header-__agy_new__",label:"New Conversation"`) || !strings.Contains(got228, `Ma("outside-of-project")`) {
			t.Errorf("2.28 shape output wrong:\n%s", got228)
		}
		checkSyntax(t, "mobile-new-conversation-button-228", got228)

		if node, err := exec.LookPath("node"); err == nil {
			harness := `
const assert = require("assert");
global.window = {
  innerWidth: 390,
  matchMedia: () => ({ matches: true })
};
let focusedCount = 0;
let focusInCount = 0;
let simulateNativeFocusIn = true;
const editorListeners = [];
const fakeEditor = {
  getAttribute(k) { return k === "data-lexical-editor" ? "true" : null; },
  addEventListener(type, fn) { if (type === "focusin") editorListeners.push(fn); },
  removeEventListener(type, fn) {
    const idx = editorListeners.indexOf(fn);
    if (idx !== -1) editorListeners.splice(idx, 1);
  },
  focus() {
    focusedCount++;
    global.document.activeElement = fakeEditor;
    if (simulateNativeFocusIn) {
      this.dispatchEvent(new FocusEvent("focusin", { bubbles: true }));
    }
  },
  dispatchEvent(ev) {
    if (ev.type === "focusin") {
      focusInCount++;
      for (const fn of editorListeners.slice()) fn(ev);
    }
  }
};
global.FocusEvent = class FocusEvent {
  constructor(type, init) { this.type = type; this.bubbles = Boolean(init && init.bubbles); }
};
global.requestAnimationFrame = (fn) => { fn(); return 1; };
global.cancelAnimationFrame = () => {};
global.document = {
  activeElement: null,
  addEventListener() {},
  querySelector(sel) {
    if (sel.includes("agent-input-box")) return fakeEditor;
    if (sel.includes("mobile-new-convo-empty")) return startedSection ? {} : null;
    return null;
  }
};
const A = {
  createElement(tag, props, ...children) {
    return { tag, props, children };
  }
};
const bB = "TooltipProvider", Ztc = "Skeleton", Bfc = "VirtualList", Muc = "ProjectRow";
let startedSection = null;
const Ma = (sec) => { startedSection = sec; };
const nf = (h) => ({ tag: "origHeader", id: h.id });
const f = "project", G = false, Lc = "proj-1", Za = false, W = {}, Fa = () => {}, X = () => {}, eb = () => {}, Ge = () => {};

function renderWith(a, displayedFlatItems) {
  const Ac = { sidebarBoundsRef: null, displayedFlatItems };
  ` + got228 + `
}

// 1. Mobile surface ("background") with non-empty items: prepends header + spacer and memoizes via WeakMap
const rawItems = [{ type: "header", id: "header-p1", label: "Project 1" }];
const tree1 = renderWith("background", rawItems);
const tree2 = renderWith("background", rawItems);
const bfc1 = tree1.children[0].children[0];
const bfc2 = tree2.children[0].children[0];
assert.strictEqual(bfc1.props.items, bfc2.props.items, "WeakMap must return stable array reference for identical input array");
assert.strictEqual(bfc1.props.customHeaderRenderer, bfc2.props.customHeaderRenderer, "customHeaderRenderer wrapper must be cached on nf");
assert.strictEqual(bfc1.props.items.length, 3, "expected header + spacer + 1 item");
assert.strictEqual(bfc1.props.items[0].id, "header-__agy_new__");
assert.strictEqual(bfc1.props.items[1].type, "spacer");

// 2. Mobile surface ("background") with empty items: still renders the New Conversation header
const emptyTree = renderWith("background", []);
const emptyBfc = emptyTree.children[0].children[0];
assert.strictEqual(emptyBfc.props.items.length, 1);
assert.strictEqual(emptyBfc.props.items[0].id, "header-__agy_new__");

// 3. Desktop surface ("sidebar"): leaves items and customHeaderRenderer untouched
const desktopTree = renderWith("sidebar", rawItems);
const desktopBfc = desktopTree.children[0].children[0];
assert.strictEqual(desktopBfc.props.items, rawItems, "desktop sidebar must receive original items untouched");
assert.strictEqual(desktopBfc.props.customHeaderRenderer, nf, "desktop sidebar must receive original customHeaderRenderer untouched");

// 4. customHeaderRenderer renders button for header-__agy_new__ and delegates others to nf
const btnEl = bfc1.props.customHeaderRenderer({ id: "header-__agy_new__" });
assert.strictEqual(btnEl.props["data-testid"], "new-conversation-button");
const otherEl = bfc1.props.customHeaderRenderer({ id: "header-p1" });
assert.strictEqual(otherEl.tag, "origHeader");

// 5. Clicking New Conversation button when native focus() fires focusin: must NOT fire duplicate synthetic focusin
btnEl.props.onClick();
assert.strictEqual(startedSection, "outside-of-project");
assert.strictEqual(focusedCount, 1, "already-focused composer must not be re-focused on subsequent ticks");
assert.strictEqual(focusInCount, 1, "native focusin must not be duplicated by synthetic FocusEvent");

// 6. When native focus() does not fire focusin, synthetic FocusEvent fires once as fallback
global.document.activeElement = null;
focusedCount = 0;
focusInCount = 0;
simulateNativeFocusIn = false;
btnEl.props.onClick();
assert.strictEqual(focusedCount, 1);
assert.strictEqual(focusInCount, 1, "synthetic FocusEvent must fire once when native focusin did not fire");

// 7. With the row above the list on the mobile home, the list leaves its items alone and registers what the row calls
window.__agyNewRowOnTop = true;
startedSection = null;
const topBfc = renderWith("background", rawItems).children[0].children[0];
assert.strictEqual(topBfc.props.items, rawItems, "the list must not add a second New Conversation row");
window.__agyStartNewConversation();
assert.strictEqual(startedSection, "outside-of-project");
window.__agyNewRowOnTop = undefined;
process.exit(0);
`
			if out, err := exec.Command(node, "-e", harness).CombinedOutput(); err != nil {
				t.Fatalf("mobile-new-conversation-button runtime harness failed: %v\n%s", err, out)
			}
		}
	})
}

func TestAntigravity229PatchShapes(t *testing.T) {
	checkSyntax := func(t *testing.T, name, code string) {
		t.Helper()
		node, err := exec.LookPath("node")
		if err != nil {
			return
		}
		if out, err := exec.Command(node, "-e", "function test(){"+code+"}").CombinedOutput(); err != nil {
			t.Fatalf("invalid JS syntax in %s: %v\n%s", name, err, out)
		}
	}

	t.Run("skip-onboarding", func(t *testing.T) {
		v229 := `function x(){c.hasOnboardingScreens&&d!==2&&(Otc(),Jtc(),bF({to:"/onboarding",search:d4a,replace:!0,throw:!0}))}`
		got := applyOnly(t, "skip-onboarding", v229, Options{})
		if strings.Contains(got, `to:"/onboarding"`) {
			t.Errorf("the onboarding redirect survived:\n%s", got)
		}
		checkSyntax(t, "skip-onboarding-229", got)
	})

	t.Run("mobile-new-convo-view", func(t *testing.T) {
		v229 := "const sGc=()=>{var a=lG(),b=jX();return(0,A.useCallback)((c,d)=>{b(iX.map(f=>({trigger:f,ran:!1})));a(c,{project:d})},[a,b])};\nvar tGc=()=>{var a=sGc(),{q:b}=cG({strict:!1}),c=(0,A.useRef)(null),d=(0,A.useRef)(null),f=(0,A.useRef)(null),[g,h]=(0,A.useState)(0);(0,A.useEffect)(()=>{var k=()=>{var m=f.current?.offsetTop??0;h(n=>n!==m?m:n)};k();if(typeof ResizeObserver!==\"undefined\"&&d.current){var l=new ResizeObserver(k);l.observe(d.current);return()=>{l.disconnect()}}},[]);v5(\"MOBILE_HOME_VIEW\");return A.createElement(\"div\",{\"data-media-drop-scope\":\"\",className:\"w-full h-full flex flex-col min-h-0 animate-fade-in\"},A.createElement(\"div\",\n{ref:c,[\"data-sidebar-scroll-container\"]:\"true\",className:\"flex-1 min-h-0 overflow-y-auto flex flex-col gap-3 pt-3 pb-2 relative\"},A.createElement(\"div\",{ref:d,className:\"shrink-0 flex flex-col gap-3 empty:hidden\"},A.createElement(qGc,{showNewConversation:!1,className:\"px-2\",conciergeTestId:\"mobile-home-concierge\"}),A.createElement(rFc,{surface:\"background\"}),A.createElement(oGc,{surface:\"background\"})),A.createElement(\"div\",{ref:f,className:\"shrink-0\"},A.createElement(TRb,null,A.createElement(kGc,\n{surface:\"background\",scrollElementRef:c,scrollMargin:g})))),A.createElement(\"div\",null))}"
		got := applyOnly(t, "mobile-new-convo-view", v229, Options{MobileUX: true})
		for _, want := range []string{
			`a(c,{project:d,replace:!0})`,
			`var _s=cG({strict:!1}),sec=_s?.section||_s?.project,isMobileNew=`,
			`"data-testid":"mobile-new-convo-empty"`,
			`scrollElementRef:c,scrollMargin:g})))),A.createElement("div",null))}`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("2.29 shape missing %q in:\n%s", want, got)
			}
		}
		checkSyntax(t, "mobile-new-convo-view-229", got)
	})

	// Only the mobile titlebar asks the header hook to treat a selected project as away from home. Its other callers,
	// such as the home view and the new conversation route, keep the plain answer, or a project's new conversation
	// shows nothing on a wide screen.
	t.Run("mobile-back-clears-section-titlebar-only", func(t *testing.T) {
		v229 := `function hCc(){var a=hk(),b=pG(),c=kG(),{product:d}=iJ(),f=qW(),g=a.get("settingsFeature"),h=zE(),k=yE(),l=Pl(),m=OX(),n=OG(),p=bCc(),r=A.useCallback(()=>{n&&l(Vr({treeId:n,isOpen:!m}))},[l,n,m]),u=a.get("remoteControlInstanceSelector"),{runtimeEnvironment:t}=nk(),v=a.get("environmentFeature"),w=a.get("remoteControlReload");a=a.get("avatarSpacer")??!1;return A.createElement("div",{className:` + "`" + `flex items-center justify-between w-full pl-2 gap-2 border-b border-border ${a?"":"pr-4"}` + "`" + `,style:{height:"calc(48px + env(safe-area-inset-top))",
paddingTop:"env(safe-area-inset-top)"}},A.createElement("div",{className:"flex items-center min-w-0 flex-1 gap-1"},b?A.createElement(A.Fragment,null,d.isGoogleInternal?A.createElement("span",{className:"text-sm font-medium text-foreground px-1"},"Jetski"):A.createElement(qAa,{className:"!h-[18px] !w-[18px] shrink-0 mx-1"}),u?A.createElement("div",{className:"min-w-0 flex-1 max-w-[220px]"},A.createElement(u)):t.isInIframe&&v&&A.createElement(fCc,{environmentFeature:v})):A.createElement(A.Fragment,
null,A.createElement(YT,{iconName:"arrow_back",onClick:()=>{c()},"aria-label":"Back to home",dataTestId:"mobile-back-to-home",size:"icon-touch"})`
		got := applyOnly(t, "mobile-back-clears-section", v229, Options{MobileUX: true})
		for _, want := range []string{
			`function hCc(){var a=hk(),b=pG(!0),c=kG(),`,
			`onClick:()=>c({clearSection:!0,clearProject:!0}),"aria-label":"Back to home"`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("2.29 shape missing %q", want)
			}
		}
		if strings.Count(got, "(!0)") != 1 {
			t.Errorf("only the titlebar's hook call may change, got %d", strings.Count(got, "(!0)"))
		}

		older := `A.createElement(YT,{iconName:"arrow_back",onClick:()=>{c()},"aria-label":"Back to home",dataTestId:"mobile-back-to-home",size:"icon-touch"})`
		if got := applyOnly(t, "mobile-back-clears-section", older, Options{MobileUX: true}); !strings.Contains(got, `onClick:()=>c({clearSection:!0,clearProject:!0}),"aria-label"`) || strings.Contains(got, "(!0)") {
			t.Errorf("a back button with no titlebar function around it must still clear the section, and change nothing else:\n%s", got)
		}
	})

	t.Run("mobile-new-convo-header", func(t *testing.T) {
		v229 := `var xHc=()=>hG({select:a=>a.location.pathname==="/"});`
		got := applyOnly(t, "mobile-new-convo-header", v229, Options{MobileUX: true})
		if want := `xHc=(_agyTb)=>hG({select:a=>a.location.pathname==="/"&&(!_agyTb||(!a.location.search?.section&&!a.location.search?.project))})`; !strings.Contains(got, want) {
			t.Errorf("2.29 shape missing %q in:\n%s", want, got)
		}
		checkSyntax(t, "mobile-new-convo-header-229", got)
	})

	t.Run("mobile-back-clears-section", func(t *testing.T) {
		v229 := `var el=A.createElement(YT,{iconName:"arrow_back",onClick:()=>{c()},"aria-label":"Back to home",dataTestId:"mobile-back-to-home",size:"icon-touch"});`
		got := applyOnly(t, "mobile-back-clears-section", v229, Options{MobileUX: true})
		if want := `onClick:()=>c({clearSection:!0,clearProject:!0}),"aria-label":"Back to home"`; !strings.Contains(got, want) {
			t.Errorf("2.29 shape missing %q in:\n%s", want, got)
		}
		checkSyntax(t, "mobile-back-clears-section-229", got)
	})

	t.Run("mobile-new-conversation-button", func(t *testing.T) {
		v229 := `var Lb=h==="project"||h==="repo";if(Lb){let Be,se;Lb&&(Be=S?"New Conversation in Workspace":"New Conversation in Project",se=He=>{He.stopPropagation();Ba(Nc)});var row=A.createElement(hGc,{onAddClick:se,newChatLabel:Be,surface:a})}return A.createElement(Uz,{delay:300,timeout:200},A.createElement("div",{ref:nb.sidebarBoundsRef,className:dj("w-full relative",!b&&"flex-1 min-h-0 h-full")},Qa?A.createElement(vFc,null):A.createElement(Yoc,{items:nb.displayedFlatItems,variant:"sidebar",surface:a,scrollElementRef:b,scrollMargin:c,subtitleContext:aa,onToggleCollapseSection:Fa,onToggleSectionHeader:ha,onTogglePagination:gb,customHeaderRenderer:Dd,getItemProps:Ee})))`
		got := applyOnly(t, "mobile-new-conversation-button", v229, Options{MobileUX: true})
		for _, want := range []string{
			`id:"header-__agy_new__",label:"New Conversation"`,
			`,variant:"sidebar",surface:a,scrollElementRef:b,scrollMargin:c,subtitleContext:aa,`,
			`Ba("outside-of-project")`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("2.29 shape missing %q in:\n%s", want, got)
			}
		}
		checkSyntax(t, "mobile-new-conversation-button-229", got)
	})

	t.Run("mobile-settings-projects", func(t *testing.T) {
		v229 := "var lzb=()=>{var a=Pl(),b=hk().settings.isScreenVisible(\"Provide Feedback\"),{sharedNavItems:c,globalScreens:d,workspaces:f,showWorkspacesSection:g}=ezb();b=[...c.filter(p=>p!==\"Account\"),...d,...(b?[\"Provide Feedback\"]:[])];var h=eyb(!0),k=h.path.length,l=k===0,m=h.path[0]??h.exiting[0],n=m?.startsWith(\"workspace:\");return A.createElement(\"div\",{ref:h.setHost,className:\"relative h-full w-full overflow-hidden\"},A.createElement(KS,{offset:-k,active:l,depth:0,footer:c.includes(\"Account\")?A.createElement(\"div\",\n{className:\"flex flex-col border-t border-border p-1\"},A.createElement(Opb,{showChevron:!0,className:\"mx-1 px-3 py-2.5\",onClick:()=>{a(nw(\"Account\"));h.push(\"Account\")}})):void 0},A.createElement(jzb,{text:\"Settings\"}),b.map(p=>A.createElement(izb,{key:p,text:p,label:VP(p),onClick:()=>{a(nw(p));h.push(p)}})),g&&A.createElement(A.Fragment,null,A.createElement(jzb,{text:\"Workspaces\"}),f.map(p=>A.createElement(izb,{key:p.uri,text:p.name,onClick:()=>{var r=p.uri;a(SJa({workspaceUri:r}));h.push(`workspace:${r}`)}})))),\nm&&A.createElement(KS,{offset:1-k,active:k===1,depth:1,exiting:h.exiting.includes(m),onExited:()=>{h.onExited(m)},header:A.createElement(kzb,{onBack:h.pop})},A.createElement(Ppb.Provider,{value:!0},n?A.createElement(gxb,null):hzb(m))))};function mzb(){return[\"Settings\"]};var JBb=A.memo(function(){var a=hk(),b=!!a.get(\"settings\")?.hideProjects,c=Ql(pw),d=Ql(qw),f=gm(),{sharedNavItems:g,globalScreens:h,workspaces:k,showWorkspacesSection:l}=ezb(),m=Ql(an),n=Ul(f.projectsStateProvider);return null});"
		got := applyOnly(t, "mobile-settings-projects", v229, Options{MobileUX: true})
		for _, want := range []string{
			`var _pm=gm(),_hp=!!hk().get("settings")?.hideProjects,_ps=Ul(_pm?.projectsStateProvider)`,
			`{text:"Projects"}`,
			`{text:"Not in Project"}`,
			`else if(_scr&&_scr!=="General"){a(nw(_scr));h.push(_scr)}`,
			`m?.startsWith("project:")&&window.__agyProjectSettings?A.createElement(window.__agyProjectSettings,null):n?A.createElement(gxb,null):hzb(m)`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("2.29 shape missing %q in:\n%s", want, got)
			}
		}
		checkSyntax(t, "mobile-settings-projects-229", got)
	})

	t.Run("mobile-conversation-row-actions", func(t *testing.T) {
		const tail = `can-hover:opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100 group-has-[:focus-visible]:opacity-100 has-[:focus-visible]:opacity-100`
		v229 := "var el=A.createElement(\"div\",{className:dj(\"agy-row-actions absolute top-0 bottom-0 -right-1 pl-6 flex items-center justify-end gap-0.5 z-10\",\n!h&&\"[&>*]:pointer-events-auto\",v?\"hidden\":Ya?\"opacity-100\":\"" + tail + "\")});"
		got := applyOnly(t, "mobile-conversation-row-actions", v229, Options{MobileUX: true})
		if !strings.Contains(got, `!h&&"[&>*]:pointer-events-auto",(v||Ya||Boolean(window.innerWidth<=768`) || !strings.Contains(got, `?"opacity-100":"`+tail+`")`) {
			t.Errorf("2.29 shape output wrong:\n%s", got)
		}
		checkSyntax(t, "mobile-conversation-row-actions-229", got)
	})

	t.Run("mobile-titlebar-delete-hook", func(t *testing.T) {
		v229 := "var {handleArchive:w,handleRestore:x,handlePin:y,handleUnpin:z,isArchiveSupported:B,\nhandleShare:C,showShareModal:E,shareUrl:F,handleCloseShareModal:G,onShare:H}=r0(a??\"\");"
		got := applyOnly(t, "mobile-titlebar-delete-hook", v229, Options{MobileUX: true})
		if !strings.Contains(got, `isArchiveSupported:B,handleDelete:agyDel,showDeleteModal:agyShowDel,isDeleteTargetRemote:agyDelRemote,setShowDeleteModal:agySetShowDel,showLoadingSpinner:agyDelSpin,handleCloseDeleteModal:agyCloseDel,handleShare:C`) {
			t.Errorf("2.29 shape output wrong:\n%s", got)
		}
		checkSyntax(t, "mobile-titlebar-delete-hook-229", got)
	})

	t.Run("mobile-delete-modal-export", func(t *testing.T) {
		v229 := `var N9b=({isOpen:a,onClose:b,onDelete:c,showLoadingSpinner:d,finalFocus:f})=>null;`
		got := applyOnly(t, "mobile-delete-modal-export", v229, Options{MobileUX: true})
		if !strings.Contains(got, `var N9b=window.__agyDeleteModal=({isOpen:a,onClose:b,onDelete:c,showLoadingSpinner:d,finalFocus:f})=>null;`) {
			t.Errorf("2.29 shape output wrong:\n%s", got)
		}
		checkSyntax(t, "mobile-delete-modal-export-229", got)
	})

	t.Run("settings-doc-row-editor", func(t *testing.T) {
		v229 := `function I3({title:a,displayPath:b,copyPath:c,description:d,content:f,modalChildren:g,badge:h,actions:k,actionsPaddingClass:l,disabled:m=!1,MarkdownRenderer:n}){var [p,r]=(0,A.useState)(!1),u=!!d||!!f||!!g,t=d||b;return A.createElement("div",null,f,g,k,u,t)}`
		got := applyOnly(t, "settings-doc-row-editor", v229, Options{})
		for _, want := range []string{
			`_R=A,_rawP=String(c??b??"");`,
			`if(!p&&agyEdit){`,
			`if(p&&agyEdit){agySetEdit(!1);return;}`,
			`var u=!!d||!!f||!!g,t=d||b;`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("2.29 shape missing %q in:\n%s", want, got)
			}
		}
		checkSyntax(t, "settings-doc-row-editor-229", got)
	})

	t.Run("force-disable-telemetry", func(t *testing.T) {
		v229 := `function x(){return{telemetryEnabled:f&&!t,marketingEmailsEnabled:!1}}`
		got := applyOnly(t, "force-disable-telemetry", v229, Options{})
		if !strings.Contains(got, `return{telemetryEnabled:!1,marketingEmailsEnabled:!1}`) {
			t.Errorf("2.29 shape output wrong:\n%s", got)
		}
		checkSyntax(t, "force-disable-telemetry-229", got)
	})

	t.Run("file-drop-accept-all", func(t *testing.T) {
		v229 := `function UC(a,b=""){if(b.startsWith("image/")||b.startsWith("video/")||b.startsWith("audio/")||jSa(b,a)||mSa(b,a)||nA(b,a))return!0;a=a.slice(a.lastIndexOf(".")+1).toLowerCase();return zYa.has(a)}`
		got := applyOnly(t, "file-drop-accept-all", v229, Options{})
		if want := `function UC(a,b=""){return!0}`; got != want {
			t.Errorf("2.29 shape: got %q, want %q", got, want)
		}
		checkSyntax(t, "file-drop-accept-all-229", got)
	})

	t.Run("file-upload-custom-text-types", func(t *testing.T) {
		v229 := `function kSa(a,b){b=b.split(";")[0].trim().toLowerCase();if(eSa.includes(b))return b;a=a.slice(a.lastIndexOf(".")+1).toLowerCase();return hSa[a]}function mA(a,b=""){return kSa(b,a)!==void 0}function lSa(a,b){a=a.slice(a.lastIndexOf(".")+1).toLowerCase();if(a!=="webm")return!1;return!0}`
		got := applyOnly(t, "file-upload-custom-text-types", v229, Options{})
		for _, want := range []string{
			`if(b.startsWith("text/"))return"text/plain";`,
			`function mA(a,b=""){return kSa(b,a)!==void 0}function lSa(a,b){a=a.slice(a.lastIndexOf(".")+1).toLowerCase();if(a!=="webm")`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("2.29 shape missing %q in:\n%s", want, got)
			}
		}
		checkSyntax(t, "file-upload-custom-text-types-229", got)
	})

	t.Run("file-upload-large-file-streaming-fallback", func(t *testing.T) {
		v229 := `function test(){var bpb=(a,b,c,d,f=5)=>{var g=tB(),h=(0,A.useCallback)(async m=>{var n=e,p=e;try{let x=c?cSa:[];if(b>=f)d?.("Maximum number of attachments reached");else{var r=iSa(m.name,m.type);if(r)if(m.size>10485760)d?.("PDF file size exceeds 10MB limit"),g(Ng.VALIDATION_CHECK_FAILED,Error("PDF file size exceeds 10MB limit"));else a();else{var u=pSa(m.name,m.type);if(u)if(m.size>10485760)d?.("Document file size exceeds 10MB limit"),` + "\n" + `g(Ng.VALIDATION_CHECK_FAILED,Error("Document file size exceeds 10MB limit"));else a();else{var t=sSa(m.name,m.type);if(t)if(m.size>20971520)d?.("Zip file size exceeds 20MB limit"),g(Ng.VALIDATION_CHECK_FAILED,Error("Zip file size exceeds 20MB limit"));else a();else{var v=kSa(m.name,m.type);if(v)if(m.size>1048576)d?.("Text file size exceeds 1MB limit"),g(Ng.VALIDATION_CHECK_FAILED,Error("Text file size exceeds 1MB limit"));` + "\n" + `else a();else if(x.includes(m.type.toLowerCase()))try{a()}catch(y){}else{var w=lSa(m.name,m.type);if(w)if(m.size>20971520)d?.("Audio file size exceeds 20MB limit"),g(Ng.VALIDATION_CHECK_FAILED,Error("Audio file size exceeds 20MB limit"));else a();else if(m.size>20971520)d?.("File size exceeds 20MB limit"),g(Ng.VALIDATION_CHECK_FAILED,Error("File size exceeds 20MB limit"));else a()}}}}}}finally{n()}},[a,b,c,d,g,f]),k=(0,A.useCallback)(async m=>{var n=e,p=e;try{if(m.length!==0){d?.(null);var r=f-b;a()}}finally{n()}},[b,h,d,f]);return{k}}}`
		got := applyOnly(t, "file-upload-large-file-streaming-fallback", v229, Options{})
		if count := strings.Count(got, `window.__agyUpload([m])`); count != 8 {
			t.Errorf("expected all 8 streaming fallback branches (max-slot + video + 6 size limits) to stream via __agyUpload, got %d in:\n%s", count, got)
		}
		if want := `window.__agySyncMediaState&&window.__agySyncMediaState(b,f);`; !strings.Contains(got, want) {
			t.Errorf("expected media state sync %q in:\n%s", want, got)
		}
		if want := `if(b>=f||(window.__agyShouldStreamSingle&&window.__agyShouldStreamSingle(m,b,f)))`; !strings.Contains(got, want) {
			t.Errorf("expected single-file streaming guard %q in:\n%s", want, got)
		}
		if want := `m=window.__agyPartitionFiles?window.__agyPartitionFiles(m,f-b,b):Array.from(m).filter(_f=>(!window.__agyHandledFiles||!window.__agyHandledFiles.has(_f))&&(!window.__agyIsFileHandled||!window.__agyIsFileHandled(_f)));if(m.length!==0){d?.(null);var r=f-b;`; !strings.Contains(got, want) {
			t.Errorf("expected batch entry filter %q in:\n%s", want, got)
		}
		checkSyntax(t, "file-upload-large-file-streaming-fallback-229", got)
	})

	t.Run("question-modal-write-in-radio", func(t *testing.T) {
		v229 := "var props={value:\"__write_in__\",checked:d,onChange:()=>{var U=\n!d;U||(O.current=!1,G());m(U);U&&(a.isMultiSelect||k())}};"
		got := applyOnly(t, "question-modal-write-in-radio", v229, Options{})
		if want := `onChange:()=>{var U=(a.isMultiSelect?!d:!0);U||(O.current=!1,G());m(U);U&&(a.isMultiSelect||`; !strings.Contains(got, want) {
			t.Errorf("2.29 shape missing %q in:\n%s", want, got)
		}
		checkSyntax(t, "question-modal-write-in-radio-229", got)
	})
}

// The mobile home turns off the sidebar's New Conversation row, and with it the top of the list PC shows.
func TestMobileHomeNewConversationRow(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	nav := `function nav({showNewConversation:a=!0,className:b,conciergeTestId:c}){var z=deps.z,y=deps.y,G=deps.G,I=[],B=!1,x=()=>"/",t={},p=()=>{},J=!1,r=()=>{},d=true,C=null,M=0;return a||!z?.hideConversationHistory||y||G||I.length>0||B?A.createElement("div",{className:dj("flex flex-col gap-1.5",b),"data-testid":"sidebar-navigation-items"},a&&A.createElement(B5,{variant:"secondary",icon:A.createElement(lt,{name:"add"}),text:"New Conversation",href:x(t),"data-testid":"new-conversation-button",` + "\n" + `onActivate:()=>{p();J&&r()},selected:d,tooltipText:"New Conversation",tooltipKeybinding:C?.keybindings}),"rest"):null}`
	got := applyOnly(t, "mobile-home-new-conversation-row", nav, Options{MobileUX: true})
	if !strings.Contains(got, `_agyHome`) {
		t.Fatalf("the patch did not apply:\n%s", got)
	}
	if off := applyOnly(t, "mobile-home-new-conversation-row", nav, Options{MobileUX: false}); strings.Contains(off, `_agyHome`) {
		t.Fatal("the row is a mobile patch")
	}
	harness := `
const assert = require("assert");
global.window = {};
const A = { createElement(tag, props, ...children) { return { tag, props, children }; } };
const dj = (...c) => c.join(" "), B5 = "SideBarButton", lt = "Icon";
const deps = { z: { hideConversationHistory: true }, y: false, G: false };
` + got + `
const home = { showNewConversation: false, className: "px-2", conciergeTestId: "mobile-home-concierge" };

// The mobile home's row is one of the plain rows, first in the column, even with nothing else to show there.
const homeTree = nav(home);
const row = homeTree.children[0];
assert.strictEqual(row.props.variant, "ghost");
assert.strictEqual(row.props.href, undefined);
assert.strictEqual(row.props.selected, false);
assert.strictEqual(row.props["data-testid"], "new-conversation-button");
assert.strictEqual(window.__agyNewRowOnTop, true);

// It starts a conversation through what the list component registered.
let started = 0;
window.__agyStartNewConversation = () => { started++; };
row.props.onClick();
assert.strictEqual(started, 1);

// The PC sidebar keeps its own row.
window.__agyNewRowOnTop = undefined;
const desk = nav({}).children[0];
assert.strictEqual(desk.props.variant, "secondary");
assert.strictEqual(desk.props.href, "/");
assert.strictEqual(desk.props.selected, true);
assert.strictEqual(desk.props.onClick, undefined);
assert.strictEqual(window.__agyNewRowOnTop, undefined);

// Without the list's patch nothing is registered, and the row still goes to a new conversation.
let assigned = "";
window.location = { assign(url) { assigned = url; } };
delete window.__agyStartNewConversation;
nav(home).children[0].props.onClick();
assert.strictEqual(assigned, "/?project=outside-of-project");

// Another caller that turns the row off still gets none.
assert.strictEqual(nav({ showNewConversation: false, className: "x" }), null);
process.exit(0);
`
	if out, err := exec.Command(node, "-e", harness).CombinedOutput(); err != nil {
		t.Fatalf("runtime harness failed: %v\n%s", err, out)
	}
}
