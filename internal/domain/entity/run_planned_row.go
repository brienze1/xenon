package entity

type RunPlannedRow struct {
	Name       string
	Method     string
	AliasName  string
	FolderPath []string
	Position   int
	Number     int
}

// NewRunPlannedRows snapshots the rows a functional run plays in each iteration, in order.
func NewRunPlannedRows(rows []RunPlanRow) []RunPlannedRow {
	planned := make([]RunPlannedRow, 0, len(rows))
	for position, row := range rows {
		planned = append(planned, RunPlannedRow{
			Position:   position,
			Number:     row.Number,
			Name:       row.Name,
			Method:     row.Method,
			AliasName:  row.aliasName(),
			FolderPath: append([]string{}, row.FolderPath...),
		})
	}
	return planned
}

func (r RunPlanRow) aliasName() string {
	if IsDefaultAliasID(r.AliasID) {
		return ""
	}
	for _, alias := range r.Aliases {
		if alias.ID == r.AliasID {
			return alias.Name
		}
	}
	return ""
}
