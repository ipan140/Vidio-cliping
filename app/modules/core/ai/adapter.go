package ai

import (
	"context"
	"fmt"
)

type TrackCandidate struct {
	StartSec float64 `json:"start_sec"`
	EndSec   float64 `json:"end_sec"`
	Score    float64 `json:"score"`
	Reason   string  `json:"reason"`
	Hook     string  `json:"hook"`
}

type Provider interface {
	Name() string
	RankTracks(ctx context.Context, transcript string, stylePrompt string) ([]TrackCandidate, error)
	DraftCopy(ctx context.Context, hook string, transcriptSnippet string) (map[string]string, error)
}

type Gateway struct {
	provider Provider
}

func NewGateway(providerName string) *Gateway {
	switch providerName {
	case "gemini":
		return &Gateway{provider: &stubProvider{name: "gemini"}}
	case "openai":
		return &Gateway{provider: &stubProvider{name: "openai"}}
	case "ollama":
		return &Gateway{provider: &stubProvider{name: "ollama"}}
	default:
		return &Gateway{provider: &deterministicProvider{}}
	}
}

func (g *Gateway) RankTracks(ctx context.Context, transcript, stylePrompt string) ([]TrackCandidate, error) {
	if g.provider == nil {
		return (&deterministicProvider{}).RankTracks(ctx, transcript, stylePrompt)
	}
	res, err := g.provider.RankTracks(ctx, transcript, stylePrompt)
	if err != nil {
		// Deterministic fallback when AI provider is unavailable
		return (&deterministicProvider{}).RankTracks(ctx, transcript, stylePrompt)
	}
	return res, nil
}

func (g *Gateway) DraftCopy(ctx context.Context, hook, transcriptSnippet string) (map[string]string, error) {
	if g.provider == nil {
		return (&deterministicProvider{}).DraftCopy(ctx, hook, transcriptSnippet)
	}
	res, err := g.provider.DraftCopy(ctx, hook, transcriptSnippet)
	if err != nil {
		return (&deterministicProvider{}).DraftCopy(ctx, hook, transcriptSnippet)
	}
	return res, nil
}

type deterministicProvider struct{}

func (d *deterministicProvider) Name() string { return "deterministic" }

func (d *deterministicProvider) RankTracks(_ context.Context, _ string, _ string) ([]TrackCandidate, error) {
	return []TrackCandidate{
		{StartSec: 10, EndSec: 40, Score: 0.85, Reason: "Opening hook segment (deterministic)", Hook: "Watch this key moment!"},
		{StartSec: 60, EndSec: 95, Score: 0.78, Reason: "Mid-video high-density segment (deterministic)", Hook: "Here is the main takeaway"},
	}, nil
}

func (d *deterministicProvider) DraftCopy(_ context.Context, hook, snippet string) (map[string]string, error) {
	return map[string]string{
		"tiktok":    fmt.Sprintf("%s #fyp #clips", hook),
		"reels":     fmt.Sprintf("%s\n\n%s", hook, snippet),
		"shorts":    hook,
	}, nil
}

type stubProvider struct {
	name string
}

func (s *stubProvider) Name() string { return s.name }

func (s *stubProvider) RankTracks(ctx context.Context, transcript, stylePrompt string) ([]TrackCandidate, error) {
	// TODO: Wire HTTP client for Gemini / OpenAI / Ollama
	return (&deterministicProvider{}).RankTracks(ctx, transcript, stylePrompt)
}

func (s *stubProvider) DraftCopy(ctx context.Context, hook, snippet string) (map[string]string, error) {
	return (&deterministicProvider{}).DraftCopy(ctx, hook, snippet)
}
