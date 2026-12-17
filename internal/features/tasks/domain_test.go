package tasks

import (
	"speccly/internal/shared/utils"
	"testing"
)

func TestValidateDueDate(t *testing.T) {
	today := utils.AppTodayUTC()

	yesterdayStr := today.AddDate(0, 0, -1).Format("2006-01-02")
	todayStr := today.Format("2006-01-02")
	tomorrowStr := today.AddDate(0, 0, 1).Format("2006-01-02")

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "past date rejected", input: yesterdayStr, wantErr: true},
		{name: "today rejected", input: todayStr, wantErr: true},
		{name: "tomorrow accepted", input: tomorrowStr, wantErr: false},
		{name: "trimmed tomorrow accepted", input: "  " + tomorrowStr + "  ", wantErr: false},
		{name: "invalid format rejected", input: "20-12-2026", wantErr: true},
		{name: "non-date text rejected", input: "mañana", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := validateDueDate(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for input %q, got nil (value=%q)", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for input %q: %v", tc.input, err)
			}
			if got != tomorrowStr {
				t.Fatalf("expected %q, got %q", tomorrowStr, got)
			}
		})
	}
}

func TestNewTaskAndUpdateDueDate(t *testing.T) {
	today := utils.AppTodayUTC()
	todayStr := today.Format("2006-01-02")
	tomorrowStr := today.AddDate(0, 0, 1).Format("2006-01-02")
	emptyStr := ""

	if _, err := newTask(1, 1, nil, ExecutionModeIndividual, "Test", "", nil, &todayStr, "", []uint64{1}, 1); err == nil {
		t.Fatal("expected newTask to reject today's due date")
	}

	task, err := newTask(1, 1, nil, ExecutionModeIndividual, "Test", "", nil, &tomorrowStr, "", []uint64{1}, 1)
	if err != nil {
		t.Fatalf("expected newTask to accept tomorrow's due date, got: %v", err)
	}
	if task.DueDate == nil || *task.DueDate != tomorrowStr {
		t.Fatalf("expected task.DueDate=%q, got %v", tomorrowStr, task.DueDate)
	}

	if _, err := buildTaskUpdateData(nil, nil, nil, nil, &todayStr, nil); err == nil {
		t.Fatal("expected buildTaskUpdateData to reject today's due date")
	}

	data, err := buildTaskUpdateData(nil, nil, nil, nil, &emptyStr, nil)
	if err != nil {
		t.Fatalf("expected empty due_date to clear field, got error: %v", err)
	}
	if val, ok := data["due_date"]; !ok || val != nil {
		t.Fatalf("expected due_date=nil, got ok=%v val=%v", ok, val)
	}
}
