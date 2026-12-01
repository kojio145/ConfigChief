package ui

import "github.com/kojio145/configchief/internal/ops"

// LinkFacts tells what the table where the new interfaces are picked needs
// besides the sheets (spec 14.23, 14.24, 14.30.7): which ports of each new
// device are those of its built-in switch, as the model of the pack says,
// and the VLANs of the old interface of each row as values. The page knows
// no form of a name and reads no sentence back.
func (s *Session) LinkFacts() (*ops.LinkFacts, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.begin()
	if err != nil {
		return nil, err
	}
	return e.LinkFacts()
}
