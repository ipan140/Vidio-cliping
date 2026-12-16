package ai

import (
	"context"
	"testing"
)

func TestGatewayDeterministic(t *testing.T) {
	gw := NewGateway("none")

	tracks, err := gw.RankTracks(context.Background(), "sample transcript", "energetic")
	if err != nil {
		t.Fatalf("RankTracks error: %v", err)
	}
	if len(tracks) != 3 {
		t.Fatalf("expected 3 tracks, got %d", len(tracks))
	}

	drafts, err := gw.DraftCopy(context.Background(), "Big hook", "Key takeaway")
	if err != nil {
		t.Fatalf("DraftCopy error: %v", err)
	}
	for _, k := range []string{"tiktok_script", "ig_carousel", "x_thread", "linkedin_post"} {
		if drafts[k] == "" {
			t.Fatalf("expected non-empty draft for %s", k)
		}
	}
}
