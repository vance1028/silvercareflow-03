package domain

import "strings"

type CareTaskFilter struct {
	PlanID string
	Status CareTaskStatus
	Search string
}

func (f CareTaskFilter) Normalize() CareTaskFilter {
	f.PlanID = strings.TrimSpace(f.PlanID)
	f.Search = strings.TrimSpace(strings.ToLower(f.Search))
	return f
}

func (f CareTaskFilter) Matches(s CareTask) bool {
	f = f.Normalize()
	if f.PlanID != "" && s.PlanID != f.PlanID {
		return false
	}
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	if f.Search != "" && !strings.Contains(strings.ToLower(s.TaskCode), f.Search) {
		return false
	}
	return true
}
