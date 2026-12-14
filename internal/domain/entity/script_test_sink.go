package entity

// ScriptTestSink receives each pm.test of a script as it is recorded.
type ScriptTestSink func(test TestResult)
