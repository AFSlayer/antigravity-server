package patches

import (
	"strings"
	"testing"
)

// The text each of these patches matches in Antigravity 2.43.0, as the bundle writes it. The liveness probe comes with
// the functions around it, and mobile-settings-projects' view with the desktop settings' hooks the patch borrows.
const (
	v243AgentInput   = "function Twe({initialQuery:a,initialCustomSubagent:b}){var c=Swe(),d=wk().get(\"inputComponent\"),{agentScriptsEnabled:f,selectedAgentScriptItem:g,setSelectedAgentScriptItem:h,globalScriptsDir:k,workspaceScriptsDir:l}=SZd(),{data:m,refetch:n,isLoading:p,error:q}=RZd(),r=(0,I.useMemo)(()=>m?.agentCustomizations??[],[m]),t=(0,I.useMemo)(()=>r.filter(u=>!u.agent?.disabled),[r]);kwe({isLoadingAgentScripts:p,agentScriptsError:q,selectedAgentScriptItem:g,enabledCustomizations:t,setSelectedAgentScriptItem:h});\ncwe({initialCustomSubagent:b,agentCustomizations:r,isLoadingAgentScripts:p,agentScriptsError:q,setSelectedAgentScriptItem:h});b=jwe({agentScriptsEnabled:f,isLoadingAgentScripts:p,agentScriptsError:q,hideAgentSelectorIfEmpty:d?.hideAgentSelectorIfEmpty,agentCustomizationsCount:r.length,selectedAgentScriptItem:g})?I.createElement(lwe,{agentScriptsEnabled:f,selectedAgentScriptItem:g,setSelectedAgentScriptItem:h,globalScriptsDir:k,workspaceScriptsDir:l,agentCustomizations:r,refreshAgentScripts:n,isLoadingAgentScripts:p,\nagentScriptsError:q}):void 0;return I.createElement(a2,{cascadeId:void 0},I.createElement(\"div\",{className:\"relative w-full\"},I.createElement(Q$d,{placement:\"floating\"}),I.createElement(vhe,{conversationId:void 0,isLoading:!1,dropdownPlacement:\"top-start\",openConversationOptimistically:c,agentSelector:b,showBottomToolbar:!0,toolbarPlacement:\"top\",renderToolbarLeading:u=>I.createElement(O8d,{menuSide:\"top\",afterProjectContent:u}),initialQuery:a})))}\nvar Uwe=({hasHomeWallpaper:a,isHomeWallpaperLoading:b})=>{var c=Ll(),d=(0,I.useRef)(null),{q:f,ws:g,customSubagent:h}=Kn({strict:!1}),"
	v243NewConvo     = "newChatLabel:CB,sharedNewChatTooltipId:ab,cloudNewChatLabel:az,sharedCloudNewChatTooltipId:Nb,onAddProject:Ab,onToggleCollapse:Tda,onDragPointerDown:Uda?wm:void 0,isHovered:le($c),surface:a,archiving:qa,isOpen:cb===$c,onMenuOpenChange:j0,isPinned:!0,onTogglePin:k0});var bf=\nn===\"project\"||n===\"repo\",Aj=n===\"status\"&&!Z;if(bf||Aj||n===\"location\")return bf=bf&&tb.has($c),Aj=!wa&&n===\"project\"&&bf?ki:void 0,bf?I.createElement(RAe,{rawId:$c,label:Qb.label,dataTitle:Qb.dataTitle,icon:Qb.icon,itemIconKind:Qb.iconKind,isCollapsed:!!Qb.isCollapsed,offline:Qb.offline,brandedProjectId:$c,projectId:$c,isArchived:sb.has($c),onAddProject:Ab,newChatLabel:CB,sharedNewChatTooltipId:ab,cloudNewChatLabel:az,sharedCloudNewChatTooltipId:Nb,onToggleCollapse:JK,onDragPointerDown:Aj,isHovered:le($c),\nsurface:a,archiving:qa,isOpen:cb===$c,onMenuOpenChange:j0,isPinned:Dc.has($c),onTogglePin:k0}):I.createElement(NAe,{rawId:$c,label:Qb.label,dataTitle:Qb.dataTitle,icon:Qb.icon,itemIconKind:Qb.iconKind,isCollapsed:!!Qb.isCollapsed,brandedProjectId:$c,machineId:Qb.machine?.id,machineLabel:Qb.machine?.label,offline:Qb.offline,headerOnly:Qb.headerOnly,onToggleCollapse:JK,isHovered:le($c),surface:a})}},[n,Z,Gc,JK,Tda,j0,ki,Qe,dk,Ha,fb,cb,bp,Ab,qa,tb,sb,a,wa,Ba,ra,OF,CB,ab,az,Nb,gl,ia,Ra,Jg,Bg,rR,PF,gs,\nDB,qR,Dc,k0,Uda,wm,Yw,yb,ha,Lk,te,je,i0,re,Bl]),UBa=Ml(Qb=>Qb.newProject?.isOpen??!1),uR=chrome.i18n.getMessage(\"5153588642556121086\"),qeb=chrome.i18n.getMessage(\"8212247023172437323\"),VBa=chrome.i18n.getMessage(\"1575206870108484647\"),l0=chrome.i18n.getMessage(\"6696423545645990543\"),reb=chrome.i18n.getMessage(\"5240854134503067769\"),seb=chrome.i18n.getMessage(\"9206493532912330151\"),teb=chrome.i18n.getMessage(\"6145191267751426496\"),WBa=chrome.i18n.getMessage(\"4830484711761084545\"),XBa=chrome.i18n.getMessage(\"2840096880645412418\"),\nYBa=chrome.i18n.getMessage(\"2488793514188841532\"),ueb=chrome.i18n.getMessage(\"8900506689910322939\"),Zw=chrome.i18n.getMessage(\"5308303056924941686\"),m0=chrome.i18n.getMessage(\"2477049633316667111\"),ZBa=chrome.i18n.getMessage(\"5804309399913032411\"),veb=chrome.i18n.getMessage(\"3489335770663621583\"),$Ba=\"\";if(ad.pendingProjectMove&&ad.pendingProjectMove.targetProjectId!==\"outside-of-project\"){let Qb=V.find($c=>$c.project.id===ad.pendingProjectMove?.targetProjectId)?.project.name||ad.pendingProjectMove.targetProjectId;\n$Ba=chrome.i18n.getMessage(\"106200946601940722\",[Qb])}return I.createElement(Bhd.Provider,{value:Pc&&aa===\"project\"},I.createElement(h6d.Provider,{value:Da},I.createElement(LBb,{delay:300,timeout:200},I.createElement(\"div\",{ref:ad.sidebarBoundsRef,className:sj(\"w-full relative\",b?\"shrink-0\":\"flex-1 min-h-0 h-full\")},se?I.createElement(rxe,null):I.createElement(Xye.Provider,{value:a===\"sidebar\"&&Z?bp:null},I.createElement(N7d,{items:ad.displayedFlatItems,surface:a,emptyMessage:rd.hideWhenEmpty?\"\":\nvoid 0,scrollElementRef:b,scrollMargin:c,subtitleContext:sa,onToggleCollapseSection:Gc,onToggleSectionHeader:Ra,onTogglePagination:fl,customHeaderRenderer:TBa"
	v243Sort         = "var uc=Ba===\"last_updated\"?\"lastUpdated\":Ba===\"last_user_prompt\"?\"lastPrompt\":ca.length===0?ua===\"last_user_prompt\"?\"lastPrompt\":ua===\"last_updated\"?\"lastUpdated\":void 0:Uc.length>1?\"lastPrompt\":void 0,Sc=Ml(Lb=>\nuc!==void 0&&uc!==qa?No(Lb,u,uc):h4),Cd=(0,I.useMemo)(()=>uc===void 0?h4:uc===qa?pc:Cze(Sc,gb,Nb),[uc,qa,pc,Sc,gb,Nb]),Jd=(0,I.useMemo)(()=>{if(Ba===\"last_updated\"||Ba===\"last_user_prompt\")return nze(bd,Cd,gb,Ba,Ab,ed).map(Zi);if(ca.length===0)return nze(bd,Cd,gb,ua,Ab,ed).map(Zi);"
	v243Settings     = "function lYc({isOpen:a=!0,announcementState:b=\"ready\"}={}){var c=bYc(),d=Ll(),f=wk(),g=f.settings.isScreenVisible(\"Provide Feedback\");f=f.get(\"settings\")?.navHeading;var {sharedNavItems:h,globalScreens:k,workspaces:l,showWorkspacesSection:m}=eYc(),n=h.filter(H=>H!==\"Account\"),p=bHc(k),q=[...n,...k,...(g?[\"Provide Feedback\"]:[])],r=SSb(!0),t=Ml($E),u=Ml(eF),[v,x]=(0,I.useState)(void 0);q=q.includes(t)||h.includes(t);u===void 0&&v!==void 0?x(void 0):u!==void 0&&u!==v&&q&&(x(u),r.path[0]!==t&&r.replace([t]));\nt=r.path.length;q=t===0;var y=r.path[0]??r.exiting[0],A=y?.startsWith(\"workspace:\"),{navigateToScreen:C}=tW(),z=()=>{u!==void 0&&d(ZE(void 0));r.pop()},B=chrome.i18n.getMessage(\"3979450167371298764\"),D=chrome.i18n.getMessage(\"8261739626463406868\"),E=A?y?.slice(10):void 0,F=E?l.find(H=>H.uri===E):void 0,G=q?\"root\":y;F=q?f??B:E!==void 0?F?.name??Tz(E):y?c(y):void 0;kEa({isOpen:a,activeKey:G,label:F,status:q||A||b!==\"pending\"?\"ready\":\"loading\",holdTransition:!q&&!A&&b===\"redirecting\",suppressOnInitialMount:!0,\nkind:q?\"panel\":\"settings\"});return I.createElement(\"div\",{ref:r.setHost,className:\"relative h-full w-full overflow-hidden\"},I.createElement(USb,{offset:-t,active:q,depth:0,footer:h.includes(\"Account\")?I.createElement(\"div\",{className:\"flex flex-col border-t border-border p-1\"},I.createElement(XGc,{showChevron:!0,className:\"mx-1 px-3 py-2.5\",onClick:()=>{C(\"Account\");r.push(\"Account\")}})):void 0},(f!==void 0||n.length>0)&&I.createElement(jYc,{text:f??B,breakWords:f!==void 0}),n.map(H=>I.createElement(iYc,\n{key:H,text:H,label:c(H),onClick:()=>{C(H);r.push(H)}})),p.map(H=>I.createElement(I.Fragment,{key:H.section},I.createElement(jYc,{text:cHc(H.section)}),H.screens.map(M=>I.createElement(iYc,{key:M,text:M,label:c(M),onClick:()=>{C(M);r.push(M)}})))),g&&I.createElement(iYc,{key:\"Provide Feedback\",text:\"Provide Feedback\",label:c(\"Provide Feedback\"),onClick:()=>{C(\"Provide Feedback\");r.push(\"Provide Feedback\")}}),m&&I.createElement(I.Fragment,null,I.createElement(jYc,{text:D}),l.map(H=>I.createElement(iYc,\n{key:H.uri,text:H.name,onClick:()=>{var M=H.uri;d(dtb({workspaceUri:M}));r.push(`workspace:${M}`)}})))),y&&I.createElement(USb,{offset:1-t,active:t===1,depth:1,exiting:r.exiting.includes(y),onExited:()=>{r.onExited(y)},header:I.createElement(kYc,{onBack:z})},I.createElement(YGc.Provider,{value:!0},A?I.createElement(HWc,null):hYc(y,a&&t===1))))};var a1c=I.memo(function(){var a=wk(),b=BE(),c=b||!!a.get(\"settings\")?.hideProjects,d=a.get(\"projectsCustomizations\")?.renameProjectsToWorkspaces??!1,f=a.get(\"settings\")?.navHeading,g=a.get(\"settingsSearch\")?.enabled??!1,h=bYc(),k=Ml($E),l=Ml(aF),m=Wn(),{sharedNavItems:n,globalScreens:p,workspaces:q,showWorkspacesSection:r}=eYc(),t=Ml(Uo),u=Pl(m.projectsStateProvider)"
	v243TitleHook    = "{handleArchive:P,showArchiveModal:Q,handleCloseArchiveModal:R,handleConfirmArchive:S,handleRestore:T,handleMarkAsRead:U,handleMarkAsUnread:V,\nhandlePin:X,handleUnpin:W,isArchiveSupported:Z,handleShare:Y,showShareModal:ba,shareUrl:ea,handleCloseShareModal:aa,onShare:ja,handleRename:fa}=Q_(a??\"\",{confirmRemoteArchive:!0})"
	v243Liveness     = "function Zbc(a,b){var c=a.ws;if(c&&!NP(a,c)){var d=Date.now()-(a.lastInboundAt.get(c)??0);!b&&d>=0&&d<2E3||a.probeSocket===c&&a.probeAwaitingPong||(OP(a),a.probeSocket=c,$bc(a,c))}}function NP(a,b){if(b.readyState===WebSocket.OPEN)return!1;acc(a,b,`socket not open (readyState ${b.readyState})`);return!0}\nfunction acc(a,b,c){var d=a.openedAt.get(b);c=[c,...(d===void 0?[]:[`open ${Math.round((Date.now()-d)/1E3)}s`]),...(typeof document!==\"undefined\"&&document.visibilityState===\"hidden\"?[\"hidden\"]:[]),...(typeof navigator!==\"undefined\"&&navigator.onLine===!1?[\"offline\"]:[])].join(\"; \");a.probeSocket===b&&OP(a);a.ws===b&&(a.ws=null,a.wakeListenersAttached&&(a.wakeListenersAttached=!1,typeof document!==\"undefined\"&&typeof document.removeEventListener===\"function\"&&document.removeEventListener(\"visibilitychange\",\na.onVisibilityChange),typeof window!==\"undefined\"&&typeof window.removeEventListener===\"function\"&&(window.removeEventListener(\"focus\",a.JSC$12941_onWindowFocus),window.removeEventListener(\"online\",a.onWindowOnline))));for(let [f,g]of[...a.pendingTimeoutCancels]){d=f;let h=g;h.socket===b&&(clearTimeout(h.timer),a.pendingTimeoutCancels.delete(d))}for(let [f,g]of[...a.JSC$12941_activeStreams])d=g,d.socket===b&&(a.JSC$12941_activeStreams.delete(f),d.onEnd(void 0,new vi(`WebSocket connection closed unexpectedly (${c})`,\n14)))}function OP(a){a.probeTimer!==void 0&&(clearTimeout(a.probeTimer),a.probeTimer=void 0);a.probeSocket=null;a.probeAwaitingPong=!1}\nfunction $bc(a,b){a.probeAwaitingPong=!0;try{b.send(JSON.stringify({streamId:ig(),type:\"ping\"}))}catch{acc(a,b,b.readyState!==WebSocket.OPEN?`socket not open (readyState ${b.readyState})`:\"ping send failed\");return}if(!NP(a,b)){var c=a.inboundFrameSeq;a.probeTimer=setTimeout(()=>{if(!NP(a,b))if(a.inboundFrameSeq!==c)bcc(a,b)?ccc(a,b):OP(a);else{var d=bcc(a,b);OP(a);b.close();acc(a,b,\"liveness probe timed out\");d&&a.options.recordError?.(bh.WEBSOCKET_LIVENESS_PROBE_FAILED,Error(\"no frames for 7000ms and ping unanswered; closing socket\"))}},\n5E3)}}function dcc(a,b){if(!a.hadOpened||a.options.dialTimeoutMs===void 0)return!1;if(b.primingError)return!0;if(b.primingType===\"opaque\")return!1;a=b.primingStatus??0;return a<200||a>=300}function ccc(a,b){a.probeAwaitingPong=!1;var c=a.inboundFrameSeq;a.probeTimer=setTimeout(()=>{NP(a,b)||(bcc(a,b)?a.inboundFrameSeq!==c?ccc(a,b):$bc(a,b):OP(a))},2E3)}function ecc(a,b){NP(a,b)||a.probeSocket===b||(OP(a),a.probeSocket=b,ccc(a,b))}\nfunction bcc(a,b){for(let c of a.JSC$12941_activeStreams.values())if(c.socket===b)return!0;return!1}"
	v243PluginSignIn = "function aJd(a){var b=wk(),{startPluginAuthSignIn:c}=fA(),d=YC(),f=Ll(),{openUrlInSystemBrowser:g}=rL(),h=!!b.get(\"pluginAuth\");b=b.get(\"preferredSignInMode\")??1;var k=h&&b===1;b=(0,I.useCallback)((m,n)=>{if(h)return $Id(n??a,m)},[a,h]);var l=(0,I.useCallback)(m=>{k&&c&&c({plugin:m.plugin,provider:m.provider,accountId:m.accountId,mode:1}).then(n=>{f(TC());g(n.authUrl)},n=>{d(bh.FETCH_ASYNC_DATA_FAILED,n instanceof Error?n:Error(String(n)))})},[k,f,d,c,g]);return{canSignIn:k,authViewFor:b,startSignIn:l}}"
	v243SidePanel    = "\"data-side-panel-body\":!0},I.createElement(EGe,{loadStatusStore:Kb,isSidePanelOpen:cb,announcedTab:Kc,titleOverride:Kc?ia.get(Kc.id):void 0,isRemoteConversation:wa,panelScope:a,scopeKey:Pb,\nisCreatingTerminal:ra,terminalLabel:xb,newTabLabel:Jb,sidePanelLabel:Cb}),kc.map(ub=>I.createElement(\"div\",{key:ub.mountKey,hidden:!ub.isSelected,className:ub.isSelected?\"h-full w-full\":\"hidden h-full w-full\"},I.createElement(gEa,{store:Kb,panelKey:ub.id},I.createElement(VFe,{panelScope:a,tabId:ub.id,tab:ub.tab,isActive:ub.isSelected,subscribeTabReselect:Y})))),!Ha&&kc.length===0&&I.createElement(AGe,{panelScope:a,isPaneOpen:cb})"
)

// What each patch writes in 2.43's text, and the output parses where it is whole enough to.
func TestAntigravity243PatchShapes(t *testing.T) {
	opts := Options{MobileUX: true, WorkspaceRoot: "/tmp/workspace"}
	for _, c := range []struct {
		id, src, before, after string
		want                   []string
	}{
		// The row has a label and a tooltip for a new conversation in the cloud before the start function.
		{"mobile-new-conversation-button", v243NewConvo, "", "", []string{
			`window.__agyStartNewConversation=()=>{window.__agyFocusComposer&&window.__agyFocusComposer();Ab("outside-of-project")}`,
			`items:a==="background"&&!window.__agyNewRowOnTop?`,
		}},
		// The ids are asked for by the sort the projects are sorted by.
		{"mobile-project-sort-ids", v243Sort, "var I,x=()=>{", "})};", []string{
			`"lastPrompt":ua!=="custom"||ca.length===0?ua==="last_user_prompt"?"lastPrompt":ua==="last_updated"?"lastUpdated":void 0:Uc.length>1`,
			`if(ua!=="custom"||ca.length===0)return nze(bd,Cd,gb,ua,Ab,ed).map(Zi);`,
		}},
		// The view tells screen readers what is open before it draws.
		{"mobile-settings-projects", v243Settings, "", "});", []string{
			`function lYc({isOpen:a=!0,announcementState:b="ready"}={}){var c=bYc(),d=Ll()`,
			`kind:q?"panel":"settings"});var _pm=Wn(),_hp=!!(BE()||wk().get("settings")?.hideProjects),_ps=Pl(_pm?.projectsStateProvider)`,
			`if(_scr)C(_scr);r.push("project:"+_pid)}else if(_scr&&_scr!=="General"){C(_scr);r.push(_scr)}`,
			`{onBack:()=>{if(y?.startsWith("project:")&&window.__agyProjectSettingsBack?.())return;z()}}`,
			`y?.startsWith("project:")&&window.__agyProjectSettings?I.createElement(window.__agyProjectSettings,null):A?I.createElement(HWc,`,
		}},
		// The dialog for archiving a remote conversation stays, and the delete dialog learns whether it is one.
		{"mobile-titlebar-delete-hook", v243TitleHook, "var a,Q_,", ";", []string{
			`{handleArchive:P,showArchiveModal:Q,handleCloseArchiveModal:R,handleConfirmArchive:S,handleRestore:T,`,
			`handleDelete:agyDel,showDeleteModal:agyShowDel,isDeleteTargetRemote:agyDelRemote,`,
			`=Q_(a??"",{confirmRemoteArchive:!0})`,
		}},
		// The ping sent on coming back keeps its wait.
		{"websocket-liveness-probe-relax", v243Liveness, "", "", []string{
			`closing socket"))}},` + "\n" + `a.probeTimer===void 0?5E3:Math.max(3E4,5E3))}}`,
		}},
		// The way to sign in is a setting.
		{"plugin-mention-remote-signin", v243PluginSignIn, "", "", []string{
			`var k=!1,_agyDesk=Boolean(h&&(b===1));k=Boolean(h&&(_agyDesk||!!window.__agyOpenPluginAuth));b=(0,I.useCallback)(`,
			`!_agyDesk&&window.__agyOpenPluginAuth?window.__agyOpenPluginAuth(m.plugin):_agyDesk&&c&&c({plugin:m.plugin,`,
		}},
		// The view is inside the provider of its load status, and the helper inside that.
		{"side-panel-closed-file-viewer", v243SidePanel, "I.createElement(\"div\",{", ");", []string{
			`I.createElement(gEa,{store:Kb,panelKey:ub.id},(window.__agyPaneTab?I.createElement(window.__agyPaneTab,{R:I,treeId:a,tab:ub.tab,open:!ub.isSelected||cb,idle:I.createElement(AGe,{panelScope:a,isPaneOpen:!1})},I.createElement(VFe,`,
			`subscribeTabReselect:Y}))))),!Ha&&kc.length===0&&`,
		}},
	} {
		got, status := applyWithStatus(t, c.id, c.src, opts)
		if status != StatusApplied {
			t.Errorf("%s: %v on 2.43's text", c.id, status)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: no %q in:\n%s", c.id, w, got)
			}
		}
		if c.id != "mobile-new-conversation-button" {
			checkSyntax(t, c.id, c.before+got+c.after)
		}
	}

	// The step that takes the agent asked for is told whether the agents are still loading.
	got, status := applyHook238(t, v243AgentInput)
	if status != StatusApplied {
		t.Fatalf("mobile-agent-picker-hook: %v on 2.43's text", status)
	}
	for _, w := range []string{
		`window.__agyPhoneAgentPicker=function(){var{customSubagent:b}=Kn({strict:!1}),d=wk().get("inputComponent"),{agentScriptsEnabled:f,`,
		`cwe({initialCustomSubagent:b,agentCustomizations:r,isLoadingAgentScripts:p,agentScriptsError:q,setSelectedAgentScriptItem:h});`,
		`:void 0;return b};function Twe({initialQuery:a,initialCustomSubagent:b}){var c=Swe(),`,
	} {
		if !strings.Contains(got, w) {
			t.Errorf("mobile-agent-picker-hook: no %q in:\n%s", w, got)
		}
	}
}

// Names that do not agree in the 2.43 forms are turned down.
func TestAntigravity243Names(t *testing.T) {
	for _, c := range []struct{ id, src, from, to string }{
		{"mobile-agent-picker-hook", v243AgentInput, `agentCustomizations:r,isLoadingAgentScripts:p,`, `agentCustomizations:r,isLoadingAgentScripts:n,`},
		{"mobile-project-sort-ids", v243Sort, `if(ca.length===0)`, `if(cb.length===0)`},
		{"mobile-project-sort-ids", v243Sort, `return nze(bd,Cd,gb,ua,`, `return nze(bd,Ce,gb,ua,`},
		{"side-panel-closed-file-viewer", v243SidePanel, `subscribeTabReselect:Y})))`, `subscribeTabReselect:Y}))`},
	} {
		other := strings.Replace(c.src, c.from, c.to, 1)
		if other == c.src {
			t.Fatalf("%s: the changed text is the same", c.id)
		}
		var status Status
		if c.id == "mobile-agent-picker-hook" {
			_, status = applyHook238(t, other)
		} else {
			_, status = applyWithStatus(t, c.id, other, Options{MobileUX: true, WorkspaceRoot: "/tmp/workspace"})
		}
		if status == StatusApplied {
			t.Errorf("%s: took %q", c.id, c.to)
		}
	}
}

// The strip of images that has had a stripRef since 2.43 is not the old side panel's tab strip.
func TestSidePanelLegacyIsNotTheImageStrip(t *testing.T) {
	const images = `I.createElement(X5b,{items:g,artifactsDir:b,className:d?void 0:"my-2",stripRef:c})`
	if _, status := applyWithStatus(t, "side-panel-closed-file-viewer-legacy", v243SidePanel+images, Options{}); status != StatusNotNeeded {
		t.Errorf("status = %v, want not needed", status)
	}
	const tabs = `I.createElement(tY,{stripRef:c,activeTabId:d})`
	if _, status := applyWithStatus(t, "side-panel-closed-file-viewer-legacy", v243SidePanel+tabs, Options{}); status != StatusMissing {
		t.Errorf("status = %v, want missing", status)
	}
}

// A ping sent by the timer has 30s for its answer, and one sent because the page came back has the bundle's 5s.
func TestAntigravity243LivenessWaits(t *testing.T) {
	got := applyOnly(t, "websocket-liveness-probe-relax", v243Liveness, Options{})
	runNode(t, `
const assert = require("assert");
globalThis.WebSocket = {OPEN: 1};
let timers = [], next = 1;
globalThis.setTimeout = (fn, ms) => { timers.push({id: next, fn, ms}); return next++; };
globalThis.clearTimeout = id => { timers = timers.filter(t => t.id !== id); };
const fire = () => { const t = timers.shift(); t.fn(); return t.ms; };
const ig = () => "id", bh = {}, vi = Error;
`+got+`
const make = () => {
  timers = [];
  const ws = {readyState: 1, sent: 0, closed: false, send() { this.sent++; }, close() { this.closed = true; }};
  const c = {ws, inboundFrameSeq: 0, probeSocket: null, probeAwaitingPong: !1, openedAt: new WeakMap, lastInboundAt: new WeakMap,
    pendingTimeoutCancels: new Map, options: {}, JSC$12941_activeStreams: new Map([[1, {socket: ws, onEnd() {}}]])};
  return [c, ws];
};
// A request: 2s without a frame, then a ping with 30s, and a frame in between starts over.
let [c, ws] = make();
ecc(c, ws);
assert.equal(fire(), 2000);
assert.equal(ws.sent, 1);
assert.equal(timers[0].ms, 30000);
c.inboundFrameSeq++;
fire();
assert.equal(ws.closed, false);
assert.equal(fire(), 2000);
assert.equal(ws.sent, 2);
assert.equal(timers[0].ms, 30000);
// Coming back while that ping waits sends no other, as the bundle has it, and its wait stays.
Zbc(c, true);
assert.equal(ws.sent, 2);
assert.equal(timers.length, 1);
assert.equal(timers[0].ms, 30000);
// Coming back while no ping waits: one with the bundle's wait, and no answer closes the socket.
c.inboundFrameSeq++;
fire();
Zbc(c, true);
assert.equal(ws.sent, 3);
assert.equal(timers.length, 1);
assert.equal(timers[0].ms, 5000);
fire();
assert.equal(ws.closed, true);
// The same with an answer: the pings after it have 30s again.
[c, ws] = make();
Zbc(c, false);
assert.equal(timers[0].ms, 5000);
c.inboundFrameSeq++;
fire();
assert.equal(fire(), 2000);
assert.equal(timers[0].ms, 30000);
`)
}

// With a saved order of projects, a sort by date still sorts them, by ids in that order.
func TestAntigravity243ProjectSortIds(t *testing.T) {
	got := applyOnly(t, "mobile-project-sort-ids", v243Sort, Options{MobileUX: true})
	runNode(t, `
const assert = require("assert");
const I = {useMemo: f => f()}, Ml = f => f({}), No = (s, u, kind) => ["store:" + kind], Cze = x => x, Zi = x => x;
const u = "live", h4 = [], pc = ["shown"], gb = {}, Nb = {}, Ab = {}, ed = {}, bd = ["p1", "p2"];
const nze = (projects, ids, conversations, by) => [ids[0] ?? "none", by];
const sort = (ua, Ba, ca, Uc) => {
  const qa = ua === "last_user_prompt" ? "lastPrompt" : "lastUpdated";
`+got+`
  var Lb = new Set(bd); return [...nze(Uc, Cd, gb, "last_user_prompt"), ...ca.filter(x => Lb.has(x))]})
  return Jd;
};
// Sorted by date in spite of the saved order, by the ids already shown in that order.
assert.deepEqual(sort("last_updated", "custom", ["p2", "p1"], []), ["shown", "last_updated"]);
assert.deepEqual(sort("last_user_prompt", "custom", ["p2", "p1"], ["p3", "p4"]), ["shown", "last_user_prompt"]);
// The folders' own sort and a custom order stay as they were.
assert.deepEqual(sort("last_updated", "last_user_prompt", ["p2", "p1"], []), ["store:lastPrompt", "last_user_prompt"]);
assert.deepEqual(sort("custom", "custom", ["p2", "p1"], []), ["none", "last_user_prompt", "p2", "p1"]);
assert.deepEqual(sort("custom", "custom", [], []), ["none", "custom"]);
`)
}
