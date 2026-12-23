package patches

import (
	"bytes"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// syntheticBundle builds a document that contains every main.js anchor once,
// separated by filler. It exercises the patch engine without shipping any of
// Antigravity's compiled code in this repository; the anchors themselves are
// checked against the real bundle by TestAnchorsMatchLiveBundle and by
// "agy-server doctor".
func syntheticBundle() []byte {
	var buf bytes.Buffer

	buf.WriteString("(function(){var filler=0;\n")
	for _, p := range All() {
		if p.Target != MainJS {
			continue
		}

		buf.WriteString("/* " + p.ID + " */\n")
		switch p.Kind {
		case Literal:
			buf.WriteString(p.Find)
		case Regexp:
			buf.WriteString(regexpFixtures[p.ID])
		}
		buf.WriteString("\nfiller++;\n")
	}
	buf.WriteString("})();\n")

	return buf.Bytes()
}

// regexpFixtures supplies a synthetic match for each regexp patch, since a
// regexp has no literal to reuse.
var regexpFixtures = map[string]string{
	"cache-bust":                                `<script src="/main.js?v=2247c7df" type="module"></script>`,
	"context-indicator-define":                  v232ContextIndicatorHook,
	"context-indicator-slot":                    v232ContextIndicatorSlot,
	"context-indicator-default-on":              v232ContextIndicatorSetting,
	"context-indicator-setting-allowed":         v232ContextIndicatorAllowed,
	"context-indicator-setting-visible":         v232ContextIndicatorVisible,
	"context-indicator-setting-in-chat":         v232ContextIndicatorSections,
	"context-indicator-setting-description":     v232ContextIndicatorDescription,
	"custom-plugins-settings-section":           `var cUb=()=>{var a=bk().get("getThemeCustomizer");return E.createElement(YU,{title:"Appearance",description:"Configure the agent's visual theme and display preferences."},E.createElement(NV,{screen:"Appearance"}),a?.(),E.createElement(zV,{expanded:b},E.createElement(NV,{screen:"Appearance",advanced:!0})))}`,
	"skip-onboarding":                           `c.hasOnboardingScreens&&e!==2&&RK({to:"/onboarding",replace:!0,throw:!0})`,
	"mobile-enter-newline":                      `registerCommand(FE,k=>{if(!k)return!1;var l=k.shiftKey&&(k.metaKey||k.ctrlKey);if(k.shiftKey&&!l)return!1;k.preventDefault();`,
	"model-effort-submenu":                      ",onClick:()=>{var y=\nv.byEffort.get(w);y&&b(y)}",
	"hide-mic-button":                           `uz.displayName="GutterHoverCommentButton";var vz=(`,
	"hide-user-profile-button":                  `function wmb({className:a=""}={}){return x.createElement("a",{href:"#",onClick:b=>{b.preventDefault()},className:` + "`w-6 h-6 rounded-full overflow-hidden shrink-0 flex items-center justify-center bg-transparent text-muted-foreground ${a}`" + `,"aria-label":"User Profile (Placeholder)"`,
	"sign-in-button":                            `rightElement:x.createElement(tz,{variant:"primary",onClick:()=>` + "\n" + `b.showLoginFlow()},"Sign In")`,
	"auth-service-login-redirect":               `async loginWithRedirect(a){var b=d;`,
	"auth-service-show-login-flow":              `async showLoginFlow(){this._onDidRequestLoginFlow.fire()}`,
	"auth-service-stub-login-redirect":          `loginWithRedirect:async()=>{console.log("[AuthService] loginWithRedirect")},showLoginFlow:async()=>{console.log("[AuthService] showLoginFlow")}`,
	"mobile-skip-notification-prompt":           `var e=!!this.storageService.get("didAskForNotificationPermission");this.notificationPermission!=="default"||e||x();`,
	"mobile-new-convo-view":                     `const tub=()=>{var a=yM(),b=IT();return(0,x.useCallback)((c,e)=>{b(HT.map(f=>({trigger:f,ran:!1})));a(c,{section:e})},[a,b])};` + "\n" + `var uub=()=>{var a=tub(),{q:b}=dM({strict:!1});return x.createElement("div",{className:"w-full h-full flex flex-col min-h-0 animate-fade-in"},x.createElement("div",{className:"flex-1 min-h-0 overflow-y-auto flex flex-col gap-6 pt-3"},x.createElement(sub,{surface:"background"})),`,
	"mobile-new-convo-header":                   `CM=()=>QL({select:a=>a.location.pathname==="/"})`,
	"mobile-agent-picker-in-model-menu":         v232AgentRouting,
	"mobile-agent-picker-hook":                  v232AgentHome,
	"mobile-agent-picker":                       v232PhoneHome,
	"mobile-agent-picker-chip":                  v232AgentChip,
	"mobile-back-clears-section":                `x.createElement(gZ,{iconName:"arrow_back",onClick:()=>c(),"aria-label":"Back to home",dataTestId:"mobile-back-to-home"})`,
	"mobile-home-new-conversation-row":          `function PVc({showNewConversation:a=!0,className:b,conciergeTestId:c}){var M=yE();return a||!z?.hideConversationHistory||y||G||I.length>0||B?A.createElement("div",{className:dj("flex flex-col gap-1.5",b),"data-testid":"sidebar-navigation-items"},a&&A.createElement(B5,{variant:"secondary",icon:A.createElement(lt,{name:"add"}),text:"New Conversation",href:x(t),"data-testid":"new-conversation-button",` + "\n" + `onActivate:()=>{p();J&&r()},selected:d,tooltipText:"New Conversation",tooltipKeybinding:C?.keybindings}),null):null;`,
	"mobile-new-conversation-button":            `Lb&&(Qb=G?"New Conversation in Workspace":"New Conversation in Project",kb=Pc=>{Pc.stopPropagation();` + "\n" + `Ma(Lc)});return A.createElement(Bfc,{items:Ac.displayedFlatItems,variant:"sidebar",surface:a,subtitleContext:W,onToggleCollapseSection:Fa,onToggleSectionHeader:X,onTogglePagination:eb,customHeaderRenderer:nf,getItemProps:Ge})`,
	"mobile-project-add-button":                 `if(d==="project"||d==="environment"||d==="status"){let za=B?void 0:d==="project"?"New Conversation in Project":d==="environment"?"New Conversation in Workspace":void 0`,
	"mobile-project-header-actions":             `className:Pm("absolute right-1 top-0 flex h-full items-center gap-1",k||t?"opacity-100":"opacity-0 group-hover/header:opacity-100 group-focus-within/header:opacity-100")`,
	"mobile-project-kebab-menu":                 `,z=(0,y.useContext)(DEb),A=lK()&&z!==null,`,
	"mobile-project-add-click-close-sidebar":    `onClick:D=>{D.stopPropagation();Skb(D)||(D.preventDefault(),d(D))}`,
	"mobile-project-sort-order":                 `if(N.length===0)return kZ(ha,D,J,U,ea).map(th);`,
	"mobile-project-sort-ids":                   `u=B==="last_updated"?"lastUpdated":B==="last_user_prompt"?"lastPrompt":c.length===0?s==="last_user_prompt"?"lastPrompt":s==="last_updated"?"lastUpdated":void 0:U.length>1?"lastPrompt":void 0,S=M(L=>u?N(L,u):h),C=(0,I.useMemo)(()=>u===void 0?h:u===q?p:Z(S),[u,q,p,S]),J=(0,I.useMemo)(()=>{if(B==="last_updated"||B==="last_user_prompt")return n(b,C,g,B,A,e).map(z);if(s!=="custom"||c.length===0)return n(b,C,g,s,A,e).map(z);`,
	"mobile-project-settings-export":            `function RNb(){var a=Hm(wX),b=Hm(xX),c=Xm(),e=$t(),{logEvent:f}=aA(),[g,h]=V3("main");return null}`,
	"mobile-settings-projects":                  `var jNb=()=>{var a=Gm(),{settingsFeature:b}=(0,A.useContext)(xk),c=!!Lj().get("settings")?.hideShortcuts,{sharedNavItems:e,globalScreens:f,workspaces:g,showWorkspacesSection:h}=eNb();b=[...e.filter(q=>q!=="Account"),...f,...(c?[]:["Shortcuts"]),...(b.hideProvideFeedback?[]:["Provide Feedback"])];var k=y0a(!0);c=k.path.length;var l=c===0,m=k.path[0]??k.exiting[0],n=m?.startsWith("workspace:");return A.createElement("div",{ref:k.setHost,className:"relative h-full w-full overflow-hidden"},A.createElement(KL,{offset:-c,active:l,depth:0,footer:e.includes("Account")?A.createElement("div",{className:"flex flex-col border-t border-border p-1"},A.createElement(ZJb,{showChevron:!0,className:"mx-1 px-3 py-2.5",onClick:()=>{a(qX("Account"));k.push("Account")}})):void 0},A.createElement(hNb,{text:"Settings"}),b.map(q=>A.createElement(gNb,{key:q,label:q,onClick:()=>{a(qX(q));k.push(q)}})),h&&A.createElement(A.Fragment,null,A.createElement(hNb,{text:"Workspaces"}),g.map(q=>A.createElement(gNb,{key:q.uri,label:q.name,onClick:()=>{var r=q.uri;a(rX({workspaceUri:r}));k.push(` + "`workspace:${r}`" + `)}})))),m&&A.createElement(KL,{offset:1-c,active:c===1,depth:1,exiting:k.exiting.includes(m),onExited:()=>{k.onExited(m)},header:A.createElement(iNb,{onBack:k.pop})},A.createElement(ECb.Provider,{value:!0},n?A.createElement(gMb,null):fNb(m))))};function kNb(){return["Settings"]};var mNb=()=>{var a=Lj(),b=!!a.get("settings")?.hideProjects;a=!!a.get("settings")?.hideShortcuts;var c=Hm(tX),e=Hm(uX),{settingsFeature:f,projectManagementFeature:g}=(0,A.useContext)(xk),{sharedNavItems:h,globalScreens:k,workspaces:l,showWorkspacesSection:m}=eNb(),n=cS(),q=Pj(g?.projectsStateProvider);return null};`,
	"mobile-user-message-actions":               `className:"absolute bottom-0.5 right-0.5 flex flex-row items-center p-1 rounded-full opacity-0 pointer-events-none group-hover/user-input-step:opacity-100 group-hover/user-input-step:pointer-events-auto transition-all bg-card user-input-buttons-shadow user-input-buttons-container"`,
	"mobile-conversation-row-actions":           `className:Pm("absolute top-0 bottom-0 -right-1 pl-6 flex items-center justify-end gap-0.5 z-10",w?"hidden":ua?"opacity-100":"opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 focus-within:opacity-100")`,
	"mobile-titlebar-delete-hook":               `var {handleArchive:v,handleRestore:w,handlePin:y,handleUnpin:z,isArchiveSupported:A,handleShare:B,showShareModal:C,shareUrl:D,handleCloseShareModal:E,onShare:F}=PX(r??"")`,
	"mobile-titlebar-delete-menu":               `r&&(L.push({iconName:"edit",tooltip:"Rename",onClick:J})`,
	"mobile-delete-modal-export":                `var hlb=({isOpen:a,onClose:b,onDelete:c,showLoadingSpinner:d})=>`,
	"mobile-titlebar-delete-modal":              `c=Zkb({cascadeId:r,paneId:c,includeRemoveFromSplit:!1});return g.length>0||c.length>0||d.length>0||a.length>0?G.createElement(G.Fragment,null,`,
	"mobile-kebab-menu-pin-archive":             `const dlb=({cascadeId:a,onDeleteClick:b,onRenameClick:c,onMarkAsReadClick:d,isUnread:f,onViewDebugClick:g})=>G.createElement(HL,{side:"bottom",align:"start",className:"min-w-[180px]",finalFocus:!1},G.createElement(IL,{onClick:c,"data-testid":"conversation-rename-menu-item"},G.createElement(U,{name:"edit",size:16,className:"text-secondary-foreground shrink-0"}),G.createElement("span",null,"Rename")),`,
	"mobile-kebab-wrapper-pin-archive":          `var elb=G.memo(function({cascadeId:a,onDeleteClick:b,onRenameClick:c,onMarkAsReadClick:d,isUnread:f,onOpenChange:g,onViewDebugClick:h}){return G.createElement(FL,{onOpenChange:g},G.createElement(GL,{asChild:!0},G.createElement(Ky,{variant:"ghost",size:"icon","aria-label":"More options","data-testid":"conversation-kebab",onClick:k=>void k.stopPropagation()},G.createElement(U,{name:"more_vert",size:16}))),G.createElement(dlb,{cascadeId:a,onDeleteClick:b,onRenameClick:c,onMarkAsReadClick:d,isUnread:f,` + "\n" + `onViewDebugClick:h}))});`,
	"mobile-kebab-call-pin-archive":             `G.createElement(elb,` + "\n" + `{cascadeId:a,onDeleteClick:()=>{sa(!0)},onRenameClick:hb,onMarkAsReadClick:vb?ja:pa,isUnread:vb,onOpenChange:Ca})`,
	"mobile-hide-aux-sidebar":                   `G.createElement(bZ,{iconName:"dock_to_bottom",onClick:m,"aria-label":"Toggle Auxiliary Pane",dataTestId:"mobile-toggle-aux-sidebar"})`,
	"settings-rules-editor":                     `var WS=({name:a,path:b,onCopyPath:c,description:d,badge:f,disabled:g=!1,isLast:h=!1,onEdit:k,editTitle:l="Edit",onDelete:m,deleteTitle:n="Delete",onToggle:p,toggleChecked:r,toggleDisabled:t=!1,expandableContent:v})=>{var w=k||m||p,[y,z]=(0,G.useState)(!1),`,
	"settings-customizations-show-edit":         `"Copy path")),!A&&n&&z.createElement(z.Fragment,null,Yz.createElement(Yz,{variant:"ghost",size:"icon-sm",onClick:n,"aria-label":`,
	"settings-doc-row-editor":                   `function V2({title:a,displayPath:b,copyPath:c,description:d,content:f,modalChildren:g,badge:h,actions:k,actionsPaddingClass:l,disabled:m=!1,MarkdownRenderer:n}){var [q,r]=(0,A.useState)(!1),t=!!d||!!f||!!g,u=d||b;`,
	"settings-restore-customizations-screen":    `;a.get("plugins")&&(l=l.filter(m=>m!=="Customizations"));`,
	"settings-restore-customizations-tab":       `h=k}else h=g;g=l=>{if(!b)return l;l=new Map(l);l.delete("Customizations");` + "\n" + `return l};if(!c.size)return g(h);`,
	"suppress-conversation-unavailable-modal":   `A({tag:"trajectory-not-found",title:"Conversation unavailable",message:"The conversation could not be loaded because its data was not found."})`,
	"force-disable-telemetry":                   `return{telemetryEnabled:f,marketingEmailsEnabled:`,
	"virtualization-disable-contraction":        `contractionSafetyPx:3E3,outerRadiusPx:5E3`,
	"folder-picker-initial-path":                `initialPath:b?b.fsPath:g?"C:/":"/",fetchDirectoryContents:`,
	"composer-upload-menu-item":                 `{icon:ea=>x.createElement(T,{name:"image",size:ea.width?Number(ea.width):14,className:ea.className}),` + "\n" + `label:"Media",onClick:oa}`,
	"file-upload-accept-all":                    `accept:".png,.jpg,.jpeg,.gif,image/png,image/jpeg,image/gif,video/webm,.mp4,video/mp4,.pdf,application/pdf,.txt,text/plain,.csv,text/csv,.json,application/json,.md,text/markdown,.py,text/x-python,.js,.mjs,text/javascript,.ts,.tsx,text/x-typescript,.html,.htm,text/html,.css,text/css",multiple:!0`,
	"file-drop-accept-all":                      `function TC(a,b=""){if(b.startsWith("image/")||b.startsWith("video/")||b.startsWith("audio/")||b==="application/pdf"||KOa(b,a)||AC(b,a))return!0;a=a.slice(a.lastIndexOf(".")+1).toLowerCase();return hPa.has(a)}`,
	"file-upload-input-reset":                   `var IRa=({onFilesSelected:a})=>{var b=(0,x.useRef)(null),c=(0,x.useCallback)(e=>{e=e.target;e.files&&a(e.files)},[a]);return{openFileDialog:(0,x.useCallback)(()=>{b.current?.click()},[]),fileInputRef:b,handleFileChange:c}};`,
	"file-upload-custom-text-types":             `function WEa(a,b){b=b.split(";")[0].trim().toLowerCase();if(UEa.includes(b))return b;a=a.slice(a.lastIndexOf(".")+1).toLowerCase();return VEa[a]}function XEa(a){return WEa("",a)!==void 0}`,
	"file-upload-large-file-streaming-fallback": `if(n)if(k.size>1048576)console.error("Text file size exceeds 1MB limit");`,
	"question-modal-write-in-radio":             `value:"__write_in__",checked:e,onChange:()=>{var D=!e;m(D);D&&(a.isMultiSelect||k())}`,
	"question-modal-write-in-focus":             `onClick:()=>{e||(m(!0),a.isMultiSelect||k())},onChange:D=>{l(D.target.value)}`,
	"question-modal-prevent-radio-focus-steal":  `if(!a.isMultiSelect&&!e&&b.length>0){let D=A.current.get(b[0]);D&&D.focus()}`,
	"autoscroll-distance-fix":                   `return E?(B.current?B.current(E):E.scrollHeight-E.clientHeight-E.scrollTop)<=a:!1`,
	"load-older-focus-keyboard-only":            v236LoadOlderButton,
	"paging-trim-waits-for-still":               `ma=Z.startIndex<oa.startIndex||Z.endIndexExclusive>oa.endIndexExclusive;if(N(ba,pa,ka))ma&&K(g.timing.oppositeDirectionCooldownMs||g.timing.retryDelayMs);else{`,
	"paging-keeps-rows-after-render":            `var Kp=class extends B.Component{getSnapshotBeforeUpdate(a){return a.anchorKey===this.props.anchorKey?null:[...this.props.getAnchorCandidates()].map(b=>({element:b,offset:0}))}componentDidUpdate(a,b,c){a=this.props.viewportRef.current;c=c?.find(({element:d})=>d.isConnected);a&&c&&(c=c.element.getBoundingClientRect().top-a.getBoundingClientRect().top-c.offset,Math.abs(c)>=.5&&(a.scrollTop+=c))}render(){return this.props.children}};`,
	"paging-loads-rows-ahead":                   `var R2a={expansion:{minBatchSize:15,multiplier:.5,maxBatchSize:50},timing:{throttleMs:100,retryDelayMs:1E3,oppositeDirectionCooldownMs:1E3},trigger:{innerRadiusPx:600,contractionSafetyPx:8E3,outerRadiusPx:1.5E4}};`,
	"scrollbar-measures-rows":                   `var na=h?oa.scrollLeft:oa.scrollTop,ta=h?oa.scrollWidth:oa.scrollHeight,ra=h?oa.clientWidth:oa.clientHeight;A.pos=na;A.scrollLength=ta;A.clientLength=ra;if(!(ra>0&&ta>ra+1))return W(),!1;`,
	"scrollbar-click-lands-in-rows":             `ea>0&&(ta=Math.min(ea,Math.max(0,ta-ra/2))/ea*pa,h?oa.scrollLeft=ta:oa.scrollTop=ta,A.pos=h?oa.scrollLeft:oa.scrollTop,Z(!0))`,
	"scrollbar-thumb-by-script":                 `function TQb(){var a=globalThis.ScrollTimeline;return typeof a==="function"?a:null}var eV=()=>B.createElement("div",{"data-overlay-scrollbar-track":""});`,
	"scrollbar-drag-follows-paging":             `pa=z.current.startScrollPos+((h?pa.clientX:pa.clientY)-z.current.startCoord)/ua*H.current.maxScrollPos,h?la.scrollLeft=pa:la.scrollTop=pa,`,
	"autoscroll-unpin-needs-input":              `var J=()=>{var L=n.current;if(L){var M=L.scrollTop,N=F(),P=Math.max(0,L.scrollHeight-L.clientHeight),O=P<v.current&&M>=P-1,Q=r.current;M<t.current&&!O?(r.current=!1,tT.delete(L)):N&&!C.current&&(r.current=!0);Q!==r.current&&y.current?.(r.current)}}`,
	"websocket-transport-default":               `function Khc(){var a=new URLSearchParams(window.location.search),b=a.get("useWebSocket");return b!==null?b==="true":a.get("wsTransport")==="2"}`,
	"websocket-liveness-probe-relax": `function QJ(a,b){var c=a.inboundFrameSeq;a.probeTimer=setTimeout(()=>{if(b.readyState!==WebSocket.OPEN)OJ(a,b);else if(lZa(a,b))if(a.inboundFrameSeq!==c)QJ(a,b);else{b.send(JSON.stringify({streamId:Ke(),type:"ping"}));var e=a.inboundFrameSeq;a.probeTimer=setTimeout(()=>{b.readyState!==WebSocket.OPEN?OJ(a,b):a.inboundFrameSeq!==e?QJ(a,b):(PJ(a),a.options.recordError?.("websocket_liveness_probe_failed",Error("no frames for 4000ms and ping unanswered; closing socket")),b.close(),OJ(a,b))},2E3)}else PJ(a)},
2E3)}`,
	"auth-startup-retry":                   `if(a._authState.state==="uninitialized"){let n=j0a(m);if(b>0&&n){let p=4-b;d(await c(new Promise(r=>{setTimeout(r,1E3*2**p)})));return a.isLoggingOut||a._currentSessionId!==f?void 0:k0a(a,b-1)}a._authActor.send({type:"SIGN_OUT"})}`,
	"user-status-keep-on-error":            `async function RPb(a,b,c,d,f,g){var h=e,k=e;try{try{var {userStatus:l}=k(await h(a.getUserStatus()));f()||(l&&b(Xq(Opa(l,c))),l?.email||g?.())}catch(m){k(),console.warn("[UserStatusSync] Failed to fetch user status:",m),f()||(b(Xq(Wb(E.UserStatusSchema))),g?.())}}finally{h()}}` + "\n" + `function SPb(){var a=nk(),b=mk(),c=Pt,d=ok(ik),f=fd()?.core.authService,k=!1,l=void 0;(0,B.useEffect)(()=>{if(c)if(d?.state==="signedOut")a(Xq(Wb(E.UserStatusSchema)));else{var p=!1,q=()=>p,t=()=>{ik(b.getState())?.state==="signedIn"&&f?.signOutIfServerHasNoCredential?.()};RPb(c,a,k,l,q,t);var u=setInterval(()=>{RPb(c,a,k,l,q,t)},6E5);return()=>{p=!0;clearInterval(u)}}},[a,c,d,f,b,k,l]);return null}`,
	"bootstrap-local-user-info-retry":      `async function Fzc(a){var b=d,c=d;try{let e=c(await b(a.lsClient.getLocalUserInfo(p(Fga,{})))),f=e.username;return{homeDirUri:Oe(e.homeDirUri),username:f}}finally{b()}};`,
	"sidecar-resolve-url":                  `var obj={resolveSidecarUrl:(C,F)=>{a:{var G=u;F=F.startsWith("/")?F:` + "`/${F}`" + `;try{let J=new URL(C),K=new URL(F,"http://dummy.local");J.pathname=K.pathname;for(let [L,N]of K.searchParams.entries())J.searchParams.set(L,N);let M=G[C];var H=M?` + "`plugin://${M}${J.pathname}${J.search}`" + `:J.toString();break a}catch(J){H=(H=G[C])?` + "`plugin://${H}${F}`" + `:` + "`${C}${F}`" + `;break a}H=void 0}return H}};`,
	"sidecar-artifact-comment-origin":      `function quc(a){var b=nk(),c=FE();(0,B.useEffect)(()=>{var d=f=>{var g=a.current,h;if(h=g?.contentWindow!=null&&f.source===g.contentWindow){h=f.origin;a:{try{var {origin:k}=new URL(g.src);var l=k==="null"?void 0:k;break a}catch{}l=void 0}h=h===l}if(h&&f.data?.type==="add-artifact-comment"){b(f.data.payload)}};window.addEventListener("message",d);return()=>{window.removeEventListener("message",d)}},[b,c,a])}`,
	"sidecar-iframe-sandbox":               `(0,B.useEffect)(()=>{if(g.current){k(!1);g.current.textContent="";let m=document.createElement("iframe");m.setAttribute("allow","clipboard-read; clipboard-write; microphone");try{asa(m,2,b)}catch(n){}m.dataset.testid="sidecar-iframe";g.current?.appendChild(m)}},[b]);`,
	"sidecar-modal-endpoint-url":           `var A=c.baseUrl||(c.webPort?` + "`http://127.0.0.1:${c.webPort}`" + `:"\u2014"),D=f==="extension";`,
	"loopback-preview-feature-gate":        `var gates={browserAuxPane:{feature:!1,applyFirst:[{runtimeGating:{host:[ti.Web.Desktop,ti.Web.Mobile],userCohort:["google"]},feature:qBb}],applyAll:[{runtimeGating:{host:[ti.Electron],customFlag:"enable-hub-builtin-browser"},feature:sBb}]},remoteConversationBrowserPane:{feature:!1,applyAll:[{runtimeGating:{host:[ti.Web.Desktop],userCohort:["google"],customFlag:"enable-remote-conversation-preview"},feature:rBb}]}};`,
	"loopback-preview-fetch-fallback":      `var svc={streamTerminalOutput:(...u)=>f(v=>v.streamTerminalOutput(...u)),fetchSandboxPort:(...u)=>f(async v=>v.fetchSandboxPort(...u)),listBackgroundTasks:(...u)=>f(async v=>v.listBackgroundTasks(...u))};`,
	"router-navigate-bridge":               `function RD(){var a=SC();return B.useCallback(b=>a.navigate({...b,from:b.from??void 0}),[void 0,a])}`,
	"plugin-mention-remote-signin":         `function nCc(a){var b=gj(),{startPluginAuthSignIn:c}=Qt(),d=St(),f=!!b.get("pluginAuth"),g=f&&CT(b.runtimeEnvironment)===1;b=(0,B.useCallback)((k,l)=>{if(f)return mCc(l??a,k)},[a,f]);var h=(0,B.useCallback)(k=>{g&&c&&c({plugin:k.plugin,provider:k.provider,accountId:k.accountId,mode:1}).then(l=>{dm(window,l.authUrl,"_blank","noopener,noreferrer")})},[g,d,c]);return{canSignIn:g,authViewFor:b,startSignIn:h}}`,
	"mcp-oauth-remote-callback":            `var mcpSvc={completeMcpOAuth:async(u,v)=>f(async w=>{var x=e,y=e;try{y(await x(w.completeMcpOAuth(Wb(Dia,{serverName:u,authorizationCode:v}))))}finally{x()}})};`,
	"plugin-oauth-remote-callback":         `var plugSvc={signInPluginAuthProvider:async u=>f(v=>v.signInPluginAuthProvider(Wb(Eja,u)))};`,
	"side-panel-closed-file-viewer":        sidePanelBodyV231,
	"side-panel-closed-file-viewer-legacy": sidePanelBodyLegacyV231,
	"conversation-nav-tab-open-pane":       conversationNavTabV231,
}

func fullOptions() Options {
	return Options{MobileUX: true, WorkspaceRoot: "/home/ubuntu/workspace", CacheKey: "testkey"}
}

func TestEachAnchorAppearsOnceInSyntheticBundle(t *testing.T) {
	body := syntheticBundle()

	for _, p := range All() {
		if p.Target != MainJS {
			continue
		}

		switch p.Kind {
		case Literal:
			if n := bytes.Count(body, []byte(p.Find)); n != 1 {
				t.Errorf("%s: expected exactly 1 anchor match, got %d", p.ID, n)
			}
		case Regexp:
			if n := len(p.FindRe.FindAll(body, -1)); n != 1 {
				t.Errorf("%s: expected exactly 1 regexp match, got %d", p.ID, n)
			}
		}
	}
}

func TestAllMainJSPatchesApply(t *testing.T) {
	out, report := Apply(MainJS, syntheticBundle(), fullOptions())

	for _, r := range report.Missing() {
		t.Errorf("%s: %s", r.ID, r.Status)
	}

	for _, p := range All() {
		if p.Target != MainJS || p.Kind != Literal {
			continue
		}
		if bytes.Contains(out, []byte(p.Find)) {
			t.Errorf("%s: anchor still present after patching", p.ID)
		}
	}
}

// The minifier wraps lines after operators, commas and semicolons, so the paging decision can be split at any of them.
func TestPagingTrimWaitsMatchesWrappedLines(t *testing.T) {
	var re *regexp.Regexp
	for _, p := range All() {
		if p.ID == "paging-trim-waits-for-still" {
			re = p.FindRe
		}
	}
	src := "ma=\nZ.startIndex<\noa.startIndex||\nZ.endIndexExclusive>\noa.endIndexExclusive;\nif(N(ba,\npa,\nka))ma&&\nK(g.timing.oppositeDirectionCooldownMs||\ng.timing.retryDelayMs);\nelse{"
	if re == nil || !re.MatchString(src) {
		t.Error("the paging decision was not matched across line breaks")
	}
}

func TestPatchedContentIsCorrect(t *testing.T) {
	out, _ := Apply(MainJS, syntheticBundle(), fullOptions())
	body := string(out)

	want := []string{
		`window.location.origin`,
		`function wmb(){return null};function wmbDisabled(`,
		`initialPath:"/home/ubuntu/workspace",fetchDirectoryContents:`,
		`Upload File`,
		`accept:"*/*",multiple:!0`,
		`function TC(a,b=""){return!0}`,
		`if(t.files&&t.files.length>0)a(t.files);t.value=""`,
		`a==="md"||a==="markdown"?"text/markdown"`,
		`window.__agyUpload([k])`,
		`var e=(window.innerWidth<=768||(window.matchMedia&&window.matchMedia("(pointer:coarse)").matches))||!!this.storageService`,
		`isMobileNew=Boolean((window.innerWidth<=768||(window.matchMedia&&window.matchMedia("(pointer:coarse)").matches))&&sec)`,
		`!a.location.search?.section`,
		`onClick:()=>c({clearSection:!0,clearProject:!0})`,
		`id:"header-__agy_new__",label:"New Conversation"`,
		`if(true){let za=`,
		`className:Pm("absolute right-1 top-0 flex h-full items-center gap-1",(k||t||Boolean(window.innerWidth<=768||(window.matchMedia&&window.matchMedia("(pointer:coarse)").matches)))?"opacity-100":"opacity-0 group-hover/header:opacity-100 group-focus-within/header:opacity-100")`,
		`,z=(0,y.useContext)(DEb),A=!1,`,
		`sidebar-toggle`,
		`if(J!=="custom"||N.length===0)return kZ(ha,D,J,U,ea).map(th);`,
		`window.__agyProjectSettings=RNb;function RNb(){`,
		`settingsScreen/navigateToProjectScreen`,
		`m?.startsWith("project:")&&window.__agyProjectSettings?A.createElement(window.__agyProjectSettings,null):`,
		`className:"relative self-end ml-auto mt-1 flex flex-row items-center p-1 rounded-full opacity-90 pointer-events-auto transition-all bg-transparent user-input-buttons-container select-none"`,
		`className:Pm("absolute top-0 bottom-0 -right-1 pl-6 flex items-center justify-end gap-0.5 z-10",(w||ua||Boolean(window.innerWidth<=768||(window.matchMedia&&window.matchMedia("(pointer:coarse)").matches)))?"opacity-100":"opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 focus-within:opacity-100")`,
		`handleDelete:agyDel,showDeleteModal:agyShowDel`,
		`L.push({iconName:"delete",tooltip:"Delete",onClick:()=>{typeof agySetShowDel==="function"&&agySetShowDel(!0)}})`,
		`window.__agyDeleteModal=({isOpen:a,onClose:b,onDelete:c,showLoadingSpinner:d})=>`,
		`window.__agyDeleteModal&&typeof agyShowDel!=="undefined"?`,
		`Save`,
		`/__agy/api/rules/save`,
		`"Copy path")),n&&z.createElement`,
		`g=l=>l;if(!c.size)return g(h);`,
		`contractionSafetyPx:8E3,outerRadiusPx:1.5E4`,
		`else if(!ma&&Z.startIndex>oa.startIndex&&window.__agyDeferTrim?.())K(250);else if(Z.startIndex<oa.startIndex&&window.__agyDeferGrow?.())K(100);else{`,
		`c=c?.find(({element:d})=>d.isConnected);window.__agyKeepRows?(window.__agyRowsDrawn?.(a,this.props.getAnchorCandidates),a&&c&&window.__agyKeepRows(a,c.element,c.offset)):a&&c&&(c=c.element.getBoundingClientRect().top-a.getBoundingClientRect().top-c.offset,Math.abs(c)>=.5&&(a.scrollTop+=c))}render(){`,
		`value:"__write_in__",checked:e,onChange:()=>{var D=(a.isMultiSelect?!e:!0);m(D);D&&(a.isMultiSelect||k())}`,
		`onClick:()=>{e||(m(!0),a.isMultiSelect||k())},onFocus:()=>{e||(m(!0),a.isMultiSelect||k())},onChange:`,
		`if(!a.isMultiSelect&&!e&&b.length>0&&document.activeElement?.getAttribute?.("data-testid")!=="ask-question-writein"&&!(window.matchMedia&&window.matchMedia("(pointer:coarse)").matches)){let D=A.current.get(b[0]);D&&D.focus()}`,
		`return E?(E.scrollHeight-E.clientHeight-E.scrollTop)<=a:!1`,
		`return b!==null?b==="true":a.get("wsTransport")!=="1"}`,
		`OJ(a,b))},Math.max(3E4,2E3))}else PJ(a)},
2E3)}`,
		`for(let _i=0;_i<3;_i++)try{e=c(await b(a.lsClient.getLocalUserInfo(p(Fga,{}))));break}`,
		`catch(m){return k(),console.warn("[UserStatusSync] Failed to fetch user status:",m),f()||g?.(),!1}`,
		`try{_ok=(await RPb(c,a,k,l,q,t))!==!1}catch{_ok=!1}`,
		`_i=k.isComposing||k.keyCode===229||(window.__agyLastCompEnd&&performance.now()-window.__agyLastCompEnd<80)`,
	}
	for _, w := range want {
		if !strings.Contains(body, w) {
			t.Errorf("missing expected replacement: %s", w)
		}
	}

	if !strings.Contains(body, `onClick:()=>{window.location.href="/__agy/signin"}`) {
		t.Error("sign-in button was not redirected")
	}

	if !strings.Contains(body, `async loginWithRedirect(a){window.location.href="/__agy/signin";return;`) {
		t.Error("authService class loginWithRedirect was not redirected")
	}

	if !strings.Contains(body, `async showLoginFlow(){window.location.href="/__agy/signin";return;`) {
		t.Error("authService class showLoginFlow was not redirected")
	}

	if !strings.Contains(body, `loginWithRedirect:async()=>{window.location.href="/__agy/signin"},showLoginFlow:async()=>{window.location.href="/__agy/signin"}`) {
		t.Error("authService stub login was not redirected")
	}
}

func TestMobileUXDisabledSkipsMobilePatches(t *testing.T) {
	_, report := Apply(MainJS, []byte(""), Options{MobileUX: false})

	byID := map[string]Result{}
	for _, r := range report {
		byID[r.ID] = r
	}

	mobileIDs := []string{
		"mobile-enter-newline",
		"mobile-skip-notification-prompt",
		"mobile-new-convo-view",
		"mobile-new-convo-header",
		"mobile-agent-picker-in-model-menu",
		"mobile-agent-picker-hook",
		"mobile-agent-picker",
		"mobile-agent-picker-chip",
		"mobile-back-clears-section",
		"mobile-new-conversation-button",
		"mobile-project-header-actions",
		"mobile-project-kebab-menu",
		"mobile-project-add-click-close-sidebar",
		"mobile-project-sort-order",
		"mobile-project-settings-export",
		"mobile-settings-projects",
		"mobile-user-message-actions",
		"mobile-conversation-row-actions",
		"mobile-titlebar-delete-hook",
		"mobile-titlebar-delete-menu",
		"mobile-delete-modal-export",
		"mobile-titlebar-delete-modal",
	}
	for _, id := range mobileIDs {
		if got := byID[id].Status; got != StatusDisabled {
			t.Errorf("%s: want disabled when MobileUX=false, got %s", id, got)
		}
	}
}

func TestMobileKebabPatchesDisabled(t *testing.T) {
	_, report := Apply(MainJS, []byte(""), fullOptions())

	byID := map[string]Result{}
	for _, r := range report {
		byID[r.ID] = r
	}

	for _, id := range []string{
		"mobile-kebab-menu-pin-archive",
		"mobile-kebab-wrapper-pin-archive",
		"mobile-kebab-call-pin-archive",
	} {
		if got := byID[id].Status; got != StatusDisabled {
			t.Errorf("%s: want disabled, got %s", id, got)
		}
	}
}

func TestDisabledPatches(t *testing.T) {
	_, report := Apply(MainJS, []byte(""), fullOptions())
	byID := map[string]Result{}
	for _, r := range report {
		byID[r.ID] = r
	}

	for _, id := range []string{
		"model-effort-submenu",
		"hide-mic-button",
		"mobile-hide-aux-sidebar",
	} {
		if got := byID[id].Status; got != StatusDisabled {
			t.Errorf("%s: want disabled, got %s", id, got)
		}
	}
}

func TestMissingAnchorIsReported(t *testing.T) {
	_, report := Apply(MainJS, []byte("nothing to see here"), fullOptions())

	if len(report.Missing()) == 0 {
		t.Fatal("expected missing anchors to be reported")
	}
	if len(report.MissingRequired()) != 1 {
		t.Errorf("want 1 missing required patch, got %d", len(report.MissingRequired()))
	}
}

func TestHTMLInjection(t *testing.T) {
	html := []byte(`<!doctype html><html><head><title>x</title>` +
		`<meta name="viewport" content="width=device-width, initial-scale=1.0, viewport-fit=cover, maximum-scale=1.0" />` +
		`</head><body><script src="/main.js"></script></body></html>`)
	out, report := Apply(HTML, html, fullOptions())
	body := string(out)

	for _, r := range report.Missing() {
		t.Errorf("unexpected missing HTML patch %s", r.ID)
	}

	want := []string{
		`id="agy-connection-prewarm"`,
		`init.mode === "no-cors" && init.credentials === "include"`,
		`window.WebSocket = WS`,
		`id="agy-touch-action"`,
		`id="agy-safe-area"`,
		`id="agy-keyboard-detect"`,
		`id="agy-scroll-input"`,
		`div[data-testid^="conversation-row-"] div.absolute.top-0::before`,
		`function justTouched(field)`,
		`isPortrait() && justTouched(t)`,
		`matchMedia("(pointer:coarse)")`,
		`id="agy-signin-banner"`,
		`/__agy/api/signin/status`,
		`href="/apple-touch-icon.png"`,
		`<link rel="manifest" href="/manifest.webmanifest">`,
		`src="/main.js?agy=testkey"`,
		`div[data-testid="user-input-step"] div.bg-card:has(.user-input-buttons-container)`,
		`div[data-testid="user-input-step"] div.bg-card:has([data-testid="queued-decorators"])`,
		`[data-testid="user-message-actions"] {`,
		`div[data-testid="conversation-view"]`,
		`div[data-testid="mobile-layout"]`,
		`div.agy-shell`,
		`align-self: stretch !important;`,
		`function isZoomed()`,
		`if (isMobileDevice() && isPortrait())`,
		`max-height: 100% !important;`,
		`overflow-y: hidden !important;`,
		`overscroll-behavior-y: contain !important;`,
		`agy-kb-p`,
		`function chatScroller()`,
		`function checkNearBottom()`,
		`function scrollChatToBottom()`,
		`var wasNearBottom = true;`,
		`[data-testid="agent-input-box"]`,
		`transition: bottom 0.28s cubic-bezier(0.16, 1, 0.3, 1)`,
		`transition: padding-bottom 0.28s cubic-bezier(0.16, 1, 0.3, 1)`,
		`{ capture: true, passive: true }`,
		`@media (pointer: coarse) and (max-width: 768px)`,
		`@media (pointer: coarse) and (min-width: 769px)`,
		`target < 100`,
		`function isMobileDevice()`,
		`function isTextInput(el)`,
		`div.fixed.inset-0:has(> .aux-drawer-popup)`,
		`var suppressComposerUntil = 0;`,
		`[data-testid="agent-input-box"]`,
		`[data-testid="ask-question-header-text"]`,
		`[data-testid="interaction-continue-button"]`,
		`calc(var(--agy-q-height, 100vh) - var(--agy-bottom, 0px) - 160px)`,
		`html.agy-has-question`,
		`body.agy-has-question`,
		`var hasActiveQuestion = false;`,
		`function updateQuestionState()`,
		`function finishQuestion()`,
		`QUESTION_SELECTOR`,
		`div.group\/pane > div.select-none:first-child div[aria-hidden="true"].shrink-0`,
		`div.group\/pane > div.select-none:first-child > div.flex.items-center.gap-1.min-w-0`,
		`padding-left: 0.75rem !important;`,
		`root.querySelector('[data-testid="autoscroll-viewport"]')`,
		`body.agy-has-question div[data-testid="conversation-view"]`,
		`window.__agyLastCompEnd = performance.now();`,
		`window.dispatchEvent(new MouseEvent('mouseup'));`,
		`agy-line-start-nav`,
		`overflow-anchor: auto !important;`,
		`handleScrollerMutation()`,
		`agy-connection-watchdog`,
		`checkAndDismissLostConnectionBanner`,
		`checkConversationSpinnerStuck`,
	}
	for _, w := range want {
		if !strings.Contains(body, w) {
			t.Errorf("missing %s in output", w)
		}
	}

	if strings.Contains(body, "min-height: 120px") {
		t.Error("min-height: 120px was found in injected styles; this breaks the empty composer height")
	}

	if strings.Contains(body, "cv.scrollTop = cv.scrollHeight") {
		t.Error("cv.scrollTop = cv.scrollHeight was found in injected scripts; this violently scrolls the parent conversation-view")
	}

	if strings.Index(body, "agy-touch-action") > strings.Index(body, "</head>") {
		t.Error("injected styles must land inside <head>")
	}
}

func TestHTMLWithoutHeadStillInjects(t *testing.T) {
	out, report := Apply(HTML, []byte(`<div id="root"></div>`), fullOptions())
	for _, r := range report.Missing() {
		if r.ID != "cache-bust" {
			t.Errorf("unexpected missing patch %s", r.ID)
		}
	}
	if !strings.Contains(string(out), "agy-touch-action") {
		t.Error("expected injection to fall back to prepending")
	}
}

func TestCacheKeyChangesWithPatchSet(t *testing.T) {
	a := CacheKey("1.0.0", Options{MobileUX: true})
	b := CacheKey("1.0.0", Options{MobileUX: false})
	c := CacheKey("1.0.1", Options{MobileUX: true})

	if a == b {
		t.Error("cache key must change when the enabled patch set changes")
	}
	if a == c {
		t.Error("cache key must change when the version changes")
	}
	if a != CacheKey("1.0.0", Options{MobileUX: true}) {
		t.Error("cache key must be stable for identical inputs")
	}
}

func TestEveryPatchIsWellFormed(t *testing.T) {
	seen := map[string]bool{}
	targets := map[string]Target{}

	for _, p := range All() {
		if p.ID == "" {
			t.Error("every patch needs an ID")
			continue
		}
		if seen[p.ID] {
			t.Errorf("%s: duplicate patch ID", p.ID)
		}
		// Apply goes down the list once, so a patch can only build on one that came before it for the same document.
		if target, listed := targets[p.Requires]; p.Requires != "" && (!listed || target != p.Target) {
			t.Errorf("%s: requires %q, which is not listed before it for %s", p.ID, p.Requires, p.Target)
		}
		seen[p.ID] = true
		targets[p.ID] = p.Target

		if p.Desc == "" {
			t.Errorf("%s: needs a user-facing Desc", p.ID)
		}
		// Apply asks Accept about a pattern's match and about nothing else.
		if p.Accept != nil && p.Kind != Regexp {
			t.Errorf("%s: Accept is for regexp patches", p.ID)
		}

		switch p.Kind {
		case Literal:
			if p.Find == "" {
				t.Errorf("%s: literal patch needs Find", p.ID)
			}
		case Regexp:
			if p.FindRe == nil {
				t.Errorf("%s: regexp patch needs FindRe", p.ID)
			}
			if regexpFixtures[p.ID] == "" {
				t.Errorf("%s: regexp patch needs an entry in regexpFixtures", p.ID)
			}
		case InjectHead:
			if p.Replace == "" && p.ReplaceFn == nil {
				t.Errorf("%s: injection needs content", p.ID)
			}
		}
	}
}

func TestAdaptiveCrossVersionCompatibility(t *testing.T) {
	v210Fixtures := map[string]string{
		"mobile-conversation-row-actions":          `className:Pm("absolute top-0 bottom-0 -right-1 pl-6 flex items-center justify-end gap-0.5 z-10",w?"hidden":ua?"opacity-100":"opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 focus-within:opacity-100")`,
		"mobile-user-message-actions":              `className:"absolute bottom-0.5 right-0.5 flex flex-row items-center p-1 rounded-full opacity-0 pointer-events-none group-hover/user-input-step:opacity-100 group-hover/user-input-step:pointer-events-auto transition-all bg-card user-input-buttons-shadow user-input-buttons-container"`,
		"mobile-kebab-menu-pin-archive":            `const dlb=({cascadeId:a,onDeleteClick:b,onRenameClick:c,onMarkAsReadClick:d,isUnread:f,onViewDebugClick:g})=>G.createElement(HL,{side:"bottom",align:"start",className:"min-w-[180px]",finalFocus:!1},G.createElement(IL,{onClick:c,"data-testid":"conversation-rename-menu-item"},G.createElement(U,{name:"edit",size:16,className:"text-secondary-foreground shrink-0"}),G.createElement("span",null,"Rename")),`,
		"mobile-kebab-wrapper-pin-archive":         `var elb=({cascadeId:a,onDeleteClick:b,onRenameClick:c,onMarkAsReadClick:d,isUnread:f,onOpenChange:g,onViewDebugClick:h})=>G.createElement(FL,{onOpenChange:g},G.createElement(GL,{asChild:!0},G.createElement(Ky,{variant:"ghost",size:"icon","aria-label":"More options","data-testid":"conversation-kebab",onClick:k=>void k.stopPropagation()},G.createElement(U,{name:"more_vert",size:16}))),G.createElement(dlb,{cascadeId:a,onDeleteClick:b,onRenameClick:c,onMarkAsReadClick:d,isUnread:f,onViewDebugClick:h}));`,
		"mobile-kebab-call-pin-archive":            `G.createElement(elb,{cascadeId:a,onDeleteClick:()=>{sa(!0)},onRenameClick:hb,onMarkAsReadClick:vb?ja:pa,isUnread:vb,onOpenChange:Ca})`,
		"question-modal-write-in-radio":            `value:"__write_in__",checked:e,onChange:()=>{var D=!e;m(D);D&&(a.isMultiSelect||k())}`,
		"question-modal-write-in-focus":            `onClick:()=>{e||(m(!0),a.isMultiSelect||k())},onChange:D=>{l(D.target.value)}`,
		"question-modal-prevent-radio-focus-steal": `if(!a.isMultiSelect&&!e&&b.length>0){let D=A.current.get(b[0]);D&&D.focus()}`,
	}

	v211Fixtures := map[string]string{
		"mobile-conversation-row-actions":          `className:$l("absolute top-0 bottom-0 -right-1 pl-6 flex items-center justify-end gap-0.5 z-10",v?"hidden":Ka?"opacity-100":"opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 focus-within:opacity-100")`,
		"mobile-user-message-actions":              `className:"absolute bottom-0.5 right-0.5 flex flex-row items-center p-1 rounded-full opacity-0 pointer-events-none group-hover/user-input-step:opacity-100 group-hover/user-input-step:pointer-events-auto transition-all bg-card user-input-buttons-shadow user-input-buttons-container"`,
		"mobile-kebab-menu-pin-archive":            `const dlb=({cascadeId:a,onDeleteClick:b,onRenameClick:c,onMarkAsReadClick:d,isUnread:f,onViewDebugClick:g})=>G.createElement(HL,{side:"bottom",align:"start",className:"min-w-[180px]",finalFocus:!1},G.createElement(IL,{onClick:c,"data-testid":"conversation-rename-menu-item"},G.createElement(U,{name:"edit",size:16,className:"text-secondary-foreground shrink-0"}),G.createElement("span",null,"Rename")),`,
		"mobile-kebab-wrapper-pin-archive":         `var ynb=y.memo(function({cascadeId:a,onDeleteClick:b,onRenameClick:c,onMarkAsReadClick:e,isUnread:f,onOpenChange:g,onViewDebugClick:h}){return y.createElement(PK,{onOpenChange:g},y.createElement(QK,{asChild:!0},y.createElement(CA,{variant:"ghost",size:"icon","aria-label":"More options","data-testid":"conversation-kebab",onClick:k=>void k.stopPropagation()},y.createElement(T,{name:"more_vert",size:16}))),y.createElement(xnb,{cascadeId:a,onDeleteClick:b,onRenameClick:c,onMarkAsReadClick:e,isUnread:f,` + "\n" + `onViewDebugClick:h}))});`,
		"mobile-kebab-call-pin-archive":            `y.createElement(ynb,` + "\n" + `{cascadeId:a,onDeleteClick:Ia,onRenameClick:va,onMarkAsReadClick:tb?ra:ma,isUnread:tb,onOpenChange:Ja})`,
		"question-modal-write-in-radio":            `value:"__write_in__",checked:e,onChange:()=>{var D=!e;m(D);D&&(a.isMultiSelect||k())}`,
		"question-modal-write-in-focus":            `onClick:()=>{e||(m(!0),a.isMultiSelect||k())},onChange:D=>{l(D.target.value)}`,
		"question-modal-prevent-radio-focus-steal": `if(!a.isMultiSelect&&!e&&b.length>0){let D=A.current.get(b[0]);D&&D.focus()}`,
	}

	v212Fixtures := map[string]string{
		"mobile-user-message-actions":              `className:"absolute bottom-0.5 right-0.5 flex flex-row items-center p-1 rounded-full opacity-0 pointer-events-none group-hover/user-input-step:opacity-100 group-hover/user-input-step:pointer-events-auto transition-all bg-card user-input-buttons-shadow user-input-buttons-container select-none"`,
		"question-modal-write-in-radio":            `value:"__write_in__",checked:e,onChange:()=>{var D=!e;m(D);D&&(a.isMultiSelect||k())}`,
		"question-modal-write-in-focus":            `onClick:()=>{e||(m(!0),a.isMultiSelect||k())},onChange:D=>{l(D.target.value)}`,
		"question-modal-prevent-radio-focus-steal": `if(!a.isMultiSelect&&!e&&b.length>0){let D=A.current.get(b[0]);D&&D.focus()}`,
	}

	v213Fixtures := map[string]string{
		"mobile-titlebar-delete-hook":              `var {handleArchive:a,handleRestore:b,handlePin:c,handleUnpin:e,isArchiveSupported:f,handleShare:g,showShareModal:h,shareUrl:k,handleCloseShareModal:l,onShare:m}=n(p??"")`,
		"mobile-titlebar-delete-modal":             `c=wAb({cascadeId:a,paneId:b,includeRemoveFromSplit:!1});return f.length>0||g.length>0||h.length>0||k.length>0?z.createElement(z.Fragment,null,`,
		"question-modal-prevent-radio-focus-steal": `if(document.hasFocus()&&!a.isMultiSelect&&!e&&b.length>0){let D=A.current.get(b[0]);D&&D.focus()}`,
		"autoscroll-distance-fix":                  `return E?(B.current?B.current(E):E.scrollHeight-E.clientHeight-E.scrollTop)<=a:!1`,
		"mobile-new-convo-view":                    `const KLb=()=>{var a=UL(),b=bU();return(0,z.useCallback)((c,e)=>{b(aU.map(f=>({trigger:f,ran:!1})));a(c,{section:e})},[a,b])};` + "\n" + `var LLb=()=>{var a=KLb(),{q:b}=xL({strict:!1});F1("MOBILE_HOME_VIEW");return z.createElement("div",{className:"w-full h-full flex flex-col min-h-0 animate-fade-in"},z.createElement("div",{className:"flex-1 min-h-0 overflow-y-auto flex flex-col gap-6 pt-3"},z.createElement(JLb,{surface:"background"})),`,
	}

	v214Fixtures := map[string]string{
		"mobile-titlebar-delete-hook":              `var {handleArchive:u,handleRestore:v,handlePin:w,handleUnpin:x,isArchiveSupported:A,handleShare:B,showShareModal:C,` + "\n" + `shareUrl:D,handleCloseShareModal:E,onShare:F}=fW(t??"")`,
		"mobile-titlebar-delete-modal":             `c=isb({cascadeId:t,paneId:c,includeRemoveFromSplit:!1});return h.length>0||c.length>0||g.length>0||b.length>0||f?z.createElement(z.Fragment,null,`,
		"question-modal-prevent-radio-focus-steal": `if(document.hasFocus()&&!a.isMultiSelect&&!e&&b.length>0){let D=A.current.get(b[0]);D&&D.focus()}`,
		"autoscroll-distance-fix":                  `return E?(B.current?B.current(E):E.scrollHeight-E.clientHeight-E.scrollTop)<=a:!1`,
	}

	versions := map[string]map[string]string{
		"2.10.0": v210Fixtures,
		"2.11.0": v211Fixtures,
		"2.12.0": v212Fixtures,
		"2.13.0": v213Fixtures,
		"2.14.0": v214Fixtures,
	}

	patches := All()
	patchMap := make(map[string]Patch)
	for _, p := range patches {
		patchMap[p.ID] = p
	}

	for ver, fixs := range versions {
		for id, snippet := range fixs {
			p, ok := patchMap[id]
			if !ok {
				t.Fatalf("[%s] patch %s not found in All()", ver, id)
			}
			if p.FindRe == nil {
				t.Fatalf("[%s] patch %s is not regexp", ver, id)
			}
			if !p.FindRe.MatchString(snippet) {
				t.Errorf("[%s] patch %s failed to match snippet: %s", ver, id, snippet)
			}
		}
	}
}

func TestAllGoFilesAreGofmtFormatted(t *testing.T) {
	cmd := exec.Command("gofmt", "-l", "../..")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("failed to run gofmt: %v", err)
	}
	unformatted := strings.TrimSpace(string(out))
	if unformatted != "" {
		t.Errorf("The following Go files are not formatted with gofmt:\n%s", unformatted)
	}
}

func TestTextInputFilterLogic(t *testing.T) {
	out, _ := Apply(HTML, []byte("<head></head><body></body>"), fullOptions())
	body := string(out)

	patternRe := regexp.MustCompile(`/(\^\([^/]+\)\$)/`)
	matches := patternRe.FindStringSubmatch(body)
	if len(matches) < 2 {
		t.Fatalf("failed to find text input filter pattern in injected script")
	}

	re, err := regexp.Compile(matches[1])
	if err != nil {
		t.Fatalf("invalid regex pattern %q extracted from script: %v", matches[1], err)
	}

	excluded := []string{"radio", "checkbox", "button", "submit", "reset", "file", "range", "color", "hidden", "image"}
	for _, typ := range excluded {
		if !re.MatchString(typ) {
			t.Errorf("expected %q to be excluded from text input list", typ)
		}
	}

	allowed := []string{"text", "search", "email", "password", "number", "tel", "url"}
	for _, typ := range allowed {
		if re.MatchString(typ) {
			t.Errorf("expected %q to be allowed as text input", typ)
		}
	}
}

func TestConnectionWatchdogScriptIntegrity(t *testing.T) {
	out, _ := Apply(HTML, []byte("<head></head><body></body>"), fullOptions())
	body := string(out)

	requiredGuards := []string{
		"activePingPromise",
		"MAX_RELOAD_ATTEMPTS = 2",
		`sessionStorage.getItem("agy_stuck_reload_count")`,
		`sessionStorage.removeItem("agy_stuck_reload_count")`,
		`sessionStorage.removeItem("agy_stuck_reload")`,
		`window.location.href = "/"`,
		`isConvoRoute`,
		`window.location.pathname.startsWith("/c/")`,
		`document.querySelector('[contenteditable="true"]')`,
		`data.available === false`,
		`now - lastPingSuccess < 3000`,
		`now - lastNetworkActivity < 5000`,
		`now - stuckTimerStart > 30000`,
		`now - lastReload > 30000`,
		`window.__agyFetchActivityTracked`,
		`res.body.getReader`,
		`window.__agyWsActivityTracked`,
		`new Proxy(window.WebSocket, {`,
		`Reflect.construct(target, args, newTarget)`,
		`d.length < 512 && wsControlFrameRe.test(d)`,
		`requestAnimationFrame`,
		`e.isComposing || e.keyCode === 229`,
		`b.style.removeProperty("display")`,
		`checkEmptyRootStuck`,
		`emptyRootTimerStart`,
		`agy_empty_root_reload_count`,
		`now - emptyRootTimerStart > 15000`,
	}

	for _, guard := range requiredGuards {
		if !strings.Contains(body, guard) {
			t.Errorf("missing watchdog safety guard %q in injected HTML", guard)
		}
	}

	// Ensure characterData is omitted from observer options to prevent token streaming jank
	watchdogRe := regexp.MustCompile(`watchdogObserver\.observe\([^,]+,\s*\{([^}]+)\}\)`)
	matches := watchdogRe.FindStringSubmatch(body)
	if len(matches) < 2 {
		t.Fatalf("failed to locate watchdogObserver.observe in injected script")
	}
	if strings.Contains(matches[1], "characterData") {
		t.Errorf("watchdogObserver should not observe characterData: %s", matches[1])
	}

	// Verify that window.location.reload() is strictly wrapped inside pingServer callback
	if !strings.Contains(body, "pingServer(function () {") || !strings.Contains(body, "window.location.reload();") {
		t.Errorf("window.location.reload() must be protected inside pingServer callback")
	}
}

func TestTopSentinelGuardAndFetchInterceptor(t *testing.T) {
	out, _ := Apply(HTML, []byte("<head></head><body></body>"), fullOptions())
	body := string(out)

	requiredGuards := []string{
		"handleScrollerMutation",
		"targetTop = lastScrollTop + delta",
		"sc.scrollTop = targetTop",
		"chatScroller",
	}

	for _, guard := range requiredGuards {
		if !strings.Contains(body, guard) {
			t.Errorf("missing top scroll prepend anchoring element %q in injected HTML", guard)
		}
	}
}

func TestAuthServiceLoginRedirectPatch(t *testing.T) {
	classInput := `async loginWithRedirect(a){var b=d,c=d;try{`
	if !authServiceLoginRedirectRe.MatchString(classInput) {
		t.Fatalf("authServiceLoginRedirectRe failed to match class method")
	}
	classReplaced := authServiceLoginRedirectRe.ReplaceAllString(classInput, `async loginWithRedirect($1){window.location.href="/__agy/signin";return;`)
	if classReplaced != `async loginWithRedirect(a){window.location.href="/__agy/signin";return;var b=d,c=d;try{` {
		t.Fatalf("unexpected class replacement: %s", classReplaced)
	}

	flowInput := `async showLoginFlow(){this._onDidRequestLoginFlow.fire()}`
	if !authServiceShowLoginFlowRe.MatchString(flowInput) {
		t.Fatalf("authServiceShowLoginFlowRe failed to match showLoginFlow method")
	}
	flowReplaced := authServiceShowLoginFlowRe.ReplaceAllString(flowInput, `async showLoginFlow(){window.location.href="/__agy/signin";return;`)
	if flowReplaced != `async showLoginFlow(){window.location.href="/__agy/signin";return;this._onDidRequestLoginFlow.fire()}` {
		t.Fatalf("unexpected showLoginFlow replacement: %s", flowReplaced)
	}

	stubInput := `const auth={loginWithRedirect:async()=>{console.log("[AuthService] loginWithRedirect")},showLoginFlow:async()=>{console.log("[AuthService] showLoginFlow")}};`
	if !authServiceStubLoginRedirectRe.MatchString(stubInput) {
		t.Fatalf("authServiceStubLoginRedirectRe failed to match stub input")
	}
	stubReplaced := authServiceStubLoginRedirectRe.ReplaceAllString(stubInput, `loginWithRedirect:async()=>{window.location.href="/__agy/signin"},showLoginFlow:async()=>{window.location.href="/__agy/signin"}`)
	expected := `const auth={loginWithRedirect:async()=>{window.location.href="/__agy/signin"},showLoginFlow:async()=>{window.location.href="/__agy/signin"}};`
	if stubReplaced != expected {
		t.Fatalf("unexpected stub replacement output: %s", stubReplaced)
	}
}

func TestSettingsRestoreCustomizationsPatch(t *testing.T) {
	settingsInput := `h.length>0&&k.set(l.screen,{sections:h})):k.set(l.screen,h);h=k}else h=g;g=l=>{if(!b)return l;l=new Map(l);l.delete("Customizations");` + "\n" + `return l};if(!c.size)return g(h);`
	if !settingsRestoreCustomizationsRe.MatchString(settingsInput) {
		t.Fatalf("settingsRestoreCustomizationsRe failed to match settings filter input")
	}
	settingsReplaced := settingsRestoreCustomizationsRe.ReplaceAllString(settingsInput, `${1}=${2}=>${2};`)
	if !strings.Contains(settingsReplaced, `h=k}else h=g;g=l=>l;if(!c.size)return g(h);`) {
		t.Fatalf("unexpected settings restore replacement output: %s", settingsReplaced)
	}
}

func TestUploaderScriptDropBehavior(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	script := strings.TrimSuffix(strings.TrimPrefix(uploaderScript, "<script>"), "</script>")
	harness := `
const assert = require("assert");
const listeners = {};
let mouseupCount = 0;
let dragleaveNullCount = 0;
let upstreamDropCount = 0;
let uploadedBatches = [];

global.Event = class Event {
  constructor(type) {
    this.type = type;
    this.defaultPrevented = false;
    this._stopped = false;
    this._immediateStopped = false;
  }
  preventDefault() { this.defaultPrevented = true; }
  stopPropagation() { this._stopped = true; }
  stopImmediatePropagation() { this._stopped = true; this._immediateStopped = true; }
};
global.MouseEvent = class MouseEvent extends global.Event {};
global.DragEvent = class DragEvent extends global.Event {
  constructor(type, init) {
    super(type);
    this.relatedTarget = init && "relatedTarget" in init ? init.relatedTarget : undefined;
  }
};

global.window = {
  location: { search: "", pathname: "/c/test-convo" },
  addEventListener(type, fn, capture) {
    if (!listeners[type]) listeners[type] = [];
    listeners[type].push({ fn, capture: Boolean(capture) });
  },
  dispatchEvent(ev) {
    if (ev.type === "mouseup") mouseupCount++;
    if (ev.type === "dragleave" && ev.relatedTarget === null) dragleaveNullCount++;
    const list = (listeners[ev.type] || []).slice();
    for (const entry of list.filter(x => x.capture)) {
      entry.fn(ev);
      if (ev._immediateStopped) return !ev.defaultPrevented;
    }
    if (ev._stopped) return !ev.defaultPrevented;
    for (const entry of list.filter(x => !x.capture)) {
      entry.fn(ev);
      if (ev._immediateStopped) return !ev.defaultPrevented;
    }
    return !ev.defaultPrevented;
  }
};
global.document = {
  getElementById() { return null; },
  createElement() { return { style: {}, appendChild() {}, addEventListener() {} }; },
  body: { appendChild() {} }
};

` + script + `

// Register stand-in upstream bubble drop listener (like m5a) and substitute __agyUpload
window.addEventListener("drop", () => { upstreamDropCount++; }, false);
window.__agyUpload = (files) => { uploadedBatches.push(Array.from(files)); };

function fireDrop(files, items) {
  const ev = new Event("drop");
  ev.dataTransfer = { files, items: items || [] };
  window.dispatchEvent(ev);
  return ev;
}

// 1. Small image (<= 1MB): only upstream drop runs, custom uploader does not run
uploadedBatches = [];
upstreamDropCount = 0;
fireDrop([{ name: "small.png", type: "image/png", size: 200 * 1024 }]);
assert.strictEqual(uploadedBatches.length, 0, "small image should not trigger custom upload");
assert.strictEqual(upstreamDropCount, 1, "small image should reach upstream drop listener");

// 2. Large image (> 1MB): only upstream drop runs (upstream compresses via canvas), custom uploader does not run
uploadedBatches = [];
upstreamDropCount = 0;
fireDrop([
  { name: "large.png", type: "image/png", size: 5 * 1024 * 1024 },
  { name: "photo.jpg", type: "image/jpeg", size: 3 * 1024 * 1024 }
]);
assert.strictEqual(uploadedBatches.length, 0, "large native images must not trigger duplicate custom upload");
assert.strictEqual(upstreamDropCount, 1, "large native images must reach upstream drop listener");

// 3. Files within 2.28.0 native limits (<= 1MB text, <= 10MB PDF/doc, <= 20MB zip/other): upstream drop runs, custom uploader does not intercept
uploadedBatches = [];
upstreamDropCount = 0;
fireDrop([
  { name: "bundle.zip", type: "application/zip", size: 4 * 1024 * 1024 },
  { name: "notes.txt", type: "text/plain", size: 200 * 1024 },
  { name: "report.pdf", type: "application/pdf", size: 5 * 1024 * 1024 }
]);
assert.strictEqual(uploadedBatches.length, 0, "files within native size limits should reach upstream drop handler");
assert.strictEqual(upstreamDropCount, 1, "files within native size limits should reach upstream drop listener");

// 4. Oversized file exceeding native limit (> 20MB zip or > 1MB text): custom uploader runs, propagation to upstream is stopped, overlays are dismissed
uploadedBatches = [];
upstreamDropCount = 0;
mouseupCount = 0;
dragleaveNullCount = 0;
const archiveFile = { name: "huge-bundle.zip", type: "application/zip", size: 25 * 1024 * 1024 };
const dropEv = fireDrop([archiveFile]);
assert.strictEqual(uploadedBatches.length, 1, "oversized file should trigger custom upload");
assert.strictEqual(uploadedBatches[0].length, 1);
assert.strictEqual(uploadedBatches[0][0].name, "huge-bundle.zip");
assert.strictEqual(upstreamDropCount, 0, "stopPropagation must prevent upstream drop listener from running simultaneously");
assert.strictEqual(dropEv.defaultPrevented, true, "drop event must be defaultPrevented");
assert.ok(mouseupCount >= 1, "mouseup must be dispatched to reset context drop overlay");
assert.ok(dragleaveNullCount >= 1, "dragleave with relatedTarget:null must be dispatched to reset media drop overlay");

// 5. Mixed native image + oversized file drop (including empty MIME .log): streams only the oversized file once, marks it in __agyHandledFiles, and lets upstream drop handler run for the native image
uploadedBatches = [];
upstreamDropCount = 0;
const mixedImage = { name: "photo.png", type: "image/png", size: 500 * 1024 };
const mixedHugeLog = { name: "huge.log", type: "", size: 3 * 1024 * 1024 };
fireDrop([mixedImage, mixedHugeLog]);
assert.strictEqual(uploadedBatches.length, 1, "mixed drop should stream oversized file immediately");
assert.strictEqual(uploadedBatches[0].length, 1, "mixed drop must not include native image in custom upload");
assert.strictEqual(uploadedBatches[0][0].name, "huge.log");
assert.strictEqual(Boolean(window.__agyHandledFiles && window.__agyHandledFiles.has(mixedHugeLog)), true, "oversized file must be tracked in __agyHandledFiles to prevent duplicate icb fallback");
assert.strictEqual(upstreamDropCount, 1, "mixed drop must reach upstream drop listener for the native image");

// 6. Directory drop & directory + oversized file mixed drop: custom uploader must ignore directories and let upstream zip handler run
uploadedBatches = [];
upstreamDropCount = 0;
fireDrop(
  [{ name: "my-folder", type: "", size: 0 }],
  [{ kind: "file", webkitGetAsEntry: () => ({ isDirectory: true, name: "my-folder" }) }]
);
assert.strictEqual(uploadedBatches.length, 0, "directory drop must not trigger custom file upload");
assert.strictEqual(upstreamDropCount, 1, "directory drop must reach upstream folder zip listener");

uploadedBatches = [];
upstreamDropCount = 0;
const folderPlusHugeZip = { name: "archive.zip", type: "application/zip", size: 25 * 1024 * 1024 };
fireDrop(
  [{ name: "my-folder", type: "", size: 0 }, folderPlusHugeZip],
  [
    { kind: "file", webkitGetAsEntry: () => ({ isDirectory: true, name: "my-folder" }) },
    { kind: "file", webkitGetAsEntry: () => ({ isDirectory: false, name: "archive.zip" }) }
  ]
);
assert.strictEqual(uploadedBatches.length, 1, "oversized file dropped alongside directory should stream");
assert.strictEqual(uploadedBatches[0][0].name, "archive.zip");
assert.strictEqual(upstreamDropCount, 1, "directory drop alongside oversized file must still reach upstream folder zip listener");

// 7. Multiple files whose individual sizes are <= 20MB but cumulative non-image size exceeds 20MB: excess files stream automatically
uploadedBatches = [];
upstreamDropCount = 0;
const zipA = { name: "part1.zip", type: "application/zip", size: 12 * 1024 * 1024 };
const zipB = { name: "part2.zip", type: "application/zip", size: 12 * 1024 * 1024 };
fireDrop([zipA, zipB]);
assert.strictEqual(uploadedBatches.length, 1, "cumulative >20MB batch should stream excess file");
assert.strictEqual(uploadedBatches[0].length, 1);
assert.strictEqual(uploadedBatches[0][0].name, "part2.zip");
assert.strictEqual(upstreamDropCount, 1, "first file within 20MB budget should still reach upstream drop listener");

// 8. Extensionless Dockerfile > 1MB is recognized as text and streamed
uploadedBatches = [];
upstreamDropCount = 0;
fireDrop([{ name: "Dockerfile", type: "", size: 2 * 1024 * 1024 }]);
assert.strictEqual(uploadedBatches.length, 1, "Dockerfile > 1MB should stream via custom uploader");
assert.strictEqual(uploadedBatches[0][0].name, "Dockerfile");
assert.strictEqual(upstreamDropCount, 0);

// 9. __agyPartitionFiles respects remaining native slot count (maxSlots)
uploadedBatches = [];
const f1 = { name: "a.txt", type: "text/plain", size: 100 };
const f2 = { name: "b.txt", type: "text/plain", size: 100 };
const f3 = { name: "c.txt", type: "text/plain", size: 100 };
const kept = window.__agyPartitionFiles([f1, f2, f3], 2, 0);
assert.strictEqual(kept.length, 2, "only maxSlots files should be kept for native attachment");
assert.strictEqual(uploadedBatches.length, 1, "overflow file beyond maxSlots should be streamed");
assert.strictEqual(uploadedBatches[0][0].name, "c.txt");

// 10. Multi-batch cumulative 20MB tracking across separate drops/selections (including intermediate 0-count re-render during async arrayBuffer)
uploadedBatches = [];
upstreamDropCount = 0;
window.__agySyncMediaState(0, 5, true);
const batch1File = { name: "batch1.zip", type: "application/zip", size: 14 * 1024 * 1024 };
fireDrop([batch1File]);
assert.strictEqual(uploadedBatches.length, 0, "first 14MB zip should fit native budget");
assert.strictEqual(upstreamDropCount, 1);
assert.strictEqual(window.__agyShouldStreamSingle(batch1File, 0, 5), false, "__agyShouldStreamSingle should consume reservation and keep 14MB in-flight");
// Simulate React re-render from setIsDraggingMedia(false) while Za.length (b) is still 0 during async arrayBuffer()
window.__agySyncMediaState(0, 5);
// Now arrayBuffer() completes and Za.length becomes 1
window.__agySyncMediaState(1, 5);
fireDrop([{ name: "batch2.zip", type: "application/zip", size: 10 * 1024 * 1024 }]);
assert.strictEqual(uploadedBatches.length, 1, "second 10MB zip exceeding 20MB cumulative budget should stream even after intermediate 0-count re-render");
assert.strictEqual(uploadedBatches[0][0].name, "batch2.zip");
assert.strictEqual(upstreamDropCount, 1, "second drop should be stopped from reaching upstream");

// 11. Fingerprint deduplication prevents duplicate upload even if DataTransfer recreates File wrapper instance
uploadedBatches = [];
window.__agySyncMediaState(0, 5, true);
const origLog = { name: "trace.log", type: "", size: 2 * 1024 * 1024, lastModified: 1700000000 };
const clonedLog = { name: "trace.log", type: "", size: 2 * 1024 * 1024, lastModified: 1700000000 };
const img = { name: "pic.png", type: "image/png", size: 100 * 1024, lastModified: 1700000000 };
fireDrop([img, origLog]);
assert.strictEqual(uploadedBatches.length, 1, "capture drop streams origLog once");
const partitioned = window.__agyPartitionFiles([img, clonedLog], 5, 0);
assert.strictEqual(uploadedBatches.length, 1, "__agyPartitionFiles must not re-upload cloned File with matching fingerprint");
assert.strictEqual(partitioned.length, 1);
assert.strictEqual(partitioned[0].name, "pic.png");
`

	if out, err := exec.Command(node, "-e", harness).CombinedOutput(); err != nil {
		t.Fatalf("uploaderScript drop harness failed: %v\n%s", err, out)
	}
}

func TestUploaderScriptChunkedUploadAndLexicalInsertion(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}

	script := strings.TrimSuffix(strings.TrimPrefix(uploaderScript, "<script>"), "</script>")
	harness := `
const assert = require("assert");
const listeners = {};
const docListeners = {};

global.Event = class Event {
  constructor(type, init) {
    this.type = type;
    this.bubbles = Boolean(init && init.bubbles);
    this.cancelable = Boolean(init && init.cancelable);
    this.defaultPrevented = false;
  }
  preventDefault() { this.defaultPrevented = true; }
  stopPropagation() {}
  stopImmediatePropagation() {}
};
global.InputEvent = class InputEvent extends global.Event {
  constructor(type, init) {
    super(type, init);
    this.inputType = init && init.inputType || "";
    this.data = init && init.data || "";
  }
};
global.MouseEvent = class MouseEvent extends global.Event {};
global.DragEvent = class DragEvent extends global.Event {};

global.FormData = class FormData {
  constructor() { this.entries = []; }
  append(k, v, filename) { this.entries.push({ k, v, filename }); }
  get(k) {
    const found = this.entries.find(e => e.k === k);
    return found ? found.v : null;
  }
};

let xhrRequests = [];
let xhrHandler = null;
global.XMLHttpRequest = class XMLHttpRequest {
  constructor() {
    this.upload = {};
    this.status = 0;
    this.responseText = "";
    this.timeout = 0;
  }
  open(method, url) {
    this.method = method;
    this.url = url;
  }
  send(body) {
    const req = { method: this.method, url: this.url, body, xhr: this };
    xhrRequests.push(req);
    if (xhrHandler) xhrHandler(req);
  }
};

let activeEditorEl = null;
global.window = {
  __agyChunkSize: 64,
  __agyRetryDelayMs: 0,
  location: { search: "?project=firmware", pathname: "/c/convo-origin" },
  addEventListener(type, fn) {
    if (!listeners[type]) listeners[type] = [];
    listeners[type].push(fn);
  },
  dispatchEvent(ev) {
    for (const fn of (listeners[ev.type] || [])) fn(ev);
    return !ev.defaultPrevented;
  }
};

global.document = {
  hidden: true,
  hasFocus() { return false; },
  addEventListener(type, fn) {
    if (!docListeners[type]) docListeners[type] = [];
    docListeners[type].push(fn);
  },
  execCommand() {
    // Simulate background / unfocused browser tab where execCommand('insertText') fails
    return false;
  },
  querySelector(sel) {
    if (sel.includes("contenteditable")) return activeEditorEl;
    return null;
  },
  getElementById() { return null; },
  createElement() {
    return {
      style: {},
      appendChild() {},
      remove() {},
      addEventListener() {}
    };
  },
  body: { appendChild() {} }
};

// Immediate setTimeout for deterministic synchronous test execution of retries
const origSetTimeout = global.setTimeout;
global.setTimeout = (fn, ms) => {
  if (ms === 0) {
    fn();
    return 0;
  }
  return origSetTimeout(fn, Math.min(ms, 5));
};

` + script + `

// Set up a mock Lexical editor on the composer element
let lexicalBuffer = "";
function createMockLexicalComposer() {
  const paragraphNode = {
    selectEnd() {
      return {
        insertText(txt) {
          lexicalBuffer += txt;
        }
      };
    }
  };
  const rootNode = {
    getTextContent() { return lexicalBuffer; },
    getLastChild() { return paragraphNode; },
    selectEnd() { return paragraphNode.selectEnd(); }
  };
  const editorState = {
    _selection: null,
    _nodeMap: new Map([["root", rootNode]])
  };
  return {
    innerText: "\n",
    focus() {},
    dispatchEvent() { return true; },
    __lexicalEditor: {
      _pendingEditorState: editorState,
      getEditorState() { return editorState; },
      focus() {},
      update(fn) { fn(); }
    }
  };
}

activeEditorEl = createMockLexicalComposer();

// 1. Test multi-chunk upload (150 bytes with 64-byte chunk size -> 3 chunks: 64, 64, 22)
//    with a transient 502 error on chunk 1 attempt 0, verifying retry and Lexical insertion while unfocused
xhrRequests = [];
let chunk1FailedOnce = false;
xhrHandler = (req) => {
  if (req.method === "POST") {
    const idx = Number(req.body.get("chunkIndex"));
    const total = Number(req.body.get("totalChunks"));
    if (idx === 1 && !chunk1FailedOnce) {
      chunk1FailedOnce = true;
      req.xhr.status = 502;
      req.xhr.onload();
      return;
    }
    req.xhr.status = 200;
    req.xhr.responseText = JSON.stringify({
      success: true,
      fileName: "216.30.11.225.rom",
      relativePath: idx === total - 1 ? "uploads/convo-origin/216.30.11.225.rom" : "",
      size: (idx + 1) * 64
    });
    req.xhr.onload();
  }
};

const fakeRomBytes = Buffer.alloc(150, 0x41);
const fakeRomFile = {
  name: "216.30.11.225.rom",
  size: fakeRomBytes.length,
  type: "application/octet-stream",
  slice(start, end) {
    return fakeRomBytes.subarray(start, end);
  }
};

window.__agyUpload([fakeRomFile]);

// Expect 4 POST requests: chunk 0, chunk 1 (502), chunk 1 (retry 200), chunk 2 (200)
assert.strictEqual(xhrRequests.length, 4, "expected 4 XHR requests including 1 retry");
assert.strictEqual(xhrRequests[0].body.get("chunkIndex"), "0");
assert.strictEqual(xhrRequests[0].body.get("totalChunks"), "3");
assert.strictEqual(xhrRequests[0].body.get("chunkOffset"), "0");
assert.strictEqual(xhrRequests[0].body.get("file").length, 64);

assert.strictEqual(xhrRequests[1].body.get("chunkIndex"), "1");
assert.strictEqual(xhrRequests[1].body.get("chunkOffset"), "64");

assert.strictEqual(xhrRequests[2].body.get("chunkIndex"), "1");
assert.strictEqual(xhrRequests[2].body.get("chunkOffset"), "64");
assert.strictEqual(xhrRequests[2].body.get("file").length, 64);

assert.strictEqual(xhrRequests[3].body.get("chunkIndex"), "2");
assert.strictEqual(xhrRequests[3].body.get("chunkOffset"), "128");
assert.strictEqual(xhrRequests[3].body.get("file").length, 22);

assert.strictEqual(
  lexicalBuffer,
  "uploads/convo-origin/216.30.11.225.rom ",
  "Lexical editor must receive uploaded file path even when document.hasFocus() is false and execCommand fails"
);

// 2. Test cross-conversation navigation during upload: path is queued until user returns to origin conversation
window.location.pathname = "/c/other-convo";
let otherConvoBuffer = "";
activeEditorEl = {
  innerText: "",
  focus() {},
  dispatchEvent() { return true; },
  __lexicalEditor: {
    _pendingEditorState: {
      _nodeMap: new Map([["root", {
        getTextContent() { return otherConvoBuffer; },
        getLastChild() { return { selectEnd() { return { insertText(t) { otherConvoBuffer += t; } }; } }; }
      }]])
    },
    update(fn) { fn(); }
  }
};

const insertedImmediately = window.__agyInsertPromptPath("uploads/convo-origin/second.rom", "convo-origin");
assert.strictEqual(insertedImmediately, false, "must not insert into a different active conversation");
assert.strictEqual(otherConvoBuffer, "", "other conversation composer must remain untouched");

// Navigate back to origin conversation and fire popstate
window.location.pathname = "/c/convo-origin";
activeEditorEl = createMockLexicalComposer();
window.dispatchEvent(new Event("popstate"));
assert.strictEqual(
  lexicalBuffer,
  "uploads/convo-origin/216.30.11.225.rom uploads/convo-origin/second.rom ",
  "queued path must be flushed into origin conversation composer upon return"
);

// 3. Test permanent chunked upload failure sends DELETE to clean up server staging file
xhrRequests = [];
xhrHandler = (req) => {
  if (req.method === "POST") {
    req.xhr.status = 400;
    req.xhr.onload();
  }
};
window.__agyUpload([fakeRomFile]);
const deleteReqs = xhrRequests.filter(r => r.method === "DELETE");
assert.strictEqual(deleteReqs.length, 1, "failed chunked upload must send DELETE to clean up staging file");
assert.ok(deleteReqs[0].url.includes("uploadId="), "DELETE request must include uploadId");

// 4. Test upload started on new conversation view ("/") does not leak into "/c/other-convo"
window.location.pathname = "/";
xhrRequests = [];
xhrHandler = (req) => {
  if (req.method === "POST") {
    // While upload is in flight, user navigates from "/" to "/c/other-convo"
    window.location.pathname = "/c/other-convo";
    req.xhr.status = 200;
    req.xhr.responseText = JSON.stringify({
      success: true,
      fileName: "home.rom",
      relativePath: "uploads/temp/home.rom",
      size: 10
    });
    req.xhr.onload();
  }
};
otherConvoBuffer = "";
activeEditorEl = {
  innerText: "",
  focus() {},
  dispatchEvent() { return true; },
  __lexicalEditor: {
    _pendingEditorState: {
      _nodeMap: new Map([["root", {
        getTextContent() { return otherConvoBuffer; },
        getLastChild() { return { selectEnd() { return { insertText(t) { otherConvoBuffer += t; } }; } }; }
      }]])
    },
    update(fn) { fn(); }
  }
};
window.__agyUpload([{ name: "home.rom", size: 10, type: "application/octet-stream" }]);
assert.strictEqual(otherConvoBuffer, "", "upload started on '/' must not insert into '/c/other-convo'");

// 5. Test upload started on new conversation view ("/") DOES promote to "/c/created-convo" when user submits the composer,
//    and ignores UUID or file:// project query values appropriately.
window.location.pathname = "/";
window.location.search = "?project=550e8400-e29b-41d4-a716-446655440000";
xhrRequests = [];
let createdConvoBuffer = "";
activeEditorEl = {
  innerText: "",
  focus() {},
  dispatchEvent() { return true; },
  __lexicalEditor: {
    _pendingEditorState: {
      _nodeMap: new Map([["root", {
        getTextContent() { return createdConvoBuffer; },
        getLastChild() { return { selectEnd() { return { insertText(t) { createdConvoBuffer += t; } }; } }; }
      }]])
    },
    update(fn) { fn(); }
  }
};
xhrHandler = (req) => {
  if (req.method === "POST") {
    assert.strictEqual(req.body.get("projectPath"), "", "UUID project param must be stripped to empty projectPath");
    // Simulate user submitting the composer on "/" which creates "/c/created-convo"
    for (const fn of (docListeners["keydown"] || [])) {
      fn({ key: "Enter", isComposing: false, keyCode: 13, target: { closest: sel => sel.includes("agent-input-box") ? {} : null } });
    }
    window.location.pathname = "/c/created-convo";
    req.xhr.status = 200;
    req.xhr.responseText = JSON.stringify({
      success: true,
      fileName: "promoted.rom",
      relativePath: ".agy-uploads/temp/promoted.rom",
      size: 10
    });
    req.xhr.onload();
  }
};
window.__agyUpload([{ name: "promoted.rom", size: 10, type: "application/octet-stream" }]);
assert.strictEqual(createdConvoBuffer, ".agy-uploads/temp/promoted.rom ", "submitted new conversation must inherit temp upload path");

// 6. Shift+Enter newline, non-submit composer buttons (e.g. model picker), or clicking outside the composer
//    must NOT promote a "/" temp upload into an existing conversation, and returning to "/" after a completed
//    submission must issue a fresh temp conversation ID.
window.location.pathname = "/";
window.location.search = "";
xhrRequests = [];
let firstTempConvo = "";
xhrHandler = (req) => {
  if (req.method === "POST") {
    firstTempConvo = req.body.get("conversationId");
    // User presses Shift+Enter (newline) and clicks model picker (aria-haspopup), then clicks sidebar row outside composer
    for (const fn of (docListeners["keydown"] || [])) {
      fn({ key: "Enter", shiftKey: true, isComposing: false, keyCode: 13, target: { closest: sel => sel.includes("agent-input-box") ? {} : null } });
    }
    const modelBtn = {
      disabled: false,
      title: "Select Model",
      textContent: "Gemini",
      getAttribute(k) { return k === "aria-haspopup" ? "menu" : ""; }
    };
    for (const fn of (docListeners["click"] || [])) {
      fn({ target: { closest: sel => sel.includes("button") ? modelBtn : (sel.includes("agent-input-box") ? {} : null) } });
      // Click sidebar conversation item outside agent-input-box
      fn({ target: { closest: () => null } });
    }
    window.location.pathname = "/c/existing-sidebar-convo";
    req.xhr.status = 200;
    req.xhr.responseText = JSON.stringify({
      success: true,
      fileName: "stay-home.rom",
      relativePath: ".agy-uploads/temp/stay-home.rom",
      size: 10
    });
    req.xhr.onload();
  }
};
let sidebarConvoBuffer = "";
activeEditorEl = {
  innerText: "",
  focus() {},
  dispatchEvent() { return true; },
  __lexicalEditor: {
    _pendingEditorState: {
      _nodeMap: new Map([["root", {
        getTextContent() { return sidebarConvoBuffer; },
        getLastChild() { return { selectEnd() { return { insertText(t) { sidebarConvoBuffer += t; } }; } }; }
      }]])
    },
    update(fn) { fn(); }
  }
};
window.__agyUpload([{ name: "stay-home.rom", size: 10, type: "application/octet-stream" }]);
assert.strictEqual(sidebarConvoBuffer, "", "Shift+Enter or model button + sidebar navigation must NOT promote temp upload");

// Flush while on /c/existing-sidebar-convo clears activeTempConvoId; returning to "/" issues a brand-new temp ID
window.__agyFlushPendingPaths();
window.location.pathname = "/";
let secondTempConvo = "";
xhrHandler = (req) => {
  if (req.method === "POST") {
    secondTempConvo = req.body.get("conversationId");
    req.xhr.status = 200;
    req.xhr.responseText = JSON.stringify({
      success: true,
      fileName: "fresh.rom",
      relativePath: ".agy-uploads/temp2/fresh.rom",
      size: 10
    });
    req.xhr.onload();
  }
};
window.__agyUpload([{ name: "fresh.rom", size: 10, type: "application/octet-stream" }]);
assert.ok(firstTempConvo.startsWith("temp_") && secondTempConvo.startsWith("temp_"), "both '/' uploads should use temp IDs");
assert.notStrictEqual(secondTempConvo, firstTempConvo, "returning to '/' after visiting a real conversation must allocate a fresh temp ID");
process.exit(0);
`

	if out, err := exec.Command(node, "-e", harness).CombinedOutput(); err != nil {
		t.Fatalf("uploaderScript chunked upload harness failed: %v\n%s", err, out)
	}
}

func TestWindowedRegexpMatchesFullScan(t *testing.T) {
	pad := bytes.Repeat([]byte("function _padFn(x){return x+1;}\n"), 1024) // 32 KB per side (> 2*regexpWindowRadius total)
	var large bytes.Buffer
	large.Write(pad)
	large.Write(syntheticBundle())
	large.Write(pad)
	paddedBundle := large.Bytes()
	emptyBundle := bytes.Repeat([]byte("function _emptyFn(y){return y*2;}\n"), 2048)

	for _, p := range All() {
		if p.Kind != Regexp {
			continue
		}
		wantLoc := p.FindRe.FindSubmatchIndex(paddedBundle)
		gotLoc := regexpFindSubmatchIndex(p.FindRe, paddedBundle)
		if len(wantLoc) != len(gotLoc) {
			t.Fatalf("%s: windowed submatch len %d != full scan len %d", p.ID, len(gotLoc), len(wantLoc))
		}
		for i := range wantLoc {
			if wantLoc[i] != gotLoc[i] {
				t.Fatalf("%s: submatch index[%d] = %d, want %d", p.ID, i, gotLoc[i], wantLoc[i])
			}
		}

		wantAll := p.FindRe.FindAllIndex(paddedBundle, -1)
		gotAll := regexpFindAllIndex(p.FindRe, paddedBundle, -1)
		if len(wantAll) != len(gotAll) {
			t.Fatalf("%s: windowed FindAllIndex count %d != full scan %d", p.ID, len(gotAll), len(wantAll))
		}
		for i := range wantAll {
			if wantAll[i][0] != gotAll[i][0] || wantAll[i][1] != gotAll[i][1] {
				t.Fatalf("%s: FindAllIndex[%d] = %v, want %v", p.ID, i, gotAll[i], wantAll[i])
			}
		}

		if gotNone := regexpFindSubmatchIndex(p.FindRe, emptyBundle); gotNone != nil {
			t.Fatalf("%s: expected nil on non-matching large buffer, got %v", p.ID, gotNone)
		}
	}

	// Patterns using ^, $, \A, or \z anchors must fall back to full-buffer evaluation
	// rather than falsely matching an interior slice boundary.
	anchoredStart := regexp.MustCompile(`^anchorTargetLiteral`)
	anchoredEnd := regexp.MustCompile(`anchorTargetLiteral$`)
	interior := append(append([]byte{}, pad...), []byte("anchorTargetLiteral")...)
	interior = append(interior, pad...)
	if regexpMatch(anchoredStart, interior) {
		t.Fatal("^ anchor falsely matched interior window boundary")
	}
	if regexpMatch(anchoredEnd, interior) {
		t.Fatal("$ anchor falsely matched interior window boundary")
	}
}

func TestOptionalPatchPreconditionDetectsDrift(t *testing.T) {
	// Drifted bundle: contains the feature's stable identifier ("resolveSidecarUrl:")
	// so Precondition returns true, but its body shape changed so FindRe does not match.
	drifted := []byte(`var helper={resolveSidecarUrl:(a,b)=>completelyChangedShape(a,b)};`)
	_, driftedReport := Apply(MainJS, drifted, fullOptions())

	var gotDrifted Result
	for _, r := range driftedReport {
		if r.ID == "sidecar-resolve-url" {
			gotDrifted = r
			break
		}
	}
	if gotDrifted.Status != StatusMissing {
		t.Fatalf("drifted bundle with satisfied Precondition: got status %q, want %q", gotDrifted.Status, StatusMissing)
	}

	// Older bundle without the feature at all: Precondition returns false, so Optional
	// cleanly reports StatusNotNeeded rather than a false alarm.
	older := []byte(`var legacyBundleWithoutSidecars = 1;`)
	_, olderReport := Apply(MainJS, older, fullOptions())

	var gotOlder Result
	for _, r := range olderReport {
		if r.ID == "sidecar-resolve-url" {
			gotOlder = r
			break
		}
	}
	if gotOlder.Status != StatusNotNeeded {
		t.Fatalf("older bundle without feature: got status %q, want %q", gotOlder.Status, StatusNotNeeded)
	}
}
