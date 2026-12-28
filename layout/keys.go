package layout

import "github.com/epistemer/i18n"

// ui's own text (§2.5, §11).
var (
	appSkip       = i18n.Key("ui.layout.app.skip", "Skip to content")
	appNavigation = i18n.Key("ui.layout.app.navigation", "Main")
	appOpenNav    = i18n.Key("ui.layout.app.open_navigation", "Open navigation")
	appWaiting    = i18n.Key("ui.layout.app.waiting", "(%d waiting)")
	appInside     = i18n.Key("ui.layout.app.waiting_inside", "(something in it waits)")
	pageCrumbs    = i18n.Key("ui.layout.page.breadcrumb", "Breadcrumb")
	schemeLabel   = i18n.Key("ui.layout.scheme.label", "Theme")
	schemeSystem  = i18n.Key("ui.layout.scheme.system", "System")
	schemeLight   = i18n.Key("ui.layout.scheme.light", "Light")
	schemeDark    = i18n.Key("ui.layout.scheme.dark", "Dark")
	localeLabel   = i18n.Key("ui.layout.locale.label", "Language")
)
