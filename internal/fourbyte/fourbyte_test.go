package fourbyte

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestLookupSortsById confirms the canonical (lowest-id, oldest) signature is
// returned first — not the higher-id spam registrations the real API returns
// first.
func TestLookupSortsById(t *testing.T) {
	const body = `{"results":[
		{"id":1065300,"text_signature":"_SIMONdotBLACK_(int8[])"},
		{"id":844301,"text_signature":"watch_tg_invmru_2f69(address,address)"},
		{"id":149,"text_signature":"approve(address,uint256)"},
		{"id":700000,"text_signature":"spamFunc(uint256)"}
	]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	r := New(srv.Client())
	r.base = srv.URL

	sigs, err := r.Lookup(context.Background(), "0x095ea7b3")
	if err != nil {
		t.Fatal(err)
	}
	if len(sigs) != 4 {
		t.Fatalf("got %d sigs, want 4", len(sigs))
	}
	if sigs[0] != "approve(address,uint256)" {
		t.Errorf("first sig = %q, want approve(address,uint256) (lowest id wins)", sigs[0])
	}
}

func TestLookupCaches(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = w.Write([]byte(`{"results":[{"id":1,"text_signature":"foo()"}]}`))
	}))
	defer srv.Close()

	r := New(srv.Client())
	r.base = srv.URL
	_, _ = r.Lookup(context.Background(), "0x12345678")
	_, _ = r.Lookup(context.Background(), "0x12345678")
	if hits != 1 {
		t.Errorf("made %d HTTP calls, want 1 (second should be cached)", hits)
	}
}
