package server

import (
	"forum/internal/database"
	"forum/internal/handler"
	"forum/internal/repository"
	"forum/internal/service"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

<<<<<<< HEAD
func TestPostsValidatesCategoryBeforeDatabaseAccess(t *testing.T) {
	t.Chdir("../..")
	db, err := database.Connect(filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatal(err)
	}
	// A closed database makes any query fail, so invalid input must be rejected first.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	router := Router(handler.NewHandler(service.NewService(repository.NewRepository(db))))

	for _, category := range []string{"", "invalid", "0", "-1", "9223372036854775808"} {
		t.Run("category="+category, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/posts?category="+category, nil)
			router.ServeHTTP(response, request)
			if response.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
			if !strings.Contains(response.Body.String(), "Invalid category") {
				t.Error("response missing category validation error")
			}
		})
	}
}

func TestHomeAndPostsNavigation(t *testing.T) {
=======
func TestPageNavigation(t *testing.T) {
>>>>>>> 0b94727 (feat: initialize post page)
	t.Chdir("../..")
	db, err := database.Connect(filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO posts (id, title, content) VALUES (1, 'A reading note <script>alert(1)</script>', 'Example content <script>alert(2)</script>'), (2, 'Another post', 'Other content')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO comments (post_id, content) VALUES (1, 'A reader says <script>hello</script>'), (2, 'Unrelated comment')`); err != nil {
		t.Fatal(err)
	}
	router := Router(handler.NewHandler(service.NewService(repository.NewRepository(db))))

	cases := []struct {
		path     string
		status   int
		contains string
	}{
		{"/", http.StatusOK, "/posts?category=1"},
		{"/posts", http.StatusOK, "A reading note &lt;script&gt;alert(1)&lt;/script&gt;"},
		{"/posts?category=1", http.StatusOK, `class="selected-category">Book`},
		{"/posts?category=999", http.StatusNotFound, "Page not found"},
		{"/posts?category=invalid", http.StatusBadRequest, "Invalid category"},
		{"/posts?category=", http.StatusBadRequest, "Invalid category"},
		{"/posts?id=1", http.StatusOK, "Example content &lt;script&gt;alert(2)&lt;/script&gt;"},
		{"/posts?id=2", http.StatusOK, "Unrelated comment"},
		{"/posts?id=999", http.StatusNotFound, "Page not found"},
		{"/posts?id=-1", http.StatusBadRequest, "Invalid post"},
		{"/posts?id=0", http.StatusBadRequest, "Invalid post"},
		{"/posts?id=invalid", http.StatusBadRequest, "Invalid post"},
		{"/posts?id=", http.StatusBadRequest, "Invalid post"},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest("GET", tc.path, nil))
			if response.Code != tc.status {
				t.Errorf("status = %d, want %d", response.Code, tc.status)
			}
			if !strings.Contains(response.Body.String(), tc.contains) {
				t.Errorf("response missing %q", tc.contains)
			}
			if tc.path == "/posts" && !strings.Contains(response.Body.String(), `href="/posts?id=1"`) {
				t.Error("posts list should link to the post detail")
			}
			if tc.path == "/posts?id=1" {
				if !strings.Contains(response.Body.String(), "A reader says &lt;script&gt;hello&lt;/script&gt;") {
					t.Error("post detail should render its comments with HTML escaped")
				}
				if strings.Contains(response.Body.String(), "Unrelated comment") {
					t.Error("post detail should not include another post's comments")
				}
			}
			if tc.path == "/" && strings.Contains(response.Body.String(), "A reading note") {
				t.Error("home should not include the posts list")
			}
		})
	}
}
