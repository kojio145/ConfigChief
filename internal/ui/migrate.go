package ui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/kojio145/configchief/internal/ops"
)

// migFindings gives the findings of a migration (appendix C 1.3) for a
// screen: the comparison and the mapping show them in their lists, and a
// row is tied to its finding by the fingerprint in the column 指摘 ID.
func migFindings(e *ops.Env, v *ops.Verdicts) []FindingView {
	out := []FindingView{}
	if v == nil {
		return out
	}
	for _, f := range v.Items {
		out = append(out, findingView(e, nil, f))
	}
	return out
}

// The screens that show findings of a migration and approve them. Each
// keeps its own list (spec 14.30.2): the mapping, the comparison, the lists
// of the customer, the logs of the work and the logs after it.
const (
	MigMapping  = "mapping"
	MigCompare  = "compare"
	MigCustomer = "customer"
	MigLogs     = "logs:" // + "load" | "verify"
)

func (s *Session) keepMig(screen string, v *ops.Verdicts) {
	if s.mig == nil {
		s.mig = map[string]*ops.Verdicts{}
	}
	s.mig[screen] = v
}

// ApproveMigration approves a finding of a migration that a screen shows
// (screen: MigMapping and the like; the list that screen showed last is the
// one looked into). scope: "" = this finding only, "device" = the findings
// of the same check, table and column on its device, "all" = those on every
// device. Nothing but state/approvals.yaml is written: the screen asks for
// the list again.
func (s *Session) ApproveMigration(screen, key, scope, reason, by string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.env == nil {
		return "", errNoCase
	}
	f := s.mig[screen].Of(key)
	if f == nil {
		return "", errGone
	}
	req := ops.ApproveRequest{Reason: reason, By: by}
	switch scope {
	case "":
		req.Finding = key
	case "device":
		if f.Device == "" {
			return "", errOneDevice
		}
		req.Rule, req.Devices, req.Table, req.Column = f.RuleID, f.Device, f.Ref.Table, f.Ref.Column
	case "all":
		req.Rule, req.Devices, req.Table, req.Column = f.RuleID, "*", f.Ref.Table, f.Ref.Column
	default:
		return "", fmt.Errorf("承認の範囲「%s」は使えません", scope)
	}
	e, err := s.beginWrite()
	if err != nil {
		return "", err
	}
	a, err := e.Approve(req, s.now())
	if err != nil {
		return "", err
	}
	if name := strings.TrimSpace(by); name != s.name {
		s.setName(name)
	}
	return approved(a.Hits), nil
}

// UnapproveMigration takes an approval back; the screen asks for the list
// again.
func (s *Session) UnapproveMigration(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.env == nil {
		return errNoCase
	}
	e, err := s.beginWrite()
	if err != nil {
		return err
	}
	return e.Unapprove(id, s.now())
}

// ApproveMigrationMany approves findings of a migration that the mapping or
// the comparison shows, picked together: one approval each, with the same
// reason (spec 14.22.10; appendix C 3.2). The screen asks for the list again.
func (s *Session) ApproveMigrationMany(screen string, keys []string, reason, by string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.env == nil {
		return "", errNoCase
	}
	list := s.mig[screen]
	if list == nil {
		return "", errGone
	}
	if len(keys) == 0 {
		return "", errors.New("承認する指摘を選んでください")
	}
	e, err := s.beginWrite()
	if err != nil {
		return "", err
	}
	done, left, err := e.ApproveFindings(list.Items, keys, reason, by, s.now())
	if err != nil {
		return "", err
	}
	if name := strings.TrimSpace(by); name != s.name {
		s.setName(name)
	}
	return manyApproved(len(done), left), nil
}
