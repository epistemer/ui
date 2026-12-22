package elements

import "github.com/epistemer/i18n"

// ui's own text (§2.5, §11). The keys and their English texts are the
// contract; an app changes them through translations.
var (
	alertInfo      = i18n.Key("ui.elements.alert.info", "Information:")
	alertSuccess   = i18n.Key("ui.elements.alert.success", "Success:")
	alertWarning   = i18n.Key("ui.elements.alert.warning", "Warning:")
	alertDanger    = i18n.Key("ui.elements.alert.danger", "Error:")
	boolYes        = i18n.Key("ui.elements.bool.yes", "Yes")
	boolNo         = i18n.Key("ui.elements.bool.no", "No")
	emptyNone      = i18n.Key("ui.elements.empty.none", "None")
	spinnerLoading = i18n.Key("ui.elements.spinner.loading", "Loading")
	imageZoom      = i18n.Key("ui.elements.image.zoom", "Enlarge %s")
	imageDownload  = i18n.Key("ui.elements.image.download", "Download")
	markdownCode   = i18n.Key("ui.elements.markdown.code", "Code %d")
	markdownTable  = i18n.Key("ui.elements.markdown.table", "Table %d")
	dialogClose    = i18n.Key("ui.components.dialog.close", "Close") // the zoom dialog's, as components' dialogs
)
