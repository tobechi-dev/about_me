package htmx

import (
	"net/http/httptest"
	"testing"
)

func TestIsFragmentRequest(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string]string
		want    bool
	}{
		{name: "ordinary request", want: false},
		{name: "htmx request", headers: map[string]string{RequestHeader: "true"}, want: true},
		{name: "htmx request with different casing", headers: map[string]string{RequestHeader: "TRUE"}, want: true},
		{name: "non-htmx value", headers: map[string]string{RequestHeader: "yes"}, want: false},
		{
			name: "history restore",
			headers: map[string]string{
				RequestHeader:               "true",
				HistoryRestoreRequestHeader: "true",
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			for key, value := range tt.headers {
				r.Header.Set(key, value)
			}
			if got := IsFragmentRequest(r); got != tt.want {
				t.Fatalf("IsFragmentRequest() = %v, want %v", got, tt.want)
			}
		})
	}
}
