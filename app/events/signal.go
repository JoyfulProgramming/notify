package events

import "time"

func init() {
	register[SignalCaptured]()
}

// SignalCaptured records one message arriving from another app. The board calls
// it "Signal Captured". GroupID and GroupName are empty for a direct message.
type SignalCaptured struct {
	SignalID string `json:"signalId"`
	// Sender is the display name. It is not unique.
	Sender string `json:"sender"`
	// SenderIdentifier is what uniquely identifies the sender in the source app.
	SenderIdentifier string `json:"senderIdentifier"`
	// IdentifierType is "phone", "email", "username" or "name".
	IdentifierType string    `json:"identifierType"`
	SourceApp      string    `json:"sourceApp"`
	GroupID        string    `json:"groupId,omitempty"`
	GroupName      string    `json:"groupName,omitempty"`
	Body           string    `json:"body"`
	ReceivedAt     time.Time `json:"receivedAt"`
}

func (SignalCaptured) EventType() string { return "SignalCaptured" }
func (SignalCaptured) Stream() string    { return "signal" }

func (e SignalCaptured) Validate() error {
	knownType := false
	switch e.IdentifierType {
	case "phone", "email", "username", "name":
		knownType = true
	}
	return required(e.EventType(),
		field{"signalId", e.SignalID == ""},
		field{"sender", e.Sender == ""},
		field{"senderIdentifier", e.SenderIdentifier == ""},
		field{"identifierType (phone, email, username or name)", !knownType},
		field{"sourceApp", e.SourceApp == ""},
		field{"groupId (a group name needs one)", e.GroupName != "" && e.GroupID == ""},
		field{"body", e.Body == ""},
		field{"receivedAt", e.ReceivedAt.IsZero()},
	)
}
