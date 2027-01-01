package timer

import "time"

type (
	Status int
	Kind   int
)

const (
	Running Status = iota
	Paused
	Completed
)

// Keep these values stable because SQLite stores the session kind.
const (
	Focus Kind = iota
	ShortBreak
	LongBreak
)

type Session struct {
	kind      Kind
	deadline  time.Time
	status    Status
	duration  time.Duration
	remaining time.Duration
	pauseTime time.Time
}

func New(kind Kind, duration time.Duration, now time.Time) *Session {
	deadline := now.Add(duration)

	return &Session{
		deadline:  deadline,
		remaining: duration,
		duration:  duration,
		status:    Running,
		kind:      kind,
	}
}

func RestorePaused(kind Kind, duration, remaining time.Duration, now time.Time) *Session {
	return &Session{
		kind:      kind,
		deadline:  now.Add(remaining),
		status:    Paused,
		duration:  duration,
		remaining: remaining,
		pauseTime: now,
	}
}

func RestoreRunning(kind Kind, duration time.Duration, deadline, now time.Time) *Session {
	session := &Session{
		kind:     kind,
		deadline: deadline,
		status:   Running,
		duration: duration,
	}
	session.Tick(now)
	return session
}

func (s *Session) Duration() time.Duration {
	return s.duration
}

func (s *Session) Deadline() time.Time {
	return s.deadline
}

func (s *Session) Remaining() time.Duration {
	return s.remaining
}

func (s *Session) Kind() Kind {
	return s.kind
}

func (s *Session) Status() Status {
	return s.status
}

func (s *Session) Pause(now time.Time) {
	if s.status != Running {
		return
	}

	s.pauseTime = now
	s.status = Paused
}

func (s *Session) Resume(now time.Time) {
	if s.status != Paused {
		return
	}

	s.status = Running
	s.deadline = s.deadline.Add(now.Sub(s.pauseTime))
}

func (s *Session) Elapsed() time.Duration {
	return s.duration - s.remaining
}

func (s *Session) Progress() float64 {
	return float64(s.Elapsed()) / float64(s.duration)
}

func (s *Session) Tick(now time.Time) {
	if s.status != Running {
		return
	}

	remaining := s.deadline.Sub(now)

	s.remaining = remaining.Round(time.Second)

	if remaining <= 0 {
		s.remaining = 0
		s.status = Completed
	}
}
