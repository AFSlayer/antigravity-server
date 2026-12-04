package patches

import (
	"strings"
	"testing"
)

// The text each patch matches in Antigravity 2.38.0, as the bundle writes it.
const (
	v238WebSocket     = "function dne(a){a=(new URLSearchParams(a)).get(\"useWebSocket\");return a!==null?a===\"true\"?\"explicit\":\"off\":\"default\"}"
	v238WriteInRadio  = "value:\"__write_in__\",checked:f,disabled:E,onChange:()=>{if(!E){var ja=!f;ja||(ua.current=!1,U());n(ja);ja&&(a.isMultiSelect||l(),document.hasFocus()&&ka.current?.focus())}},classNa"
	v238WriteInFocus  = "\"data-testid\":\"ask-question-writein\",value:d,disabled:E,\nonClick:()=>{fa()},onChange:ja=>{E||(ja=ja.target.value,J.curre"
	v238UserStatus    = "catch(q){if(l(),console.warn(\"[UserStatusSync] Failed to fetch user status:\",q),!f()){var n=q instanceof Th&&q.code===7?v9a(q.rawMessage||q.message):void 0;(a=n)?p(z9a(a)):(h===\"clearStatus\"&&p(ND(vc(H.UserStatusSchema))),g?.())}}}finally{k()}}\nfunction okc(){var a=(0,F.useContext)(Zl)?.store,b=Id()?.core.authService;return(0,F.useCallback)(()=>{a&&Xl(a.getState())?.state===\"signedIn\"&&b?.signOutIfServerHasNoCredential?.()},[a,b])}\nfunction pkc(){var a=(0,F.useContext)(Zl)?.store,b=(0,F.useContext)(fC),c=Kk(),d=c.get(\"models\")?.geminiModelsOnly===!0,f=c.get(\"settings\")?.onTelemetrySettingChanged,g=okc();return(0,F.useCallback)(async()=>{var h=e,k=e;try{if(b&&a){var l=Xl(a.getState());k(await h(nkc({agentService:b,store:a,geminiModelsOnly:d,onTelemetrySettingChanged:f,isDisposed:()=>Xl(a.getState())!==l,onStatusUnavailable:g,ifFetchFails:\"keepStatus\"})))}}finally{h()}},[a,b,d,f,g])}\nfunction qkc(){var a=bm(),b=am(),c=(0,F.useContext)(fC),d=cm(Xl),f=Id()?.core.authService,g=Dp(),h=Kk(),k=h.get(\"models\")?.geminiModelsOnly===!0,l=h.get(\"settings\")?.onTelemetrySettingChanged,m=okc(),n=(0,F.useRef)(d?.context.authSuccessCount);(0,F.useEffect)(()=>{if(c)if(d?.state===\"signedOut\")n.current=d.context.authSuccessCount,a(ND(vc(H.UserStatusSchema))),a($E.util.resetApiState()),a(TD.util.resetApiState()),a(QE.util.resetApiState());else{var r=d?.context.authSuccessCount;d?.state===\"signedIn\"&&\nr!==void 0&&n.current!==void 0&&r!==n.current&&(a($E.util.resetApiState()),a(QE.util.resetApiState()));n.current=r;var t=!1,v=()=>t;nkc({agentService:c,store:b,geminiModelsOnly:k,onTelemetrySettingChanged:l,isDisposed:v,onStatusUnavailable:m,ifFetchFails:\"clearStatus\"});var w=setInterval(()=>{nkc({agentService:c,store:b,geminiModelsOnly:k,onTelemetrySettingChanged:l,isDisposed:v,onStatusUnavailable:m,ifFetchFails:\"keepStatus\"})},6E5);return()=>{t=!0;clearInterval(w)}"
	v238HeaderActions = "className:Mj(\"absolute right-1 top-0 flex h-full items-center\",E?\"gap-0.5\":\"gap-1\",k||y?\"opacity-100\":E?Mj(\"can-hover:opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 focus-within:opacity-100 transition-opacity\",\"group-hover/header:opacity-100 group-focus-within/header:opacity-100\"):\"opacity-0 group-hover/header:opacity-100 group-focus-within/header:opacity-100\")"
	v238RowActions    = "className:Mj(\"agy-row-actions flex items-center justify-end gap-0.5 z-10\",de?\"relative -mr-1 opacity-100\":\"absolute top-0 bottom-0 -right-1 pl-6\",\nmh&&\"agy-shortcut-masked-actions\",!k&&\"[&>*]:pointer-events-auto\",z||aa?\"hidden\":de||cb?\"opacity-100\":\"can-hover:opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100 group-has-[:focus-visible]:opacity-100 has-[:focus-visible]:opacity-100\")"
	v238KebabMenu     = "function ATd(a){var {isOpen:b,onOpenChange:c,ariaLabel:d,sortMode:f,onSortModeChange:g,size:h=\"icon\",surface:k=\"sidebar\"}=a;a=yTd(a);var l=uM(),m=C_(),n=x4(k);return l||a.length===0&&!g?null:"
	v238Upload        = "var zPb=(a,b,c,d,f=5,g,h)=>{var k=tF(),l=(0,F.useCallback)((q,r)=>{if(!g||g.get(r)===!0)return!1;q=uWa(q.name);d?.(q);k(gh.VALIDATION_CHECK_FAILED,Error(q));return!0},[g,d,k]),m=(0,F.useCallback)(async q=>{var r=e,t=e;try{let z=c?jWa:[],A=pWa(q.name,q.type);if(A){if(!l(q,A))if(q.size>10485760)d?.(\"PDF file size exceeds 10MB limit\"),k(gh.VALIDATION_CHECK_FAILED,Error(\"PDF file size exceeds 10MB limit\"));else try{a([t(await r(cO(q,A)))])}catch(B){t(),k(gh.VALIDATION_CHECK_FAILED,B)}}else{var v=yWa(q.name,\nq.type);if(v){if(!l(q,v))if(q.size>10485760)d?.(\"Document file size exceeds 10MB limit\"),k(gh.VALIDATION_CHECK_FAILED,Error(\"Document file size exceeds 10MB limit\"));else try{a([t(await r(cO(q,v)))])}catch(B){t(),k(gh.VALIDATION_CHECK_FAILED,B)}}else{var w=EWa(q.name,q.type);if(w){if(!l(q,w))if(q.size>20971520)d?.(\"Zip file size exceeds 20MB limit\"),k(gh.VALIDATION_CHECK_FAILED,Error(\"Zip file size exceeds 20MB limit\"));else try{a([t(await r(cO(q,w)))])}catch(B){t(),k(gh.VALIDATION_CHECK_FAILED,B)}}else{var x=\nwWa(q.name,q.type);if(x){if(!l(q,x))if(q.size>1048576)d?.(\"Text file size exceeds 1MB limit\"),k(gh.VALIDATION_CHECK_FAILED,Error(\"Text file size exceeds 1MB limit\"));else try{a([t(await r(cO(q,x)))])}catch(B){t(),k(gh.VALIDATION_CHECK_FAILED,B)}}else if(z.includes(q.type.toLowerCase())){if(!l(q,q.type.toLowerCase()))try{let {blob:B,durationSeconds:C}=t(await r(MWa(q))),D=new Uint8Array(t(await r(B.arrayBuffer()))),{inlineData:E}=t(await r(bO(t(await r(IWa(D,B.type))),\"image/png\",10240,320))),G=vc(H.MediaSchema,\n{mimeType:B.type,uri:\"\",payload:{case:\"inlineData\",value:D},durationSeconds:C,description:q.name});G.thumbnail=E;a([G])}catch(B){t(),k(gh.VALIDATION_CHECK_FAILED,B)}}else{var y=xWa(q.name,q.type);if(y){if(!l(q,y))if(q.size>20971520)d?.(\"Audio file size exceeds 20MB limit\"),k(gh.VALIDATION_CHECK_FAILED,Error(\"Audio file size exceeds 20MB limit\"));else try{let B=t(await r(q.arrayBuffer())),C=new Uint8Array(B),D=vc(H.MediaSchema,{mimeType:y,description:q.name,payload:{case:\"inlineData\",value:C}});a([D])}catch(B){t(),\nk(gh.VALIDATION_CHECK_FAILED,B)}}else if(![\"image/png\",\"image/jpeg\",\"image/gif\",\"image/svg+xml\",\"image/webp\"].includes(q.type.toLowerCase())){let B=q.type.toLowerCase();if(!(g===void 0||g.get(B)!==!0&&vWa(q))||!l(q,B||\"application/octet-stream\"))if(q.size>20971520)d?.(\"File size exceeds 20MB limit\"),k(gh.VALIDATION_CHECK_FAILED,Error(\"File size exceeds 20MB limit\"));else try{a([t(await r(cO(q,\"application/octet-stream\")))])}catch(C){t(),d?.(\"Failed to attach file\"),k(gh.VALIDATION_CHECK_FAILED,C)}}else if(!l(q,\nq.type.toLowerCase()))try{let {inlineData:B,mimeType:C}=t(await r(wPb(q,1048576,1024))),{inlineData:D}=t(await r(wPb(q,10240,320))),E=vc(H.MediaSchema,{mimeType:C,description:q.name,payload:{case:\"inlineData\",value:B},thumbnail:D});a([E])}catch(B){t(),d?.(\"Failed to process image\"),k(gh.VALIDATION_CHECK_FAILED,B)}}}}}}finally{r()}},[a,c,d,k,l,g]),n=(0,F.useCallback)(async q=>{var r=e,t=e;try{if(q.length!==0){d?.(null);var v=Array.from(q),w=v.flatMap(y=>yPb(y)??[]);if(w.length>0&&h?.(w)&&(v=v.filter(y=>\n!yPb(y)),v.length===0))return;q=f-b;if(q<=0)d?.(\"Maximum number of attachments reached\");else{var x=v.slice(0,q);v.length>q&&d?.(\"Maximum number of attachments reached\");t(await r(Promise.allSettled(x.map(m))))}}}finally{r()}},[b,m,d,f,h]),p=(0,F.useCallback)(async q=>{var r=e,t=e;try{if(!q.webkitGetAsEntry?.()?.isDirectory){var v=q.getAsFile();v&&t(await r(n([v])))}}finally{r()}},[n]);"
	v238SidecarFrame  = "let fa=document.createElement(\"iframe\");try{Bsa(fa,2,V)}catch(ca){T(ca);return}V1c(fa,{untrusted:p});R2c(fa,K.current);S.appendChild(fa);E.current=fa;let ba=()=>{G.current=fa;z(ca=>ca+1)},ha=ca=>{P.cu"
	v238SidecarNote   = "function y2c(a){var b=bm(),c=TP();(0,F.useEffect)(()=>{var d=f=>{var g=a.current;if(g?.contentWindow!=null&&f.source===g.contentWindow&&(g=Y1c(g))&&f.origin===g&&f.data?.type===\"add-artifact-comment\"){a:{var h=f.data.payload;if(typeof h===\"object\"&&h!==null){f=h.comment;var k=h.selection,l=h.pageTitle;g=h.sidecarViewLink;b:if(h="
	v238AgentInput    = "function xSd({initialQuery:a,initialCustomSubagent:b}){var c=wSd(),d=Kk().get(\"inputComponent\"),{agentScriptsEnabled:f,selectedAgentScriptItem:g,setSelectedAgentScriptItem:h,globalScriptsDir:k,workspaceScriptsDir:l}=vNc(),{data:m,refetch:n,isLoading:p,error:q}=uNc(),r=(0,F.useMemo)(()=>m?.agentCustomizations??[],[m]),t=(0,F.useMemo)(()=>r.filter(v=>!v.agent?.disabled),[r]);VRd({isLoadingAgentScripts:p,agentScriptsError:q,selectedAgentScriptItem:g,enabledCustomizations:t,setSelectedAgentScriptItem:h});\nNRd({initialCustomSubagent:b,agentCustomizations:r,setSelectedAgentScriptItem:h});b=URd({agentScriptsEnabled:f,isLoadingAgentScripts:p,agentScriptsError:q,hideAgentSelectorIfEmpty:d?.hideAgentSelectorIfEmpty,agentCustomizationsCount:r.length,selectedAgentScriptItem:g})?F.createElement(YRd,{agentScriptsEnabled:f,selectedAgentScriptItem:g,setSelectedAgentScriptItem:h,globalScriptsDir:k,workspaceScriptsDir:l,agentCustomizations:r,refreshAgentScripts:n,isLoadingAgentScripts:p,agentScriptsError:q}):void 0;\nreturn F.createElement(f4,{cascadeId:void 0},F.createElement(\"div\",{className:\"relative w-full\"},F.createElement(M4,{className:\"!absolute bottom-[calc(100%+8px)] left-0 right-0 z-20 !bg-card shadow-lg !mb-0\"}),F.createElement(X4,{conversationId:void 0,isLoading:!1,dropdownPlacement:\"top-start\",openConversationOptimistically:c,agentSelector:b,showBottomToolbar:!0,toolbarPlacement:\"top\",renderToolbarLeading:v=>F.createElement(Ayd,{menuSide:\"top\",afterProjectContent:v}),initialQuery:a})))}\nconst ySd=({hasHomeWallpaper:a,isHomeWallpaperLoading:b})=>{var c=bm(),d=(0,F.useRef)(null),{q:f,ws:g,customSubagent:h}=Fo({strict:!1}),"
	v238SettingsView  = "var Gqc=()=>{var a=vqc(),b=bm(),c=Kk().settings.isScreenVisible(\"Provide Feedback\"),{sharedNavItems:d,globalScreens:f,workspaces:g,showWorkspacesSection:h}=yqc();c=[...d.filter(w=>w!==\"Account\"),...f,...(c?[\"Provide Feedback\"]:[])];var k=dRb(!0),l=cm(BF),m=cm(ffb),[n,p]=(0,F.useState)(void 0),q=c.includes(l)||d.includes(l);m===void 0&&n!==void 0?p(void 0):m!==void 0&&m!==n&&q&&(p(m),k.path[0]!==l&&k.replace([l]));l=k.path.length;q=l===0;var r=k.path[0]??k.exiting[0],t=r?.startsWith(\"workspace:\"),\nv=()=>{m!==void 0&&b(zF(void 0));k.pop()};return F.createElement(\"div\",{ref:k.setHost,className:\"relative h-full w-full overflow-hidden\"},F.createElement(fRb,{offset:-l,active:q,depth:0,footer:d.includes(\"Account\")?F.createElement(\"div\",{className:\"flex flex-col border-t border-border p-1\"},F.createElement(Oec,{showChevron:!0,className:\"mx-1 px-3 py-2.5\",onClick:()=>{b(xF(\"Account\"));k.push(\"Account\")}})):void 0},F.createElement(Eqc,{text:\"Settings\"}),c.map(w=>F.createElement(Dqc,{key:w,text:w,label:a(w),\nonClick:()=>{b(xF(w));k.push(w)}})),h&&F.createElement(F.Fragment,null,F.createElement(Eqc,{text:\"Workspaces\"}),g.map(w=>F.createElement(Dqc,{key:w.uri,text:w.name,onClick:()=>{var x=w.uri;b($eb({workspaceUri:x}));k.push(`workspace:${x}`)}})))),r&&F.createElement(fRb,{offset:1-l,active:l===1,depth:1,exiting:k.exiting.includes(r),onExited:()=>{k.onExited(r)},header:F.createElement(Fqc,{onBack:v})},F.createElement(Pec.Provider,{value:!0},t?F.createElement(loc,null):Cqc(r,l===1)"
	v238SettingsTail  = "var a=Kk(),b=gtb(),c=b||!!a.get(\"settings\")?.hideProjects,d=a.get(\"settingsSearch\")?.enabled??!1,f=vqc(),g=cm(BF),h=cm(CF),k=So(),{sharedNavItems:l,globalScreens:m,workspaces:n,showWorkspacesSection:p}=yqc(),q=cm(yp),r=fm(k.projectsStateProvider)"
	v238FolderPicker  = "let l=b?jle(typeof b===\"string\"?jg(b):b):\"/\";d=async n=>{var p=e,q=e;try{let r=Cg(n.startsWith(\"file://\")?n:kle(n)),t=vc(pja,{uri:r});q(await p(a.lsClient.createDirectory(t)))}finally{p()}};let m=g(await f(h({initialPath:l,fetchDirectoryContents:async n=>{var p=e,q=e;try{try{let r=Cg(n.startsWith(\"file://\")?n:kle(n)),\nt=vc(oja,{uri:r});return q(await p(a.lsClient."
	v238TitleBar      = "function sOd({cascadeId:a}){var b=Kk(),c=k0b(),d=GP(),{product:f}=jL(),g=dO(),h=b.get(\"settingsFeature\"),k=lM(),l=oL(),m=bm(),n=TZ(),p=nP(),q=j5(),r=SP(),t=mP(r),v=(0,F.useContext)(OW),w=a?null:v,x=(0,F.useContext)(yvc),y=(0,F.useContext)(Avc);v=MP();v=pOd(v);y=y.mobileBackStack!=null&&(y.customBackAction!=null&&y.customBackAction>y.mobileBackStack||y.breadcrumbs!=null&&y.breadcrumbs>y.mobileBackStack);x=c||a||v||y?null:x;var z=!!x?.eyebrow;y=z?60:48;F.useLayoutEffect(()=>{if(typeof document!==\"undefined\"){var E=\ndocument.documentElement;if(z)return E.setAttribute(\"data-mobile-titlebar-height\",\"60\"),E.style.setProperty(\"--mobile-titlebar-height\",\"60px\"),()=>{E.removeAttribute(\"data-mobile-titlebar-height\");E.style.removeProperty(\"--mobile-titlebar-height\")};E.removeAttribute(\"data-mobile-titlebar-height\");E.style.removeProperty(\"--mobile-titlebar-height\")}},[z]);var A=ZMd(!p||c||q||n?void 0:a);p=p&&!q&&A&&!n;var B=F.useCallback(()=>{r&&m(Mt({panelScope:r,isOpen:!n}))},[m,r,n]);q=b.get(\"machineSwitcher\");A=\nb.runtimeEnvironment;var C=b.get(\"environmentFeature\"),D=b.get(\"remoteControlReload\");b=b.get(\"avatarSpacer\")??!1;return F.createElement(\"div\",{\"data-testid\":\"mobile-title-bar\",\"data-mobile-titlebar-nested\":z?\"true\":void 0,className:`flex items-center justify-between w-full pl-2 gap-2 border-b border-border ${b?\"\":\"pr-4\"}`,style:{height:`calc(${y}px + env(safe-area-inset-top))`,paddingTop:\"env(safe-area-inset-top)\"}},F.createElement(\"div\",{className:\"flex items-center min-w-0 flex-1 gap-1\"},c?F.createElement(F.Fragment,\nnull,f.isGoogleInternal?F.createElement(\"span\",{className:\"font-medium text-foreground px-2\"},\"Jetski\"):F.createElement(e2a,{className:\"!h-[18px] !w-[18px] shrink-0 mx-2\"}),q?F.createElement(\"div\",{className:\"min-w-0 flex-1 max-w-[220px]\"},F.createElement(q)):A.isInIframe&&C&&F.createElement(qOd,{environmentFeature:C})):x!=null?F.createElement($Md,{stack:x,barHeightPx:y,fallbackOnBack:d}):F.createElement(F.Fragment,null,F.createElement(HW,{iconName:\"arrow_back\",onClick:()=>{if(w!=null)w.onClick();\nelse d()},\"aria-label\":w?.label??\"Back to home\",dataTestId:w!=null?w.testId??\"titlebar-custom-back-button\":\"mobile-back-to-home\",size:\"icon-touch\"})"
)

// 2.38 rewrote or extended what these patches match. Each applies to the text it matches in 2.38, with what it does in
// the text, and the result parses where it is whole enough to.
func TestAntigravity238PatchShapes(t *testing.T) {
	for _, c := range []struct {
		id, src, wrap string
		want          []string
	}{
		// The function is handed the query string.
		{"websocket-transport-default", v238WebSocket, "", []string{`function dne(a){var _agyQ=a;a=(new URLSearchParams(a)).get("useWebSocket");return a!==null?a==="true"?"explicit":"off":new URLSearchParams(_agyQ).get("wsTransport")==="1"?"off":"explicit"}`}},
		// The write-in can be disabled.
		{"question-modal-write-in-radio", v238WriteInRadio, "", []string{`onChange:()=>{if(!E){var ja=(a.isMultiSelect?!f:!0);`}},
		{"question-modal-write-in-focus", v238WriteInFocus, "", []string{`onClick:()=>{fa()},onFocus:()=>{fa()},onChange:`}},
		// Signing out resets three caches; a new sign-in resets two of them again before the poll starts.
		{"user-status-keep-on-error", v238UserStatus, "", []string{`a($E.util.resetApiState()),a(TD.util.resetApiState()),a(QE.util.resetApiState());else{var r=d?.context.authSuccessCount;`, `n.current=r;var t=!1,v=()=>t;let _agyRetry,`}},
		// The gap is set apart, and a compact layout's actions show without hover.
		{"mobile-project-header-actions", v238HeaderActions, "", []string{`className:Mj("absolute right-1 top-0 flex h-full items-center",E?"gap-0.5":"gap-1",(k||y||Boolean(window.innerWidth<=768||(window.matchMedia&&window.matchMedia("(pointer:coarse)").matches)))?"opacity-100":E?Mj(`}},
		// The actions are placed by a condition, and hidden and shown by two names each. They are hidden for touch input,
		// which shows them instead, and on a row whose machine is offline, which still hides them.
		{"mobile-conversation-row-actions", v238RowActions, "", []string{`,aa?"hidden":(z||de||cb||Boolean(window.innerWidth<=768||(window.matchMedia&&window.matchMedia("(pointer:coarse)").matches)))?"opacity-100":"can-hover:opacity-0`}},
		// The menu has a surface, and works out a name from it.
		{"mobile-project-kebab-menu", v238KebabMenu, "", []string{`var l=uM(),m=C_(),n=x4(k);return a.length===0&&!g?null:`}},
		// The number of attachments is checked where a batch comes in.
		{"file-upload-large-file-streaming-fallback", v238Upload, "", []string{
			`var zPb=(a,b,c,d,f=5,g,h)=>{window.__agySyncMediaState&&window.__agySyncMediaState(b,f);`,
			`try{if(window.__agyShouldStreamSingle&&window.__agyShouldStreamSingle(q)){`,
			`if(q.size>10485760){if(window.__agyUpload){`,
			`q=window.__agyPartitionFiles?window.__agyPartitionFiles(q,f-b,b):`,
		}},
		// The comment is taken from the origin the frame was given, which the proxy's sandbox policy takes away.
		{"sidecar-artifact-comment-origin", v238SidecarNote, "", []string{`(g=f.origin==="null"&&!!window.__agySidecarMessageOK&&window.__agySidecarMessageOK(g.src,f.data)?"null":Y1c(g))&&f.origin===g&&f.data?.type==="add-artifact-comment"`}},
		// The run is a component of its own.
		{"mobile-agent-picker-hook", v238AgentInput, "", []string{`window.__agyPhoneAgentPicker=function(){var{customSubagent:b}=Fo({strict:!1}),d=Kk().get("inputComponent"),{agentScriptsEnabled:f,`, `:void 0;return b};function xSd({initialQuery:a,initialCustomSubagent:b}){var c=wSd(),`}},
		// The desktop settings hide projects by a hook before the setting, and the phone's do too.
		{"mobile-settings-projects", v238SettingsView + ")))};function zz(){" + v238SettingsTail, "", []string{`F.createElement(Eqc,{text:"Projects"})`, `,_hp=!!(gtb()||Kk().get("settings")?.hideProjects),_ps=fm(_pm?.projectsStateProvider)`}},
		// The path is converted first, and a callback that creates folders is declared before the picker.
		{"folder-picker-initial-path", v238FolderPicker, "", []string{`let m=g(await f(h({initialPath:"/tmp/workspace",fetchDirectoryContents:`}},
		// The titlebar is handed the conversation, so its hooks start one name later and the home hook is c.
		{"mobile-back-clears-section", v238TitleBar, "", []string{`function sOd({cascadeId:a}){var b=Kk(),c=k0b(!0),d=GP(),`, `else d({clearSection:!0,clearProject:!0})},"aria-label":w?.label??"Back to home",`}},
	} {
		src := c.src
		if c.id == "mobile-agent-picker-hook" {
			// The hook builds on mobile-agent-picker-in-model-menu, which needs its own text.
			got, status := applyHook238(t, src)
			if status != StatusApplied {
				t.Errorf("%s: %v", c.id, status)
				continue
			}
			for _, w := range c.want {
				if !strings.Contains(got, w) {
					t.Errorf("%s: no %q in:\n%s", c.id, w, got)
				}
			}
			continue
		}
		got, status := applyWithStatus(t, c.id, src, Options{MobileUX: true, WorkspaceRoot: "/tmp/workspace"})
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
	got, _ := applyWithStatus(t, "websocket-transport-default", v238WebSocket, Options{})
	checkSyntax(t, "websocket-transport-default", got)
	got, _ = applyWithStatus(t, "file-upload-large-file-streaming-fallback", v238Upload, Options{})
	checkSyntax(t, "file-upload-large-file-streaming-fallback", got+"};")
}

// applyHook238 applies the agent picker hook to the 2.38 component, which runs only where
// mobile-agent-picker-in-model-menu applied, by applying the hook's pattern directly as Apply would.
func applyHook238(t *testing.T, src string) (string, Status) {
	t.Helper()
	for _, p := range All() {
		if p.ID != "mobile-agent-picker-hook" {
			continue
		}
		loc := p.FindRe.FindStringSubmatchIndex(src)
		if loc == nil {
			return src, StatusMissing
		}
		g := submatches([]byte(src), loc)
		if !p.Accept(g) {
			return src, StatusMissing
		}
		return src[:loc[0]] + p.ReplaceMatch(g, Options{MobileUX: true}) + src[loc[1]:], StatusApplied
	}
	t.Fatal("mobile-agent-picker-hook is not registered")
	return "", StatusMissing
}

// The 2.38 forms are taken only where their names agree.
func TestAntigravity238Names(t *testing.T) {
	for _, c := range []struct{ id, src, from, to string }{
		// A function handed one string that reads another.
		{"websocket-transport-default", v238WebSocket, `(new URLSearchParams(a))`, `(new URLSearchParams(b))`},
		// A message checked against another event's origin.
		{"sidecar-artifact-comment-origin", v238SidecarNote, `&&f.origin===g&&`, `&&e.origin===g&&`},
	} {
		other := strings.Replace(c.src, c.from, c.to, 1)
		if other == c.src {
			t.Fatalf("%s: nothing was changed", c.id)
		}
		if got, status := applyWithStatus(t, c.id, other, Options{MobileUX: true}); status == StatusApplied && got != other {
			t.Errorf("%s: a form whose names do not agree was taken", c.id)
		}
	}
	// A picker run that leaves its picker in another name than the agent asked for.
	other := strings.Replace(v238AgentInput, `;b=URd(`, `;z=URd(`, 1)
	if other == v238AgentInput {
		t.Fatal("picker: nothing was changed")
	}
	if _, status := applyHook238(t, other); status == StatusApplied {
		t.Error("a run that leaves its picker elsewhere was taken")
	}
}

// Before 2.38 only touch input hid the row's actions, and the patch writes what it always has.
func TestConversationRowActionsOneCondition(t *testing.T) {
	src := `className:Mj("agy-row-actions absolute top-0 bottom-0 -right-1 pl-6 flex items-center justify-end gap-0.5 z-10",Tf&&"agy-shortcut-masked-actions",!h&&"[&>*]:pointer-events-auto",y?"hidden":lb?"opacity-100":"can-hover:opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100")`
	got, status := applyWithStatus(t, "mobile-conversation-row-actions", src, Options{MobileUX: true})
	if status != StatusApplied {
		t.Fatalf("%v", status)
	}
	want := `className:Mj("agy-row-actions absolute top-0 bottom-0 -right-1 pl-6 flex items-center justify-end gap-0.5 z-10",Tf&&"agy-shortcut-masked-actions",!h&&"[&>*]:pointer-events-auto",(y||lb||Boolean(window.innerWidth<=768||(window.matchMedia&&window.matchMedia("(pointer:coarse)").matches)))?"opacity-100":"can-hover:opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100")`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	checkSyntax(t, "mobile-conversation-row-actions", "var Mj,Tf,h,y,lb,v={"+got+"};")
}

// The agent picker's run is written as the bundle writes it: a line break anywhere in the component leaves the same
// code, give or take the break, and the function it declares parses.
func TestAgentInput238LineBreaks(t *testing.T) {
	compact := func(s string) string { return strings.Join(strings.Fields(s), "") }
	base, status := applyHook238(t, v238AgentInput)
	if status != StatusApplied {
		t.Fatalf("%v", status)
	}
	end := strings.Index(v238AgentInput, ":void 0;") + len(":void 0;")
	positions := lineBreakPositions(v238AgentInput[:end])
	// The break the reviewer found first, after the component's first prop.
	positions = append(positions, strings.Index(v238AgentInput, "initialQuery:a,")+len("initialQuery:a,"))
	step := 1 + len(positions)/80
	for i := 0; i < len(positions); i += step {
		pos := positions[i]
		src := v238AgentInput[:pos] + "\n" + v238AgentInput[pos:]
		got, status := applyHook238(t, src)
		if status != StatusApplied {
			t.Errorf("a line break at %d: %v", pos, status)
			continue
		}
		if compact(got) != compact(base) {
			t.Errorf("a line break at %d changed the result: %q", pos, src[max(0, pos-30):min(len(src), pos+30)])
			continue
		}
		fn := got[:strings.Index(got, "function xSd(")]
		checkSyntax(t, "mobile-agent-picker-hook", "var Fo,Kk,wSd,F;"+fn)
	}
	// The last position again, alone, so that it runs whatever the step.
	pos := positions[len(positions)-1]
	got, _ := applyHook238(t, v238AgentInput[:pos]+"\n"+v238AgentInput[pos:])
	checkSyntax(t, "mobile-agent-picker-hook", "var Fo,Kk,wSd,F;"+got[:strings.Index(got, "function xSd(")])
}

// 2.38 gives the sidecar's frame Google's sandbox with its URL, as soon as it is created, and the frame is left with it
// as it has always run: sidecar-iframe-sandbox steps aside and the frame's code is not changed.
func TestSidecar238KeepsGooglesSandbox(t *testing.T) {
	got, status := applyWithStatus(t, "sidecar-iframe-sandbox", v238SidecarFrame, Options{MobileUX: true})
	if status != StatusNotNeeded {
		t.Errorf("%v, want not needed", status)
	}
	if got != v238SidecarFrame {
		t.Errorf("the frame was changed:\n%s", got)
	}
	// Before 2.38 the frame is given its allow list before its URL, and the patch is applied as it always was.
	older := strings.Replace(v238SidecarFrame, `let fa=document.createElement("iframe");`, `let fa=document.createElement("iframe");fa.setAttribute("allow","clipboard-read; clipboard-write");`, 1)
	if older == v238SidecarFrame {
		t.Fatal("nothing was changed")
	}
	if sidecarFrameSandboxedByGoogle([]byte(older)) || !sidecarFrameSandboxedByGoogle([]byte(v238SidecarFrame)) {
		t.Error("the two forms are not told apart")
	}
	if got, status := applyWithStatus(t, "sidecar-iframe-sandbox", older, Options{MobileUX: true}); status != StatusApplied ||
		!strings.Contains(got, `let fa=document.createElement("iframe");fa.setAttribute("sandbox",`) {
		t.Errorf("the older form: %v\n%s", status, got)
	}
}
