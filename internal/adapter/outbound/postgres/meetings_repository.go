package postgres

import (
	"context"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"api/internal/core/domain"
)

// MeetingsRepository stores the live sessions' own data (live.joins, wellbeing.psych_appointments) and reads the
// live classes of the virtual classroom
type MeetingsRepository struct {
	c *Client
}

func NewMeetingsRepository(c *Client) *MeetingsRepository {
	return &MeetingsRepository{c: c}
}

// RecordJoin counts one more entry of the person into the call; the first one stays
func (r *MeetingsRepository) RecordJoin(ctx context.Context, institutionID, source, sourceID, userID, studentID, name string, at time.Time) error {
	_, err := r.c.pool.Exec(ctx, `INSERT INTO live.joins (institution_id, source, source_id, user_id, student_id, display_name, first_at, last_at)
		VALUES ($1, $2, $3, $4, $5::uuid, $6, $7, $7)
		ON CONFLICT (source, source_id, user_id) DO UPDATE SET last_at = EXCLUDED.last_at, joins = live.joins.joins + 1,
			display_name = EXCLUDED.display_name, student_id = coalesce(EXCLUDED.student_id, live.joins.student_id)`,
		institutionID, source, sourceID, userID, nilIfEmpty(studentID), name, at)
	return academicErr(err)
}

// Joins are the people who entered the call: their clicks on "Unirse" and, when LiveKit confirmed it, the real time
// in the room. Closed connections count as reported; an open one counts up to now while it is plausible: until the
// later of capAt (the planned end plus the join window) and grace after the person connected, never past
// domain.LiveSessionMaxStay. Past that it stops counting and is marked as an estimated exit
func (r *MeetingsRepository) Joins(ctx context.Context, institutionID, source, sourceID string, now, capAt time.Time, grace time.Duration) ([]domain.LiveJoin, error) {
	rows, err := r.c.pool.Query(ctx, `SELECT j.user_id, coalesce(j.student_id::text, ''), j.display_name, j.first_at, j.last_at, j.joins,
			coalesce(v.n, 0), v.first_at, v.last_at,
			coalesce((SELECT floor(sum(extract(epoch FROM upper(x) - lower(x))))::int FROM unnest(v.r) AS x), 0),
			coalesce(v.in_room, false), coalesce(v.estimated, false)
		FROM live.joins j
		LEFT JOIN LATERAL (
			SELECT count(*)::int AS n, min(e.joined_at) AS first_at, max(e.ends) AS last_at,
				range_agg(tstzrange(e.joined_at, e.ends, '[)')) AS r,
				bool_or(e.left_at IS NULL AND $4::timestamptz < e.cap) AS in_room,
				bool_or(e.left_at IS NULL AND $4::timestamptz >= e.cap) AS estimated
			FROM (SELECT s.joined_at, s.left_at, c.cap,
					coalesce(s.left_at, greatest(s.joined_at, least($4::timestamptz, c.cap))) AS ends
				FROM live.participant_sessions s
				CROSS JOIN LATERAL (SELECT least(greatest($5::timestamptz, s.joined_at + $6::interval), s.joined_at + interval '6 hours') AS cap) c
				WHERE s.source = j.source AND s.source_id = j.source_id AND s.user_id = j.user_id) e
		) v ON true
		WHERE j.institution_id = $1 AND j.source = $2 AND j.source_id = $3 ORDER BY j.first_at`,
		institutionID, source, sourceID, now, capAt, grace)
	if err != nil {
		return nil, academicErr(err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.LiveJoin, error) {
		var j domain.LiveJoin
		var n, conns, secs int32
		err := row.Scan(&j.UserID, &j.StudentID, &j.DisplayName, &j.FirstAt, &j.LastAt, &n,
			&conns, &j.VerifiedFirstAt, &j.VerifiedLastAt, &secs, &j.InRoom, &j.ExitEstimated)
		j.Joins, j.Connections, j.VerifiedSeconds = int(n), int(conns), int(secs)
		return j, err
	})
	if out == nil {
		out = []domain.LiveJoin{}
	}
	return out, academicErr(err)
}

// ---------- LiveKit webhooks ----------

// ApplyLiveKitEvent stores one verified LiveKit event in a single transaction: the event id first (a repeated id
// changes nothing), then the connection it opens or closes, then the person's verified totals in live.joins,
// recomputed from every closed connection (union of intervals), never incremented. The live.joins row is locked
// first, so events of the same person apply one after the other. The institution comes from that row, which the
// platform wrote when it handed out the token; an identity with no row is ignored
func (r *MeetingsRepository) ApplyLiveKitEvent(ctx context.Context, ev domain.LiveRoomEvent) (string, error) {
	tx, err := r.c.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if ev.EventID != "" {
		tag, err := tx.Exec(ctx, `INSERT INTO live.webhook_events (event_id, event, room_name, created_at) VALUES ($1, $2, $3, $4)
			ON CONFLICT (event_id) DO NOTHING`, ev.EventID, ev.Event, truncate(ev.RoomName, 120), ev.At)
		if err != nil {
			return "", err
		}
		if tag.RowsAffected() == 0 {
			return domain.WebhookDuplicate, tx.Commit(ctx)
		}
	}

	var users []string
	result := domain.WebhookApplied
	switch ev.Event {
	case domain.LiveKitParticipantJoined, domain.LiveKitParticipantLeft, domain.LiveKitParticipantAborted:
		var institutionID string
		err := tx.QueryRow(ctx, `SELECT institution_id FROM live.joins WHERE source = $1 AND source_id = $2 AND user_id = $3 FOR UPDATE`,
			ev.Source, ev.SourceID, ev.UserID).Scan(&institutionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.WebhookIgnored, tx.Commit(ctx)
		}
		if err != nil {
			return "", err
		}
		if ev.Event == domain.LiveKitParticipantJoined {
			// A late or repeated join never reopens a closed connection; it can only move its start earlier
			_, err = tx.Exec(ctx, `INSERT INTO live.participant_sessions (institution_id, source, source_id, user_id, participant_sid, room_sid, joined_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
				ON CONFLICT (source, source_id, participant_sid) DO UPDATE SET
					joined_at = CASE WHEN EXCLUDED.joined_at < live.participant_sessions.joined_at
							AND (live.participant_sessions.left_at IS NULL OR live.participant_sessions.left_at - EXCLUDED.joined_at <= interval '6 hours')
						THEN EXCLUDED.joined_at ELSE live.participant_sessions.joined_at END,
					room_sid = CASE WHEN live.participant_sessions.room_sid = '' THEN EXCLUDED.room_sid ELSE live.participant_sessions.room_sid END`,
				institutionID, ev.Source, ev.SourceID, ev.UserID, truncate(ev.ParticipantSID, 64), truncate(ev.RoomSID, 64), ev.JoinedAt)
		} else {
			reason := domain.SessionEndLeft
			if ev.Event == domain.LiveKitParticipantAborted {
				reason = domain.SessionEndAborted
			}
			// The first exit reported wins; the exit is never before the join nor past the longest stay
			_, err = tx.Exec(ctx, `INSERT INTO live.participant_sessions (institution_id, source, source_id, user_id, participant_sid, room_sid, joined_at, left_at, end_reason)
				VALUES ($1, $2, $3, $4, $5, $6, $7::timestamptz,
					greatest($7::timestamptz, least($8::timestamptz, $7::timestamptz + interval '6 hours')),
					CASE WHEN $8::timestamptz - $7::timestamptz > interval '6 hours' THEN 'capped' ELSE $9::varchar END)
				ON CONFLICT (source, source_id, participant_sid) DO UPDATE SET
					left_at = greatest(live.participant_sessions.joined_at, least($8::timestamptz, live.participant_sessions.joined_at + interval '6 hours')),
					end_reason = CASE WHEN $8::timestamptz - live.participant_sessions.joined_at > interval '6 hours' THEN 'capped' ELSE $9::varchar END
				WHERE live.participant_sessions.left_at IS NULL`,
				institutionID, ev.Source, ev.SourceID, ev.UserID, truncate(ev.ParticipantSID, 64), truncate(ev.RoomSID, 64), ev.JoinedAt, ev.At, reason)
		}
		if err != nil {
			return "", err
		}
		users = []string{ev.UserID}
	case domain.LiveKitRoomFinished:
		// Lock the people of the session in a fixed order, then close what is still open in this room instance
		if _, err := tx.Exec(ctx, `SELECT 1 FROM live.joins WHERE source = $1 AND source_id = $2 ORDER BY user_id FOR UPDATE`, ev.Source, ev.SourceID); err != nil {
			return "", err
		}
		rows, err := tx.Query(ctx, `UPDATE live.participant_sessions SET
				left_at = greatest(joined_at, least($3::timestamptz, joined_at + interval '6 hours')),
				end_reason = CASE WHEN $3::timestamptz - joined_at > interval '6 hours' THEN 'capped' ELSE 'room_finished' END
			WHERE source = $1 AND source_id = $2 AND left_at IS NULL AND ($4 = '' OR room_sid = $4 OR room_sid = '')
			RETURNING user_id::text`, ev.Source, ev.SourceID, ev.At, ev.RoomSID)
		if err != nil {
			return "", err
		}
		users, err = pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return "", err
		}
		// The event ledger only has to outlive LiveKit's retries; old entries go when a room finishes
		if _, err := tx.Exec(ctx, `DELETE FROM live.webhook_events WHERE received_at < now() - interval '90 days'`); err != nil {
			return "", err
		}
	default:
		result = domain.WebhookIgnored
	}

	seen := map[string]bool{}
	for _, u := range users {
		if seen[u] {
			continue
		}
		seen[u] = true
		if _, err := tx.Exec(ctx, `WITH s AS (
				SELECT count(*)::int AS n, min(joined_at) AS first_at, max(left_at) AS last_at,
					range_agg(tstzrange(joined_at, left_at, '[)')) FILTER (WHERE left_at IS NOT NULL) AS r
				FROM live.participant_sessions WHERE source = $1 AND source_id = $2 AND user_id = $3)
			UPDATE live.joins j SET verified_sessions = s.n, verified_first_at = s.first_at, verified_last_at = s.last_at,
				verified_seconds = coalesce((SELECT floor(sum(extract(epoch FROM upper(x) - lower(x))))::int FROM unnest(s.r) AS x), 0)
			FROM s WHERE j.source = $1 AND j.source_id = $2 AND j.user_id = $3`, ev.Source, ev.SourceID, u); err != nil {
			return "", err
		}
	}
	return result, tx.Commit(ctx)
}

// truncate keeps s within n bytes without splitting a character
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func (r *MeetingsRepository) LiveItems(ctx context.Context, institutionID string, roomIDs []string, from, to time.Time, publishedOnly bool, day time.Time) ([]domain.LiveTarget, error) {
	if len(roomIDs) == 0 {
		return []domain.LiveTarget{}, nil
	}
	rows, err := r.c.pool.Query(ctx, `SELECT i.id, i.room_id, i.title, i.starts_at, i.duration_minutes, i.provider, i.url
		FROM classroom.items i JOIN classroom.rooms r ON r.id = i.room_id JOIN classroom.units u ON u.id = i.unit_id
		WHERE r.institution_id = $1 AND i.room_id = ANY($2::uuid[]) AND i.kind = 'live'
		  AND i.starts_at >= $3 AND i.starts_at < $4
		  AND (NOT $5 OR (i.published AND u.published AND (u.opens_on IS NULL OR u.opens_on <= $6::date)))
		ORDER BY i.starts_at`, institutionID, roomIDs, from, to, publishedOnly, day)
	if err != nil {
		return nil, academicErr(err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.LiveTarget, error) {
		t := domain.LiveTarget{InstitutionID: institutionID, Source: domain.SourceClass}
		var d int16
		err := row.Scan(&t.ID, &t.RoomID, &t.Title, &t.StartsAt, &d, &t.Provider, &t.Link)
		t.DurationMin = int(d)
		return t, err
	})
	if out == nil {
		out = []domain.LiveTarget{}
	}
	return out, academicErr(err)
}

const appointmentSelect = `SELECT a.id, a.case_id, a.student_id, s.given_names || ' ' || s.paternal_surname || coalesce(' ' || nullif(s.maternal_surname, ''), ''), a.scheduled_at, a.duration_min, a.mode,
	a.provider, a.link, a.status, coalesce(a.host_user_id::text, ''), a.created_by_name
	FROM wellbeing.psych_appointments a JOIN people.students s ON s.id = a.student_id`

func scanAppointment(row pgx.Row) (domain.PsychAppointment, error) {
	var a domain.PsychAppointment
	var d int16
	err := row.Scan(&a.ID, &a.CaseID, &a.StudentID, &a.StudentName, &a.ScheduledAt, &d, &a.Mode, &a.Provider, &a.Link, &a.Status, &a.HostUserID, &a.CreatedName)
	a.DurationMin = int(d)
	return a, err
}

// SaveAppointment creates (the student comes from the case) or reschedules an appointment, which goes back to scheduled
func (r *MeetingsRepository) SaveAppointment(ctx context.Context, institutionID string, a domain.PsychAppointment) (domain.PsychAppointment, error) {
	id := a.ID
	var err error
	if id == "" {
		err = r.c.pool.QueryRow(ctx, `INSERT INTO wellbeing.psych_appointments (institution_id, case_id, student_id, scheduled_at, duration_min, mode, provider,
				link, host_user_id, created_by_name)
			SELECT $1, c.id, c.student_id, $3, $4, $5, $6, $7, $8::uuid, $9 FROM wellbeing.psych_cases c WHERE c.institution_id = $1 AND c.id = $2
			RETURNING id`, institutionID, a.CaseID, a.ScheduledAt, a.DurationMin, a.Mode, a.Provider, a.Link, nilIfEmpty(a.HostUserID), a.CreatedName).Scan(&id)
	} else {
		err = r.c.pool.QueryRow(ctx, `UPDATE wellbeing.psych_appointments SET scheduled_at = $3, duration_min = $4, mode = $5, provider = $6, link = $7,
				status = 'scheduled', host_user_id = coalesce($8::uuid, host_user_id)
			WHERE institution_id = $1 AND id = $2 RETURNING id`,
			institutionID, id, a.ScheduledAt, a.DurationMin, a.Mode, a.Provider, a.Link, nilIfEmpty(a.HostUserID)).Scan(&id)
	}
	if err != nil {
		return domain.PsychAppointment{}, academicErr(err)
	}
	return r.Appointment(ctx, institutionID, id)
}

func (r *MeetingsRepository) Appointment(ctx context.Context, institutionID, id string) (domain.PsychAppointment, error) {
	a, err := scanAppointment(r.c.pool.QueryRow(ctx, appointmentSelect+` WHERE a.institution_id = $1 AND a.id = $2`, institutionID, id))
	return a, academicErr(err)
}

func (r *MeetingsRepository) SetAppointmentStatus(ctx context.Context, institutionID, id, status string) (domain.PsychAppointment, error) {
	tag, err := r.c.pool.Exec(ctx, `UPDATE wellbeing.psych_appointments SET status = $3 WHERE institution_id = $1 AND id = $2`, institutionID, id, status)
	if err != nil {
		return domain.PsychAppointment{}, academicErr(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.PsychAppointment{}, domain.ErrNotFound
	}
	return r.Appointment(ctx, institutionID, id)
}

func (r *MeetingsRepository) Appointments(ctx context.Context, institutionID, caseID, studentID string, from, to *time.Time) ([]domain.PsychAppointment, error) {
	rows, err := r.c.pool.Query(ctx, appointmentSelect+` WHERE a.institution_id = $1
		  AND ($2 = '' OR a.case_id::text = $2) AND ($3 = '' OR a.student_id::text = $3)
		  AND ($4::timestamptz IS NULL OR a.scheduled_at >= $4) AND ($5::timestamptz IS NULL OR a.scheduled_at < $5)
		ORDER BY a.scheduled_at DESC`, institutionID, caseID, studentID, from, to)
	if err != nil {
		return nil, academicErr(err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.PsychAppointment, error) { return scanAppointment(row) })
	if out == nil {
		out = []domain.PsychAppointment{}
	}
	return out, academicErr(err)
}
