package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestApply(t *testing.T) {
	patches := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/configs/app/default/application":
			w.Write([]byte(`{"releaseKey":"1","configurations":{"k":"new"}}`))
		case "/api/v1/namespaces/a/configmaps/c":
			if r.Method == "PATCH" {
				var p struct{ Data map[string]string }
				json.NewDecoder(r.Body).Decode(&p)
				if p.Data["k"] != "new" || len(p.Data) != 1 {
					t.Error(p)
				}
				patches++
			} else {
				w.Write([]byte(`{"metadata":{"resourceVersion":"2"},"data":{"k":"old","other":"keep"}}`))
			}
		default:
			t.Error(r.URL)
		}
	})
	client := &http.Client{Transport: localTransport{handler}}
	path := t.TempDir() + "/token"
	os.WriteFile(path, []byte("test"), 0600)
	s := Sync{Config{"http://fixture", "app", "default", "application", "", []Target{{"a", "c", []string{"k"}}}}, client, client, "http://fixture", path}
	if e := s.apply(); e != nil || patches != 1 {
		t.Fatal(e, patches)
	}
	s.c.Targets[0].Keys = []string{"missing"}
	if s.apply() == nil || patches != 1 {
		t.Fatal("missing key accepted")
	}
}

type localTransport struct{ h http.Handler }

func (t localTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	w := httptest.NewRecorder()
	t.h.ServeHTTP(w, r)
	return w.Result(), nil
}
