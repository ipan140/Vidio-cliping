package media

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var (
	srtTimeRe = regexp.MustCompile(`(\d{2}):(\d{2}):(\d{2})[,.](\d{3})\s*-->\s*(\d{2}):(\d{2}):(\d{2})[,.](\d{3})`)
	tagRe     = regexp.MustCompile(`\[[^\]]*\]|\([^)]*\)`)
	fillerRe  = regexp.MustCompile(`(?i)\b(eh|em|hmm+|anu)\b,?\s*`)
	punctRe   = regexp.MustCompile(`([!?])+`)
	dotsRe    = regexp.MustCompile(`\.{4,}`)
	spaceRe   = regexp.MustCompile(`\s+`)
	trailRe   = regexp.MustCompile(`[.,]+$`)
)

func cleanSubtitleText(raw string) string {
	s := tagRe.ReplaceAllString(raw, "")
	s = fillerRe.ReplaceAllString(s, "")
	s = punctRe.ReplaceAllString(s, "$1")
	s = dotsRe.ReplaceAllString(s, " ")
	s = strings.NewReplacer(",", " ", ".", " ").Replace(s)
	s = spaceRe.ReplaceAllString(s, " ")
	s = strings.TrimSpace(s)
	s = trailRe.ReplaceAllString(s, "")
	return strings.ToUpper(strings.TrimSpace(s))
}

// FindSourceSRT finds the first .srt file matching sourceID in rawDir.
func FindSourceSRT(rawDir, sourceID string) string {
	matches, err := filepath.Glob(filepath.Join(rawDir, sourceID+"*.srt"))
	if err != nil || len(matches) == 0 {
		return ""
	}
	return matches[0]
}

// SliceSRT parses inputSRT, keeps cues overlapping [startSec, endSec],
// shifts timestamps relative to startSec (starting at 00:00:00,000), and writes outputSRT.
func SliceSRT(inputSRT, outputSRT string, startSec, endSec float64) error {
	raw, err := os.ReadFile(inputSRT)
	if err != nil {
		return err
	}

	content := strings.ReplaceAll(string(raw), "\r\n", "\n")
	blocks := strings.Split(strings.TrimSpace(content), "\n\n")

	var outBlocks []string
	idx := 1
	for _, block := range blocks {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) < 2 {
			continue
		}

		timeLineIdx := 0
		if !srtTimeRe.MatchString(lines[0]) && len(lines) >= 3 && srtTimeRe.MatchString(lines[1]) {
			timeLineIdx = 1
		}
		m := srtTimeRe.FindStringSubmatch(lines[timeLineIdx])
		if m == nil {
			continue
		}

		cueStart := parseSRTTime(m[1], m[2], m[3], m[4])
		cueEnd := parseSRTTime(m[5], m[6], m[7], m[8])
		if cueEnd <= startSec || cueStart >= endSec {
			continue
		}

		adjStart := cueStart - startSec
		if adjStart < 0 {
			adjStart = 0
		}
		adjEnd := cueEnd - startSec
		if adjEnd > endSec-startSec {
			adjEnd = endSec - startSec
		}
		if adjEnd <= adjStart {
			continue
		}

		text := cleanSubtitleText(strings.Join(lines[timeLineIdx+1:], " "))
		if text == "" {
			continue
		}
		outBlocks = append(outBlocks, fmt.Sprintf("%d\n%s --> %s\n%s", idx, formatSRTTime(adjStart), formatSRTTime(adjEnd), text))
		idx++
	}

	if err := os.MkdirAll(filepath.Dir(outputSRT), 0o755); err != nil {
		return err
	}
	return os.WriteFile(outputSRT, []byte(strings.Join(outBlocks, "\n\n")+"\n"), 0o644)
}

func parseSRTTime(h, m, s, ms string) float64 {
	hh, _ := strconv.Atoi(h)
	mm, _ := strconv.Atoi(m)
	ss, _ := strconv.Atoi(s)
	mss, _ := strconv.Atoi(ms)
	return float64(hh*3600+mm*60+ss) + float64(mss)/1000.0
}

func formatSRTTime(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	totalMS := int(sec*1000 + 0.5)
	hh := totalMS / 3600000
	mm := (totalMS % 3600000) / 60000
	ss := (totalMS % 60000) / 1000
	ms := totalMS % 1000
	return fmt.Sprintf("%02d:%02d:%02d,%03d", hh, mm, ss, ms)
}
