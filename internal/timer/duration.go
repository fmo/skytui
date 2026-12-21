package timer

import (
	"errors"
	"time"
)

// ValidateDuration checks that a session lasts a positive whole number of seconds.
func ValidateDuration(duration time.Duration) error {
	if duration < time.Second || duration%time.Second != 0 {
		return errors.New("duration should be at least 1 second and use whole seconds")
	}
	return nil
}
