package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPostSummary(t *testing.T) {
	var got Summary
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode: %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	want := Summary{Total: 3, Failed: 1, Elapsed: "12ms"}
	if err := postSummary(context.Background(), server.URL, want); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("summary = %+v, want %+v", got, want)
	}
}
