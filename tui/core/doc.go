// Package tui (import path github.com/krewire/ui/tui/core) is the
// command-line application model of the Krewire TUI module. It builds on the
// standard library's flag and log/slog packages and on
// github.com/krewire/ui/tui/term.
//
// Responsibilities:
//   - Application lifecycle (App, Run, version, slog integration).
//   - Command tree composition (Command, groups, aliases, hints).
//   - Progressive-disclosure help (core workflows first, the full command
//     reference with --all).
//   - Output modes (--colored, --plain, --ui, --json, --agent, --compact)
//     and streams (data on stdout, diagnostics on stderr).
//   - Fuzzy command suggestions for mistyped commands.
//
// Related packages in the same module:
//
//   - github.com/krewire/ui/tui: facade that re-exports the most used names
//     from this package and from term.
//   - github.com/krewire/ui/tui/core/prompt: prompts and formatted output
//     blocks.
//   - github.com/krewire/ui/tui/term: terminal capability detection, ANSI
//     styling and raw terminal primitives. It never imports this package.
//   - github.com/krewire/ui/tui/screen: alternate-screen renderer.
//
// Add a subpackage only when a subsystem has a distinct API contract,
// stateful behaviour and can be tested on its own. Avoid generic utils,
// common or internal packages.
package tui
