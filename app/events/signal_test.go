package events

import (
	"testing"
	"time"
)

func TestSignalCapturedValidate(t *testing.T) {
	direct := SignalCaptured{
		SignalID: "s1", Sender: "Mike", SenderIdentifier: "+447700900111", IdentifierType: "phone",
		SourceApp: "WhatsApp", Body: "Hello", ReceivedAt: time.Now(),
	}
	if err := direct.Validate(); err != nil {
		t.Errorf("direct message: %v", err)
	}

	unknownType := direct
	unknownType.IdentifierType = "carrier-pigeon"
	nameWithoutGroup := direct
	nameWithoutGroup.GroupName = "Mum's Chat"
	for name, e := range map[string]SignalCaptured{"unknown identifier type": unknownType, "group name without id": nameWithoutGroup} {
		if e.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
