package patches

import (
	"bytes"
	"regexp"
	"strings"
)

// Since 2.36 the phone's settings view reads the screen asked for from the store and opens it itself, so its names do
// different jobs: the first is the screen's label, the store's dispatch comes second, the screen open in the second
// panel is r rather than m, and the back button calls a function of its own that also clears what was asked for. This
// is that view, for mobile-settings-projects, matched with the hooks the patch borrows from the desktop settings that
// follow it. Each name the patch writes with is a named group; the others are names the view must use the same way,
// which settingsProjects236IsKnown checks. Since 2.41 the view goes to a screen with a navigateToScreen function from a
// hook instead of the store's dispatch, and its headings are translated names. Since 2.42 the view is a function
// declaration that takes whether it is open, shows the app's own heading where it has one, and groups the screens in
// sections between the list and the workspaces. Since 2.43 it tells screen readers which screen is open, between the back
// button's function and what it draws. Its match starts at the "var " inside the function, so that every
// form starts with "var ", which keeps the search fast. A release breaks its lines where it likes, so white space is
// allowed before every object the view hands on.
const settingsProjects236Name = `[a-zA-Z0-9_$]+`

var mobileSettingsProjects236 = func() string {
	n := settingsProjects236Name
	named := func(name string) string { return `(?P<` + name + `>` + n + `)` }
	// The "var " that starts the view is matched before the two forms, and put back in mobileSettingsProjects236Replace.
	return `(?P<s236head>(?:` + n + `=\(\)=>\{var )?` + n + `=` + n + `\(\),` + named("s236dispatch") + `=` + n + `\(\),` +
		`(?:` + n + `=` + n + `\(\)\.settings\.isScreenVisible\("Provide Feedback"\),|` + n + `=` + n + `\(\),` + n + `=` + n +
		`\.settings\.isScreenVisible\("Provide Feedback"\);` + n + `=` + n + `\.get\("settings"\)\?\.navHeading;var )\{sharedNavItems:` + n + `,globalScreens:` + n + `,workspaces:` + n +
		`,showWorkspacesSection:` + n + `\}=` + n + `\(\)(?:;[^;]{1,200};var |,[^;]{1,300}?,)` + named("s236stack") + `=` + n + `\(!0\),[\s\S]{1,600}?;var ` +
		named("s236current") + `=` + named("s236stackPath") + `\.path\[0\]\?\?` + n + `\.exiting\[0\],` + n + `=` + n +
		`\?\.startsWith\("workspace:"\),\s*(?:\{navigateToScreen:` + named("s236navScreen") + `\}=\s*` + n + `\(\),\s*)?` + named("s236back") +
		`=\s*\(\)=>\{[^{}]{0,120}\.pop\(\)\}(?:,\s*` + n + `=chrome\.i18n\.getMessage\("\d+"\))*` +
		`(?:,\s*` + n + `=` + n + `\?\s*` + n + `\?\.slice\(10\):\s*void 0,[^{}]{1,300}?;\s*` + n + `\(\{isOpen:[^{}]{1,400}\}\))?;)` +
		`(?P<s236list>return ` + named("s236react") + `\.createElement\("div",\s*\{ref:` + named("s236stackHost") +
		`\.setHost,className:"relative h-full w-full overflow-hidden"\},\s*` + n + `\.createElement\(` + n + `,\s*\{offset:-` + n +
		`,active:` + n + `,depth:0,footer:` + n + `\.includes\("Account"\)\?` + n + `\.createElement\("div",\s*\{className:"flex flex-col border-t border-border p-1"\},\s*` +
		n + `\.createElement\(` + n + `,\s*\{showChevron:!0,\s*className:"mx-1 px-3 py-2\.5",onClick:\(\)=>\{(?:` + named("s236dispatchAccount") + `\(` +
		named("s236navigate") + `\("Account"\)\)|` + named("s236navScreenAccount") + `\("Account"\));` + n + `\.push\("Account"\)\}\}\)\):\s*void 0\},\s*` +
		`(?:\(` + n + `!==void 0\|\|` + n + `\.length>0\)&&)?` + n + `\.createElement\(` + named("s236header") + `,\s*\{text:(?:"Settings"|` + n + `|` + n + `\?\?` + n + `)(?:,breakWords:` + n +
		`!==void 0)?\}\),` + n + `\.map\(` + n + `=>` + n + `\.createElement\(` + named("s236item") +
		`,\s*\{key:` + n + `,text:` + n + `,label:` + n + `\(` + n + `\),\s*onClick:\(\)=>\{(?:` + n + `\(` + n + `\(` + n + `\)\)|` + n + `\(` + n + `\));` + n +
		`\.push\(` + n + `\)\}\}\)\),\s*(?:[\s\S]{1,800}?,)?` + n + `&&` + n + `\.createElement\(` + n + `\.Fragment,\s*null,\s*` + n + `\.createElement\(` + n + `,\s*\{text:(?:"Workspaces"|` + n + `)\}\),` + n + `\.map\(` + n + `=>` + n +
		`\.createElement\(` + n + `,\s*\{key:` + n + `\.uri,text:` + n + `\.name,\s*onClick:\(\)=>\{var ` + n + `=` + n + `\.uri;` + n + `\(` + n +
		`\(\{workspaceUri:` + n + `\}\)\);` + n + `\.push\(` + "`" + `workspace:\$\{` + n + `\}` + "`" + `\)\}\}\)\)\))` +
		`(?P<s236second>\),\s*` + named("s236currentShown") + `&&` + n + `\.createElement\(` + n + `,\s*\{offset:1-` + n + `,active:` + n + `===\s*1,depth:1,exiting:` + n +
		`\.exiting\.includes\(` + named("s236currentExiting") + `\),onExited:\(\)=>\{` + n + `\.onExited\(` + named("s236currentExited") + `\)\},header:` + n + `\.createElement\(` + n + `,\s*\{onBack:` +
		named("s236backUsed") + `\}\)\},` + n + `\.createElement\(` + n + `\.Provider,\s*\{value:!0\},)` +
		`(?P<s236content>` + n + `\?` + n + `\.createElement\(` + n + `,\s*null\):` + n + `\(` + named("s236currentDrawn") + `,\s*(?:` + n + `&&)?` + n + `===1\))` +
		`(?P<s236tail>\)\)\)\};[\s\S]+?var a=` + named("s236useApp") + `\(\),(?:b=` + named("s236policy") + `\(\),c=b\|\||b=)!!a\.get\("settings"\)\?\.hideProjects[\s\S]{1,400}?` +
		`(?:\{(?:settingsFeature:` + n + `,)?projectManagementFeature:` + n + `\}=(?P<s236pmContext>\(0,` + n + `\.useContext\)\(` + n + `\))|` + n +
		`=(?P<s236pmHook>` + n + `\(\)),\s*\{sharedNavItems:)[\s\S]{1,400}?,` + n + `=` + named("s236useProjects") + `\(` + n + `\??\.projectsStateProvider\))`
}()

// settingsProjectsParts are what the patch writes with: the names it calls and the pieces of the view it keeps.
type settingsProjectsParts struct {
	head, list, second, content, tail string
	dispatch, current, stack, react   string
	navigate, header, item            string
	useApp, pmInit, useProjects       string
	// policy is the hook the desktop settings also hide projects by since 2.38, or empty.
	policy string
	// back is the back button's handler, h.pop up to 2.35 and a function of the view's own since, which the patch
	// first offers to the project settings.
	back string
	// navScreen is the function 2.41's view goes to a screen with, or empty where it dispatches navigate's action.
	navScreen string
}

// renderSettingsProjects is the view with the Projects and Not in Project sections, the address's deep link, and the
// project settings in the second panel. Since 2.41 the projects list can hold outside-of-project, which Not in Project
// already shows, so Projects leaves it out.
func renderSettingsProjects(p settingsProjectsParts) string {
	d, c, stk, react := p.dispatch, p.current, p.stack, p.react
	goTo := d + `(` + p.navigate + `(_scr))`
	if p.navScreen != "" {
		goTo = p.navScreen + `(_scr)`
	}
	hidden := `!!` + p.useApp + `().get("settings")?.hideProjects`
	if p.policy != "" {
		hidden = `!!(` + p.policy + `()||` + p.useApp + `().get("settings")?.hideProjects)`
	}
	return p.head + p.pmInit + `,_hp=` + hidden + `,_ps=` + p.useProjects + `(_pm?.projectsStateProvider),_pl=(_ps||[]).filter(_x=>_x?.project&&!_x.project.isWorkspaceOnly&&!_x.project.archived&&_x.project.id!=="outside-of-project"),_init=(0,` + react + `.useRef)(!1);window.__agyProjectSettingsHost=!!` + c + `?.startsWith("project:");if(!window.__agyProjectSettingsHost)window.__agyProjectSettingsBack=null;(0,` + react + `.useEffect)(()=>()=>{window.__agyProjectSettingsHost=!1;window.__agyProjectSettingsBack=null},[]);(0,` + react + `.useEffect)(()=>{if(_init.current)return;_init.current=!0;try{var _u=new URLSearchParams(window.location.search),_cl=s=>s?s.replace(/^"|"$/g,""):"",_pid=_cl(_u.get("settingsProjectId")),_scr=_cl(_u.get("settingsScreen"));if(_pid){` + d + `({type:"settingsScreen/setContextProjectId",payload:_pid});` + d + `({type:"settingsScreen/navigateToProjectScreen",payload:{projectId:_pid}});if(_scr)` + goTo + `;` + stk + `.push("project:"+_pid)}else if(_scr&&_scr!=="General"){` + goTo + `;` + stk + `.push(_scr)}}catch(_e){}},[]);` + p.list + `,!_hp&&_pm&&_pl.length>0&&` + react + `.createElement(` + react + `.Fragment,null,` + react + `.createElement(` + p.header + `,{text:"Projects"}),_pl.map(_p=>` + react + `.createElement(` + p.item + `,{key:_p.project.id,text:_p.project.name||"Project",label:_p.project.name||"Project",onClick:()=>{` + d + `({type:"settingsScreen/setContextProjectId",payload:_p.project.id});` + d + `({type:"settingsScreen/navigateToProjectScreen",payload:{projectId:_p.project.id}});` + stk + `.push("project:"+_p.project.id)}}))),_pm&&` + react + `.createElement(` + react + `.Fragment,null,` + react + `.createElement(` + p.header + `,{text:"Not in Project"}),` + react + `.createElement(` + p.item + `,{key:"outside-of-project",text:"Conversations",label:"Conversations",onClick:()=>{` + d + `({type:"settingsScreen/setContextProjectId",payload:"outside-of-project"});` + d + `({type:"settingsScreen/navigateToProjectScreen",payload:{projectId:"outside-of-project"}});` + stk + `.push("project:outside-of-project")}}))` +
		strings.Replace(p.second, `{onBack:`+p.back+`}`, `{onBack:()=>{if(`+c+`?.startsWith("project:")&&window.__agyProjectSettingsBack?.())return;`+p.back+`()}}`, 1) +
		c + `?.startsWith("project:")&&window.__agyProjectSettings?` + react + `.createElement(window.__agyProjectSettings,null):` + p.content + p.tail
}

// settingsProjects236 gives a named group of mobileSettingsProjectsRe's 2.36 form, or nil.
func settingsProjects236(groups [][]byte, name string) []byte {
	i := mobileSettingsProjectsRe.SubexpIndex(name)
	if i < 0 || i >= len(groups) {
		return nil
	}
	return groups[i]
}

// settingsProjects236IsKnown says whether a match of the 2.36 form is the view the patch writes for: the stack it
// pushes onto is the one the view is drawn with and reads the open screen from, the screen it shows is the open one,
// the back button is the view's own function, and the store's dispatch is the one the Account row calls.
func settingsProjects236IsKnown(groups [][]byte) bool {
	g := func(name string) []byte { return settingsProjects236(groups, name) }
	if g("s236head") == nil {
		return true
	}
	return bytes.Equal(g("s236stack"), g("s236stackPath")) && bytes.Equal(g("s236stack"), g("s236stackHost")) &&
		bytes.Equal(g("s236current"), g("s236currentShown")) && bytes.Equal(g("s236current"), g("s236currentExiting")) &&
		bytes.Equal(g("s236current"), g("s236currentExited")) && bytes.Equal(g("s236current"), g("s236currentDrawn")) &&
		bytes.Equal(g("s236back"), g("s236backUsed")) &&
		(g("s236navScreen") != nil && bytes.Equal(g("s236navScreen"), g("s236navScreenAccount")) ||
			g("s236navScreen") == nil && bytes.Equal(g("s236dispatch"), g("s236dispatchAccount")))
}

// mobileSettingsProjects236Replace writes the 2.36 form.
func mobileSettingsProjects236Replace(groups [][]byte) string {
	g := func(name string) string { return string(settingsProjects236(groups, name)) }
	pmInit := `var {projectManagementFeature:_pm}=` + g("s236pmContext")
	if settingsProjects236(groups, "s236pmHook") != nil {
		pmInit = `var _pm=` + g("s236pmHook")
	}
	return renderSettingsProjects(settingsProjectsParts{
		head: "var " + g("s236head"), list: g("s236list"), second: g("s236second"), content: g("s236content"), tail: g("s236tail"),
		dispatch: g("s236dispatch"), current: g("s236current"), stack: g("s236stack"), react: g("s236react"),
		navigate: g("s236navigate"), header: g("s236header"), item: g("s236item"),
		useApp: g("s236useApp"), pmInit: pmInit, useProjects: g("s236useProjects"), back: g("s236back"), policy: g("s236policy"),
		navScreen: g("s236navScreen"),
	})
}

// mobileHomeRowsReadTheirName says whether a match of mobileHomeNewConvoRowRe that stores whether the rows are drawn
// in a name, as 2.36 does, then returns on that name, or since 2.41 returns early unless that name is set.
func mobileHomeRowsReadTheirName(g [][]byte) bool {
	if g[3] == nil {
		return true
	}
	name := regexp.QuoteMeta(string(g[3]))
	return regexp.MustCompile(`;\s*return\s+` + name + `\s*\?|;\s*if\(!` + name + `\)return null;`).Match(g[4])
}

// mobileHomeRowsInVarList says whether a match of mobileHomeNewConvoRowRe whose condition follows a comma, as since
// 2.39, is in a var list, which the flag the patch adds can join. The statement the comma is in starts after the last
// semicolon before it.
func mobileHomeRowsInVarList(g [][]byte) bool {
	head := bytes.TrimRight(g[1], " \t\r\n")
	if !bytes.HasSuffix(head, []byte(",")) {
		return true
	}
	statement := bytes.TrimLeft(head[bytes.LastIndexByte(head, ';')+1:], " \t\r\n")
	return bytes.HasPrefix(statement, []byte("var ")) || bytes.HasPrefix(statement, []byte("let ")) || bytes.HasPrefix(statement, []byte("const "))
}
