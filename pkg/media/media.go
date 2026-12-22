package media

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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
		"-f", "bestvideo[height<=1080][ext=mp4]+bestaudio[ext=m4a]/best[height<=1080][ext=mp4]/best",
		"--write-auto-sub",
		"--sub-lang", subLang,
		"--convert-subs", "srt",
		"-o", outputTpl,
	}
	if dir := filepath.Dir(r.FFMPEGBin); dir != "." && dir != "" {
		args = append(args, "--ffmpeg-location", dir)
	}
	args = append(args, url)
	cmd := exec.CommandContext(ctx, r.YTDLPBin, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// Fallback without subtitles if YouTube rate-limits subtitle download (e.g. HTTP 429)
		fallbackArgs := []string{
			"-f", "bestvideo[height<=1080][ext=mp4]+bestaudio[ext=m4a]/best[height<=1080][ext=mp4]/best",
			"-o", outputTpl,
		}
		if dir := filepath.Dir(r.FFMPEGBin); dir != "." && dir != "" {
			fallbackArgs = append(fallbackArgs, "--ffmpeg-location", dir)
		}
		fallbackArgs = append(fallbackArgs, url)
		fbCmd := exec.CommandContext(ctx, r.YTDLPBin, fallbackArgs...)
		if fbOut, fbErr := fbCmd.CombinedOutput(); fbErr != nil {
			return "", fmt.Errorf("yt-dlp failed: %w (%s)", fbErr, strings.TrimSpace(string(fbOut)))
		}
		_ = out
	}
	return filepath.Join(outDir, sourceID+".mp4"), nil
}

// ProbeDuration returns the video duration in seconds using ffprobe.
func (r *Runner) ProbeDuration(ctx context.Context, filePath string) float64 {
	ffprobeBin := "ffprobe"
	if dir := filepath.Dir(r.FFMPEGBin); dir != "." && dir != "" {
		ffprobeBin = filepath.Join(dir, "ffprobe.exe")
	}
	cmd := exec.CommandContext(ctx, ffprobeBin,
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		filePath,
	)
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	dur, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil {
		return 0
	}
	return dur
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

// ProbeChannel returns the uploader/channel name for a remote video URL via yt-dlp.
func (r *Runner) ProbeChannel(ctx context.Context, rawURL string) string {
	if rawURL == "" || (!strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://")) {
		return ""
	}
	cmd := exec.CommandContext(ctx, r.YTDLPBin, "--no-warnings", "--skip-download", "--print", "%(uploader)s", rawURL)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	name := strings.TrimSpace(string(out))
	if name == "" || name == "NA" {
		return ""
	}
	return name
}

// CutVerticalClip cuts a segment, crops/scales to 9:16 (1080x1920), and optionally burns SRT subtitles.
func (r *Runner) CutVerticalClip(ctx context.Context, inputPath, outputPath, srtPath string, startSec, endSec float64) error {
	return r.CutClip(ctx, inputPath, outputPath, srtPath, "9:16", startSec, endSec)
}

// CutClip cuts a segment, crops/scales to the target aspectRatio, and optionally burns SRT subtitles.
func (r *Runner) CutClip(ctx context.Context, inputPath, outputPath, srtPath, aspectRatio string, startSec, endSec float64) error {
	return r.CutClipWithBranding(ctx, inputPath, outputPath, srtPath, aspectRatio, "", "", startSec, endSec)
}

// CutClipWithBranding cuts a segment, applies framing, optional SRT subtitles, optional top-left logo overlay, and optional watermark text.
func (r *Runner) CutClipWithBranding(ctx context.Context, inputPath, outputPath, srtPath, aspectRatio, logoPath, watermarkText string, startSec, endSec float64) error {
	duration := endSec - startSec
	if duration <= 0 {
		return fmt.Errorf("invalid clip duration: %.2f", duration)
	}

	w, h := ResolveDimensions(aspectRatio)
	var vf string
	if h > w {
		// Zoomed blurred-background layout: ~62% height box matching the reference proportions.
		fgH := int(float64(h) * 0.62)
		if fgH%2 != 0 {
			fgH++
		}
		vf = fmt.Sprintf("split=2[bg][fg];[bg]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,boxblur=20:5[bg2];[fg]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d[fg2];[bg2][fg2]overlay=(W-w)/2:(H-h)/2", w, h, w, h, w, fgH, w, fgH)
	} else {
		vf = fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d", w, h, w, h)
	}
	if srtPath != "" {
		escapedSRT := strings.ReplaceAll(filepath.ToSlash(srtPath), ":", "\\:")
		vf = fmt.Sprintf("%s,subtitles='%s':force_style='FontName=Montserrat ExtraBold,FontSize=10,Bold=1,PrimaryColour=&H001BE0FF,OutlineColour=&H00000000,BackColour=&H64000000,Outline=1.2,Shadow=1,MarginL=20,MarginR=20,MarginV=38,Alignment=2'", vf, escapedSRT)
	}

	hasLogo := false
	if logoPath != "" {
		if _, err := os.Stat(logoPath); err == nil {
			hasLogo = true
		}
	}

	textX := 48
	textY := 76
	if hasLogo {
		textX = 218
		textY = 110
	}
	ytIconPath := filepath.Join("storage", "assets", "youtube.png")
	hasYTIcon := false
	ytIconY := 0
	if _, err := os.Stat(ytIconPath); err == nil {
		hasYTIcon = true
	}

	if watermarkText != "" {
		fontOpt := ""
		if _, err := os.Stat(`C:\Windows\Fonts\arialbd.ttf`); err == nil {
			fontOpt = "fontfile='C\\:/Windows/Fonts/arialbd.ttf':"
		} else if _, err := os.Stat(`C:\Windows\Fonts\arial.ttf`); err == nil {
			fontOpt = "fontfile='C\\:/Windows/Fonts/arial.ttf':"
		}
		lines := strings.Split(strings.ToUpper(watermarkText), "\n")
		for idx, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			escText := strings.NewReplacer("\\", "\\\\", ":", "\\:", "'", "\\'").Replace(line)
			ly := textY - (len(lines)-1)*14 + idx*38
			lx := textX
			if strings.HasPrefix(line, "YT ") {
				if hasYTIcon {
					ytIconY = ly - 3
					lx = textX + 42
				} else {
					// Fallback sleek red YouTube badge before the channel name.
					vf = fmt.Sprintf("%s,drawbox=x=%d:y=%d:w=34:h=24:color=#FF0000@1:t=fill", vf, textX, ly+2)
					vf = fmt.Sprintf("%s,drawtext=%stext='▶':fontcolor=white:fontsize=16:x=%d:y=%d", vf, fontOpt, textX+10, ly+5)
					lx = textX + 42
				}
			}
			vf = fmt.Sprintf("%s,drawtext=%stext='%s':fontcolor=white:fontsize=30:x=%d:y=%d:borderw=2:bordercolor=black@0.75:shadowcolor=black@0.8:shadowx=2:shadowy=2", vf, fontOpt, escText, lx, ly)
		}
	}

	args := []string{
		"-y",
		"-ss", fmt.Sprintf("%.3f", startSec),
		"-t", fmt.Sprintf("%.3f", duration),
		"-i", inputPath,
	}
	useYT := hasYTIcon && ytIconY > 0
	if hasLogo && useYT {
		args = append(args, "-i", logoPath, "-i", ytIconPath,
			"-filter_complex", fmt.Sprintf("[0:v]%s[base];[1:v]scale=145:145:force_original_aspect_ratio=increase,crop=145:145,format=yuva420p,geq=lum='p(X,Y)':a='if(lte(hypot(X-72,Y-72),72),255,0)'[logo];[base][logo]overlay=48:64[withlogo];[2:v]scale=34:-1[yt];[withlogo][yt]overlay=%d:%d", vf, textX, ytIconY),
		)
	} else if hasLogo {
		args = append(args, "-i", logoPath,
			"-filter_complex", fmt.Sprintf("[0:v]%s[base];[1:v]scale=145:145:force_original_aspect_ratio=increase,crop=145:145,format=yuva420p,geq=lum='p(X,Y)':a='if(lte(hypot(X-72,Y-72),72),255,0)'[logo];[base][logo]overlay=48:64", vf),
		)
	} else if useYT {
		args = append(args, "-i", ytIconPath,
			"-filter_complex", fmt.Sprintf("[0:v]%s[base];[1:v]scale=38:-1[yt];[base][yt]overlay=%d:%d", vf, textX, ytIconY),
		)
	} else {
		args = append(args, "-vf", vf)
	}
	args = append(args,
		"-c:v", "libx264",
		"-preset", "fast",
		"-crf", "23",
		"-c:a", "aac",
		"-b:a", "128k",
		outputPath,
	)

	cmd := exec.CommandContext(ctx, r.FFMPEGBin, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}
