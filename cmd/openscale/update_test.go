package main

import (
	"path/filepath"
	"testing"

	"openscale/internal/domain"
	"openscale/internal/station"
	"openscale/internal/update"
)

// TestANilServiceBecomesANilInterfaceAndNotATypedNil is a non-regression test for
// a panic that took the whole HTTP connection down on every station running a
// development build.
//
// Putting a nil *update.Service into an interface produces an interface that IS
// NOT nil. The `s.updater == nil` guard of every handler then answers false, the
// method is called on a nil receiver, and the first field it reads panics -- three
// seconds later the dashboard poll does it again.
//
// The comparison below looks tautological and is not: `web.Updater(service)` with
// a nil service would pass a `!= nil` test, which is exactly the trap.
func TestANilServiceBecomesANilInterfaceAndNotATypedNil(t *testing.T) {
	if updater := updaterFor(nil); updater != nil {
		t.Fatalf("un service absent devient une interface non nulle (%T) : "+
			"la garde des gestionnaires ne le verra pas et ils paniqueront", updater)
	}
	if poller := newUpdatePoller(nil); poller != nil {
		t.Fatalf("un service absent devient un Poller non nul (%T) : "+
			"la station lancerait une goroutine qui panique une fois par jour", poller)
	}
}

// TestAServiceThatExistsIsHandedOverIntact.
func TestAServiceThatExistsIsHandedOverIntact(t *testing.T) {
	service := &update.Service{}
	if updater := updaterFor(service); updater == nil {
		t.Fatal("un service présent n'atteint pas la couche HTTP")
	}
	var poller station.Poller = newUpdatePoller(service)
	if poller == nil {
		t.Fatal("un service présent ne donne aucun sondage quotidien")
	}
}

// TestADevelopmentBuildBuildsNoService: « dev » is not a version number, and
// comparing it to a release would tell a station it is out of date by an
// arithmetic nobody can defend.
func TestADevelopmentBuildBuildsNoService(t *testing.T) {
	if _, err := update.ParseVersion(version); err == nil && version == "dev" {
		t.Fatal("« dev » est lu comme un numéro de version")
	}
}

// TestUpdatePathsSetsDataRootToParentOfConfigAndNotDataDir ensures update.ps1 receives
// DataRoot pointing at the root directory containing config.json and data\, rather than
// data\ itself (which placed backups and install.log under data\).
func TestUpdatePathsSetsDataRootToParentOfConfigAndNotDataDir(t *testing.T) {
	got := updatePaths(
		"/Program Files/OpenScale/openscale.exe",
		"/ProgramData/OpenScale/config.json",
		"/ProgramData/OpenScale/data",
	)
	if got.InstallDir != filepath.Clean("/Program Files/OpenScale") {
		t.Errorf("InstallDir = %q, want %q", got.InstallDir, "/Program Files/OpenScale")
	}
	if got.DataRoot != filepath.Clean("/ProgramData/OpenScale") {
		t.Errorf("DataRoot = %q, want %q", got.DataRoot, "/ProgramData/OpenScale")
	}
	if got.UpdatesDir != filepath.Clean("/ProgramData/OpenScale/data/updates") {
		t.Errorf("UpdatesDir = %q, want %q", got.UpdatesDir, "/ProgramData/OpenScale/data/updates")
	}
}

type recordedTechEntry struct {
	level, source, code, message, detail string
}

type stubTechnicalLog struct {
	entries []recordedTechEntry
}

func (l *stubTechnicalLog) Technical(level, source, code, message, detail string) {
	l.entries = append(l.entries, recordedTechEntry{level, source, code, message, detail})
}

// TestLogUpdateOutcomeMapsEveryStatusToExpectedLevel checks severity and French
// diagnostic output for all four update.ps1 outcome statuses.
func TestLogUpdateOutcomeMapsEveryStatusToExpectedLevel(t *testing.T) {
	cases := []struct {
		status    string
		wantLevel string
	}{
		{update.StatusSucceeded, domain.LevelInfo},
		{update.StatusRolledBack, domain.LevelWarn},
		{update.StatusNotStarted, domain.LevelWarn},
		{update.StatusRolledBackUnhealthy, domain.LevelError},
	}
	for _, tc := range cases {
		log := &stubTechnicalLog{}
		logUpdateOutcome(log, update.Outcome{
			Status: tc.status, From: "1.6.1", To: "1.7.0", Reason: "détail test",
		})
		if len(log.entries) != 1 {
			t.Fatalf("%s: %d entries, want 1", tc.status, len(log.entries))
		}
		got := log.entries[0]
		if got.level != tc.wantLevel || got.source != "system" || got.detail != "détail test" {
			t.Errorf("%s: got %+v, want level=%s", tc.status, got, tc.wantLevel)
		}
	}
}
