package entity

import (
	"strconv"
	"strings"
	"testing"

	"github.com/brienze1/xenon/internal/domain/enums/runcheckkind"
	"github.com/brienze1/xenon/internal/domain/enums/runstepstate"
	"github.com/brienze1/xenon/internal/domain/enums/scriptownerkind"
	"github.com/brienze1/xenon/internal/domain/enums/teststatus"
)

func scannedScript(owner string, calls ...ScannedCall) ScriptScanned {
	return ScriptScanned{Script: ScriptRef{OwnerKind: scriptownerkind.Request, OwnerName: owner}, Scan: ScriptScan{Calls: calls}}
}

func literalTest(name string) ScannedCall {
	return ScannedCall{Kind: runcheckkind.Test, Text: NewKnownText(name)}
}

func dynamicTest() ScannedCall {
	return ScannedCall{Kind: runcheckkind.Test, Text: NewUnknownText()}
}

func partialTest(before, after string) ScannedCall {
	return ScannedCall{Kind: runcheckkind.Test, Text: NewKnownText(before).Join(NewUnknownText()).Join(NewKnownText(after))}
}

func passed(name string) TestResult {
	return TestResult{Name: name, Status: teststatus.Passed}
}

func checksOf(step RunRowStep) string {
	parts := make([]string, 0, len(step.Checks))
	for _, check := range step.Checks {
		part := check.Label + ":" + check.State.String()
		if !check.Expected {
			part += "+"
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, " ")
}

func plannedLive(pre ...ScriptScanned) *RunRowLive {
	live := NewRunRowLive()
	live.Plan(NewRunRowSteps(pre, nil))
	return live
}

func TestNewRunRowStepsLabelsScannedCalls(t *testing.T) {
	steps := NewRunRowSteps(
		[]ScriptScanned{scannedScript("S", literalTest("ok"), dynamicTest(), ScannedCall{Kind: runcheckkind.SendRequest, Text: NewKnownText("GET {{api}}/a")}, ScannedCall{Kind: runcheckkind.SendRequest, Text: NewUnknownText()})},
		[]ScriptScanned{scannedScript("S")},
	)
	if len(steps) != 3 || steps[1].Phase.String() != "request" || steps[2].Phase.String() != "post_response" {
		t.Fatalf("steps = %+v", steps)
	}
	if got := checksOf(steps[0]); got != "ok:waiting Test #2:waiting GET {{api}}/a:waiting pm.sendRequest #2:waiting" {
		t.Errorf("checks = %q", got)
	}
}

func TestRunRowLiveRecordsTests(t *testing.T) {
	cases := []struct {
		name  string
		scan  []ScannedCall
		tests []TestResult
		want  string
	}{
		{"literal names match", []ScannedCall{literalTest("a"), literalTest("b")}, []TestResult{passed("b"), passed("a")}, "a:passed b:passed"},
		{"dynamic name takes the actual name", []ScannedCall{dynamicTest()}, []TestResult{passed("check 0")}, "check 0:passed"},
		{"partly known name takes the real one", []ScannedCall{partialTest("built ", " ok")}, []TestResult{passed("built 7 ok")}, "built 7 ok:passed"},
		{"exact before fitting before unnamed", []ScannedCall{dynamicTest(), partialTest("a", ""), literalTest("ab")}, []TestResult{passed("ab"), passed("ac"), passed("b")}, "b:passed ac:passed ab:passed"},
		{"partly known name of another test", []ScannedCall{partialTest("built ", "")}, []TestResult{passed("other")}, "built …:waiting other:passed+"},
		{"unmatched tests are appended", []ScannedCall{literalTest("loop"), literalTest("never")}, []TestResult{passed("loop"), passed("loop")}, "loop:passed never:waiting loop:passed+"},
		{"failed and skipped", []ScannedCall{literalTest("a"), literalTest("b")}, []TestResult{{Name: "a", Status: teststatus.Failed, ErrorMessage: "boom"}, {Name: "b", Status: teststatus.Skipped}}, "a:failed b:skipped"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			live := plannedLive(scannedScript("S", tc.scan...))
			live.StartStep(0)
			for _, test := range tc.tests {
				live.RecordTest(0, test)
			}
			if got := checksOf(live.Steps[0]); got != tc.want {
				t.Errorf("checks = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRunRowLiveCursorFollowsTheScript(t *testing.T) {
	live := plannedLive(scannedScript("S", literalTest("first"), ScannedCall{Kind: runcheckkind.SendRequest, Text: NewKnownText("GET u")}, literalTest("after")))
	live.StartStep(0)
	if got := checksOf(live.Steps[0]); got != "first:running GET u:waiting after:waiting" {
		t.Errorf("started = %q", got)
	}
	live.RecordTest(0, passed("first"))
	if got := checksOf(live.Steps[0]); got != "first:passed GET u:running after:waiting" {
		t.Errorf("after first = %q", got)
	}
	ref := live.StartRequest(0, "GET", "u")
	if got := checksOf(live.Steps[0]); ref != 1 || got != "first:passed GET u:running after:waiting" {
		t.Errorf("in flight = %d %q", ref, got)
	}
	live.FinishRequest(0, ref, false)
	if got := checksOf(live.Steps[0]); got != "first:passed GET u:done after:running" {
		t.Errorf("done = %q", got)
	}
}

func TestRunRowLiveListReplacesTheChecksOfAStep(t *testing.T) {
	live := plannedLive(scannedScript("S", literalTest("old")))
	live.List(0, ScriptScan{Calls: []ScannedCall{literalTest("new"), literalTest("next")}})
	live.StartStep(0)
	live.List(9, ScriptScan{})
	if got := checksOf(live.Steps[0]); got != "new:running next:waiting" {
		t.Errorf("checks = %q", got)
	}
}

func TestScriptScanWithSecretsMasked(t *testing.T) {
	scan := ScriptScan{Calls: []ScannedCall{partialTest("uses key ", " now")}}
	masked := scan.WithSecretsMasked(func(text string) (string, bool) { return strings.ReplaceAll(text, "key", "•"), true })
	if got := masked.Calls[0].Text.String(); got != "uses • … now" {
		t.Errorf("masked = %q", got)
	}
}

func TestRunRowLiveFinishStep(t *testing.T) {
	live := plannedLive(scannedScript("S", literalTest("a"), literalTest("never"), literalTest("legacy")))
	live.StartStep(0)
	live.RecordTest(0, passed("a"))
	live.FinishStep(0, false, []TestResult{passed("a"), passed("legacy")})
	if got := checksOf(live.Steps[0]); live.Steps[0].State != runstepstate.Passed || got != "a:passed never:not_run legacy:passed" {
		t.Errorf("finished = %s %q", live.Steps[0].State, got)
	}
	live.FinishStep(1, true, nil)
	if live.Steps[1].State != runstepstate.Failed {
		t.Errorf("failed request step = %s", live.Steps[1].State)
	}
}

func TestRunRowLiveSkipRestAndStoppedSteps(t *testing.T) {
	live := plannedLive(scannedScript("A", literalTest("a")), scannedScript("B", literalTest("b")))
	live.StartStep(0)
	live.FinishStep(0, false, nil)
	live.StartStep(1)
	stopped := live.StoppedSteps()
	if stopped[0].State != runstepstate.Passed || stopped[1].State != runstepstate.Stopped || stopped[2].State != runstepstate.NotRun || len(stopped[1].Checks) != 0 {
		t.Errorf("stopped = %+v", stopped)
	}
	live.SkipRest(2)
	if live.Steps[2].State != runstepstate.NotRun || live.Steps[1].State != runstepstate.Running {
		t.Errorf("skipped = %+v", live.Steps)
	}
}

func TestRunRowLiveKeepsEveryTestAndTheLastConsoleLines(t *testing.T) {
	live := plannedLive(scannedScript("S", dynamicTest()))
	live.StartStep(0)
	for index := range 5000 {
		live.RecordTest(0, passed("check "+strconv.Itoa(index)))
		live.Log(ConsoleEntry{ID: strconv.Itoa(index)})
	}
	checks := live.Steps[0].Checks
	if len(checks) != 5000 || checks[4999].Label != "check 4999" {
		t.Errorf("checks = %d, last %+v", len(checks), checks[len(checks)-1])
	}
	if len(live.Console) != LiveConsoleLimit || live.EarlierConsole != 4500 || live.Console[0].ID != "4500" {
		t.Errorf("console = %d, earlier %d, first %s", len(live.Console), live.EarlierConsole, live.Console[0].ID)
	}
}

func TestRunChangeLiveKeepsHandedOutCopies(t *testing.T) {
	run := listingRun(1, "running")
	run.Starting(RunPlanRow{Name: "A"}, 0, 0, run.StartedAt)
	run.ChangeLive(func(live *RunRowLive) { live.Plan(NewRunRowSteps(nil, nil)) })
	copied := run
	run.ChangeLive(func(live *RunRowLive) { live.StartStep(0) })
	if copied.Progress.Live.Steps[0].State != runstepstate.Waiting || run.Progress.Live.Steps[0].State != runstepstate.Running {
		t.Errorf("copy changed: %+v", copied.Progress.Live.Steps)
	}
	run.Record(RunRowResult{}, run.StartedAt)
	if run.Progress.Live != nil || run.Progress.IsRowRunning() {
		t.Errorf("recorded progress = %+v", run.Progress)
	}
	run.ChangeLive(func(*RunRowLive) { t.Error("no row runs") })
}

func TestRunExportedDropsLiveViewFields(t *testing.T) {
	run := listingRun(1, "running", RunRowResult{Position: 2, Steps: []RunRowStep{{}}})
	run.Starting(RunPlanRow{Name: "A"}, 1, 0, run.StartedAt)
	exported := run.Exported()
	if len(exported.Planned) != 0 || exported.Rows[0].Position != 0 || exported.Rows[0].Steps != nil || exported.Progress.Live != nil || exported.Progress.IsRowRunning() || exported.Progress.Position != 0 {
		t.Errorf("exported = %+v", exported)
	}
	if len(run.Planned) != 3 || run.Rows[0].Position != 2 {
		t.Error("Exported changed the run")
	}
}
