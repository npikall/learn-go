package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

type StubPlayerStore struct {
	scores   map[string]int
	winCalls []string
}

func (s *StubPlayerStore) GetPlayerScore(name string) int {
	score := s.scores[name]
	return score
}

func (s *StubPlayerStore) RecordWin(name string) {
	s.winCalls = append(s.winCalls, name)
}

func TestGETPlayers(t *testing.T) {
	store := &StubPlayerStore{
		scores: map[string]int{
			"foo": 20,
			"bar": 10,
		},
	}
	server := &PlayerServer{Store: store}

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
	server := &PlayerServer{Store: store}

	t.Run("returns accepted on POST", func(t *testing.T) {
		resp := httptest.NewRecorder()
		req := newPostWinRequest("foo")

		server.ServeHTTP(resp, req)

		assertStatus(t, resp.Code, http.StatusAccepted)
		assertEqualsf(t, len(store.winCalls), 1, "RecordWin calls")
	})
}

func newGetScoreRequest(name string) *http.Request {
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/players/%s", name), nil)
	return req
}

func newPostWinRequest(name string) *http.Request {
	req, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("/players/%s", name), nil)
	return req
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

func assertEqualsf[T any](t testing.TB, got, want T, format string, args ...any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: got=%+v, want=%+v", fmt.Sprintf(format, args...), got, want)
	}
}
