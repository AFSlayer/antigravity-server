package patches

import (
	"strings"
	"testing"
)

// The text each patch matches in Antigravity 2.37.0, as the bundle writes it.
const (
	v237BackButton = "var axd=F.memo(function(){var a=rk(),b=ZQb(),c=HR(),{product:d}=pN(),f=cQ(),g=a.get(\"settingsFeature\"),h=JP(),k=uN(),l=Hl(),m=t0(),n=oR(),p=f6(),q=SR(),r=nR(q),t=qR(),v=(0,F.useContext)(i6),w=t?null:v;v=NR();v=Ywd(v);var x=svd(!n||b||p||m?void 0:t);n=n&&!p&&x&&!m;var y=F.useCallback(()=>{q&&l(Os({panelScope:q,isOpen:!m}))},[l,q,m]);p=a.get(\"machineSwitcher\");x=a.runtimeEnvironment;var z=a.get(\"environmentFeature\"),A=a.get(\"remoteControlReload\");a=a.get(\"avatarSpacer\")??!1;return F.createElement(\"div\",\n{className:`flex items-center justify-between w-full pl-2 gap-2 border-b border-border ${a?\"\":\"pr-4\"}`,style:{height:\"calc(48px + env(safe-area-inset-top))\",paddingTop:\"env(safe-area-inset-top)\"}},F.createElement(\"div\",{className:\"flex items-center min-w-0 flex-1 gap-1\"},b?F.createElement(F.Fragment,null,d.isGoogleInternal?F.createElement(\"span\",{className:\"font-medium text-foreground px-2\"},\"Jetski\"):F.createElement(z_a,{className:\"!h-[18px] !w-[18px] shrink-0 mx-2\"}),p?F.createElement(\"div\",{className:\"min-w-0 flex-1 max-w-[220px]\"},\nF.createElement(p)):x.isInIframe&&z&&F.createElement(Zwd,{environmentFeature:z})):F.createElement(F.Fragment,null,F.createElement(xY,{iconName:\"arrow_back\",onClick:()=>{if(w!=null)w.onClick();else c()},\"aria-label\":w?.label??\"Back to home\",dataTestId:w!=null?w.testId??\"titlebar-custom-back-button\":\"mobile-back-to-home\",size:\"icon-touch\"})"
	v237UserStatus = "catch(q){if(l(),console.warn(\"[UserStatusSync] Failed to fetch user status:\",q),!f()){var n=q instanceof Ih&&q.code===7?W3a(q.rawMessage||q.message):void 0;(a=n)?p($3a(a)):(h===\"clearStatus\"&&p(QD(kc(G.UserStatusSchema))),g?.())}}}finally{k()}}\nfunction ajc(){var a=Gl(),b=td()?.core.authService;return(0,F.useCallback)(()=>{Cl(a.getState())?.state===\"signedIn\"&&b?.signOutIfServerHasNoCredential?.()},[a,b])}\nfunction bjc(){var a=Gl(),b=(0,F.useContext)(hC),c=rk(),d=c.get(\"models\")?.geminiModelsOnly===!0,f=c.get(\"settings\")?.onTelemetrySettingChanged,g=ajc();return(0,F.useCallback)(async()=>{var h=e,k=e;try{if(b){var l=Cl(a.getState());k(await h($ic({agentService:b,store:a,geminiModelsOnly:d,onTelemetrySettingChanged:f,isDisposed:()=>Cl(a.getState())!==l,onStatusUnavailable:g,ifFetchFails:\"keepStatus\"})))}}finally{h()}},[a,b,d,f,g])}\nfunction cjc(){var a=Hl(),b=Gl(),c=(0,F.useContext)(hC),d=Il(Cl),f=td()?.core.authService,g=jp(),h=rk(),k=h.get(\"models\")?.geminiModelsOnly===!0,l=h.get(\"settings\")?.onTelemetrySettingChanged,m=ajc();(0,F.useEffect)(()=>{if(c)if(d?.state===\"signedOut\")a(QD(kc(G.UserStatusSchema))),a(MF.util.resetApiState()),a($D.util.resetApiState());else{var q=!1,r=()=>q;$ic({agentService:c,store:b,geminiModelsOnly:k,onTelemetrySettingChanged:l,isDisposed:r,onStatusUnavailable:m,ifFetchFails:\"clearStatus\"});var t=\nsetInterval(()=>{$ic({agentService:c,store:b,geminiModelsOnly:k,onTelemetrySettingChanged:l,isDisposed:r,onStatusUnavailable:m,ifFetchFails:\"keepStatus\"})},6E5);return()=>{q=!0;clearInterval(t)}"
)

// 2.37 rewrote what these patches match.
func TestAntigravity237PatchShapes(t *testing.T) {
	for _, c := range []struct {
		id, src string
		want    []string
	}{
		// A screen can give the back button its own action; the home it goes to without one clears the project.
		{"mobile-back-clears-section", v237BackButton, []string{
			`var axd=F.memo(function(){var a=rk(),b=ZQb(!0),c=HR(),`,
			`onClick:()=>{if(w!=null)w.onClick();else c({clearSection:!0,clearProject:!0})},"aria-label":w?.label??"Back to home",`,
		}},
		// Signing out resets two API caches.
		{"user-status-keep-on-error", v237UserStatus, []string{
			`a(QD(kc(G.UserStatusSchema))),a(MF.util.resetApiState()),a($D.util.resetApiState());else{`,
			`ifFetchFails:"keepStatus"`,
		}},
	} {
		got, status := applyWithStatus(t, c.id, c.src, Options{MobileUX: true})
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

	got, _ := applyWithStatus(t, "mobile-back-clears-section", v237BackButton, Options{MobileUX: true})
	if strings.Count(got, "clearSection") != 1 || strings.Count(got, "(!0)") != 1 {
		t.Errorf("only the home call and the titlebar's hook may change:\n%s", got)
	}
	checkSyntax(t, "mobile-back-clears-section", got+")))});")
	got, _ = applyWithStatus(t, "user-status-keep-on-error", v237UserStatus, Options{MobileUX: true})
	checkSyntax(t, "user-status-keep-on-error", "async function f(){try{try{}"+got+"}},[a,b,c,d,k,l,m])}")
}

// The 2.37 button is taken only where it reads one name for the screen's back action.
func TestBackButton237ReadsOneAction(t *testing.T) {
	other := strings.Replace(v237BackButton, `"aria-label":w?.label??"Back to home"`, `"aria-label":v?.label??"Back to home"`, 1)
	if other == v237BackButton {
		t.Fatal("nothing was changed")
	}
	if _, status := applyWithStatus(t, "mobile-back-clears-section", other, Options{MobileUX: true}); status == StatusApplied {
		t.Error("a button reading two names for its back action was taken")
	}
}
