package tool

import (
	"fmt"
	"time"
)

// MissingOfflineTaskStatus allows a newly accepted 115 task to become visible.
// A missing list entry is neither a completed download nor proof of deletion.
func MissingOfflineTaskStatus(task *DownloadTask, now time.Time) *Status {
	status := &Status{Status: "waiting for the task to appear in the 115 offline task list"}
	started := task.GetStartTime()
	if started != nil && now.Sub(*started) >= 0 && now.Sub(*started) < time.Minute {
		return status
	}
	status.Status = "task not found in the 115 offline task list; download outcome is unknown"
	status.Err = fmt.Errorf("%s", status.Status)
	return status
}
