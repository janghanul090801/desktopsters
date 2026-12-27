// Package search provides keyless metadata search for the editor's album
// search box. It queries public services from Go (avoiding webview CORS
// restrictions) and returns one normalized result shape for all media types.
package search

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const userAgent = "TopsterWallpaper/1.0 (+https://topsters.org)"

// Result is the normalized search result consumed by the frontend.
type Result struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Creator  string `json:"creator,omitempty"`
	CoverURL string `json:"coverUrl"`
	Source   string `json:"source,omitempty"`
}

// Searcher holds HTTP endpoints so they can be replaced in tests.
type Searcher struct {
	HTTP           *http.Client
	ITunesURL      string
	DeezerURL      string
	OpenLibraryURL string
	SteamURL       string
	WikipediaURL   string
	IMDbURL        string
}

// NewSearcher returns a Searcher configured with the public endpoints.
func NewSearcher() *Searcher {
	return &Searcher{
		HTTP:           &http.Client{Timeout: 25 * time.Second},
		ITunesURL:      "https://itunes.apple.com/search",
		DeezerURL:      "https://api.deezer.com/search/album",
		OpenLibraryURL: "https://openlibrary.org/search.json",
		SteamURL:       "https://store.steampowered.com/api/storesearch/",
		WikipediaURL:   "https://en.wikipedia.org/w/api.php",
		IMDbURL:        "https://v3.sg.media-imdb.com/suggestion/x/",
	}
}

// Search queries the given media type: music, books, games, movies or shows.
func (s *Searcher) Search(ctx context.Context, kind, query string) ([]Result, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []Result{}, nil
	}

	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "music":
		return s.searchMusic(ctx, query)
	case "books":
		return s.searchBooks(ctx, query)
	case "games":
		return s.searchGames(ctx, query)
	case "movies":
		return s.searchTitles(ctx, query, "movie", "film", "wikipedia-film")
	case "shows":
		return s.searchTitles(ctx, query, "show", "TV series", "wikipedia-tv")
	default:
		return nil, fmt.Errorf("지원하지 않는 검색 유형입니다: %s", kind)
	}
}

func (s *Searcher) searchMusic(ctx context.Context, query string) ([]Result, error) {
	results, err := s.searchITunes(ctx, query)
	if err == nil && len(results) > 0 {
		return results, nil
	}
	deezerResults, deezerErr := s.searchDeezer(ctx, query)
	if deezerErr == nil {
		return deezerResults, nil
	}
	if err != nil {
		return nil, err
	}
	return results, nil
}

type itunesResponse struct {
	Results []struct {
		CollectionID   int64  `json:"collectionId"`
		CollectionName string `json:"collectionName"`
		ArtistName     string `json:"artistName"`
		ArtworkURL100  string `json:"artworkUrl100"`
		WrapperType    string `json:"wrapperType"`
		CollectionType string `json:"collectionType"`
	} `json:"results"`
}

var artworkSizePattern = regexp.MustCompile(`/\d+x\d+(bb)?\.`)

func upgradeITunesArtwork(raw string) string {
	if raw == "" {
		return ""
	}
	if artworkSizePattern.MatchString(raw) {
		return artworkSizePattern.ReplaceAllString(raw, "/600x600bb.")
	}
	return strings.Replace(raw, "100x100", "600x600", 1)
}

func (s *Searcher) searchITunes(ctx context.Context, query string) ([]Result, error) {
	params := url.Values{
		"term":   {query},
		"entity": {"album"},
		"limit":  {"25"},
	}
	var payload itunesResponse
	if err := s.getJSON(ctx, s.ITunesURL+"?"+params.Encode(), &payload); err != nil {
		return nil, fmt.Errorf("iTunes 음악 검색에 실패했습니다: %w", err)
	}
	out := make([]Result, 0, len(payload.Results))
	for _, item := range payload.Results {
		title := strings.TrimSpace(item.CollectionName)
		cover := upgradeITunesArtwork(item.ArtworkURL100)
		if title == "" || cover == "" {
			continue
		}
		id := "itunes-" + strconv.FormatInt(item.CollectionID, 10)
		out = append(out, Result{
			ID:       id,
			Title:    title,
			Creator:  strings.TrimSpace(item.ArtistName),
			CoverURL: cover,
			Source:   "iTunes Search",
		})
	}
	return dedupe(out, 25), nil
}

type deezerResponse struct {
	Data []struct {
		ID     int64  `json:"id"`
		Title  string `json:"title"`
		Artist struct {
			Name string `json:"name"`
		} `json:"artist"`
		CoverXL  string `json:"cover_xl"`
		CoverBig string `json:"cover_big"`
	} `json:"data"`
}

func (s *Searcher) searchDeezer(ctx context.Context, query string) ([]Result, error) {
	params := url.Values{
		"q":     {query},
		"limit": {"25"},
	}
	var payload deezerResponse
	if err := s.getJSON(ctx, s.DeezerURL+"?"+params.Encode(), &payload); err != nil {
		return nil, fmt.Errorf("Deezer 음악 검색에 실패했습니다: %w", err)
	}
	out := make([]Result, 0, len(payload.Data))
	for _, item := range payload.Data {
		title := strings.TrimSpace(item.Title)
		cover := item.CoverXL
		if cover == "" {
			cover = item.CoverBig
		}
		if title == "" || cover == "" {
			continue
		}
		out = append(out, Result{
			ID:       "deezer-" + strconv.FormatInt(item.ID, 10),
			Title:    title,
			Creator:  strings.TrimSpace(item.Artist.Name),
			CoverURL: cover,
			Source:   "Deezer",
		})
	}
	return dedupe(out, 25), nil
}

type openLibraryResponse struct {
	Docs []struct {
		Key             string   `json:"key"`
		Title           string   `json:"title"`
		AuthorName      []string `json:"author_name"`
		CoverEditionKey string   `json:"cover_edition_key"`
		CoverID         int64    `json:"cover_i"`
	} `json:"docs"`
}

func (s *Searcher) searchBooks(ctx context.Context, query string) ([]Result, error) {
	params := url.Values{
		"q":      {query},
		"limit":  {"25"},
		"fields": {"key,title,author_name,cover_edition_key,cover_i"},
	}
	var payload openLibraryResponse
	if err := s.getJSON(ctx, s.OpenLibraryURL+"?"+params.Encode(), &payload); err != nil {
		return nil, fmt.Errorf("Open Library 검색에 실패했습니다: %w", err)
	}
	out := make([]Result, 0, len(payload.Docs))
	for _, doc := range payload.Docs {
		title := strings.TrimSpace(doc.Title)
		if title == "" {
			continue
		}
		var cover string
		switch {
		case doc.CoverEditionKey != "":
			cover = "https://covers.openlibrary.org/b/olid/" + url.PathEscape(doc.CoverEditionKey) + "-L.jpg"
		case doc.CoverID > 0:
			cover = "https://covers.openlibrary.org/b/id/" + strconv.FormatInt(doc.CoverID, 10) + "-L.jpg"
		default:
			continue
		}
		creator := ""
		if len(doc.AuthorName) > 0 {
			creator = strings.TrimSpace(doc.AuthorName[0])
		}
		out = append(out, Result{
			ID:       "openlibrary-" + strings.TrimPrefix(doc.Key, "/"),
			Title:    title,
			Creator:  creator,
			CoverURL: cover,
			Source:   "Open Library",
		})
	}
	return dedupe(out, 25), nil
}

type steamResponse struct {
	Items []struct {
		Type      string `json:"type"`
		Name      string `json:"name"`
		ID        int64  `json:"id"`
		TinyImage string `json:"tiny_image"`
	} `json:"items"`
}

func (s *Searcher) searchGames(ctx context.Context, query string) ([]Result, error) {
	params := url.Values{
		"term": {query},
		"cc":   {"us"},
		"l":    {"en"},
	}
	var payload steamResponse
	if err := s.getJSON(ctx, s.SteamURL+"?"+params.Encode(), &payload); err != nil {
		return nil, fmt.Errorf("Steam 게임 검색에 실패했습니다: %w", err)
	}
	out := make([]Result, 0, len(payload.Items))
	for _, item := range payload.Items {
		title := strings.TrimSpace(item.Name)
		if title == "" || item.ID <= 0 || (item.Type != "" && item.Type != "app") {
			continue
		}
		id := strconv.FormatInt(item.ID, 10)
		out = append(out, Result{
			ID:       "steam-" + id,
			Title:    title,
			CoverURL: "https://shared.akamai.steamstatic.com/store_item_assets/steam/apps/" + id + "/library_600x900.jpg",
			Source:   "Steam",
		})
	}
	return dedupe(out, 20), nil
}

type imdbResponse struct {
	Results []struct {
		ID    string `json:"id"`
		Title string `json:"l"`
		Kind  string `json:"q"`
		Image *struct {
			URL string `json:"imageUrl"`
		} `json:"i"`
	} `json:"d"`
}

// searchTitles searches movies or TV shows. IMDb's public suggestion endpoint
// is used first because it returns high-resolution posters for real titles;
// Wikipedia is kept as a keyless fallback.
func (s *Searcher) searchTitles(ctx context.Context, query, kind, wikiSuffix, wikiSource string) ([]Result, error) {
	imdbResults, imdbErr := s.searchIMDb(ctx, query, kind)
	if imdbErr == nil && len(imdbResults) > 0 {
		return imdbResults, nil
	}
	wikiResults, wikiErr := s.searchWikipedia(ctx, query, wikiSuffix, wikiSource)
	if wikiErr == nil {
		return wikiResults, nil
	}
	if imdbErr != nil {
		return nil, imdbErr
	}
	return nil, wikiErr
}

func (s *Searcher) searchIMDb(ctx context.Context, query, kind string) ([]Result, error) {
	if strings.TrimSpace(s.IMDbURL) == "" {
		return nil, errors.New("IMDb 검색 주소가 설정되지 않았습니다")
	}
	endpoint := s.IMDbURL + url.PathEscape(strings.ToLower(strings.TrimSpace(query))) + ".json"
	var payload imdbResponse
	if err := s.getJSON(ctx, endpoint, &payload); err != nil {
		return nil, fmt.Errorf("IMDb 검색에 실패했습니다: %w", err)
	}
	out := make([]Result, 0, len(payload.Results))
	for _, item := range payload.Results {
		title := strings.TrimSpace(item.Title)
		id := strings.TrimSpace(item.ID)
		cover := ""
		if item.Image != nil {
			cover = strings.TrimSpace(item.Image.URL)
		}
		if id == "" || title == "" || cover == "" || !imdbTypeMatches(kind, item.Kind) {
			continue
		}
		out = append(out, Result{
			ID:       "imdb-" + id,
			Title:    title,
			CoverURL: cover,
			Source:   "IMDb",
		})
	}
	return dedupe(out, 25), nil
}

// imdbTypeMatches keeps only feature films for movie searches and only series
// for TV show searches, dropping things like video games, shorts and podcasts
// that IMDb's suggestion endpoint returns for ambiguous queries.
func imdbTypeMatches(kind, imdbKind string) bool {
	q := strings.ToLower(strings.TrimSpace(imdbKind))
	switch kind {
	case "movie":
		switch q {
		case "feature", "movie", "tv movie", "tv film":
			return true
		}
		return false
	case "show":
		return strings.Contains(q, "series") && !strings.Contains(q, "podcast")
	default:
		return false
	}
}

type wikipediaResponse struct {
	Query struct {
		Pages map[string]struct {
			PageID    int64  `json:"pageid"`
			Title     string `json:"title"`
			Index     int    `json:"index"`
			Thumbnail *struct {
				Source string `json:"source"`
				Width  int    `json:"width"`
				Height int    `json:"height"`
			} `json:"thumbnail"`
		} `json:"pages"`
	} `json:"query"`
}

func (s *Searcher) searchWikipedia(ctx context.Context, query, suffix, source string) ([]Result, error) {
	params := url.Values{
		"action":       {"query"},
		"generator":    {"search"},
		"gsrsearch":    {query + " " + suffix},
		"gsrnamespace": {"0"},
		"gsrlimit":     {"20"},
		"prop":         {"pageimages"},
		"piprop":       {"thumbnail"},
		"pithumbsize":  {"600"},
		"format":       {"json"},
	}
	var payload wikipediaResponse
	if err := s.getJSON(ctx, s.WikipediaURL+"?"+params.Encode(), &payload); err != nil {
		return nil, fmt.Errorf("Wikipedia 검색에 실패했습니다: %w", err)
	}

	type page struct {
		id, index int64
		title     string
		thumb     string
	}
	pages := make([]page, 0, len(payload.Query.Pages))
	for _, p := range payload.Query.Pages {
		if p.Thumbnail == nil || strings.TrimSpace(p.Thumbnail.Source) == "" {
			continue
		}
		title := strings.TrimSpace(p.Title)
		if title == "" {
			continue
		}
		pages = append(pages, page{
			id:    p.PageID,
			index: int64(p.Index),
			title: title,
			thumb: p.Thumbnail.Source,
		})
	}
	sort.SliceStable(pages, func(i, j int) bool { return pages[i].index < pages[j].index })

	out := make([]Result, 0, len(pages))
	for _, p := range pages {
		out = append(out, Result{
			ID:       "wiki-" + strconv.FormatInt(p.id, 10),
			Title:    p.title,
			CoverURL: p.thumb,
			Source:   source,
		})
	}
	return dedupe(out, 20), nil
}

func (s *Searcher) getJSON(ctx context.Context, endpoint string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	client := s.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return errors.New("검색 서버에 연결할 수 없습니다")
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("검색 서버가 %s 오류를 반환했습니다", res.Status)
	}
	limited := io.LimitReader(res.Body, 8<<20)
	dec := json.NewDecoder(limited)
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("검색 응답을 해석하지 못했습니다: %w", err)
	}
	return nil
}

func dedupe(results []Result, limit int) []Result {
	seen := make(map[string]bool, len(results))
	out := make([]Result, 0, len(results))
	for _, r := range results {
		key := r.ID
		if key == "" {
			key = r.CoverURL + "|" + r.Title
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, r)
		if len(out) >= limit {
			break
		}
	}
	return out
}
