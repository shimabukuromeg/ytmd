package transcript

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"regexp"
	"strconv"
	"strings"
)

type Entry struct {
	Text     string
	OffsetMs int
}

type Result struct {
	Title   string
	Entries []Entry
}

type xmlTranscript struct {
	XMLName xml.Name  `xml:"transcript"`
	Texts   []xmlText `xml:"text"`
}

type xmlText struct {
	Start string `xml:"start,attr"`
	Dur   string `xml:"dur,attr"`
	Text  string `xml:",chardata"`
}

var (
	reAPIKey  = regexp.MustCompile(`"INNERTUBE_API_KEY":\s*"([a-zA-Z0-9_-]+)"`)
	reTitle   = regexp.MustCompile(`<meta name="title" content="(.*?)"`)
	reHTMLTag = regexp.MustCompile(`<[^>]*>`)
)

const (
	watchURL      = "https://www.youtube.com/watch?v=%s"
	innertubeURL  = "https://www.youtube.com/youtubei/v1/player?key=%s"
)

func Fetch(videoID, language string) (*Result, error) {
	jar, _ := cookiejar.New(nil) // nil options never returns error
	client := &http.Client{Jar: jar}

	// Step 1: Fetch video page to get API key and title
	pageURL := fmt.Sprintf(watchURL, videoID)
	req, err := http.NewRequest("GET", pageURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch video page: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	pageHTML := string(body)

	// Handle consent page
	if strings.Contains(pageHTML, `action="https://consent.youtube.com/s"`) {
		return nil, fmt.Errorf("consent page detected, cannot proceed")
	}

	// Extract title
	title := ""
	if m := reTitle.FindStringSubmatch(pageHTML); len(m) > 1 {
		title = html.UnescapeString(m[1])
	}

	// Extract API key
	apiKeyMatch := reAPIKey.FindStringSubmatch(pageHTML)
	if len(apiKeyMatch) < 2 {
		return nil, fmt.Errorf("could not extract API key from page")
	}
	apiKey := apiKeyMatch[1]

	// Step 2: Fetch innertube player data (using Android client like Python library)
	captionTracks, err := fetchInnertubeData(client, videoID, apiKey)
	if err != nil {
		return nil, err
	}

	// Step 3: Find the right caption track
	captionURL, err := findCaptionURL(captionTracks, language)
	if err != nil {
		return nil, err
	}

	// Step 4: Fetch caption XML
	entries, err := fetchCaptionXML(client, captionURL)
	if err != nil {
		return nil, err
	}

	return &Result{
		Title:   title,
		Entries: entries,
	}, nil
}

type innertubeRequest struct {
	Context  innertubeContext `json:"context"`
	VideoID  string          `json:"videoId"`
}

type innertubeContext struct {
	Client innertubeClient `json:"client"`
}

type innertubeClient struct {
	ClientName    string `json:"clientName"`
	ClientVersion string `json:"clientVersion"`
}

type captionTrack struct {
	BaseURL      string `json:"baseUrl"`
	LanguageCode string `json:"languageCode"`
	Kind         string `json:"kind"`
}

func fetchInnertubeData(client *http.Client, videoID, apiKey string) ([]captionTrack, error) {
	reqBody := innertubeRequest{
		Context: innertubeContext{
			Client: innertubeClient{
				ClientName:    "ANDROID",
				ClientVersion: "20.10.38",
			},
		},
		VideoID: videoID,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	endpoint := fmt.Sprintf(innertubeURL, apiKey)
	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create innertube request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("innertube request failed: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Captions struct {
			PlayerCaptionsTracklistRenderer struct {
				CaptionTracks []captionTrack `json:"captionTracks"`
			} `json:"playerCaptionsTracklistRenderer"`
		} `json:"captions"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse innertube response: %w", err)
	}

	tracks := result.Captions.PlayerCaptionsTracklistRenderer.CaptionTracks
	if len(tracks) == 0 {
		return nil, fmt.Errorf("no captions available for this video")
	}

	return tracks, nil
}

func findCaptionURL(tracks []captionTrack, language string) (string, error) {
	// Prefer manually created transcripts (non-asr) over auto-generated
	for _, t := range tracks {
		if t.LanguageCode == language && t.Kind != "asr" {
			return cleanURL(t.BaseURL), nil
		}
	}
	for _, t := range tracks {
		if t.LanguageCode == language {
			return cleanURL(t.BaseURL), nil
		}
	}
	// Fallback to first available
	return cleanURL(tracks[0].BaseURL), nil
}

func cleanURL(u string) string {
	// Remove fmt=srv3 if present (we want default XML format)
	u = strings.ReplaceAll(u, "&fmt=srv3", "")
	return u
}

func fetchCaptionXML(client *http.Client, captionURL string) ([]Entry, error) {
	resp, err := client.Get(captionURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch caption data: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read caption data: %w", err)
	}

	if len(body) == 0 {
		return nil, fmt.Errorf("empty caption response")
	}

	var transcript xmlTranscript
	if err := xml.Unmarshal(body, &transcript); err != nil {
		return nil, fmt.Errorf("failed to parse caption XML: %w", err)
	}

	entries := make([]Entry, 0, len(transcript.Texts))
	for _, t := range transcript.Texts {
		text := html.UnescapeString(strings.TrimSpace(t.Text))
		text = reHTMLTag.ReplaceAllString(text, "")
		if text == "" {
			continue
		}
		offsetMs := parseSeconds(t.Start)
		entries = append(entries, Entry{
			Text:     text,
			OffsetMs: offsetMs,
		})
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("no transcript entries found")
	}

	return entries, nil
}

func parseSeconds(s string) int {
	sec, _ := strconv.ParseFloat(s, 64)
	return int(sec*1000 + 0.5)
}
