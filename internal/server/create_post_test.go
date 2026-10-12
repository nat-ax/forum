package server

import (
	"forum/internal/database"
	"forum/internal/handler"
	"forum/internal/repository"
	"forum/internal/service"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCreatePost(t *testing.T) {
	t.Chdir("../..")
	db, err := database.Connect(filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	router := Router(handler.NewHandler(service.NewService(repository.NewRepository(db))))
	submit := func(body string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/posts/new", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}

	t.Run("form and create link", func(t *testing.T) {
		for path, expected := range map[string]string{
			"/posts":     `href="/posts/new"`,
			"/posts/new": `action="/posts/new" method="POST"`,
		} {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), expected) {
				t.Fatalf("GET %s: status %d, expected %q", path, response.Code, expected)
			}
		}
	})

	t.Run("save redirect and read", func(t *testing.T) {
		content := "First paragraph.\n\nA reader says <script>hello</script>."
		response := submit(url.Values{"title": {"  A new post  "}, "content": {content}}.Encode())
		if response.Code != http.StatusSeeOther {
			t.Fatalf("status = %d, want 303: %s", response.Code, response.Body.String())
		}
		location, err := url.Parse(response.Header().Get("Location"))
		if err != nil {
			t.Fatal(err)
		}
		id, err := strconv.ParseInt(location.Query().Get("id"), 10, 64)
		if err != nil || id <= 0 || location.Path != "/posts" {
			t.Fatalf("invalid post redirect: %s", location)
		}
		var savedTitle, savedContent string
		if err := db.QueryRow("SELECT title, content FROM posts WHERE id = ?", id).Scan(&savedTitle, &savedContent); err != nil {
			t.Fatal(err)
		}
		if savedTitle != "A new post" || savedContent != content {
			t.Fatalf("saved post = %q / %q", savedTitle, savedContent)
		}
		for range 2 {
			detail := httptest.NewRecorder()
			router.ServeHTTP(detail, httptest.NewRequest(http.MethodGet, location.String(), nil))
			if detail.Code != http.StatusOK || !strings.Contains(detail.Body.String(), "A reader says &lt;script&gt;hello&lt;/script&gt;.") {
				t.Fatalf("new post detail did not render escaped content: %s", detail.Body.String())
			}
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM posts").Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("refresh created duplicates: %d posts", count)
		}
		second := submit(url.Values{"title": {"Another post"}, "content": {"Another body"}}.Encode())
		if second.Code != http.StatusSeeOther || second.Header().Get("Location") == location.String() {
			t.Fatal("another post should receive a distinct ID")
		}
	})

	t.Run("invalid input preserves form without inserting", func(t *testing.T) {
		var beforeCount int
		if err := db.QueryRow("SELECT COUNT(*) FROM posts").Scan(&beforeCount); err != nil {
			t.Fatal(err)
		}
		cases := []struct {
			name    string
			title   string
			content string
			message string
		}{
			{"empty title", "   ", "Keep <script>my draft</script>", "Please enter a title."},
			{"empty content", "Keep my title", " \n ", "Please enter some content."},
			{"long title", strings.Repeat("a", 351), "Keep my content", "Your post is too long."},
			{"long content", "Keep my title", strings.Repeat("a", 35001), "Your post is too long."},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				response := submit(url.Values{"title": {tc.title}, "content": {tc.content}}.Encode())
				if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), tc.message) {
					t.Fatalf("status %d, missing validation message %q", response.Code, tc.message)
				}
				if tc.name == "empty title" && !strings.Contains(response.Body.String(), "Keep &lt;script&gt;my draft&lt;/script&gt;") {
					t.Error("invalid form should preserve and escape the draft")
				}
			})
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM posts").Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != beforeCount {
			t.Fatalf("invalid forms changed post count: got %d, want %d", count, beforeCount)
		}
	})

	t.Run("malformed and oversized forms", func(t *testing.T) {
		if response := submit("title=%zz&content=test"); response.Code != http.StatusBadRequest {
			t.Errorf("malformed form status = %d, want 400", response.Code)
		}
		if response := submit("content=" + strings.Repeat("a", 256<<10)); response.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("oversized form status = %d, want 413", response.Code)
		}
	})
}
