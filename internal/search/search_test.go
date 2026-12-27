package search

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testSearcher(handler http.HandlerFunc) *Searcher {
	srv := httptest.NewServer(handler)
	s := NewSearcher()
	s.ITunesURL = srv.URL + "/itunes"
	s.DeezerURL = srv.URL + "/deezer"
	s.OpenLibraryURL = srv.URL + "/openlibrary"
	s.SteamURL = srv.URL + "/steam"
	s.WikipediaURL = srv.URL + "/wikipedia"
	s.IMDbURL = srv.URL + "/imdb/"
	return s
}

func TestSearchMusicITunes(t *testing.T) {
	s := testSearcher(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/itunes" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"resultCount":2,"results":[
			{"collectionId":1,"collectionName":"OK Computer","artistName":"Radiohead","artworkUrl100":"https://img.example/100x100bb.jpg"},
			{"collectionId":2,"collectionName":"","artistName":"Nobody","artworkUrl100":"https://img.example/x.jpg"}
		]}`))
	})
	results, err := s.Search(context.Background(), "music", "radiohead")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("len = %d, want 1", len(results))
	}
	if results[0].Title != "OK Computer" || results[0].Creator != "Radiohead" {
		t.Errorf("unexpected result: %+v", results[0])
	}
	if results[0].CoverURL != "https://img.example/600x600bb.jpg" {
		t.Errorf("artwork not upgraded: %s", results[0].CoverURL)
	}
}

func TestSearchMusicFallsBackToDeezer(t *testing.T) {
	s := testSearcher(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/itunes":
			w.WriteHeader(http.StatusInternalServerError)
		case "/deezer":
			_, _ = w.Write([]byte(`{"data":[{"id":42,"title":"In Rainbows","artist":{"name":"Radiohead"},"cover_xl":"https://img.example/xl.jpg","cover_big":"https://img.example/big.jpg"}]}`))
		default:
			http.NotFound(w, r)
		}
	})
	results, err := s.Search(context.Background(), "music", "radiohead")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Source != "Deezer" || results[0].CoverURL != "https://img.example/xl.jpg" {
		t.Fatalf("unexpected fallback results: %+v", results)
	}
}

func TestSearchBooks(t *testing.T) {
	s := testSearcher(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"docs":[
			{"key":"/works/OL1W","title":"Dune","author_name":["Frank Herbert"],"cover_edition_key":"OL123M"},
			{"key":"/works/OL2W","title":"No Cover","author_name":["Someone"]},
			{"key":"/works/OL3W","title":"Cover By ID","author_name":["A"],"cover_i":555}
		]}`))
	})
	results, err := s.Search(context.Background(), "books", "dune")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("len = %d, want 2: %+v", len(results), results)
	}
	if results[0].CoverURL != "https://covers.openlibrary.org/b/olid/OL123M-L.jpg" || results[0].Creator != "Frank Herbert" {
		t.Errorf("unexpected first result: %+v", results[0])
	}
	if results[1].CoverURL != "https://covers.openlibrary.org/b/id/555-L.jpg" {
		t.Errorf("unexpected second result: %+v", results[1])
	}
}

func TestSearchGames(t *testing.T) {
	s := testSearcher(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"total":2,"items":[
			{"type":"app","name":"Hades","id":1145360,"tiny_image":"https://x/tiny.jpg"},
			{"type":"sub","name":"Pack","id":99,"tiny_image":"https://x/tiny.jpg"}
		]}`))
	})
	results, err := s.Search(context.Background(), "games", "hades")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Title != "Hades" {
		t.Fatalf("unexpected results: %+v", results)
	}
	want := "https://shared.akamai.steamstatic.com/store_item_assets/steam/apps/1145360/library_600x900.jpg"
	if results[0].CoverURL != want {
		t.Errorf("cover = %s, want %s", results[0].CoverURL, want)
	}
}

func TestSearchWikipediaOrdersByIndex(t *testing.T) {
	s := testSearcher(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/wikipedia" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"query":{"pages":{
			"2":{"pageid":2,"title":"Second","index":2,"thumbnail":{"source":"https://img/2.jpg"}},
			"1":{"pageid":1,"title":"First","index":1,"thumbnail":{"source":"https://img/1.jpg"}},
			"3":{"pageid":3,"title":"No Image","index":0}
		}}}`))
	})
	for _, kind := range []string{"movies", "shows"} {
		results, err := s.Search(context.Background(), kind, "test")
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 2 || results[0].Title != "First" || results[1].Title != "Second" {
			t.Fatalf("%s: unexpected order: %+v", kind, results)
		}
	}
}

const imdbFixture = `{"d":[
	{"id":"tt1375666","l":"Inception","q":"feature","y":2010,"i":{"imageUrl":"https://img.example/inception.jpg"}},
	{"id":"tt1790736","l":"Inception: The Cobol Job","q":"video","i":{"imageUrl":"https://img.example/cobol.jpg"}},
	{"id":"tt9999999","l":"No Poster","q":"feature"},
	{"id":"nm0000138","l":"Leonardo DiCaprio","q":"actor","i":{"imageUrl":"https://img.example/leo.jpg"}},
	{"id":"tt0903747","l":"Breaking Bad","q":"TV series","i":{"imageUrl":"https://img.example/bb.jpg"}},
	{"id":"tt1234567","l":"Breaking Bad Podcast","q":"podcast series","i":{"imageUrl":"https://img.example/pod.jpg"}}
]}`

func TestSearchIMDbFiltersMoviesAndShows(t *testing.T) {
	s := testSearcher(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/imdb/inception.json" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(imdbFixture))
	})

	movies, err := s.Search(context.Background(), "movies", "Inception")
	if err != nil {
		t.Fatal(err)
	}
	if len(movies) != 1 || movies[0].Title != "Inception" || movies[0].Source != "IMDb" || movies[0].CoverURL != "https://img.example/inception.jpg" {
		t.Fatalf("unexpected movie results: %+v", movies)
	}
	if movies[0].ID != "imdb-tt1375666" {
		t.Errorf("movie id = %q", movies[0].ID)
	}

	shows, err := s.Search(context.Background(), "shows", "Inception")
	if err != nil {
		t.Fatal(err)
	}
	if len(shows) != 1 || shows[0].Title != "Breaking Bad" {
		t.Fatalf("unexpected show results: %+v", shows)
	}
}

func TestSearchIMDbFallsBackToWikipedia(t *testing.T) {
	s := testSearcher(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/wikipedia":
			_, _ = w.Write([]byte(`{"query":{"pages":{"1":{"pageid":1,"title":"Fallback Film","index":1,"thumbnail":{"source":"https://img/film.jpg"}}}}}`))
		default:
			http.Error(w, "imdb unavailable", http.StatusServiceUnavailable)
		}
	})
	results, err := s.Search(context.Background(), "movies", "fallback")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Title != "Fallback Film" || results[0].Source != "wikipedia-film" {
		t.Fatalf("unexpected fallback results: %+v", results)
	}
}

func TestSearchEmptyAndUnknown(t *testing.T) {
	s := NewSearcher()
	results, err := s.Search(context.Background(), "music", "   ")
	if err != nil || len(results) != 0 || results == nil {
		t.Fatalf("empty query should return empty slice: %v %#v", err, results)
	}
	if _, err := s.Search(context.Background(), "podcasts", "x"); err == nil {
		t.Error("unknown kind should return error")
	}
}

func TestSearchServerError(t *testing.T) {
	s := testSearcher(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusBadGateway)
	})
	if _, err := s.Search(context.Background(), "books", "dune"); err == nil {
		t.Error("expected error for bad status")
	}
}
