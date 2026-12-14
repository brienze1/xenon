package entity

import (
	"reflect"
	"testing"
)

func TestNewRunPlannedRows(t *testing.T) {
	rows := []RunPlanRow{
		{RunRow: RunRow{RequestID: "a", Selected: true}, Name: "Login", Method: "POST", FolderPath: []string{"Auth"}, Number: 1},
		{RunRow: RunRow{RequestID: "b", AliasID: "x", Selected: true}, Name: "Get", Method: "GET", Aliases: []RequestAlias{{ID: "x", Name: "Admin"}}, Number: 2},
		{RunRow: RunRow{RequestID: "c", AliasID: "gone", Selected: true}, Name: "Gone", Method: "GET", Number: 3},
	}

	got := NewRunPlannedRows(rows)

	want := []RunPlannedRow{
		{Position: 0, Number: 1, Name: "Login", Method: "POST", FolderPath: []string{"Auth"}},
		{Position: 1, Number: 2, Name: "Get", Method: "GET", AliasName: "Admin", FolderPath: []string{}},
		{Position: 2, Number: 3, Name: "Gone", Method: "GET", FolderPath: []string{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("NewRunPlannedRows() = %+v, want %+v", got, want)
	}
}
