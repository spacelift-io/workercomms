package pollcomms

import "time"

// MaxPollHold stays under the proxy/LB idle timeout (ALB default 60s) so idle
// polls end in a server 204, not a proxy-induced 504 + client backoff.
const MaxPollHold = 55 * time.Second

// WorkerDisconnectGrace is the time without a poll after which a worker is
// removed from Spacelift and its run is failed. It is five poll cycles, each
// of one full hold and 5 seconds. A gone that fails is sent again for this long
// at most, since after that the worker is removed without it.
const WorkerDisconnectGrace = 5 * (MaxPollHold + 5*time.Second)

// PollRequest is the body a worker sends with every poll.
type PollRequest struct {
	PublicKey      string         `json:"public_key"`
	BuildTimestamp *int64         `json:"build_timestamp,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
	Available      *bool          `json:"available,omitempty"`
	// LauncherGeneration tells Spacelift which hardcoded set of capabilities the
	// build supports. Absent means 0, the launcher generation of builds that
	// predate the field, which supports none.
	LauncherGeneration int `json:"launcher_generation,omitempty"`
}

// IsAvailable reports whether the worker can take work; workers that predate Available always can.
func (r PollRequest) IsAvailable() bool {
	return r.Available == nil || *r.Available
}

// Ack is by ULID; the message type lives inside Payload (a messages.Message).
type PollResponse struct {
	ULID    string `json:"ulid"`
	Payload []byte `json:"payload"`
}
