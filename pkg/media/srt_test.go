package media

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSliceSRT(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, "in.srt")
	outPath := filepath.Join(dir, "out.srt")

	sample := `1
00:00:05,000 --> 00:00:08,000
Too early

2
00:00:12,000 --> 00:00:15,500
Inside clip one

3
00:00:25,000 --> 00:00:28,000
Too late
`
	if err := os.WriteFile(inPath, []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := SliceSRT(inPath, outPath, 10, 20); err != nil {
		t.Fatalf("SliceSRT failed: %v", err)
	}

	gotBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	got := string(gotBytes)
	if !strings.Contains(got, "00:00:02,000 --> 00:00:05,500") || !strings.Contains(got, "Inside clip one") {
		t.Fatalf("unexpected sliced srt:\n%s", got)
	}
	if strings.Contains(got, "Too early") || strings.Contains(got, "Too late") {
		t.Fatalf("expected out-of-range cues to be filtered:\n%s", got)
	}
}
