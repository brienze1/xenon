package entity

import "github.com/brienze1/xenon/internal/domain/enums"

// ScriptScan lists the pm.test and pm.sendRequest calls found in a script's source, in source order.
type ScriptScan struct {
	Calls []ScannedCall
}

type ScannedCall struct {
	Kind    enums.RunCheckKind
	Name    string
	Method  string
	URL     string
	Literal bool
}

type ScriptScanned struct {
	Script ScriptRef
	Scan   ScriptScan
}
