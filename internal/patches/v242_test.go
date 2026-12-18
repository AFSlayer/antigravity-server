package patches

import (
	"regexp"
	"strings"
	"testing"
)

// The text each of these patches matches in Antigravity 2.42.0, as the bundle writes it, and for mobile-settings-projects
// the phone's settings view with the desktop settings' hooks the patch borrows, 80 KB further on.
const (
	v242AuthStub     = "loginWithRedirect:async()=>{console.log(\"[AuthService] loginWithRedirect\")},\nshowLoginFlow:async()=>{console.log(\"[AuthService] showLoginFlow\")}"
	v242Transport    = "a=p?new B4e(f,k(),a.onWebSocketFallback):f}else a=k()"
	v242TitleHook    = "{handleArchive:P,handleRestore:Q,handleMarkAsRead:R,handleMarkAsUnread:S,handlePin:T,handleUnpin:U,isArchiveSupported:X,handleShare:Z,\nshowShareModal:V,shareUrl:Y,handleCloseShareModal:W,onShare:ba,handleRename:ca}=m0(a??\"\")"
	v242TitleMenu    = "a&&(hb.push({iconName:\"edit\",tooltip:Za,\nonClick:va})"
	v242Kebab        = "function Noe(a){var {isOpen:b,onOpenChange:c,ariaLabel:d,size:f=\"icon\",surface:g=\"sidebar\"}=a,h=UL(),k=y3(g);return h||!Hoe(a)?null:"
	v242AddClick     = "onClick:va=>{va.stopPropagation();\nupd(va)||(va.preventDefault(),n(h))}"
	v242NewConvo     = "newChatLabel:Lw,sharedNewChatTooltipId:sb,onAddProject:tc,onToggleCollapse:Sy,onDragPointerDown:Hca?rl:void 0,isHovered:ce(Uc),surface:a,archiving:la,isOpen:fb===Uc,onMenuOpenChange:EQ,isPinned:!0,onTogglePin:iK});var Xe=k===\"project\"||k===\"repo\",Rj=k===\"status\"&&!V;if(Xe||Rj||k===\"location\")return Xe=Xe&&Ta.has(Uc),Rj=!pa&&k===\"project\"&&Xe?Xl:void 0,Xe?H.createElement(rre,{rawId:Uc,label:Mb.label,dataTitle:Mb.dataTitle,icon:Mb.icon,\nitemIconKind:Mb.iconKind,isCollapsed:!!Mb.isCollapsed,offline:Mb.offline,brandedProjectId:Uc,projectId:Uc,isArchived:cb.has(Uc),onAddProject:tc,newChatLabel:Lw,sharedNewChatTooltipId:sb,onToggleCollapse:uF,onDragPointerDown:Rj,isHovered:ce(Uc),surface:a,archiving:la,isOpen:fb===Uc,onMenuOpenChange:EQ,isPinned:hc.has(Uc),onTogglePin:iK}):H.createElement(nre,{rawId:Uc,label:Mb.label,dataTitle:Mb.dataTitle,icon:Mb.icon,itemIconKind:Mb.iconKind,isCollapsed:!!Mb.isCollapsed,brandedProjectId:Uc,machineId:Mb.machine?.id,\nmachineLabel:Mb.machine?.label,offline:Mb.offline,onToggleCollapse:uF,isHovered:ce(Uc),surface:a})}},[k,V,kb,uF,Sy,EQ,Xl,We,Lj,Ka,bb,fb,Qo,tc,la,Ta,cb,a,pa,sa,xa,Gk,Lw,sb,kn,oa,Ha,Nf,wg,GQ,FB,Wu,FQ,EB,hc,iK,Hca,rl,Mw,gd,ka,bl,hd,Dd,HQ,Tc,Gi]),xcb=Fl(Mb=>Mb.newProject?.isOpen??!1),ycb=chrome.i18n.getMessage(\"5153588642556121086\"),tAa=chrome.i18n.getMessage(\"8212247023172437323\"),uAa=chrome.i18n.getMessage(\"1575206870108484647\"),vAa=chrome.i18n.getMessage(\"6696423545645990543\"),zcb=chrome.i18n.getMessage(\"5240854134503067769\"),\nPw=chrome.i18n.getMessage(\"9206493532912330151\"),q_=chrome.i18n.getMessage(\"6145191267751426496\"),wAa=chrome.i18n.getMessage(\"4830484711761084545\"),Acb=chrome.i18n.getMessage(\"2840096880645412418\"),Bcb=chrome.i18n.getMessage(\"2488793514188841532\"),Ccb=chrome.i18n.getMessage(\"8900506689910322939\"),Dcb=chrome.i18n.getMessage(\"5308303056924941686\"),Ica=chrome.i18n.getMessage(\"2477049633316667111\"),Ecb=chrome.i18n.getMessage(\"5804309399913032411\"),Fcb=chrome.i18n.getMessage(\"3489335770663621583\"),r_=\n\"\";if(Xc.pendingProjectMove&&Xc.pendingProjectMove.targetProjectId!==\"outside-of-project\"){let Mb=T.find(Uc=>Uc.project.id===Xc.pendingProjectMove?.targetProjectId)?.project.name||Xc.pendingProjectMove.targetProjectId;r_=chrome.i18n.getMessage(\"106200946601940722\",[Mb])}return H.createElement(o6c.Provider,{value:nc&&ca===\"project\"},H.createElement(K$c.Provider,{value:Ca},H.createElement(vxb,{delay:300,timeout:200},H.createElement(\"div\",{ref:Xc.sidebarBoundsRef,className:yj(\"w-full relative\",b?\"shrink-0\":\n\"flex-1 min-h-0 h-full\")},Db?H.createElement($me,null):H.createElement(ype.Provider,{value:a===\"sidebar\"&&V?Qo:null},H.createElement(moe,{items:Xc.displayedFlatItems,surface:a,emptyMessage:Tb.hideWhenEmpty?\"\":void 0,scrollElementRef:b,scrollMargin:c,subtitleContext:wa,onToggleCollapseSection:kb,onToggleSectionHeader:Ha,onTogglePagination:tl,customHeaderRenderer:wcb"
	v242AgentRouting = "r_=n===\"top\"&&!q,Mb=P&&S&&T&&n===\"top\"&&Fb.connectors,[Uc,ce]=(0,H.useState)(),Xe=(0,H.useCallback)(Vc=>{ce({plugin:Vc,isOpen:!0,openOn:\"signIn\"})},[]),Rj=(0,H.useCallback)(Vc=>{ce({plugin:Vc,isOpen:!0,openOn:\"configure\"})},[]),Sp=(0,H.useMemo)(()=>Mb?H.createElement(N9d,{conversationId:d,projectFolderUris:ge,onSignInPlugin:Xe,onOpenPlugin:Rj,getVeAnchor:Pw}):void 0,[Mb,d,ge,Xe,Rj,Pw]),Gcb=(0,H.useMemo)(()=>q?void 0:H.createElement(ice,{placement:b,conversationId:na,fallbackConversationId:qa?\nt:void 0,isSideQuestion:!(!r||qa||!t),canStartSideQuestion:jn,bestOfNConfig:r||!rf?void 0:{isBestOfNEnabled:tj,setIsBestOfNEnabled:ul,selectedBestOfNModels:xh,setSelectedBestOfNModels:lj,maxForks:Gi},footerExtra:r_?f:void 0,orchestratorPickable:dd}),[dd,q,r,rf,qa,jn,t,b,na,xh,lj,tj,ul,Gi,r_,f]),pSe=(0,H.useMemo)(()=>Nf?{provider:Nf,mentionComponent:Q9d}:void 0,[Nf]),Jca=Fl(Vc=>Uo(Vc,d)?.battleId??na),hFc=Fl(Vc=>Jca?Vc.messageHistory.byConversationId[Jca]??Bob:Da!==void 0?Vc.messageHistory.byMachine[Da]??\nBob:Vc.messageHistory.entries),iFc=(0,H.useCallback)(Vc=>{d&&Jca&&sa(Eob({serialized:Vc,conversationId:Jca,machine:Da}))},[d,sa,Jca,Da]),qSe=(0,H.useMemo)(()=>({entries:hFc,addEntry:iFc}),[hFc,iFc]),rSe=(0,H.useMemo)(()=>nd?H.createElement(u9d,{onFeedback:fe}):void 0,[nd,fe]),jFc=yi?.critique?.isClBadgeUrl,kFc=yi?.corpHost?.classifyCorpUrlBadge,sSe=(0,H.useCallback)(Vc=>IGb(Vc,jFc,kFc),[jFc,kFc]),lFc=r?void 0:H.createElement(nhe,{cascadeId:d});if(rd)return H.createElement(\"div\",{className:\"relative z-10 flex flex-col gap-1 min-h-0 w-full\"},\nl&&H.createElement(\"div\",{className:\"relative z-[1] mb-1 flex flex-col min-h-0\"},l),lFc,H.createElement(\"div\",{className:\"relative z-[1]\"},H.createElement(t9d,{targetN:rd.targetN,bannerText:rd.bannerText,onAccept:()=>{Ac(!0)},onReject:()=>{Ac(!1)}})));var mFc=!Hb&&Bb?.project.backendType===2,nFc=!r&&(!Yc||xd&&da&&qb!==4)&&(da||mFc);return H.createElement(\"div\",{ref:vAa,className:\"relative z-10 flex flex-col gap-1 min-h-0 transition-opacity group-data-[pane-unfocused]/pane:opacity-75\"},l&&H.createElement(\"div\",\n{className:\"relative z-[1] mb-1 flex flex-col min-h-0\"},l),!r&&H.createElement(n9d,{parentCascadeId:d,MarkdownRenderer:e1,openUri:(Vc,ee,Mg)=>{Va(Vc,{event:ee,target:Mg?.target,useExternalBrowser:!!Mg?.useExternalBrowser})}}),Vb&&H.createElement(H.Fragment,null,n===\"top\"&&p&&H.createElement(\"div\",{className:\"flex items-center min-w-0 pl-1 pr-2\"},p(null)),H.createElement(aie,{onDismiss:Qc,onSelectCitcWorkspace:ue,onLearnMore:qe})),H.createElement(\"div\",{className:Vb?\"hidden\":\"contents\",onFocus:oa?\nje:void 0},H.createElement($he,{initialContent:oa?u:void 0,feedbackBanner:rSe,voiceDock:lFc,cascadeId:d,draftScopeKey:na??DD(Da),inExistingConversation:!(!d&&!qa),isSubagent:!!dg,predictionStepCount:th?jj?.stepCount:void 0,predictionTurnToken:th?jj?.turnToken:void 0,floatingBanner:r?void 0:H.createElement(R$d,{project:Hb?void 0:Bb,isRemoteControlTarget:Cd,workspaceUris:Hb?cie:void 0,inputBoxRef:Pc,conversationId:d,bestOfNConfig:ed,isFeedbackBannerShown:nd,isSurveyBlocked:Vb||!!x||!!l||!!D||kh||Mf,\nhasNonTextDraft:Sy||iK,adminDisabledBanner:Ub?{kind:\"remoteAgents\",message:rc}:fc?{kind:\"localAgents\",message:Kd}:void 0}),onPromptTextChange:Sc,handleSubmit:le,sendQueuedMessage:sh,restoreReviewComments:Kf,cancelInvocation:Wu,mentionsConfig:pSe,onDriveLinkResolveError:Fp,onOpenDrivePlugin:EB&&P&&I&&(Q||M)?R:void 0,allowDriveContext:EB,canSetUpDrive:GQ,comments:Sy||iK?H.createElement(H.Fragment,null,Sy&&H.createElement(fMb,{groups:uF,artifactsDir:ycb,getUrlTabIcon:sSe,onGroupClick:Acb,onCommentClick:Bcb,\nonEditComment:Ccb,onDeleteComment:Dcb,diffViewModes:EQ}),iK&&H.createElement(D8d,{cascadeId:Hca})):void 0,ref:Pc,isRunning:gf,canQueue:Se&&!ei&&ja,canSendWithoutText:Sy||iK,isConvoLoading:a,modelSelector:Gcb,environmentSelector:la,agentSelector:r_?void 0:f"
	v242Unpin        = "var ba=r.current;if(ba){var ca=ba.clientHeight,aa=Math.max(0,ba.scrollHeight-ca),fa=lO(ba,aa),ka=aa-fa<=a,ja=aa<x.current&&fa>=aa-1,ma=fa-v.current,va=$1b(ba),la=!1;if(ma<0&&u.current&&!ja&&!va){var ha=ba.clientWidth;la=ha!==y.current;y.current=ha;ha=ca>A.current;if(la=la||\nha||aa<x.current)(ha=iO())&&ha.y?(la=ha.target,la=la instanceof Node&&!X1b(ba,la)?ha.source===\"key\"&&la.contains(ba):!0):la=!1,la=!la}ha=aa-x.current;ha=va||ma>0&&ha>0&&ma<=ha+1||ma<0&&ha<0&&ma>=ha-1;var da=u.current;C.current===null||ma===0||ja||ha||(C.current=null);ma<0&&!ja&&!la&&!va?(u.current=!1,mO.delete(ba)):ma>0&&ka&&!K.current&&"
	v242Trim         = "var pb=\nYa<kc.startIndex;if(!tc&&Qa(Ob,zb,Ib))Ja(!pb,!xd),(pb||xd)&&db(g.timing.oppositeDirectionCooldownMs||g.timing.retryDelayMs);else{"
	v242RowsKept     = "componentDidUpdate(a,b,c){if((a=this.props.viewportRef.current)&&c&&c.length!==0){a:{b=this.props.getAnchorCandidates;var d=this.props.getAnchorId;for(var f of c){if(f.element.isConnected){var g={anchor:f,element:f.element};break a}if(f.id!==null&&d){if(!g){g=new Map;for(var h of b()){c=d(h);if(c===null||g.has(c))continue;let {width:k,height:l}=h.getBoundingClientRect();k===0&&l===0||g.set(c,h)}}if(c=g.get(f.id)){g={anchor:f,element:c};break a}}}g=null}g?(g=g.element.getBoundingClientRect().top-\na.getBoundingClientRect().top-g.anchor.offset+this.clampedDelta,Math.abs(g)<.5?kO(this):(f=a.scrollTop,h=Math.max(0,f+g),Math.abs(h-f)>=.5&&(a.scrollTop=h),h=a.scrollTop,h!==f&&jO.set(a,{targetTop:h,markedAt:performance.now()}),g=Math.max(0,f)+g,g<-.5?(this.clampedDelta=g-h,this.clampedAtScrollTop=h,this.listeningViewport!==a&&(this.listeningViewport&&this.listeningViewport.removeEventListener(\"scroll\",this.handleViewportScroll),a.addEventListener(\"scroll\",this.handleViewportScroll,{passive:!0}),\nthis.listeningViewport=a)):kO(this))):kO(this)}}"
	v242UserStatus   = "catch(A){n();console.warn(\"[UserStatusSync] Failed to fetch user status:\",A);let C=u&&(x<t.minValidFetchSeq||x<t.latestAppliedSeq);if(!f()&&!C){var q=A instanceof ui&&A.code===7?zeb(A.rawMessage||\nA.message):void 0;(a=q)?r(Eeb(a)):(h===\"clearStatus\"&&r(oB(Ec(J.UserStatusSchema))),g?.())}}finally{n(),u&&(t.inFlightCount=Math.max(0,t.inFlightCount-1),!y&&!f()&&x>=t.minValidFetchSeq&&x>=t.latestAppliedSeq&&(t.lastPassiveAttemptTimestamp=Date.now())),v&&(t.forceRefreshInFlightCount=Math.max(0,t.forceRefreshInFlightCount-1))}}finally{m()}}\nfunction Qpd(){var a=(0,H.useContext)(Bl)?.store,b=Md()?.core.authService;return(0,H.useCallback)(()=>{a&&Al(a.getState())?.state===\"signedIn\"&&b?.signOutIfServerHasNoCredential?.()},[a,b])}\nfunction Rpd(){var a=(0,H.useContext)(Bl)?.store,b=Jn(),c=xib();return(0,H.useCallback)(()=>{if(a){var d=a.getState();if(BD(d)){var f=b.retrieveUserQuotaSummary?.bind(b);f?cmb(d)!==void 0&&CD({retrieveUserQuotaSummary:f,recordError:c},a.dispatch):a.dispatch(AD.util.invalidateTags([{type:\"ModelQuota\",id:\"all\"}]))}}},[a,b,c])}\nfunction Spd(){var a=(0,H.useContext)(Bl)?.store,b=(0,H.useContext)(Iz),c=qk(),d=c.get(\"models\")?.geminiModelsOnly===!0,f=c.get(\"settings\")?.onTelemetrySettingChanged,g=Qpd();return(0,H.useCallback)(async h=>{var k=e,l=e;try{if(b&&a){var m=Al(a.getState());l(await k($1({agentService:b,store:a,geminiModelsOnly:d,onTelemetrySettingChanged:f,isDisposed:()=>Al(a.getState())!==m,onStatusUnavailable:g,ifFetchFails:\"keepStatus\",forceRefresh:h?.forceRefresh})))}}finally{k()}},[a,b,d,f,g])}\nfunction Tpd(){var a=El(),b=Fl(Al),c=qk().get(\"inputComponent\")?.showModelUsage===!0,d=DO(\"enable-ge-baic-quota-visibility\"),f=c||d,g=b?.context.isGcpTos===!0,h=(0,H.useRef)(f);(0,H.useEffect)(()=>{var k=!h.current&&f;h.current=f;k&&g&&a(AD.util.resetApiState())},[a,g,f]);return null}\nfunction Upd(){var a=El(),b=Dl(),c=(0,H.useContext)(Iz),d=Fl(Al),f=Md()?.core.authService,g=to(),h=qk(),k=h.get(\"models\")?.geminiModelsOnly===!0,l=h.get(\"settings\")?.onTelemetrySettingChanged,m=Qpd(),n=Rpd(),p=(0,H.useRef)(d?.context.authSuccessCount),q=(0,H.useRef)(!1),r=(0,H.useRef)(SE());(0,H.useEffect)(()=>()=>{vKb(b)},[b]);(0,H.useEffect)(()=>{if(c){var v=d?.state===\"signedIn\",x=q.current&&!v;q.current=v;if(d?.state===\"signedOut\"||x){if(p.current=d?.context.authSuccessCount,a(oB(Ec(J.UserStatusSchema))),\nyKb(b),d?.state===\"signedOut\"||d?.state===\"validatingLogin\")return}else if(d?.state===\"validatingLogin\")return;v=d?.context.authSuccessCount;d?.state===\"signedIn\"&&v!==void 0&&p.current!==void 0&&v!==p.current&&(yKb(b,{preserveAccountEmail:!0}),a(AD.util.resetApiState()),a(mC.util.resetApiState()),a(qD.util.resetApiState()));p.current=v;var y=uKb(b),A=!1,C=()=>A;$1({agentService:c,store:b,geminiModelsOnly:k,onTelemetrySettingChanged:l,isDisposed:C,onStatusUnavailable:m,ifFetchFails:\"clearStatus\",\nonRefreshLocalModelQuota:n});var z=setInterval(()=>{$1({agentService:c,store:b,geminiModelsOnly:k,onTelemetrySettingChanged:l,isDisposed:C,onStatusUnavailable:m,ifFetchFails:\"keepStatus\",onRefreshLocalModelQuota:n})},6E5),B=E=>{if(!A){var F=IK.get(b)?.externalUpgrade;xKb(F)&&F.generation===E?y.forceRefreshInFlightCount>0||$1({agentService:c,store:b,geminiModelsOnly:k,onTelemetrySettingChanged:l,isDisposed:C,onStatusUnavailable:m,ifFetchFails:\"keepStatus\",forceRefresh:!0,onRefreshLocalModelQuota:n}):\nJK(y)}};y.runForceRefresh=B;r.current=SE();var D=RE(()=>{var E=SE(),F=!r.current&&E;r.current=E;if(F&&!A){E=Date.now();var G=IK.get(b)?.externalUpgrade;xKb(G,E)?(F=y.retryScheduledForGeneration!==G.generation,y.forceRefreshInFlightCount===0&&(F||E-y.lastForceFetchTimestamp>=15E3)&&B(G.generation),F&&(JK(y),y.retryScheduledForGeneration=G.generation,y.retryTimeoutIds=Opd.map(I=>setTimeout(()=>{y.runForceRefresh?.(G.generation)},I)))):y.inFlightCount>0||E-y.lastFetchTimestamp<3E5||E-y.lastPassiveAttemptTimestamp<\n15E3||$1({agentService:c,store:b,geminiModelsOnly:k,onTelemetrySettingChanged:l,isDisposed:C,onStatusUnavailable:m,ifFetchFails:\"keepStatus\",onRefreshLocalModelQuota:n})}});return()=>{A=!0;y.runForceRefresh===B&&(y.runForceRefresh=void 0);clearInterval(z);D()}"
	v242Settings     = "function Dzd({isOpen:a=!0}={}){var b=tzd(),c=El(),d=qk(),f=d.settings.isScreenVisible(\"Provide Feedback\");d=d.get(\"settings\")?.navHeading;var {sharedNavItems:g,globalScreens:h,workspaces:k,showWorkspacesSection:l}=wzd(),m=g.filter(D=>D!==\"Account\"),n=wnd(h),p=[...m,...h,...(f?[\"Provide Feedback\"]:[])],q=hQb(!0),r=Fl(XD),t=Fl(bE),[u,v]=(0,H.useState)(void 0);p=p.includes(r)||g.includes(r);t===void 0&&u!==void 0?v(void 0):t!==void 0&&t!==u&&p&&(v(t),q.path[0]!==r&&q.replace([r]));r=q.path.length;p=\nr===0;var x=q.path[0]??q.exiting[0],y=x?.startsWith(\"workspace:\"),{navigateToScreen:A}=A1(),C=()=>{t!==void 0&&c(WD(void 0));q.pop()},z=chrome.i18n.getMessage(\"3979450167371298764\"),B=chrome.i18n.getMessage(\"8261739626463406868\");return H.createElement(\"div\",{ref:q.setHost,className:\"relative h-full w-full overflow-hidden\"},H.createElement(jQb,{offset:-r,active:p,depth:0,footer:g.includes(\"Account\")?H.createElement(\"div\",{className:\"flex flex-col border-t border-border p-1\"},H.createElement(rnd,{showChevron:!0,\nclassName:\"mx-1 px-3 py-2.5\",onClick:()=>{A(\"Account\");q.push(\"Account\")}})):void 0},(d!==void 0||m.length>0)&&H.createElement(Bzd,{text:d??z,breakWords:d!==void 0}),m.map(D=>H.createElement(Azd,{key:D,text:D,label:b(D),onClick:()=>{A(D);q.push(D)}})),n.map(D=>H.createElement(H.Fragment,{key:D.section},H.createElement(Bzd,{text:xnd(D.section)}),D.screens.map(E=>H.createElement(Azd,{key:E,text:E,label:b(E),onClick:()=>{A(E);q.push(E)}})))),f&&H.createElement(Azd,{key:\"Provide Feedback\",text:\"Provide Feedback\",\nlabel:b(\"Provide Feedback\"),onClick:()=>{A(\"Provide Feedback\");q.push(\"Provide Feedback\")}}),l&&H.createElement(H.Fragment,null,H.createElement(Bzd,{text:B}),k.map(D=>H.createElement(Azd,{key:D.uri,text:D.name,onClick:()=>{var E=D.uri;c(sob({workspaceUri:E}));q.push(`workspace:${E}`)}})))),x&&H.createElement(jQb,{offset:1-r,active:r===1,depth:1,exiting:q.exiting.includes(x),onExited:()=>{q.onExited(x)},header:H.createElement(Czd,{onBack:C})},H.createElement(snd.Provider,{value:!0},y?H.createElement(Eyd,\nnull):zzd(x,a&&r===1))))};\nvar uBd=H.memo(function(){var a=qk(),b=sI(),c=b||!!a.get(\"settings\")?.hideProjects,d=a.get(\"settings\")?.navHeading,f=a.get(\"settingsSearch\")?.enabled??!1,g=tzd(),h=Fl(XD),k=Fl(YD),l=Ln(),{sharedNavItems:m,globalScreens:n,workspaces:p,showWorkspacesSection:q}=wzd(),r=Fl(po),t=Il(l.projectsStateProvider)"
)

// What each patch writes in 2.42's text, and the output parses where it is whole enough to.
func TestAntigravity242PatchShapes(t *testing.T) {
	opts := Options{MobileUX: true, WorkspaceRoot: "/tmp/workspace"}
	for _, c := range []struct {
		id, src string
		want    []string
	}{
		// A line break after the first method.
		{"auth-service-stub-login-redirect", v242AuthStub, []string{`loginWithRedirect:async()=>{window.location.href="/__agy/signin"},showLoginFlow:async()=>{window.location.href="/__agy/signin"}`}},
		// The socket alone on https too, wsTransport=1 still turning it off.
		{"websocket-transport-default", v242Transport, []string{`a=new URLSearchParams(window.location.search).get("wsTransport")==="1"?k():f}else a=k()`}},
		// Line breaks after other fields.
		{"mobile-titlebar-delete-hook", v242TitleHook, []string{`handleDelete:agyDel,showDeleteModal:agyShowDel`}},
		{"mobile-titlebar-delete-menu", v242TitleMenu, []string{`a&&(hb.push({iconName:"edit",tooltip:Za,onClick:va}),hb.push({iconName:"delete",tooltip:"Delete",`}},
		// The menu asks whether it has items rather than taking the sort.
		{"mobile-project-kebab-menu", v242Kebab, []string{`h=UL(),k=y3(g);return !Hoe(a)?null:`}},
		// The add button is handed the project, which it keeps.
		{"mobile-project-add-click-close-sidebar", v242AddClick, []string{`onClick:va=>{va.stopPropagation();upd(va)||(function(){`, `}(),va.preventDefault(),n(h))}`}},
		// The row is handed the start function as onAddProject.
		{"mobile-new-conversation-button", v242NewConvo, []string{
			`window.__agyStartNewConversation=()=>{window.__agyFocusComposer&&window.__agyFocusComposer();tc("outside-of-project")}`,
			`items:a==="background"&&!window.__agyNewRowOnTop?`,
		}},
		// 3,119 characters between the two uses of the decision.
		{"mobile-agent-picker-in-model-menu", v242AgentRouting, []string{`r_=!q,Mb=`}},
		// The height first, and the position worked out from the distance.
		{"autoscroll-unpin-needs-input", v242Unpin, []string{`ma<0&&!ja&&!la&&!va?(u.current&&!K.current&&window.__agyIsSpontaneousScroll?.(ba)?ba.scrollTo({top:ba.scrollHeight,behavior:"instant"}):(u.current=!1,mO.delete(ba))):`}},
		// Whether the window grows is a statement of its own.
		{"paging-trim-waits-for-still", v242Trim, []string{`else if(!tc&&!(pb||xd)&&zb.startIndex>kc.startIndex&&window.__agyDeferTrim?.())db(250);else if(!tc&&zb.startIndex<kc.startIndex&&window.__agyDeferGrow?.())db(100);else{`}},
		// The move adds what it kept first.
		{"paging-keeps-rows-after-render", v242RowsKept, []string{
			`componentDidUpdate(a,b,c){window.__agyKeepRows&&window.__agyRowsDrawn?.(this.props.viewportRef.current,this.props.getAnchorCandidates);`,
			`g=null}window.__agyKeepRows?(g&&window.__agyKeepRows(a,g.element,g.anchor.offset),kO(this)):g?(g=g.element.getBoundingClientRect().top-`,
		}},
		// The catch keeps the status unless the refresh was stale; the first refresh and the poll go through the retry,
		// beside the bundle's own refresh on an upgrade and on coming back to the page.
		{"user-status-keep-on-error", v242UserStatus, []string{
			`var q=A instanceof ui&&A.code===7?zeb(A.rawMessage||` + "\n" + `A.message):void 0;return (a=q)?r(Eeb(a)):(g?.(),!1)}return C?void 0:!1}finally{`,
			`_agyRun(!0);var z=setInterval(()=>{_agyRun(!1)},6E5),B=E=>{`,
			`ifFetchFails:"clearStatus",` + "\n" + `onRefreshLocalModelQuota:n}):$1({`,
			`return()=>{A=!0;y.runForceRefresh===B&&(y.runForceRefresh=void 0);clearInterval(z);D();clearTimeout(_agyRetry);`,
		}},
		// The view is a function declaration with the app's heading and screens in sections.
		{"mobile-settings-projects", v242Settings, []string{
			`function Dzd({isOpen:a=!0}={}){var b=tzd(),c=El()`,
			`var _pm=Ln(),_hp=!!(sI()||qk().get("settings")?.hideProjects),_ps=Il(_pm?.projectsStateProvider)`,
			`if(_scr)A(_scr);q.push("project:"+_pid)}else if(_scr&&_scr!=="General"){A(_scr);q.push(_scr)}`,
			`{onBack:()=>{if(x?.startsWith("project:")&&window.__agyProjectSettingsBack?.())return;C()}}`,
			`x?.startsWith("project:")&&window.__agyProjectSettings?H.createElement(window.__agyProjectSettings,null):y?H.createElement(Eyd,`,
		}},
	} {
		got, status := applyWithStatus(t, c.id, c.src, opts)
		if status != StatusApplied {
			t.Errorf("%s: %v on 2.42's text", c.id, status)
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
	parse("auth-service-stub-login-redirect", v242AuthStub, "({", "});")
	parse("websocket-transport-default", v242Transport, "var a,p,B4e,f,k;if(p){", ";")
	parse("mobile-titlebar-delete-menu", v242TitleMenu, "var a,hb,Za,va;", ");")
	parse("mobile-project-kebab-menu", v242Kebab, "", "0};")
	parse("mobile-project-add-click-close-sidebar", v242AddClick, "({", "});")
	parse("paging-trim-waits-for-still", v242Trim, "var Ya,kc,tc,Qa,Ob,zb,Ib,Ja,xd,db,g;", "}")
	parse("mobile-settings-projects", v242Settings, "", "});")
}

// Names that do not agree in the 2.42 forms are turned down: a menu that returns on another name than its touch check,
// a choice whose socket is not the one it otherwise uses, and a move that keeps another row than the one found.
func TestAntigravity242Names(t *testing.T) {
	moveOther := func(src string) string {
		i := strings.Index(src, "g=null}") + len("g=null}")
		return src[:i] + regexp.MustCompile(`\bg\b`).ReplaceAllString(src[i:], "z")
	}
	for _, c := range []struct{ id, src, other string }{
		{"mobile-project-kebab-menu", v242Kebab, strings.Replace(v242Kebab, "return h||", "return k||", 1)},
		{"websocket-transport-default", v242Transport, strings.Replace(v242Transport, ":f}else", ":g}else", 1)},
		{"websocket-transport-default", v242Transport, strings.Replace(v242Transport, "a=k()", "a=m()", 1)},
		{"paging-keeps-rows-after-render", v242RowsKept, moveOther(v242RowsKept)},
	} {
		if c.other == c.src {
			t.Fatalf("%s: the changed text is the same", c.id)
		}
		if got, status := applyWithStatus(t, c.id, c.other, Options{MobileUX: true, WorkspaceRoot: "/tmp/workspace"}); status == StatusApplied && got != c.other {
			t.Errorf("%s: took names that do not agree", c.id)
		}
	}
}
