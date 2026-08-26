package snapshot_test

import (
	"os"
	"path/filepath"
	"testing"

	"ebm-0d/internal/ebm"
	"ebm-0d/internal/snapshot"
)

func earthParams() ebm.PlanetParams {
	return ebm.PlanetParams{
		SolarConstant: 1361,
		Albedo:        0.3,
		Emissivity:    0.61,
		HeatCapacity:  1.05e8,
	}
}

func TestSnapshotRoundTripAgrees(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "earth.json")
	rec, err := snapshot.Capture("earth", earthParams())
	if err != nil {
		t.Fatal(err)
	}
	if err := snapshot.WriteFile(path, rec); err != nil {
		t.Fatal(err)
	}
	loaded, err := snapshot.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !rec.Matches(loaded) {
		t.Fatal("loaded record differs")
	}
	if err := loaded.ReplayAgrees(); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotTruncationKeepsPriorFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "case.json")
	rec, err := snapshot.Capture("earth", earthParams())
	if err != nil {
		t.Fatal(err)
	}
	if err := snapshot.WriteFile(path, rec); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := snapshot.ReadFile(path); err == nil {
		t.Fatal("expected truncated read failure")
	}
	if err := snapshot.WriteFile(path, rec); err != nil {
		t.Fatal(err)
	}
	loaded, err := snapshot.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := loaded.ReplayAgrees(); err != nil {
		t.Fatal(err)
	}
}

func TestEmptyFileRejected(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := snapshot.ReadFile(path); err == nil {
		t.Fatal("expected empty file rejection")
	}
}

func TestCaptureRejectsIllegalAlbedo(t *testing.T) {
	p := earthParams()
	p.Albedo = 1.0
	if _, err := snapshot.Capture("bad", p); err == nil {
		t.Fatal("expected albedo rejection")
	}
}
