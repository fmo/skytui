package project

import "fmt"

type SessionUnassigner interface {
	UnassignProject(projectID string) error
}

// DeleteAndUnassignSessions unassigns sessions after the project backup succeeds.
// The bool reports whether that step completed, even if project removal failed.
func (s *Store) DeleteAndUnassignSessions(projectID string, sessions SessionUnassigner) (bool, error) {
	reassigned := false
	err := s.DeleteAfterBackup(projectID, func() error {
		if err := sessions.UnassignProject(projectID); err != nil {
			return fmt.Errorf("reassign project sessions: %w", err)
		}
		reassigned = true
		return nil
	})
	return reassigned, err
}
