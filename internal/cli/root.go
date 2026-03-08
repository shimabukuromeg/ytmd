package cli

import (
	"fmt"
	"os"

	"github.com/shimabukuromeg/ytmd/internal/markdown"
	"github.com/shimabukuromeg/ytmd/internal/transcript"
	"github.com/spf13/cobra"
)

func NewRootCmd(version string) *cobra.Command {
	var (
		output     string
		lang       string
		timestamps bool
	)

	root := &cobra.Command{
		Use:   "ytmd <youtube-url>",
		Short: "Fetch YouTube transcript and output as Markdown",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			videoURL := args[0]

			videoID, err := transcript.ParseVideoID(videoURL)
			if err != nil {
				return fmt.Errorf("invalid YouTube URL: %w", err)
			}

			fmt.Fprintf(os.Stderr, "Fetching transcript for %s (lang=%s)...\n", videoID, lang)

			result, err := transcript.Fetch(videoID, lang)
			if err != nil && lang != "en" {
				fmt.Fprintf(os.Stderr, "Language %q not available, trying \"en\"...\n", lang)
				result, err = transcript.Fetch(videoID, "en")
			}
			if err != nil {
				return fmt.Errorf("failed to fetch transcript: %w", err)
			}

			md := markdown.Render(result, videoURL, timestamps)

			if output != "" {
				if err := os.WriteFile(output, []byte(md), 0644); err != nil {
					return fmt.Errorf("failed to write file: %w", err)
				}
				fmt.Fprintf(os.Stderr, "Wrote %s\n", output)
				return nil
			}

			fmt.Print(md)
			return nil
		},
	}

	root.Flags().StringVarP(&output, "output", "o", "", "Output file path")
	root.Flags().StringVarP(&lang, "lang", "l", "ja", "Preferred transcript language")
	root.Flags().BoolVarP(&timestamps, "timestamps", "t", false, "Include timestamps in output")

	root.AddCommand(newVersionCmd(version))

	return root
}
