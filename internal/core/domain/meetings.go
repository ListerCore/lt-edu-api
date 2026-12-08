package domain

import "time"

// Live sessions (clases en vivo): live classes of the virtual classroom, tutoring sessions and psychology
// appointments. The host picks where the call happens: inside the platform (LiveKit) or an external link (Meet)
const (
	ProviderPlatform = "platform"
	ProviderMeet     = "meet"

	SourceClass      = "class"
	SourceTutoring   = "tutoring"
	SourcePsychology = "psychology"
)

// ValidProvider reports whether v is a known provider
func ValidProvider(v string) bool { return v == ProviderPlatform || v == ProviderMeet }

// LiveTarget is what the meeting service needs to let someone into a call: the session, the person's role in it and
// who they are (StudentID is set for the student taking part)
type LiveTarget struct {
	InstitutionID string
	Source        string
	ID            string
	Title         string
	Context       string
	StartsAt      time.Time
	DurationMin   int
	Provider      string
	Link          string
	HostName      string
	IsHost        bool
	Cancelled     bool
	StudentID     string
	// Live classes: the room of the item
	RoomID string
}

// Ends is when the session is planned to end
func (t LiveTarget) Ends() time.Time {
	return t.StartsAt.Add(time.Duration(t.DurationMin) * time.Minute)
}

// Live join window for participants: from JoinEarly before the start until JoinLate after the end
const (
	JoinEarly = 15 * time.Minute
	JoinLate  = 30 * time.Minute
)

// CanJoinAt reports whether the person may enter at now: hosts any time, the rest inside the window
func (t LiveTarget) CanJoinAt(now time.Time) bool {
	if t.Cancelled {
		return false
	}
	if t.IsHost {
		return true
	}
	return !now.Before(t.StartsAt.Add(-JoinEarly)) && !now.After(t.Ends().Add(JoinLate))
}

// LiveJoin is one person who entered a call. FirstAt, LastAt and Joins count the clicks on "Unirse" (the platform
// handing out the token or the external link); the Verified fields come from LiveKit's signed webhooks: the time the
// person really spent in the room
type LiveJoin struct {
	UserID      string
	StudentID   string
	DisplayName string
	FirstAt     time.Time
	LastAt      time.Time
	Joins       int

	// Kind: AttendanceVerified when LiveKit confirmed at least one connection, AttendanceLinkClick otherwise
	Kind string
	// VerifiedSeconds is the time in the room, overlapping connections counted once (open ones up to now)
	VerifiedSeconds int
	// Connections are the LiveKit connections of the person (reconnections included)
	Connections     int
	VerifiedFirstAt *time.Time
	VerifiedLastAt  *time.Time
	// InRoom: a connection is open right now · ExitEstimated: a connection never reported its exit and its time is
	// counted only up to the planned end plus JoinLate
	InRoom        bool
	ExitEstimated bool
}

// Attendance kinds of a live join
const (
	// AttendanceVerified is time in the room confirmed by LiveKit (signed webhooks)
	AttendanceVerified = "verified_livekit"
	// AttendanceLinkClick is only the click on "Unirse": Google Meet, or a platform call with no confirmed connection
	AttendanceLinkClick = "link_click"
)

// LiveKit webhook events the platform reads
const (
	LiveKitParticipantJoined  = "participant_joined"
	LiveKitParticipantLeft    = "participant_left"
	LiveKitParticipantAborted = "participant_connection_aborted"
	LiveKitRoomFinished       = "room_finished"
)

// LiveSessionMaxStay caps one LiveKit connection (the longest a platform token lives)
const LiveSessionMaxStay = 6 * time.Hour

// Why a LiveKit connection ended
const (
	SessionEndLeft         = "left"
	SessionEndAborted      = "aborted"
	SessionEndRoomFinished = "room_finished"
	SessionEndCapped       = "capped"
)

// LiveKitEvent is a verified LiveKit webhook, reduced to what the platform keeps. Room and participant come from
// LiveKit, which only lets people into the room their platform token names
type LiveKitEvent struct {
	ID        string
	Event     string
	CreatedAt time.Time
	RoomName  string
	RoomSID   string
	// Participant (participant events only)
	ParticipantSID string
	Identity       string
	JoinedAt       time.Time
}

// LiveRoomEvent is a LiveKit event already tied to a session: the source and id come from the room name the API
// gave the token, the user from the identity
type LiveRoomEvent struct {
	EventID        string
	Event          string
	At             time.Time
	Source         string
	SourceID       string
	RoomName       string
	RoomSID        string
	UserID         string
	ParticipantSID string
	JoinedAt       time.Time
}

// Results of handling a LiveKit webhook
const (
	WebhookApplied   = "ok"
	WebhookDuplicate = "duplicate"
	WebhookIgnored   = "ignored"
)

// PsychAppointment is a scheduled psychology session with the student of a case
type PsychAppointment struct {
	ID          string
	CaseID      string
	StudentID   string
	StudentName string
	ScheduledAt time.Time
	DurationMin int
	Mode        string
	Provider    string
	Link        string
	Status      string
	HostUserID  string
	CreatedName string
}

var (
	ErrLiveNotConfigured = newError(KindUnavailable, "live_not_configured", "Las videollamadas dentro de la plataforma no están disponibles por ahora. Usa un enlace de Google Meet.")
	ErrLiveForbidden     = newError(KindForbidden, "live_forbidden", "No participas en esta sesión.")
	ErrLiveNotOpen       = newError(KindLocked, "live_not_open", "La sesión se abre 15 minutos antes de empezar y cierra 30 minutos después de terminar.")
	ErrLiveCancelled     = newError(KindLocked, "live_cancelled", "Esta sesión fue cancelada.")
	ErrLiveNotVirtual    = newError(KindLocked, "live_not_virtual", "Esta sesión no es virtual.")
	ErrLiveNoLink        = newError(KindLocked, "live_no_link", "El anfitrión aún no agregó el enlace de la videollamada.")
	// ErrLiveKitSignature: the webhook does not carry a valid LiveKit signature for this body
	ErrLiveKitSignature = newError(KindUnauthenticated, "invalid_signature", "Firma de webhook no válida.")
	// ErrLiveKitPayload: signed, but the body is not a LiveKit event
	ErrLiveKitPayload = newError(KindInvalid, "invalid_body", "El cuerpo del webhook no es válido.")
)
