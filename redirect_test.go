package retryablehttp

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClient_Redirect307_308(t *testing.T) {
	for _, code := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		t.Run(fmt.Sprintf("status-%d", code), func(t *testing.T) {
			var gotBody []byte
			var gotMethod string
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/redirect" {
					http.Redirect(w, r, "/target", code)
					return
				}
				if r.URL.Path == "/target" {
					gotMethod = r.Method
					var err error
					gotBody, err = io.ReadAll(r.Body)
					if err != nil {
						t.Errorf("failed to read body: %v", err)
					}
					w.WriteHeader(http.StatusOK)
					return
				}
				w.WriteHeader(http.StatusNotFound)
			}))
			defer ts.Close()

			client := NewClient()
			req, err := NewRequest("POST", ts.URL+"/redirect", bytes.NewReader([]byte("hello redirect")))
			if err != nil {
				t.Fatalf("err: %v", err)
			}

			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("err: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				t.Errorf("expected status 200, got %d", resp.StatusCode)
			}
			if gotMethod != "POST" {
				t.Errorf("expected method POST, got %q", gotMethod)
			}
			if string(gotBody) != "hello redirect" {
				t.Errorf("expected body %q, got %q", "hello redirect", string(gotBody))
			}
		})
	}
}

func TestClient_Redirect302(t *testing.T) {
	var gotBody []byte
	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/target", http.StatusFound)
			return
		}
		if r.URL.Path == "/target" {
			gotMethod = r.Method
			var err error
			gotBody, err = io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("failed to read body: %v", err)
			}
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := NewClient()
	req, err := NewRequest("POST", ts.URL+"/redirect", bytes.NewReader([]byte("hello redirect")))
	if err != nil {
		t.Fatalf("err: %v", err)
		return
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("err: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
	if gotMethod != "GET" {
		t.Errorf("expected method GET, got %q", gotMethod)
	}
	if len(gotBody) != 0 {
		t.Errorf("expected empty body, got %q", string(gotBody))
	}
}

func TestClient_Redirect_NonRewindableBody(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/target", http.StatusTemporaryRedirect)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	client := NewClient()

	httpReq, err := http.NewRequest("POST", ts.URL+"/redirect", bytes.NewReader([]byte("cannot rewind")))
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	httpReq.GetBody = nil

	req := &Request{
		Request: httpReq,
	}

	_, err = client.Do(req)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "GetBody") {
		t.Errorf("expected error about GetBody, got: %v", err)
	}
}
