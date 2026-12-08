package twitter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestRetweets(t *testing.T) {
	tests := []struct {
		name            string
		status          int
		headers         map[string]string
		body            string
		want            []string
		wantErr         bool
		wantErrContains string
	}{
		{
			name:    "test successful retweeters retrieval",
			status:  http.StatusOK,
			body:    `{"data":[{"username":"user1"},{"username":"user2"}]}`,
			want:    []string{"user1", "user2"},
			wantErr: false,
		},
		{
			name:    "empty list",
			status:  http.StatusOK,
			body:    `{}`,
			want:    []string{},
			wantErr: false,
		},
		{
			name:    "malformed json",
			status:  http.StatusOK,
			body:    `{"data": [`,
			wantErr: true,
		},
		{
			name:            "unauthorized",
			status:          http.StatusUnauthorized,
			body:            `{"title":"Unauthorized"}`,
			wantErr:         true,
			wantErrContains: `"title":"Unauthorized"`,
		},
		{
			name:            "too many requests",
			status:          http.StatusTooManyRequests,
			headers:         map[string]string{"x-rate-limit-reset": "1800000000"},
			body:            `{"title":"Too Many Requests"}`,
			wantErr:         true,
			wantErrContains: `rate limit exceeded, reset at 2027-01-15T08:00:00Z`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet {
					t.Errorf("Expected GET request, got %s", r.Method)
				}

				pathPattern := regexp.MustCompile(`^/2/tweets/\d+/retweeted_by$`)
				if !pathPattern.MatchString(r.URL.Path) {
					t.Errorf("Expected request to /2/tweets/{tweetID}/retweeted_by, got %s", r.URL.Path)
				}

				if strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") == false {
					t.Errorf("Expected Authorization header to start with Bearer, got %s", r.Header.Get("Authorization"))
				}

				authHeader := r.Header.Get("Authorization")
				token := strings.TrimPrefix(authHeader, "Bearer ")

				if token != "test-token" {
					t.Errorf("Expected Bearer token should be 'test-token', got %s", token)
				}

				w.Header().Set("Content-Type", "application/json")
				if tt.headers != nil {
					for k, v := range tt.headers {
						w.Header().Set(k, v)
					}
				}
				w.WriteHeader(tt.status)

				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := NewClient(server.Client(), server.URL, "test-token")
			got, err := client.Retweeters(context.Background(), "123456")
			if tt.wantErr == false && err != nil {
				t.Fatalf("client.Retweeters() error = %v", err)
			}
			if tt.wantErr == true && err == nil {
				t.Fatalf("client.Retweeters() expected error but got none")
			}
			if tt.wantErrContains != "" && !strings.Contains(err.Error(), tt.wantErrContains) {
				t.Errorf("client.Retweeters() error = %q, want it to contain %q", err, tt.wantErrContains)
			}
			if tt.wantErr {
				return
			}
			if slices.Equal(got, tt.want) == false {
				t.Errorf("client.Retweeters() got = %v, want %v", got, tt.want)
			}

		})
	}
}

func TestRetweetersPagination(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("pagination_token") {
		case "":
			_, _ = w.Write([]byte(`{"data":[{"username":"user1"}],"meta":{"next_token":"page-2"}}`))
		case "page-2":
			_, _ = w.Write([]byte(`{"data":[{"username":"user2"}]}`))
		default:
			t.Errorf("unexpected pagination_token: %q", r.URL.Query().Get("pagination_token"))
		}
	}))
	defer server.Close()

	client := NewClient(server.Client(), server.URL, "test-token")
	got, err := client.Retweeters(context.Background(), "123456")
	if err != nil {
		t.Fatalf("client.Retweeters() error = %v", err)
	}
	want := []string{"user1", "user2"}
	if !slices.Equal(got, want) {
		t.Fatalf("result of Retweeters() is not equal wanted. got = %v, want = %v", got, want)
	}

}
