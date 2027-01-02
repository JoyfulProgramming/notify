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

func TestDefaultNameStartsWithTheChapter(t *testing.T) {
	got := defaultName("Manage Contacts", "Sender Rules View")

	if want := "manage-contacts-sender-rules"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestDefaultNameDoesNotRepeatTheChapter(t *testing.T) {
	got := defaultName("Create Project", "ProjectSettingsListView (Create Project)")

	if want := "create-project-settings-list"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
