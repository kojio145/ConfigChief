package main

import "github.com/kojio145/configchief/internal/ui"

// The check of new configurations (spec 14.35).

// ConfigCheckStart tells the files of input/new and the bases that can be
// used, before the check runs.
func (a *App) ConfigCheckStart() (r0 *ui.ConfigCheckStartView, err error) {
	defer a.guard("ConfigCheckStart", &err)
	return a.s.ConfigCheckStart()
}

// RunConfigCheck checks input/new with the bases ticked and shows the
// devices asked for (none = all).
func (a *App) RunConfigCheck(bases, devices []string) (r0 *ui.ConfigCheckView, err error) {
	defer a.guard("RunConfigCheck", &err)
	return a.s.RunConfigCheck(bases, devices)
}

// ConfigCheckDevice gives one device of the result: its text with the
// findings on the lines.
func (a *App) ConfigCheckDevice(host string) (r0 *ui.ConfigDeviceView, err error) {
	defer a.guard("ConfigCheckDevice", &err)
	return a.s.ConfigCheckDevice(host)
}

// ApproveConfigCheck approves the findings picked, one approval each.
func (a *App) ApproveConfigCheck(keys []string, reason, by string) (r0 *ui.ConfigCheckView, err error) {
	defer a.guard("ApproveConfigCheck", &err)
	return a.s.ApproveConfigCheck(keys, reason, by)
}

// UnapproveConfigCheck takes an approval away.
func (a *App) UnapproveConfigCheck(id string) (r0 *ui.ConfigCheckView, err error) {
	defer a.guard("UnapproveConfigCheck", &err)
	return a.s.UnapproveConfigCheck(id)
}

// WriteRulesTemplate writes the template of the table of rules and tells
// where (the path in the case).
func (a *App) WriteRulesTemplate() (r0 string, err error) {
	defer a.guard("WriteRulesTemplate", &err)
	return a.s.WriteRulesTemplate()
}

// WriteRulesDraft makes a draft of the table of rules from the new
// configurations that are there (spec 14.38).
func (a *App) WriteRulesDraft(share, head int, devices []string) (r0 *ui.RulesDraftView, err error) {
	defer a.guard("WriteRulesDraft", &err)
	return a.s.WriteRulesDraft(share, head, devices)
}

// SetConfigCheckPair keeps the old device chosen for a new one ("" = take
// the choice away) and tells what was done.
func (a *App) SetConfigCheckPair(newHost, oldHost string) (r0 string, err error) {
	defer a.guard("SetConfigCheckPair", &err)
	return a.s.SetConfigCheckPair(newHost, oldHost)
}
