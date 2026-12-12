package patches

import (
	"strings"
	"testing"
)

// The text each of these patches matches in Antigravity 2.40.0, as the bundle writes it.
const (
	v240Appearance   = ",F.createElement(lU,{screen:\"Appearance\"}),a?a():F.createElement(hxc,null),"
	v240ProjectRows  = "newChatLabel:Wh,\nonAddClick:Ng=>{Ng.stopPropagation();Ic(lc)},onClick:()=>{tp||yb(lc)},onPointerDown:!na&&nk.length>1?Ng=>{Ng.button===0&&Kr(lc,Ng)}:void 0,isHovered:dd(lc),surface:a,archiving:la,isOpen:bb===lc,onOpenChange:Ng=>{Za(Ng?lc:null)},isPinned:!0,onTogglePin:Sa?ic:void 0});var Fd=h===\"project\"||h===\"repo\",Gh=h===\"status\"&&!V;if(Fd||Gh||h===\"location\"){Fd=Fd&&kb.has(lc);let Ng,Eq;Fd&&(Ng=Wh,Eq=Yw=>{Yw.stopPropagation();Ic(lc)});dd={item:Hb,brandedProjectId:lc,projectId:Fd?lc:void 0,machine:Hb.machine,offline:Hb.offline,\nonAddClick:Eq,newChatLabel:Ng,onClick:()=>{jq||yb(lc)},onPointerDown:!na&&h===\"project\"&&Fd?Yw=>{Yw.button===0&&Gr(lc,Yw)}:void 0,isHovered:dd(lc),surface:a};return Fd?F.createElement($$d,{...dd,projectId:lc,archiving:la,isOpen:bb===lc,onOpenChange:Yw=>{Za(Yw?lc:null)},isPinned:qb.has(lc),onTogglePin:Sa?ic:void 0}):F.createElement(X$d,{...dd})}}},[h,V,yb,Gr,jq,In,El,Fa,gb,bb,Qa,Ic,la,kb,a,na,ta,ya,qk,Wh,Kf,ra,La,jm,Oe,Je,ph,yd,Le,xf,qb,Sa,nk,tp,Kr,ic,xb,uc,da,Oi,le,Vb,xj,hj,rh]),ce=rm(Hb=>Hb.newProject?.isOpen??\n!1),df=\"\";me.pendingProjectMove&&me.pendingProjectMove.targetProjectId!==\"outside-of-project\"&&(df='Move this conversation to \"'+(S.find(Hb=>Hb.project.id===me.pendingProjectMove?.targetProjectId)?.project.name||me.pendingProjectMove.targetProjectId)+'\"?');return F.createElement(c6c.Provider,{value:Sa&&aa===\"project\"},F.createElement(KKd.Provider,{value:$c},F.createElement(Rsb,{delay:300,timeout:200},F.createElement(\"div\",{ref:me.sidebarBoundsRef,className:lk(\"w-full relative\",b?\"shrink-0\":\"flex-1 min-h-0 h-full\")},\nPd?F.createElement(s8d,null):F.createElement(F9d.Provider,{value:a===\"sidebar\"&&V?Qa:null},F.createElement(eMd,{items:me.displayedFlatItems,surface:a,emptyMessage:Ee.hideWhenEmpty?\"\":void 0,scrollElementRef:b,scrollMargin:c,subtitleContext:va,onToggleCollapseSection:yb,onToggleSectionHeader:La,onTogglePagination:Oh,customHeaderRenderer:Qc"
	v240TitleActions = "{handleArchive:I,handleRestore:K,\nhandleMarkAsRead:J,handleMarkAsUnread:M,handlePin:N,handleUnpin:O,isArchiveSupported:Q,handleShare:P,showShareModal:R,shareUrl:S,handleCloseShareModal:T,onShare:W,handleRename:Z}=q0(a??\"\")"
	v240TitleMenu    = "b=bLd({cascadeId:a,paneId:b,includeRemoveFromSplit:!1});var ia=(0,F.useContext)(O1d);ia=a?[]:ia;var oa=c.length>0||b.length>0||da.length>0||D.length>0||G.length>0||ka||d;return ia.length>0||oa?F.createElement(F.Fragment,\nnull,"
	v240Autoscroll   = "var X=q.current;if(X){var Y=X.scrollTop,U=Math.max(0,X.scrollHeight-X.clientHeight),aa=U-Y<=a,ba=U<u.current&&Y>=U-1,ca=Y-v.current,da=nYb(X),ha=!1;if(ca<0&&t.current&&!ba&&!da){ha=X.clientWidth;var fa=ha!==x.current;x.current=ha;if(ha=fa||U<u.current)(fa=dN())&&fa.y?(ha=fa.target,ha=ha instanceof Node&&!lYb(X,ha)?fa.source===\"key\"&&ha.contains(X):!0):ha=!1,ha=!ha}fa=U-u.current;fa=da||ca>0&&\nfa>0&&ca<=fa+1||ca<0&&fa<0&&ca>=fa-1;var ea=t.current;y.current===null||ca===0||ba||fa||(y.current=null);ca<0&&!ba&&!ha&&!da?(t.current=!1,gN.delete(X)):ca>0&&aa&&!K.current&&"
	v240Paging       = "var $b=yb.startIndex,Ec=$b<Tc.startIndex;if(!Qb&&Bb(Kb,yb,Eb))kb(!Ec,!qb),(Ec||qb)&&Nb(g.timing.oppositeDirectionCooldownMs||g.timing.retryDelayMs);else{"
	v240UserStatus   = "catch(p){if(l(),console.warn(\"[UserStatusSync] Failed to fetch user status:\",p),!f()){var m=p instanceof ej&&p.code===7?Wab(p.rawMessage||p.message):void 0;(a=m)?n($ab(a)):(h===\"clearStatus\"&&n(qB(zc(H.UserStatusSchema))),g?.())}}}finally{k()}}\nfunction czc(){var a=(0,F.useContext)(nm)?.store,b=Ld()?.core.authService;return(0,F.useCallback)(()=>{a&&mm(a.getState())?.state===\"signedIn\"&&b?.signOutIfServerHasNoCredential?.()},[a,b])}\nfunction dzc(){var a=(0,F.useContext)(nm)?.store,b=(0,F.useContext)(Nz),c=pl(),d=c.get(\"models\")?.geminiModelsOnly===!0,f=c.get(\"settings\")?.onTelemetrySettingChanged,g=czc();return(0,F.useCallback)(async()=>{var h=e,k=e;try{if(b&&a){var l=mm(a.getState());k(await h(bzc({agentService:b,store:a,geminiModelsOnly:d,onTelemetrySettingChanged:f,isDisposed:()=>mm(a.getState())!==l,onStatusUnavailable:g,ifFetchFails:\"keepStatus\"})))}}finally{h()}},[a,b,d,f,g])}\nfunction ezc(){var a=qm(),b=pm(),c=(0,F.useContext)(Nz),d=rm(mm),f=Ld()?.core.authService,g=Zo(),h=pl(),k=h.get(\"models\")?.geminiModelsOnly===!0,l=h.get(\"settings\")?.onTelemetrySettingChanged,m=czc(),n=(0,F.useRef)(d?.context.authSuccessCount),p=(0,F.useRef)(!1);(0,F.useEffect)(()=>{if(c){var t=d?.state===\"signedIn\",v=p.current&&!t;p.current=t;if(d?.state===\"signedOut\"||v){if(n.current=d?.context.authSuccessCount,a(qB(zc(H.UserStatusSchema))),d?.state===\"signedOut\"||d?.state===\"validatingLogin\")return}else if(d?.state===\n\"validatingLogin\")return;t=d?.context.authSuccessCount;d?.state===\"signedIn\"&&t!==void 0&&n.current!==void 0&&t!==n.current&&(a(gD.util.resetApiState()),a(aC.util.resetApiState()),a(XC.util.resetApiState()));n.current=t;var u=!1,x=()=>u;bzc({agentService:c,store:b,geminiModelsOnly:k,onTelemetrySettingChanged:l,isDisposed:x,onStatusUnavailable:m,ifFetchFails:\"clearStatus\"});var y=setInterval(()=>{bzc({agentService:c,store:b,geminiModelsOnly:k,onTelemetrySettingChanged:l,isDisposed:x,onStatusUnavailable:m,\nifFetchFails:\"keepStatus\"})},6E5);return()=>{u=!0;clearInterval(y)}"
	v240SidecarNote  = "v?.contentWindow!=null&&t.source===v.contentWindow){var u=Efd(v);if(u&&t.origin===u){var x=Yfd(t.data);if(x){"
	v240NavTab       = "x=!f||v.sidePanel&&Es(v,u)?v.sidePanelV2.conversationPanes[u]?.activeTabId:void 0"
)

// Each patch applies to the text it matches in 2.40, with what it does in the text, and the result parses where it is
// whole enough to.
func TestAntigravity240PatchShapes(t *testing.T) {
	opts := Options{MobileUX: true, WorkspaceRoot: "/tmp/workspace"}
	for _, c := range []struct {
		id, src string
		want    []string
	}{
		// A default customizer is drawn when there is no function; the section goes after it.
		{"custom-plugins-settings-section", v240Appearance, []string{`a?a():F.createElement(hxc,null),window.__agyCustomPluginsSection?F.createElement(window.__agyCustomPluginsSection,{React:F}):null,`}},
		// The label is a name of its own; the start function is the pinned project row's.
		{"mobile-new-conversation-button", v240ProjectRows, []string{`window.__agyStartNewConversation=()=>{window.__agyFocusComposer&&window.__agyFocusComposer();Ic("outside-of-project")});return F.createElement(c6c.Provider`, `items:a==="background"&&!window.__agyNewRowOnTop?`, `customHeaderRenderer:(a==="background"?(Qc.__agyHdr||`}},
		// The read and unread handlers come between the restore and the pin, and are kept.
		{"mobile-titlebar-delete-hook", v240TitleActions, []string{"handleRestore:K,\nhandleMarkAsRead:J,handleMarkAsUnread:M,handlePin:N,handleUnpin:O,isArchiveSupported:Q,handleDelete:agyDel,", `handleRename:Z}=q0(a??"")`}},
		// The fragment's props are on the next line.
		{"mobile-titlebar-delete-modal", v240TitleMenu, []string{"F.createElement(F.Fragment,\nnull,window.__agyDeleteModal&&typeof agyShowDel"}},
		// A drop the bundle puts down to the layout is left to it; any other is checked as before.
		{"autoscroll-unpin-needs-input", v240Autoscroll, []string{`ca<0&&!ba&&!ha&&!da?(t.current&&!K.current&&window.__agyIsSpontaneousScroll?.(X)?X.scrollTo({top:X.scrollHeight,behavior:"instant"}):(t.current=!1,gN.delete(X))):ca>0&&aa&&!K.current&&`}},
		// A run while the page is hidden is not held.
		{"paging-trim-waits-for-still", v240Paging, []string{`else if(!Qb&&!(Ec||qb)&&yb.startIndex>Tc.startIndex&&window.__agyDeferTrim?.())Nb(250);else if(!Qb&&yb.startIndex<Tc.startIndex&&window.__agyDeferGrow?.())Nb(100);else{`}},
		// The sign-out branch no longer resets the caches.
		{"user-status-keep-on-error", v240UserStatus, []string{`return (a=m)?n($ab(a)):(g?.(),!1)}return!1}`, `var u=!1,x=()=>u;let _agyRetry,`, `ifFetchFails:"clearStatus"`}},
		// The message is read by a function of its own after the two checks.
		{"sidecar-artifact-comment-origin", v240SidecarNote, []string{`t.source===v.contentWindow){var u=t.origin==="null"&&!!window.__agySidecarMessageOK&&window.__agySidecarMessageOK(v.src,t.data)?"null":Efd(v);if(u&&t.origin===u){var x=Yfd(t.data);if(x){`}},
		// Only the new side panel is read.
		{"conversation-nav-tab-open-pane", v240NavTab, []string{`x=v.sidePanel&&Es(v,u)?v.sidePanelV2.conversationPanes[u]?.activeTabId:void 0`}},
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
	parse("custom-plugins-settings-section", v240Appearance, "var F,lU,a,hxc;[", "0];")
	parse("mobile-titlebar-delete-hook", v240TitleActions, "var a,q0,", ";")
	parse("autoscroll-unpin-needs-input", v240Autoscroll, "var q,t,u,v,x,y,a,K,M,G,O,R,S,gN,nYb,lYb,dN;", "!fa&&(t.current=!0)}")
	parse("paging-trim-waits-for-still", v240Paging, "var yb,Tc,Qb,Bb,Kb,Eb,kb,qb,Nb,g;", "}")
	parse("sidecar-artifact-comment-origin", v240SidecarNote, "var v,t,Efd,Yfd;if(", "}}}")
	parse("conversation-nav-tab-open-pane", v240NavTab, "var f,v,u,Es,", ";")
}

// The paging decision of 2.40 is run: the trim and the growth are held while the tracker asks, and a run while the
// page is hidden goes ahead as the bundle has it.
func TestAntigravity240PagingHidden(t *testing.T) {
	got, status := applyWithStatus(t, "paging-trim-waits-for-still", v240Paging, Options{MobileUX: true})
	if status != StatusApplied {
		t.Fatalf("%v", status)
	}
	runNode(t, `"use strict";
const assert = require("assert");
global.window = global;
function run({ next, now, hidden, skip, defer }) {
  const calls = [];
  window.__agyDeferTrim = () => defer;
  window.__agyDeferGrow = () => defer;
  const yb = { startIndex: next }, Tc = { startIndex: now }, Qb = hidden, qb = false, Kb = 0, Eb = 0;
  const Bb = () => skip, kb = () => calls.push("settle"), Nb = ms => calls.push(ms);
  const g = { timing: { oppositeDirectionCooldownMs: 5, retryDelayMs: 7 } };
  `+got+`calls.push("load")}
  return calls;
}
// Rows dropped above and rows added above wait while the tracker asks.
assert.deepStrictEqual(run({ next: 10, now: 0, hidden: false, skip: false, defer: true }), [250]);
assert.deepStrictEqual(run({ next: 0, now: 10, hidden: false, skip: false, defer: true }), [100]);
assert.deepStrictEqual(run({ next: 10, now: 0, hidden: false, skip: false, defer: false }), ["load"]);
// The bundle's own wait comes first.
assert.deepStrictEqual(run({ next: 0, now: 10, hidden: false, skip: true, defer: true }), ["settle", 5]);
// A hidden page neither skips nor waits.
assert.deepStrictEqual(run({ next: 10, now: 0, hidden: true, skip: true, defer: true }), ["load"]);
assert.deepStrictEqual(run({ next: 0, now: 10, hidden: true, skip: true, defer: true }), ["load"]);
`)
}

// The 2.40 forms are taken only where their names agree.
func TestAntigravity240Names(t *testing.T) {
	for _, c := range []struct{ id, src, from, to string }{
		// A customizer that tests one name and calls another.
		{"custom-plugins-settings-section", v240Appearance, `a?a():`, `a?b():`},
		// A message checked against another frame's origin.
		{"sidecar-artifact-comment-origin", v240SidecarNote, `var u=Efd(v);`, `var u=Efd(q);`},
		// A message read and then another name tested.
		{"sidecar-artifact-comment-origin", v240SidecarNote, `if(x){`, `if(y){`},
		// Rows added above worked out into one name and another tested.
		{"paging-trim-waits-for-still", v240Paging, `,Ec=$b<`, `,Wc=$b<`},
	} {
		other := strings.Replace(c.src, c.from, c.to, 1)
		if other == c.src {
			t.Fatalf("%s: nothing was changed", c.id)
		}
		if got, status := applyWithStatus(t, c.id, other, Options{MobileUX: true}); status == StatusApplied && got != other {
			t.Errorf("%s: a form whose names do not agree was taken", c.id)
		}
	}
}
