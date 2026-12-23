package patches

import (
	"regexp"
	"strconv"
	"strings"
)

// Since 2.38 the run that builds the agent picker is no longer in the new conversation screen: it is a component of its
// own, declared just before the screen, which the screen hands the query and the agent the address asks for. The run
// reads the input's settings into a name of its own and leaves the picker in the name that held the agent asked for.
// The screen still reads the address, with the hook the function needs, so the match runs on to the screen's start for
// that hook's name.
//
// mobile-agent-picker-hook declares the function before the component, as a statement of its own, and leaves the
// component and the screen as they are. The pattern is the second branch of mobileAgentPickerHookRe, after agentScreen's
// groups: whole is the component up to its return, run is the part of it the function runs, from the input's settings
// on, and after is what follows the component up to the screen's reading of the address.
var agentInput238 = func() (s struct {
	pattern           string
	names             map[string][]int
	whole, run, after int
}) {
	b := shapeBuilder{groups: agentScreen.re.NumSubexp()}
	s.whole = b.open()
	b.code(`function «component»({initialQuery:«query»,initialCustomSubagent:«asked»}){var «optimistic»=«useOptimistic»(),`)
	b.raw(`\s*`)
	s.run = b.open()
	b.code(`«input»=«useApp»().get("inputComponent"),`)
	b.raw(`\s*`)
	b.code(`{agentScriptsEnabled:«enabled»,selectedAgentScriptItem:«chosen»,setSelectedAgentScriptItem:«choose»,globalScriptsDir:«global»,workspaceScriptsDir:«workspace»}=«agents»(),{data:«data»,refetch:«again»,isLoading:«loading»,error:«error»}=«fetch»(`)
	b.raw(`\s*`)
	writeAgentPickerRunChoice(&b)
	b.raw(`\s*`)
	b.code(`«asked»=«shown»({agentScriptsEnabled:«enabled»,isLoadingAgentScripts:«loading»,agentScriptsError:«error»,hideAgentSelectorIfEmpty:«input»?.hideAgentSelectorIfEmpty,agentCustomizationsCount:«all».length,selectedAgentScriptItem:«chosen»})?«React».createElement(«picker»,{agentScriptsEnabled:«enabled»,selectedAgentScriptItem:«chosen»,setSelectedAgentScriptItem:«choose»,globalScriptsDir:«global»,workspaceScriptsDir:«workspace»,agentCustomizations:«all»,refreshAgentScripts:«again»,isLoadingAgentScripts:«loading»,agentScriptsError:«error»}):void 0;`)
	b.close()
	b.close()
	s.after = b.open()
	b.raw(`[\s\S]{1,1000}?`)
	b.code(`({hasHomeWallpaper:«wallpaper»,isHomeWallpaperLoading:«wallpaperLoading»})=>{var «dispatch»=«useDispatch»(),«lastProject»=(0,«screenReact».useRef)(null),{q:«screenQuery»,ws:«project»,customSubagent:«screenAsked»}=«useAddress»({strict:!1}),`)
	b.close()
	s.names = map[string][]int{}
	for role, at := range b.names {
		s.names[role] = at
	}
	s.pattern = b.String()
	return s
}()

// The names the 2.38 component declares, which nothing the function reads from outside itself may be.
var agentInput238Declares = []string{"query", "asked", "optimistic", "input", "enabled", "chosen", "choose", "global", "workspace", "data", "again", "loading", "error", "all", "offered"}

// agentInput238IsKnown says whether a 2.38 match is the component the function can stand in for: each role is one name
// wherever it is written, the component declares each of its names once, and the hooks and components the run reads
// from outside, and the screen's address hook, are none of them.
func agentInput238IsKnown(groups [][]byte) bool {
	if !sameNames(groups, agentInput238.names) || !agentPickerAskedIsKnown(groups, agentInput238.names) {
		return false
	}
	name := func(role string) string { return string(groups[agentInput238.names[role][0]]) }
	declared := map[string]bool{}
	for _, role := range agentInput238Declares {
		if declared[name(role)] {
			return false
		}
		declared[name(role)] = true
	}
	for _, role := range []string{"useAddress", "useApp", "React", "agents", "fetch", "inStep", "askedFor", "shown", "picker"} {
		if declared[name(role)] {
			return false
		}
	}
	return name("React") == name("screenReact")
}

// renderAgentInput238 declares the function before the component. It reads the agent asked for with the screen's
// address hook and the input's settings the way the component does, runs the component's run as the bundle writes it,
// line breaks and all, and gives back what the run leaves in the name of the agent asked for.
func renderAgentInput238(groups [][]byte) string {
	name := func(role string) string { return string(groups[agentInput238.names[role][0]]) }
	return `window.__agyPhoneAgentPicker=function(){var{customSubagent:` + name("asked") + `}=` + name("useAddress") + `({strict:!1}),` +
		string(groups[agentInput238.run]) + `return ` + name("asked") + `};` + string(groups[agentInput238.whole]) + string(groups[agentInput238.after])
}

var mobileAgentPickerHookRe = regexp.MustCompile(agentScreen.re.String() + `|` + agentInput238.pattern)

func mobileAgentPickerHookIsKnown(groups [][]byte) bool {
	if groups[agentInput238.whole] != nil {
		return agentInput238IsKnown(groups)
	}
	return agentScreenIsKnown(groups)
}

func renderMobileAgentPickerHook(groups [][]byte) string {
	if groups[agentInput238.whole] != nil {
		return renderAgentInput238(groups)
	}
	return expandGroups(mobileAgentPickerHookReplace, groups)
}

// expandGroups writes a ${n} template with what the groups captured.
func expandGroups(template string, groups [][]byte) string {
	var out strings.Builder
	for i := 0; i < len(template); i++ {
		if template[i] == '$' && i+1 < len(template) && template[i+1] == '{' {
			end := strings.IndexByte(template[i:], '}')
			if n, err := strconv.Atoi(template[i+2 : i+end]); err == nil && n < len(groups) {
				out.Write(groups[n])
				i += end
				continue
			}
		}
		out.WriteByte(template[i])
	}
	return out.String()
}
