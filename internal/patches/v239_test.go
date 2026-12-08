package patches

import (
	"strings"
	"testing"
)

// The text each of these patches matches in Antigravity 2.39.0, as the bundle writes it.
const (
	v239HomeView    = "var P7d=()=>{var a=lO(),b=BZ();return(0,F.useCallback)((c,d)=>{b(AZ.map(f=>({trigger:f,ran:!1})));a(c,{project:d})},[a,b])},Q7d=()=>{var a=km(),b=lm(XHa),c=P7d(),d=hl(),{q:f}=Go({strict:!1}),g=(0,F.useRef)(null),[h,k]=(0,F.useState)(null),l=(0,F.useRef)(null),m=(0,F.useRef)(null),[n,p]=(0,F.useState)(0),q=(0,F.useCallback)(t=>{g.current=t;k(t)},[]),r=(0,F.useCallback)(t=>{a(VHa(t))},[a]);JEd({container:h,storedScrollPosition:b,saveScroll:r});(0,F.useEffect)(()=>{var t=()=>{var u=m.current?.offsetTop??\n0;p(x=>x!==u?u:x)};t();if(typeof ResizeObserver!==\"undefined\"&&l.current){var v=new ResizeObserver(t);v.observe(l.current,{box:\"border-box\"});return()=>{v.disconnect()}}},[]);M4(\"MOBILE_HOME_VIEW\");return F.createElement(\"div\",{\"data-media-drop-scope\":\"\",className:\"w-full h-full flex flex-col min-h-0 animate-fade-in\"},F.createElement(\"div\",{ref:q,[\"data-sidebar-scroll-container\"]:\"true\",className:`flex-1 min-h-0 overflow-y-auto flex flex-col relative ${d?\"pb-1\":\"pb-2\"}`},F.createElement(\"div\",{ref:l,\nclassName:`shrink-0 flex flex-col empty:hidden ${d?\"gap-0.5 pt-1 pb-1\":\"gap-2 pt-2 pb-3\"}`},F.createElement(N7d,{showNewConversation:!1,compact:!0,className:\"px-2\",conciergeTestId:\"mobile-home-concierge\",surface:\"background\"}),F.createElement(O4d,{surface:\"background\"}),F.createElement(K7d,{surface:\"background\"})),F.createElement(\"div\",{ref:m,className:\"shrink-0\"},F.createElement(qJd,null,F.createElement(B7d,{surface:\"background\",scrollElementRef:g,scrollMargin:n})))),"
	v239NavRows     = "{showNewConversation:a=!0,compact:b=!1,className:c,conciergeTestId:d,surface:f=\"sidebar\"}){var g=D_(),h=yK(),k=N4b(),l=oZd(),m=Q4b(),n=R4b(),{config:p,navigate:q,isOpen:r}=t6c(),t=nO(),v=qO(),u=e5b(),x=uTd(\"new_conversation_button\"),{toggleSidebar:y}=b_(),z=Dm(),A=vO({to:\"/\"}),B=vO({to:\"/customizations\"}),C=C_(),E=Xk(),D=sI(),G=D?.conciergeCos?.SidebarButton,H=(E.get(\"conciergeAgent\")?.enabled??!1)&&!!G;D=D?.chatskiConnect?.sidebarButton;var J=(E.get(\"jetskiSpaces\")?.enabled??!1)&&!!D,\nK=bL(\"openNewConversation\"),L=cL(\"openNewConversation\"),N=bL(\"openScheduledTasks\"),O=cL(\"openScheduledTasks\"),P=E.get(\"plugins\")??!1,R=E.get(\"sidebarItemsFeature\"),Q=(0,F.useMemo)(()=>(R?.items??[]).filter(ba=>!Zk(ba)),[R?.items]),S=a_(),T=E.get(\"extensibility\");E=om(T?.enabled)??!1;T=om(T?.cloudTriggers?.triggers)??[];T=OUd(T.filter(ba=>ba.optionId));var W=EJ(),Y=(ba,U)=>ba&&g&&!h&&f===\"sidebar\"?F.createElement(\"kbd\",{\"aria-hidden\":\"true\",className:Sj(\"agy-sidebar-shortcut-hint agy-shortcut-keycap font-sans ml-auto -mr-0.5 shrink-0 items-center justify-center\",\n\"hidden group-hover/sidebar-button:inline-flex group-focus-visible/sidebar-button:inline-flex\"),\"data-compact-glyphs\":ba.includes(\"+\")?void 0:\"true\",\"data-testid\":U},ba):void 0,V=a||l||E||P||Q.length>0||H||J,X=(0,F.useRef)(null);return V?F.createElement(\"div\",{ref:X,className:Sj(\"flex flex-col\",b?\"gap-0.5\":g?\"gap-1\":\"gap-1.5\",c),\"data-testid\":\"sidebar-navigation-items\"},a&&F.createElement(j5,{icon:F.createElement(ky,{name:\"add\"}),variant:g?\"outline\":\"secondary\",text:\"New Conversation\",badge:Y(L,\"new-conversation-shortcut\"),\nhref:C(A),\"data-testid\":\"new-conversation-button\",onActivate:()=>{x();S&&y()},selected:!g&&k,"
	v239RulesRow    = "var hyc=({name:a,path:b,onCopyPath:c,description:d,badge:f,disabled:g=!1,adminDisabled:h=!1,disabledReason:k,toggleTooltip:l,isLast:m=!1,onDelete:n,deleteTitle:p,onToggle:q,toggleChecked:r,toggleDisabled:t=!1,expandableContent:v,actions:u})=>{var x=\"Toggle \"+a;p=p??\"Delete\";var y=u||n||q,[z,A]=(0,F.useState)(!1),"
	v239AuthRetry   = "_authState.state===\"uninitialized\"){a.startupAuth.lastErrorCode=Qub(q);let r=$ub(q),t=k||!c||!c.hasToken||c.hasUncommittedCandidate||c.isGcpTos&&!c.projectId?void 0:c,v=!!t&&q instanceof Qi&&q.code===4;if(b>0&&r&&!v){l=!1;a.activeValidations--;\nlet u=4-b;f(await d(new Promise(x=>{setTimeout(x,1E3*2**u)})));return sH(a,g)?void 0:fvb(a,b-1)}"
	v239UserStatus  = "catch(q){if(l(),console.warn(\"[UserStatusSync] Failed to fetch user status:\",q),!f()){var n=q instanceof Qi&&q.code===7?uab(q.rawMessage||q.message):void 0;(a=n)?p(yab(a)):(h===\"clearStatus\"&&p(MB(Dc(I.UserStatusSchema))),g?.())}}}finally{k()}}\nfunction nuc(){var a=(0,F.useContext)(hm)?.store,b=Fd()?.core.authService;return(0,F.useCallback)(()=>{a&&fm(a.getState())?.state===\"signedIn\"&&b?.signOutIfServerHasNoCredential?.()},[a,b])}\nfunction ouc(){var a=(0,F.useContext)(hm)?.store,b=(0,F.useContext)(bA),c=Xk(),d=c.get(\"models\")?.geminiModelsOnly===!0,f=c.get(\"settings\")?.onTelemetrySettingChanged,g=nuc();return(0,F.useCallback)(async()=>{var h=e,k=e;try{if(b&&a){var l=fm(a.getState());k(await h(muc({agentService:b,store:a,geminiModelsOnly:d,onTelemetrySettingChanged:f,isDisposed:()=>fm(a.getState())!==l,onStatusUnavailable:g,ifFetchFails:\"keepStatus\"})))}}finally{h()}},[a,b,d,f,g])}\nfunction puc(){var a=km(),b=jm(),c=(0,F.useContext)(bA),d=lm(fm),f=Fd()?.core.authService,g=up(),h=Xk(),k=h.get(\"models\")?.geminiModelsOnly===!0,l=h.get(\"settings\")?.onTelemetrySettingChanged,m=nuc(),n=(0,F.useRef)(d?.context.authSuccessCount),p=(0,F.useRef)(!1);(0,F.useEffect)(()=>{if(c){var t=d?.state===\"signedIn\",v=p.current&&!t;p.current=t;if(d?.state===\"signedOut\"||v){if(n.current=d?.context.authSuccessCount,a(MB(Dc(I.UserStatusSchema))),kuc(a,b),d?.state===\"signedOut\"||d?.state===\"validatingLogin\")return}else if(d?.state===\n\"validatingLogin\")return;t=d?.context.authSuccessCount;d?.state===\"signedIn\"&&t!==void 0&&n.current!==void 0&&t!==n.current&&(a(aD.util.resetApiState()),a(WB.util.resetApiState()),a(RC.util.resetApiState()));n.current=t;var u=!1,x=()=>u;muc({agentService:c,store:b,geminiModelsOnly:k,onTelemetrySettingChanged:l,isDisposed:x,onStatusUnavailable:m,ifFetchFails:\"clearStatus\"});var y=setInterval(()=>{muc({agentService:c,store:b,geminiModelsOnly:k,onTelemetrySettingChanged:l,isDisposed:x,onStatusUnavailable:m,\nifFetchFails:\"keepStatus\"})},6E5);return()=>{u=!0;clearInterval(y)}"
	v239SidecarNote = "t?.contentWindow!=null&&r.source===t.contentWindow){var v=med(t);if(v&&r.origin===v){var u=r.data?.type;v=u===\"replace-artifact-comment\""
	v239BrowserPane = "browserAuxPane:{feature:!1,applyAll:[{runtimeGating:{host:[Gj.Web.Desktop,Gj.Web.Mobile],userCohort:[\"google\"]},feature:tnc},...(a.buildBindings?.liveBrowser?[{runtimeGating:{host:[Gj.Web.Desktop],userCohort:[\"google\"],customFlag:a.buildBindings.liveBrowser.mendelCustomFlag},feature:{engine:\"extension\",newTabLabel:\"New Browser\",paneTitle:\"Browser\",openLinkMenuItem:{id:\"open-in-preview\",\nlabel:\"Open in Side Panel\",testId:\"link-context-menu-open-in-preview\"},content:a.buildBindings.liveBrowser.content}},...(a.buildBindings.liveBrowser.unifiedMendelCustomFlag&&a.buildBindings.liveBrowser.unifiedContent?[{runtimeGating:{host:[Gj.Web.Desktop],userCohort:[\"google\"],customFlag:a.buildBindings.liveBrowser.unifiedMendelCustomFlag},feature:{engine:\"extension\",newTabLabel:\"New Browser\",paneTitle:\"Browser\",openLinkMenuItem:{id:\"open-in-preview\",label:\"Open in Side Panel\",testId:\"link-context-menu-open-in-preview\"},\ncontent:a.buildBindings.liveBrowser.unifiedContent}}]:[])]:[]),{runtimeGating:{host:[Gj.Electron],customFlag:\"enable-hub-builtin-browser\"},feature:C?vnc:!1}]},remoteConversationBrowserPane:{feature:!1,applyAll:[{runtimeGating:{host:[Gj.Web.Desktop],userCohort:[\"google\"],customFlag:\"enable-remote-conversation-preview\"},feature:unc"
	v239PanelBody   = "\"data-side-panel-body\":!0},Ya.map(bb=>F.createElement(\"div\",{key:bb.mountKey,hidden:!bb.isSelected,className:bb.isSelected?\"h-full w-full\":\"hidden h-full w-full\"},F.createElement(vae,{panelScope:a,tabId:bb.id,tab:bb.tab,isActive:bb.isSelected}))),!wa&&Ya.length===\n0&&F.createElement(Xae,{panelScope:a,isPaneOpen:ha})"
)

// 2.39 joined declarations with commas, wrapped rows, and kept side panel tabs mounted. Each patch applies to the
// text it matches in 2.39, with what it does in the text, and the result parses where it is whole enough to.
func TestAntigravity239PatchShapes(t *testing.T) {
	opts := Options{MobileUX: true, WorkspaceRoot: "/tmp/workspace"}
	for _, c := range []struct {
		id, src string
		want    []string
	}{
		// The two components are declared in one var list.
		{"mobile-new-convo-view", v239HomeView, []string{`a(c,{project:d,replace:!0})},[a,b])},Q7d=()=>{`, `var _s=Go({strict:!1}),sec=_s?.section||_s?.project,isMobileNew=`, `isMobileNew?F.createElement("div",{"data-testid":"mobile-new-convo-empty"`}},
		// The rows' condition is declared in the middle of a var list, so the flag joins that list.
		{"mobile-home-new-conversation-row", v239NavRows, []string{`void 0,_agyHome=d==="mobile-home-concierge",_agyHomeTop=_agyHome&&(window.__agyNewRowOnTop=!0),V=a||_agyHome||l||E||`, `"data-testid":"sidebar-navigation-items"},(a||_agyHome)&&F.createElement(j5,{icon:`, `selected:!_agyHome&&(!g&&k),`}},
		// The delete title gets its default in the body, after a toggle label.
		{"settings-rules-editor", v239RulesRow, []string{`deleteTitle:p,onToggle:q,`, `var _R=F,_rawP=String(b||"");`, `var x="Toggle "+a;p=p??"Delete";var y=u||n||q,[z,A]=(0,F.useState)(!1),`}},
		// The retry marks the check done first, and asks a function whether the sign-in was left behind.
		{"auth-startup-retry", v239AuthRetry, []string{`if(b>0&&r&&!v){l=!1;a.activeValidations--;`, `return sH(a,g)?void 0:fvb(a,b>1?b-1:Date.now()<(a.__agyAuthRetryUntil??=Date.now()+3E5)?1:0)}`}},
		// The sign-out branch also resets when a signed-in session ends, and waits while a sign-in is checked.
		{"user-status-keep-on-error", v239UserStatus, []string{`var u=!1,x=()=>u;`, `ifFetchFails:"clearStatus"`}},
		// The frame and the origin are checked in two ifs, and the origin is a name of its own.
		{"sidecar-artifact-comment-origin", v239SidecarNote, []string{`r.source===t.contentWindow){var v=r.origin==="null"&&!!window.__agySidecarMessageOK&&window.__agySidecarMessageOK(t.src,r.data)?"null":med(t);if(v&&r.origin===v){var u=r.data?.type;v=u==="replace-artifact-comment"`}},
		// A unified browser sits between the pane's gate and the remote conversation's.
		{"loopback-preview-feature-gate", v239BrowserPane, []string{`browserAuxPane:{feature:!1,applyAll:[{runtimeGating:{host:[Gj.Web.Desktop,Gj.Web.Mobile]},feature:unc}`}},
		// Kept tabs are drawn in hidden divs, and every tab is wrapped; only the selected one is told the panel is closed.
		{"side-panel-closed-file-viewer", v239PanelBody, []string{`(window.__agyPaneTab?F.createElement(window.__agyPaneTab,{R:F,treeId:a,tab:bb.tab,open:!bb.isSelected||ha,idle:F.createElement(Xae,{panelScope:a,isPaneOpen:!1})},F.createElement(vae,{panelScope:a,tabId:bb.id,tab:bb.tab,isActive:bb.isSelected})):F.createElement(vae,{panelScope:a,tabId:bb.id,tab:bb.tab,isActive:bb.isSelected}))`}},
	} {
		got, status := applyWithStatus(t, c.id, c.src, opts)
		if status != StatusApplied {
			t.Errorf("%s: %v", c.id, status)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: no %q in:\n%s", c.id, w, got)
			}
		}
	}
	parse := func(id, src, before, after string) {
		t.Helper()
		got, _ := applyWithStatus(t, id, src, opts)
		checkSyntax(t, id, before+got+after)
	}
	parse("mobile-home-new-conversation-row", v239NavRows, "function N7d(", "x:1})):null}")
	parse("settings-rules-editor", v239RulesRow, "", "_z=1};")
	parse("auth-startup-retry", v239AuthRetry, "async function f(a,b,c,d,f,g,k,l,q){if(a.", "}}")
	parse("sidecar-artifact-comment-origin", v239SidecarNote, "var t,r,med;if(", ";}}")
	parse("side-panel-closed-file-viewer", v239PanelBody, "var F,Ya,wa,a,vae,Xae,ha;F.createElement(\"div\",{", ");")
}

// The tabs of a closed panel are drawn by window.__agyPaneTab, which is told the panel is closed only for the selected
// one. Without the helper they are drawn as before.
func TestAntigravity239PanelBodyDraws(t *testing.T) {
	got, status := applyWithStatus(t, "side-panel-closed-file-viewer", v239PanelBody, Options{MobileUX: true})
	if status != StatusApplied {
		t.Fatalf("%v", status)
	}
	runNode(t, `"use strict";
const assert = require("assert");
global.window = global;
const F = { createElement: (type, props, ...children) => ({ type, props, children }) };
const vae = "vae", Xae = "Xae", a = { kind: "cascadeId", cascadeId: "A" };
const file = { id: "file__x.pdf", content: { type: "fileView" } }, term = { id: "terminal__1", content: { type: "terminal" } };
const Ya = [{ id: term.id, mountKey: "t", tab: term, isSelected: false }, { id: file.id, mountKey: "f", tab: file, isSelected: true }];
function body(ha, wa) { return F.createElement("div", {`+got+`); }
for (const helper of [undefined, function Helper() {}]) {
  window.__agyPaneTab = helper;
  const [kept, selected] = body(false, file).children[0];
  if (!helper) {
    assert.strictEqual(kept.children[0].type, vae);
    assert.strictEqual(selected.children[0].type, vae);
  } else {
    // A kept tab is drawn by the same component whether it is selected or not, and is open while it is not.
    assert.strictEqual(kept.children[0].type, helper);
    assert.strictEqual(kept.children[0].props.open, true);
    assert.strictEqual(kept.children[0].children[0].type, vae);
    // Selecting the kept tab keeps its component, so it is not drawn again, and tells it the panel is closed.
    Ya[0].isSelected = true; Ya[1].isSelected = false;
    const [keptNow, fileNow] = body(false, term).children[0];
    assert.strictEqual(keptNow.children[0].type, helper);
    assert.strictEqual(keptNow.children[0].props.open, false);
    assert.strictEqual(fileNow.children[0].props.open, true);
    Ya[0].isSelected = false; Ya[1].isSelected = true;
    const wrap = selected.children[0];
    assert.strictEqual(wrap.type, helper);
    assert.strictEqual(wrap.props.R, F);
    assert.strictEqual(wrap.props.treeId, a);
    assert.strictEqual(wrap.props.tab, file);
    assert.strictEqual(wrap.props.open, false);
    // The empty view, closed, stands in for a file held back, so the hook that follows the address stays.
    assert.deepStrictEqual(wrap.props.idle, { type: Xae, props: { panelScope: a, isPaneOpen: false }, children: [] });
    assert.strictEqual(wrap.children[0].type, vae);
  }
}
`)
}

// The flag joins the rows' var list only where the comma is in one. A comma in an expression statement is turned down,
// and the bundle is reported, rather than given a name it does not declare.
func TestAntigravity239RowsOnlyInVarList(t *testing.T) {
	other := strings.Replace(v239NavRows, `;var W=EJ(),Y=`, `;W=EJ(),Y=`, 1)
	if other == v239NavRows {
		t.Fatal("nothing was changed")
	}
	if _, status := applyWithStatus(t, "mobile-home-new-conversation-row", `conciergeTestId:"mobile-home-concierge"`+other, Options{MobileUX: true}); status != StatusMissing {
		t.Errorf("a comma outside a var list: %v, want missing", status)
	}
}

// The 2.39 forms are taken only where their names agree, and the panel's form takes a line break where its groups meet.
func TestAntigravity239Names(t *testing.T) {
	for _, c := range []struct{ id, src, from, to string }{
		// A message checked against another frame's origin.
		{"sidecar-artifact-comment-origin", v239SidecarNote, `var v=med(t);`, `var v=med(q);`},
		// A tab drawn with another tab's id.
		{"side-panel-closed-file-viewer", v239PanelBody, `tabId:bb.id,tab:bb.tab`, `tabId:cb.id,tab:bb.tab`},
	} {
		other := strings.Replace(c.src, c.from, c.to, 1)
		if other == c.src {
			t.Fatalf("%s: nothing was changed", c.id)
		}
		if got, status := applyWithStatus(t, c.id, other, Options{MobileUX: true}); status == StatusApplied && got != other {
			t.Errorf("%s: a form whose names do not agree was taken", c.id)
		}
	}
	for _, at := range []string{`"hidden h-full w-full"},`, `isActive:bb.isSelected})`} {
		src := strings.Replace(v239PanelBody, at, at+"\n", 1)
		if src == v239PanelBody {
			t.Fatalf("%q is not in the panel", at)
		}
		if _, status := applyWithStatus(t, "side-panel-closed-file-viewer", src, Options{MobileUX: true}); status != StatusApplied {
			t.Errorf("a line break after %q: %v", at, status)
		}
	}
}
