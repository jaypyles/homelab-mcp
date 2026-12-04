package jsonapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResolveURLRejectsTraversal(t *testing.T) {
	_, err := resolveURL("http://sonarr:8989", "/../etc/passwd", nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDoTruncatesBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"x":"` + string(make([]byte, DefaultResponseLimit+100)) + `"}`))
	}))
	defer srv.Close()

	res := Do(nil, srv.URL, nil, 100, RequestInput{Path: "/"})
	if !res.Truncated {
		t.Fatalf("expected truncated, got %+v", res)
	}
}

func TestSubstituteToken(t *testing.T) {
	p, err := SubstituteToken("/api/v1/media/movie/{token}/", "abc")
	if err != nil || p != "/api/v1/media/movie/abc/" {
		t.Fatalf("got %q err %v", p, err)
	}
	_, err = SubstituteToken("/api/v1/media/movie/{token}/", "{token}")
	if err == nil {
		t.Fatal("expected error when placeholder remains after substitution")
	}
}