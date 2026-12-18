package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

type StubPlayerStore struct {
	scores   map[string]int
	winCalls []string
	league   []Player
}

func (s *StubPlayerStore) GetPlayerScore(name string) int {
	score := s.scores[name]
	return score
}

func (s *StubPlayerStore) RecordWin(name string) {
	s.winCalls = append(s.winCalls, name)
}

func (s *StubPlayerStore) GetLeagueTable() []Player {
	return s.league
}

func TestGETPlayers(t *testing.T) {
	store := &StubPlayerStore{
		scores: map[string]int{
			"foo": 20,
			"bar": 10,
		},
	}
	server := NewPlayerServer(store)

	t.Run("returns foo's score", func(t *testing.T) {
		resp := httptest.NewRecorder()
		req := newGetScoreRequest("foo")

		server.ServeHTTP(resp, req)

		assertResponseBody(t, resp, "20")
	})

	t.Run("returns bar's score", func(t *testing.T) {
		resp := httptest.NewRecorder()
		req := newGetScoreRequest("bar")

		server.ServeHTTP(resp, req)

		assertResponseBody(t, resp, "10")
	})

	t.Run("returns 404 on missing player", func(t *testing.T) {
		resp := httptest.NewRecorder()
		req := newGetScoreRequest("baz")

		server.ServeHTTP(resp, req)

		assertStatus(t, resp.Code, http.StatusNotFound)
	})
}

func TestStoreWins(t *testing.T) {
	store := &StubPlayerStore{
		scores: map[string]int{},
	}
	server := NewPlayerServer(store)

	t.Run("returns accepted on POST", func(t *testing.T) {
		resp := httptest.NewRecorder()
		req := newPostWinRequest("foo")

		server.ServeHTTP(resp, req)

		assertStatus(t, resp.Code, http.StatusAccepted)
		assertEqualsf(t, len(store.winCalls), 1, "RecordWin calls")
	})
}

func TestLeague(t *testing.T) {
	t.Run("returns leagueTable as JSON", func(t *testing.T) {
		wantedTable := []Player{
			{"Cleo", 32},
			{"Chris", 20},
			{"Tiest", 14},
		}
		store := StubPlayerStore{nil, nil, wantedTable}
		server := NewPlayerServer(&store)

		resp := httptest.NewRecorder()
		req := newLeagueRequest()

		server.ServeHTTP(resp, req)

		got := getLeagueFromResponse(t, resp.Body)
		assertStatus(t, resp.Code, http.StatusOK)
		assertEqualsf(t, got, wantedTable, "JSON LeagueTable")
		assertContentType(t, resp, jsonContentType)
	})
}

func newLeagueRequest() *http.Request {
	req, _ := http.NewRequest(http.MethodGet, "/league", nil)
	return req
}

func newGetScoreRequest(name string) *http.Request {
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/players/%s", name), nil)
	return req
}

func newPostWinRequest(name string) *http.Request {
	req, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("/players/%s", name), nil)
	return req
}

func getLeagueFromResponse(t testing.TB, body io.Reader) (league []Player) {
	t.Helper()
	err := json.NewDecoder(body).Decode(&league)
	requireNoErrorf(t, err, "Unable to Decode %q into Player", body)
	return
}

func assertResponseBody(t testing.TB, resp *httptest.ResponseRecorder, want string) {
	t.Helper()
	got := resp.Body.String()
	if got != want {
		t.Errorf("HTTP response body: got=%s, want=%s", got, want)
	}
}

func assertStatus(t testing.TB, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("HTTP status code: got %d, want %d", got, want)
	}
}

func assertContentType(t testing.TB, response *httptest.ResponseRecorder, want string) {
	t.Helper()
	got := response.Result().Header
	if got.Get("content-type") != want {
		t.Errorf("Wrong Content-Type: got %q, want %q", got, want)
	}
}

func assertEqualsf[T any](t testing.TB, got, want T, format string, args ...any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: got=%+v, want=%+v", fmt.Sprintf(format, args...), got, want)
	}
}

func requireNoErrorf(t testing.TB, err error, format string, args ...any) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: unexpected error: %q", fmt.Sprintf(format, args...), err)
	}
}
