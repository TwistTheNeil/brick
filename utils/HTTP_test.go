package utils

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPGetStatus(t *testing.T) {
	for _, status := range []int{200, 201, 302, 401, 429, 500} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
				fmt.Fprint(w, `{"message":"provider response"}`)
			}))
			defer server.Close()

			var result struct{ Message string }
			err := HTTPGet(server.URL+"?appid=test-key", &result)
			if status == 200 || status == 201 {
				if err != nil || result.Message != "provider response" {
					t.Fatalf("unexpected result: %+v, error: %v", result, err)
				}
				return
			}

			if err == nil || !strings.Contains(err.Error(), fmt.Sprint(status)) {
				t.Fatalf("expected HTTP status %d in error, got %v", status, err)
			}
			if strings.Contains(err.Error(), "test-key") {
				t.Error("status error includes the API key")
			}
			if result.Message != "" {
				t.Error("decoded a failed response")
			}
		})
	}
}
