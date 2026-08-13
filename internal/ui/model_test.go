package ui

import (
	"errors"
	"testing"

	gh "github.com/swibrow/github-actions-tui/internal/github"
)

func TestJobStatusUpdateDoesNotInterruptStepLogJump(t *testing.T) {
	for _, tc := range []struct {
		name string
		msg  JobStatusMsg
	}{
		{
			name: "successful poll",
			msg: JobStatusMsg{Job: &gh.WorkflowJob{
				ID:     1,
				Name:   "build",
				Status: "in_progress",
				Steps: []gh.JobStep{
					{Name: "checkout"},
					{Name: "test"},
				},
			}},
		},
		{
			name: "failed poll",
			msg:  JobStatusMsg{Err: errors.New("temporary polling failure")},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := NewModel(nil, "", "")
			m.view = ViewLogs
			m.currentJob = &gh.WorkflowJob{
				ID:     1,
				Name:   "build",
				Status: "in_progress",
				Steps: []gh.JobStep{
					{Name: "checkout"},
					{Name: "test"},
				},
			}
			m.logs.SetSteps(m.currentJob.Steps, m.currentJob.Name, m.currentJob.Status, true)
			m.logs.stepCursor = 1
			m.logs.SetScrollToStep(m.logs.StepCursor())
			m.logs.SetLoading(true)

			updated, _ := m.Update(tc.msg)
			got := updated.(Model)

			if !got.logs.loading {
				t.Fatal("polling update cleared the in-flight log request")
			}

			got.logs.SetContent("##[group]checkout\n##[endgroup]\n##[group]test\n##[endgroup]", "build")

			if got.logs.showingSteps {
				t.Fatal("log response did not open log content")
			}
			if got.logs.scrollToStep != -1 {
				t.Fatal("selected step was not consumed when logs loaded")
			}
			if got.logs.viewport.YOffset() != 1 {
				t.Fatalf("viewport offset = %d, want selected step line 1", got.logs.viewport.YOffset())
			}
		})
	}
}
