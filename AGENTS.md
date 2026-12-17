# Architecture direction

SkyTUI is moving gradually toward a ports and adapters architecture. Use this as a direction for small refactors as the project evolves.

- `internal/domain` holds project and session types, timer rules, and history calculations.
- `internal/service` coordinates workflows such as project deletion and session completion. Define small interfaces here when a workflow needs interchangeable implementations of storage or other external capabilities.
- `internal/infra` holds concrete adapters such as CSV storage, migration, and OS notifications.
- `internal/tui` holds Bubble Tea screens, messages, input handling, and rendering.

Services depend on the domain. The TUI calls service operations, and `main.go` supplies the concrete adapters. Extract one boundary at a time and preserve existing behavior, saved data formats, and recovery guarantees during refactors.
