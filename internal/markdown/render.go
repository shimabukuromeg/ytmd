package markdown

import (
	"fmt"
	"strings"

	"github.com/shimabukuromeg/ytmd/internal/transcript"
)

func Render(result *transcript.Result, videoURL string, withTimestamps bool) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("# %s\n\n", result.Title))
	sb.WriteString(fmt.Sprintf("Source: %s\n\n", videoURL))
	sb.WriteString("---\n\n")

	if withTimestamps {
		for _, e := range result.Entries {
			ts := formatTimestamp(e.OffsetMs)
			sb.WriteString(fmt.Sprintf("**[%s]** %s\n\n", ts, e.Text))
		}
	} else {
		for i, e := range result.Entries {
			if i > 0 {
				sb.WriteString(" ")
			}
			sb.WriteString(e.Text)
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

func formatTimestamp(ms int) string {
	totalSec := ms / 1000
	h := totalSec / 3600
	m := (totalSec % 3600) / 60
	s := totalSec % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}
