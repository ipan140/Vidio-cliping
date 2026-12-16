package media

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

type Runner struct {
	YTDLPBin  string
	FFMPEGBin string
}

func NewRunner(ytdlpBin, ffmpegBin string) *Runner {
	return &Runner{
		YTDLPBin:  ytdlpBin,
		FFMPEGBin: ffmpegBin,
	}
}

// DownloadSource downloads video + auto/embedded subtitles using yt-dlp.
// subLang can be "en,id", "all", or any comma-separated language codes.
func (r *Runner) DownloadSource(ctx context.Context, url, outDir, sourceID, subLang string) (string, error) {
	if subLang == "" {
		subLang = "en,id"
	}
	outputTpl := filepath.Join(outDir, fmt.Sprintf("%s.%%(ext)s", sourceID))
	args := []string{
		"-f", "bestvideo[ext=mp4]+bestaudio[ext=m4a]/best[ext=mp4]/best",
		"--write-auto-sub",
		"--sub-lang", subLang,
		"--convert-subs", "srt",
		"-o", outputTpl,
		url,
	}
	cmd := exec.CommandContext(ctx, r.YTDLPBin, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("yt-dlp failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return filepath.Join(outDir, sourceID+".mp4"), nil
}

// ResolveDimensions returns width and height for common CapCut / social aspect ratios.
func ResolveDimensions(aspectRatio string) (int, int) {
	switch aspectRatio {
	case "16:9":
		return 1920, 1080
	case "1:1":
		return 1080, 1080
	case "4:5":
		return 1080, 1350
	case "3:4":
		return 1080, 1440
	case "4:3":
		return 1440, 1080
	case "21:9":
		return 2560, 1080
	default: // "9:16"
		return 1080, 1920
	}
}

// CutVerticalClip cuts a segment, crops/scales to 9:16 (1080x1920), and optionally burns SRT subtitles.
func (r *Runner) CutVerticalClip(ctx context.Context, inputPath, outputPath, srtPath string, startSec, endSec float64) error {
	return r.CutClip(ctx, inputPath, outputPath, srtPath, "9:16", startSec, endSec)
}

// CutClip cuts a segment, crops/scales to the target aspectRatio, and optionally burns SRT subtitles.
func (r *Runner) CutClip(ctx context.Context, inputPath, outputPath, srtPath, aspectRatio string, startSec, endSec float64) error {
	duration := endSec - startSec
	if duration <= 0 {
		return fmt.Errorf("invalid clip duration: %.2f", duration)
	}

	w, h := ResolveDimensions(aspectRatio)
	vf := fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d", w, h, w, h)
	if srtPath != "" {
		escapedSRT := strings.ReplaceAll(filepath.ToSlash(srtPath), ":", "\\:")
		vf = fmt.Sprintf("%s,subtitles='%s'", vf, escapedSRT)
	}

	args := []string{
		"-y",
		"-ss", fmt.Sprintf("%.3f", startSec),
		"-t", fmt.Sprintf("%.3f", duration),
		"-i", inputPath,
		"-vf", vf,
		"-c:v", "libx264",
		"-preset", "fast",
		"-crf", "23",
		"-c:a", "aac",
		"-b:a", "128k",
		outputPath,
	}

	cmd := exec.CommandContext(ctx, r.FFMPEGBin, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}
