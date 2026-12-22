package tasks

import (
	"speccly/internal/shared/utils"
	"testing"
)

func TestNormalizePriority(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		allowEmpty bool
		want       string
		wantErr    bool
	}{
		{name: "empty defaults to MEDIUM on create", input: "", allowEmpty: true, want: PriorityMedium},
		{name: "empty rejected on update/filter", input: "", allowEmpty: false, wantErr: true},
		{name: "lowercase normalized", input: " urgent ", allowEmpty: false, want: PriorityUrgent},
		{name: "LOW accepted", input: "LOW", allowEmpty: false, want: PriorityLow},
		{name: "HIGH accepted", input: "high", allowEmpty: true, want: PriorityHigh},
		{name: "invalid rejected", input: "CRITICAL", allowEmpty: true, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizePriority(tc.input, tc.allowEmpty)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got %q", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("expected %q, got %q", tc.want, got)
			}
		})
	}
}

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

func TestNewTaskAndUpdateFields(t *testing.T) {
	today := utils.AppTodayUTC()
	todayStr := today.Format("2006-01-02")
	tomorrowStr := today.AddDate(0, 0, 1).Format("2006-01-02")
	emptyStr := ""
	highPriority := "high"
	badPriority := "SUPER"

	if _, err := newTask(1, 1, nil, ExecutionModeIndividual, "Test", "", nil, "", &todayStr, "", []uint64{1}, 1); err == nil {
		t.Fatal("expected newTask to reject today's due date")
	}

	if _, err := newTask(1, 1, nil, ExecutionModeIndividual, "Test", "", nil, badPriority, &tomorrowStr, "", []uint64{1}, 1); err == nil {
		t.Fatal("expected newTask to reject invalid priority")
	}

	task, err := newTask(1, 1, nil, ExecutionModeIndividual, "Test", "", nil, "", &tomorrowStr, "", []uint64{1}, 1)
	if err != nil {
		t.Fatalf("expected newTask to succeed, got: %v", err)
	}
	if task.Priority != PriorityMedium {
		t.Fatalf("expected default priority=%q, got %q", PriorityMedium, task.Priority)
	}
	if task.DueDate == nil || *task.DueDate != tomorrowStr {
		t.Fatalf("expected task.DueDate=%q, got %v", tomorrowStr, task.DueDate)
	}

	if _, err := buildTaskUpdateData(nil, nil, nil, nil, nil, &todayStr, nil); err == nil {
		t.Fatal("expected buildTaskUpdateData to reject today's due date")
	}

	if _, err := buildTaskUpdateData(nil, nil, nil, nil, &badPriority, nil, nil); err == nil {
		t.Fatal("expected buildTaskUpdateData to reject invalid priority")
	}

	data, err := buildTaskUpdateData(nil, nil, nil, nil, &highPriority, &emptyStr, nil)
	if err != nil {
		t.Fatalf("expected valid update, got error: %v", err)
	}
	if data["priority"] != PriorityHigh {
		t.Fatalf("expected priority=%q, got %v", PriorityHigh, data["priority"])
	}
	if val, ok := data["due_date"]; !ok || val != nil {
		t.Fatalf("expected due_date=nil, got ok=%v val=%v", ok, val)
	}
}
