package postgres

import (
	"context"
	"testing"
	"time"

	"api/internal/core/domain"
)

// testLiveKitSessions runs inside TestMeetingsSQL, on its fixture: ana and the host already clicked "Unirse" on the
// platform class (rows in live.joins)
func testLiveKitSessions(t *testing.T, c *Client, r *MeetingsRepository, inst, item, ana, host string, start, capAt time.Time) {
	t.Helper()
	ctx := context.Background()
	minute := func(n int) time.Time { return start.Add(time.Duration(n) * time.Minute) }
	room := domain.SourceClass + "-" + item
	apply := func(id, event, user, sid string, joined, at time.Time, want string) {
		t.Helper()
		got, err := r.ApplyLiveKitEvent(ctx, domain.LiveRoomEvent{EventID: id, Event: event, At: at, Source: domain.SourceClass, SourceID: item,
			RoomName: room, RoomSID: "RM_1", UserID: user, ParticipantSID: sid, JoinedAt: joined})
		if err != nil || got != want {
			t.Fatalf("%s %s: %q, %v (want %q)", id, event, got, err, want)
		}
	}
	stored := func(user string) (secs, n int) {
		t.Helper()
		if err := c.pool.QueryRow(ctx, `SELECT verified_seconds, verified_sessions FROM live.joins WHERE source = 'class' AND source_id = $1 AND user_id = $2`,
			item, user).Scan(&secs, &n); err != nil {
			t.Fatal(err)
		}
		return secs, n
	}
	read := func(now time.Time) map[string]domain.LiveJoin {
		t.Helper()
		list, err := r.Joins(ctx, inst, domain.SourceClass, item, now, capAt, domain.JoinLate)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]domain.LiveJoin{}
		for _, j := range list {
			out[j.UserID] = j
		}
		return out
	}
	t.Cleanup(func() {
		_, _ = c.pool.Exec(context.Background(), `DELETE FROM live.webhook_events WHERE event_id LIKE 'EV_test_%'`)
	})

	// Join: open connection, counted up to now while it lasts
	apply("EV_test_1", domain.LiveKitParticipantJoined, ana, "PA_1", minute(1), minute(1), domain.WebhookApplied)
	if j := read(minute(11))[ana]; j.Connections != 1 || j.VerifiedSeconds != 600 || !j.InRoom || j.ExitEstimated {
		t.Fatalf("open connection = %+v", j)
	}
	// The same event again changes nothing
	apply("EV_test_1", domain.LiveKitParticipantJoined, ana, "PA_1", minute(1), minute(1), domain.WebhookDuplicate)
	// Leave: closed and stored (20 minutes)
	apply("EV_test_2", domain.LiveKitParticipantLeft, ana, "PA_1", minute(1), minute(21), domain.WebhookApplied)
	if secs, n := stored(ana); secs != 1200 || n != 1 {
		t.Fatalf("after leaving: %d s, %d sessions", secs, n)
	}
	// A second exit of the same connection (other event id) does not move it: the first exit wins
	apply("EV_test_3", domain.LiveKitParticipantLeft, ana, "PA_1", minute(1), minute(30), domain.WebhookApplied)
	if secs, _ := stored(ana); secs != 1200 {
		t.Fatalf("second exit moved the total: %d", secs)
	}
	// Reconnection overlapping the first connection one minute (two tabs): the overlap counts once
	apply("EV_test_4", domain.LiveKitParticipantJoined, ana, "PA_2", minute(20), minute(20), domain.WebhookApplied)
	apply("EV_test_5", domain.LiveKitParticipantLeft, ana, "PA_2", minute(20), minute(31), domain.WebhookApplied)
	if secs, n := stored(ana); secs != 1800 || n != 2 {
		t.Fatalf("overlap: %d s, %d sessions (want 1800, 2)", secs, n)
	}
	// Out of order: the exit arrives before the join; the late join does not reopen it
	apply("EV_test_6", domain.LiveKitParticipantLeft, ana, "PA_3", minute(40), minute(45), domain.WebhookApplied)
	apply("EV_test_7", domain.LiveKitParticipantJoined, ana, "PA_3", minute(40), minute(40), domain.WebhookApplied)
	if secs, n := stored(ana); secs != 2100 || n != 3 {
		t.Fatalf("out of order: %d s, %d sessions (want 2100, 3)", secs, n)
	}
	// The host never reported leaving: the end of the room closes the connection
	apply("EV_test_8", domain.LiveKitParticipantJoined, host, "PH_1", minute(-5), minute(-5), domain.WebhookApplied)
	apply("EV_test_9", domain.LiveKitRoomFinished, "", "", time.Time{}, minute(70), domain.WebhookApplied)
	if secs, _ := stored(host); secs != 75*60 {
		t.Fatalf("room finished: host %d s (want 4500)", secs)
	}
	var reason string
	if err := c.pool.QueryRow(ctx, `SELECT end_reason FROM live.participant_sessions WHERE participant_sid = 'PH_1'`).Scan(&reason); err != nil || reason != domain.SessionEndRoomFinished {
		t.Fatalf("end reason = %q, %v", reason, err)
	}
	// A connection that never ends counts up to the later of the planned end + 30 min and 30 min after it started
	apply("EV_test_10", domain.LiveKitParticipantJoined, ana, "PA_4", minute(80), minute(80), domain.WebhookApplied)
	if j := read(minute(240))[ana]; j.VerifiedSeconds != 2100+30*60 || j.InRoom || !j.ExitEstimated || j.Connections != 4 {
		t.Fatalf("estimated exit = %+v", j)
	}
	// Longest stay: an exit 7 hours later is capped at 6
	apply("EV_test_11", domain.LiveKitParticipantLeft, ana, "PA_4", minute(80), minute(80+7*60), domain.WebhookApplied)
	if err := c.pool.QueryRow(ctx, `SELECT end_reason FROM live.participant_sessions WHERE participant_sid = 'PA_4'`).Scan(&reason); err != nil || reason != domain.SessionEndCapped {
		t.Fatalf("cap reason = %q, %v", reason, err)
	}
	if secs, _ := stored(ana); secs != 2100+6*3600 {
		t.Fatalf("capped total = %d", secs)
	}
	// An identity that never clicked "Unirse" for this session is ignored (and the event is still recorded)
	apply("EV_test_12", domain.LiveKitParticipantJoined, "0193d0c0-0000-7000-8000-000000000001", "PX_1", minute(5), minute(5), domain.WebhookIgnored)
	apply("EV_test_12", domain.LiveKitParticipantJoined, "0193d0c0-0000-7000-8000-000000000001", "PX_1", minute(5), minute(5), domain.WebhookDuplicate)

	// Constraints: no negative or reversed durations, no session without a join
	if _, err := c.pool.Exec(ctx, `UPDATE live.joins SET verified_seconds = -1 WHERE user_id = $1`, ana); err == nil {
		t.Fatal("negative verified_seconds accepted")
	}
	if _, err := c.pool.Exec(ctx, `UPDATE live.participant_sessions SET left_at = joined_at - interval '1 second' WHERE participant_sid = 'PA_1'`); err == nil {
		t.Fatal("exit before join accepted")
	}
	if _, err := c.pool.Exec(ctx, `INSERT INTO live.participant_sessions (institution_id, source, source_id, user_id, participant_sid, joined_at)
		VALUES ($1, 'class', $2, '0193d0c0-0000-7000-8000-000000000002', 'PX_2', now())`, inst, item); err == nil {
		t.Fatal("session without a join accepted")
	}
}
