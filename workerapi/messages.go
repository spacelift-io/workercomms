package workerapi

import (
	"encoding/json"
	"time"
)

type ChangeRunStateMessage struct {
	NewState RunState `json:"new_state"`
	Note     *string  `json:"note,omitempty"`
}

// LauncherStartedMessage names the preparing state that the run started.
type LauncherStartedMessage struct {
	RunStateVersion int `json:"run_state_version"`
	// StartedAt is when the node of the run's Pod was ready to start its containers. The
	// Kubernetes controller reports only after the launcher started, so the call comes later than
	// the start. Without it, the server stamps the call on its own clock.
	StartedAt *time.Time `json:"started_at,omitempty"`
}

type PostIntentResultMessage struct {
	ResponseType string          `json:"response_type"`
	ResponseBody json.RawMessage `json:"response_body"`
}
