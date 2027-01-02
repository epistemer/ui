package components

import "github.com/epistemer/i18n"

// ui's own text (§2.5, §11).
var (
	dialogClose  = i18n.Key("ui.components.dialog.close", "Close")
	replyNotYet  = i18n.Key("ui.components.reply.not_yet", "Saved, but it can't be chosen yet")
	confirmTitle = i18n.Key("ui.components.confirm.title", "Are you sure?")
	confirmYes   = i18n.Key("ui.components.confirm.yes", "Confirm")
	confirmNo    = i18n.Key("ui.components.confirm.no", "Cancel")
	toastClose   = i18n.Key("ui.components.toast.close", "Dismiss")
	toastFailed  = i18n.Key("ui.components.toast.failed", "That was refused, or got no answer. Reload the page to see how things stand.")

	actionDialogLabel = i18n.Key("ui.components.actions.dialog", "Action")
)

// The page's status line says what a Spinner does, and a toast's hidden level words
// are Alert's: the same keys, one translation.
var (
	toastLoading = i18n.Key("ui.elements.spinner.loading", "Loading")

	toastInfo    = i18n.Key("ui.elements.alert.info", "Information:")
	toastSuccess = i18n.Key("ui.elements.alert.success", "Success:")
	toastWarning = i18n.Key("ui.elements.alert.warning", "Warning:")
	toastDanger  = i18n.Key("ui.elements.alert.danger", "Error:")
)
