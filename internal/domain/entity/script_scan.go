package entity

type ScriptScan struct {
	Calls []ScannedCall
}

func (s ScriptScan) WithSecretsMasked(mask func(text string) (string, bool)) ScriptScan {
	masker := secretMasker{mask: mask}
	calls := make([]ScannedCall, 0, len(s.Calls))
	for _, call := range s.Calls {
		call.Text = call.Text.MapParts(masker.text)
		calls = append(calls, call)
	}
	return ScriptScan{Calls: calls}
}
