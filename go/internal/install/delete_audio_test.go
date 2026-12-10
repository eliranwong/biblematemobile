package install

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDeleteAudioWithCustomFreesSpaceOffline(t *testing.T) {
	dataDir := t.TempDir()
	customDir := t.TempDir()

	label := "NET (American accent; verse-by-verse)"
	item, ok := AudioByLabelWithCustom(nil, dataDir, customDir, "", label) //nolint:staticcheck // nil ctx keeps the catalog offline
	if !ok {
		t.Fatalf("built-in catalog is missing %q", label)
	}
	dir := audioTargetDirFor(dataDir, customDir, item)
	if err := os.MkdirAll(filepath.Join(dir, "1_1"), 0o755); err != nil {
		t.Fatal(err)
	}
	payload := []byte("0123456789")
	if err := os.WriteFile(filepath.Join(dir, "1_1", "a.mp3"), payload, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := dirSizeBytes(dir); got != int64(len(payload)) {
		t.Fatalf("dirSizeBytes = %d, want %d", got, len(payload))
	}

	freed, err := DeleteAudioWithCustom(nil, dataDir, customDir, "", label) //nolint:staticcheck
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if freed != int64(len(payload)) {
		t.Fatalf("freed = %d, want %d", freed, len(payload))
	}
	if dirHasFiles(dir) {
		t.Fatalf("audio directory still has files after delete")
	}

	// Deleting again is a harmless no-op.
	if freed, err := DeleteAudioWithCustom(nil, dataDir, customDir, "", label); err != nil || freed != 0 { //nolint:staticcheck
		t.Fatalf("second delete = (%d, %v), want (0, nil)", freed, err)
	}

	if _, err := DeleteAudioWithCustom(nil, dataDir, customDir, "", "No such audio"); err == nil { //nolint:staticcheck
		t.Fatalf("expected an error for an unknown audio label")
	}
}

func TestDeleteAudioWithCustomUsesCachedPrivateCatalog(t *testing.T) {
	dataDir := t.TempDir()
	customDir := t.TempDir()

	cache := `{"audio":[{"label":"Private Set (test)","module":"PRIV","repo":"org/repo","folder":"default"}]}`
	if err := os.WriteFile(filepath.Join(customDir, ".custom_catalog.json"), []byte(cache), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(customDir, "audio", "bibles", "PRIV", "default")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x.mp3"), []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}

	// No token: the private catalog is unavailable, so the cached copy must still allow deletion.
	freed, err := DeleteAudioWithCustom(nil, dataDir, customDir, "", "Private Set (test)") //nolint:staticcheck
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if freed != 3 {
		t.Fatalf("freed = %d, want 3", freed)
	}
	if _, statErr := os.Stat(filepath.Join(customDir, "audio", "bibles", "PRIV")); !os.IsNotExist(statErr) {
		t.Fatalf("empty module folder should be removed, stat err = %v", statErr)
	}
}
