package tool

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/OpenListTeam/OpenList/v4/internal/errs"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
)

type retry115Tool struct {
	name   string
	adds   int
	status func(*DownloadTask) (*Status, error)
}

func (f *retry115Tool) Name() string                               { return f.name }
func (f *retry115Tool) Items() []model.SettingItem                 { return nil }
func (f *retry115Tool) Init() (string, error)                      { return "ok", nil }
func (f *retry115Tool) IsReady() bool                              { return true }
func (f *retry115Tool) Run(*DownloadTask) error                    { return errs.NotSupport }
func (f *retry115Tool) AddURL(*AddUrlArgs) (string, error)         { f.adds++; return "accepted-task", nil }
func (f *retry115Tool) Remove(*DownloadTask) error                 { return nil }
func (f *retry115Tool) Status(task *DownloadTask) (*Status, error) { return f.status(task) }

func Test115RunRetryResumesAcceptedTask(t *testing.T) {
	for _, name := range []string{"115 Cloud", "115 Open"} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			fake := &retry115Tool{name: name, status: func(*DownloadTask) (*Status, error) {
				return &Status{Err: errors.New("status lookup failed after successful submission")}, nil
			}}
			task := &DownloadTask{tool: fake, Toolname: name, TempDir: "/fixture", DstDirPath: "/fixture"}
			task.SetCtx(ctx)
			if err := task.Run(); err == nil {
				t.Fatal("first run must report the status failure")
			}
			if task.GID != "accepted-task" {
				t.Fatal("accepted task identifier was lost")
			}
			fake.status = func(*DownloadTask) (*Status, error) { return &Status{Completed: true, Progress: 100}, nil }
			if err := task.Run(); err != nil {
				t.Fatal(err)
			}
			if fake.adds != 1 {
				t.Fatalf("AddURL called %d times, want exactly one across retries", fake.adds)
			}
		})
	}
}

func TestEmptyStatusIsBoundedWithoutPanic(t *testing.T) {
	fake := &retry115Tool{name: "115 Cloud", status: func(*DownloadTask) (*Status, error) { return nil, nil }}
	task := &DownloadTask{tool: fake, GID: "already-accepted"}
	for i := 0; i < 6; i++ {
		done, err := task.Update()
		if i < 5 && (done || err != nil) {
			t.Fatalf("poll %d stopped too early", i)
		}
		if i == 5 && (!done || err == nil) {
			t.Fatal("empty status must eventually report an error")
		}
	}
	fake.status = func(*DownloadTask) (*Status, error) { return &Status{Progress: 42}, nil }
	if done, err := task.Update(); done || err != nil {
		t.Fatalf("recovered poll failed: %v", err)
	}
	if task.callStatusRetried != 0 || task.GetProgress() != 42 || task.GID != "already-accepted" {
		t.Fatal("poll recovery lost its state")
	}
	if fake.adds != 0 {
		t.Fatal("status polling must never submit a URL")
	}
}

func TestMissingOfflineTaskStatus(t *testing.T) {
	now := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name    string
		age     time.Duration
		started bool
		waiting bool
	}{
		{"new", 0, true, true}, {"sync-delay", 59 * time.Second, true, true},
		{"expired", time.Minute, true, false}, {"missing-start", 0, false, false},
		{"future-start", -time.Second, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			task := &DownloadTask{}
			if tc.started {
				task.SetStartTime(now.Add(-tc.age))
			}
			status := MissingOfflineTaskStatus(task, now)
			if status == nil || status.Completed {
				t.Fatal("missing task must have a non-completed status")
			}
			if (status.Err == nil) != tc.waiting {
				t.Fatalf("waiting=%v, error=%v", tc.waiting, status.Err)
			}
		})
	}
}
