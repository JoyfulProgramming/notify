package main

import "testing"

func TestAllowedImports(t *testing.T) {
	for _, pkg := range []string{"net/http", "notify/app/kit", "notify/app/kit/kittest", "notify/app/events",
		"notify/app/slices/a", "notify/app/slices/a/internal/x", "github.com/starfederation/datastar-go/datastar"} {
		if !allowed("a", pkg) {
			t.Errorf("rejected %s", pkg)
		}
	}
	for _, pkg := range []string{"notify/app/slices/b", "notify/app/slices/a-b", "notify/app/kitchen",
		"notify/app/cmd/notify/internal/natsbus", "notify/pkg/bus", "github.com/nats-io/nats.go", "C"} {
		if allowed("a", pkg) {
			t.Errorf("allowed %s", pkg)
		}
	}
}

func TestDefaultName(t *testing.T) {
	for title, want := range map[string]string{
		"ProjectSettingsListView (Create Project)": "project-settings-list-view",
		"Sender Rules View":                        "sender-rules-view",
		"CreateProject":                            "create-project",
	} {
		if got := defaultName(title); got != want {
			t.Errorf("defaultName(%q) = %q, want %q", title, got, want)
		}
	}
}
