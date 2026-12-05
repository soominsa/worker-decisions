package db_test

// D-051 (REQ-07-026): a channel gets only the event kinds it picked.

import (
	"testing"

	"claude-remote/db"
)

func TestFixed_D051_ChannelGetsOnlyPickedEvents(t *testing.T) {
	ch := db.NotificationChannel{NotifyOn: "completed, plan "}
	for ev, want := range map[string]bool{"completed": true, "plan": true, "failed": false, "task_started": false, "": false} {
		if got := ch.ShouldNotify(ev); got != want {
			t.Errorf("ShouldNotify(%q) = %v, want %v", ev, got, want)
		}
	}
	none := db.NotificationChannel{NotifyOn: ""}
	if none.ShouldNotify("completed") {
		t.Error("a channel that picked nothing got an event")
	}
}
