package tts

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindBestPiperModel(t *testing.T) {
	dir := t.TempDir()
	files := []string{
		"en_US-amy-medium.onnx",
		"en_US-lessac-high.onnx",
		"en_US-lessac-medium.onnx",
		"en_GB-alan-medium.onnx",
		"en_GB-cori-high.onnx",
		"en_GB-alba-medium.onnx",
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("stub"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	us := FindBestPiperModel([]string{dir}, "american")
	if filepath.Base(us) != "en_US-lessac-high.onnx" {
		t.Fatalf("expected en_US-lessac-high.onnx, got %s", us)
	}

	gb := FindBestPiperModel([]string{dir}, "british")
	if filepath.Base(gb) != "en_GB-cori-high.onnx" {
		t.Fatalf("expected en_GB-cori-high.onnx, got %s", gb)
	}
}

func TestFindBestSherpaCantoneseModel(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "vits-cantonese-hf-xiaomaiiwn")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"vits-cantonese-hf-xiaomaiiwn.onnx", "tokens.txt", "lexicon.txt"} {
		if err := os.WriteFile(filepath.Join(sub, f), []byte("stub"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gotDir, gotModel := FindBestSherpaCantoneseModel([]string{dir})
	if gotDir != sub || filepath.Base(gotModel) != "vits-cantonese-hf-xiaomaiiwn.onnx" {
		t.Fatalf("unexpected sherpa model: dir=%q model=%q", gotDir, gotModel)
	}
}

func TestIgnoreMacOSMetadataFiles(t *testing.T) {
	dir := t.TempDir()
	macMeta := filepath.Join(dir, "__MACOSX")
	macSub := filepath.Join(macMeta, "vits-cantonese-hf-xiaomaiiwn")
	realSub := filepath.Join(dir, "vits-cantonese-hf-xiaomaiiwn")
	for _, d := range []string{macSub, realSub} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{
		filepath.Join(macMeta, "._en_US-lessac-high.onnx"),
		filepath.Join(macMeta, "._en_GB-cori-high.onnx"),
		filepath.Join(macMeta, "._zh_CN-huayan-medium.onnx"),
		filepath.Join(macSub, "._vits-cantonese-hf-xiaomaiiwn.onnx"),
		filepath.Join(macSub, "tokens.txt"),
		filepath.Join(dir, "en_US-lessac-high.onnx"),
		filepath.Join(dir, "en_GB-cori-high.onnx"),
		filepath.Join(dir, "zh_CN-huayan-medium.onnx"),
		filepath.Join(realSub, "vits-cantonese-hf-xiaomaiiwn.onnx"),
		filepath.Join(realSub, "tokens.txt"),
	} {
		if err := os.WriteFile(p, []byte("stub"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if got := FindBestPiperModel([]string{dir}, "american"); got != filepath.Join(dir, "en_US-lessac-high.onnx") {
		t.Fatalf("expected real en_US model, got %q", got)
	}
	if got := FindBestPiperModel([]string{dir}, "british"); got != filepath.Join(dir, "en_GB-cori-high.onnx") {
		t.Fatalf("expected real en_GB model, got %q", got)
	}
	if got := FindBestPiperChineseModel([]string{dir}, "mandarin"); got != filepath.Join(dir, "zh_CN-huayan-medium.onnx") {
		t.Fatalf("expected real zh_CN model, got %q", got)
	}
	gotDir, gotModel := FindBestSherpaCantoneseModel([]string{dir})
	if gotDir != realSub || gotModel != filepath.Join(realSub, "vits-cantonese-hf-xiaomaiiwn.onnx") {
		t.Fatalf("expected real cantonese model, got dir=%q model=%q", gotDir, gotModel)
	}
}

func TestHasLinuxModel(t *testing.T) {
	dir := t.TempDir()
	if HasLinuxModel([]string{dir}, "american") || HasLinuxModel([]string{dir}, "british") ||
		HasLinuxModel([]string{dir}, "mandarin") || HasLinuxModel([]string{dir}, "cantonese") {
		t.Fatalf("expected empty dir to report no models")
	}

	// Only American installed: British must still report false so on-demand download triggers.
	if err := os.WriteFile(filepath.Join(dir, "en_US-lessac-high.onnx"), []byte("stub"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !HasLinuxModel([]string{dir}, "american") {
		t.Fatalf("expected american model to be detected")
	}
	if HasLinuxModel([]string{dir}, "british") {
		t.Fatalf("expected british model to be false when only en_US exists")
	}

	// Add British + Mandarin + Cantonese
	if err := os.WriteFile(filepath.Join(dir, "en_GB-cori-high.onnx"), []byte("stub"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "zh_CN-huayan-medium.onnx"), []byte("stub"), 0o644); err != nil {
		t.Fatal(err)
	}
	cantonDir := filepath.Join(dir, "vits-cantonese-hf-xiaomaiiwn")
	if err := os.MkdirAll(cantonDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"vits-cantonese-hf-xiaomaiiwn.onnx", "tokens.txt"} {
		if err := os.WriteFile(filepath.Join(cantonDir, f), []byte("stub"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for _, accent := range []string{"american", "british", "mandarin", "cantonese"} {
		if !HasLinuxModel([]string{dir}, accent) {
			t.Fatalf("expected %s model to be detected", accent)
		}
	}
}
