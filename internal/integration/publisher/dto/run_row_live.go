package dto

import "github.com/brienze1/xenon/internal/domain/entity"

type RunRowLive struct {
	Steps          []RunRowStep   `json:"steps"`
	Console        []ConsoleEntry `json:"console"`
	EarlierConsole int            `json:"earlier_console"`
}

func NewRunRowLive(live *entity.RunRowLive) *RunRowLive {
	if live == nil {
		return nil
	}
	console := make([]ConsoleEntry, 0, len(live.Console))
	for _, entry := range live.Console {
		console = append(console, NewConsoleEntry(entry))
	}
	return &RunRowLive{Steps: NewRunRowSteps(live.Steps), Console: console, EarlierConsole: live.EarlierConsole}
}
