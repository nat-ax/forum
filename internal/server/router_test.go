package server

import (
	"context"
	"fmt"
	"forum/internal/database"
	"forum/internal/handler"
	"forum/internal/repository"
	"forum/internal/service"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	authPackage "github.com/markusnieminen1/goauth"
	"github.com/markusnieminen1/goauth/domain/sharedmodels"
	authConfig "github.com/markusnieminen1/goauth/setup"
)

func TestPostsValidatesCategoryBeforeDatabaseAccess(t *testing.T) {
	t.Chdir("../..")
	db, err := database.Connect(filepath.Join(t.TempDir(), "forum.db"))
	if err != nil {
		t.Fatal(err)
	}

	authConfig.ProtectedRouteRequestPerInterval = 10_000
	authApp, err := authPackage.NewAuthApp(authPackage.Config{DB: db})

	if err != nil {
		t.Fatal(err)
	}

	// A closed database makes any query fail, so invalid input must be rejected first.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	svc := service.NewService(repository.NewRepository(db), authApp.AccountService)

	h, err := handler.NewHandler(svc, authApp)

	if err != nil {
		t.Fatal(err)
	}
	router := Router(h, authApp)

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

	authApp, err := authPackage.NewAuthApp(authPackage.Config{DB: db})

	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Context(context.Background())

	userEmail := "testaus@testi.fi"
	UserPWD := "Testaus_!2"
	Username := "testaus"

	_, err = authApp.AccountService.Register(ctx, sharedmodels.RegisterInput{Email: userEmail, Password: UserPWD, Username: Username})

	if err != nil && !strings.Contains(err.Error(), "Unique") {
		t.Fatal(err)
	}

	fresh_cookies, err := authApp.AuthenticationService.Login(ctx, sharedmodels.LoginInput{Email: userEmail, Password: UserPWD})

	if err != nil {
		t.Fatal(err)
	}

	authConfig.ProtectedRouteRequestPerInterval = 10_000
	svc := service.NewService(repository.NewRepository(db), authApp.AccountService)

	h, err := handler.NewHandler(svc, authApp)

	if err != nil {
		t.Fatal(err)
	}
	router := Router(h, authApp)

	compare_string := fmt.Sprintf(`href="/user/%d"`, int(*fresh_cookies.UserID))

	cases := []struct {
		path     string
		status   int
		contains string
	}{
		{"/", http.StatusOK, "/posts?category=1"},
		{"/posts", http.StatusOK, "A reading note &lt;script&gt;alert(1)&lt;/script&gt;"},
		{"/posts/new", http.StatusOK, `action="/posts/new" method="POST"`},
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

	t.Run("profile navigation on post pages", func(t *testing.T) {
		for _, path := range []string{"/posts", "/posts?id=1", "/posts/new"} {

			request := httptest.NewRequest(http.MethodGet, path, nil)
			request.AddCookie(fresh_cookies.RefreshToken)
			request.AddCookie(fresh_cookies.AccessToken)

			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), compare_string) {
				t.Errorf("GET %s should preserve profile navigation: status %d", path, response.Code)
			}
		}
	})

	t.Run("create post and preserve navigation", func(t *testing.T) {
		for _, tc := range []struct {
			body   string
			status int
		}{
			{"title=&content=Keep+my+draft", http.StatusBadRequest},
			{"title=Merged+post&content=Created+after+merging+main&categories=1", http.StatusSeeOther},
		} {
			request := httptest.NewRequest(http.MethodPost, "/posts/new", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

			request.AddCookie(fresh_cookies.RefreshToken)
			request.AddCookie(fresh_cookies.AccessToken)

			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Fatalf("POST /posts/new status = %d, want %d", response.Code, tc.status)
			}
			if tc.status == http.StatusBadRequest {
				if !strings.Contains(response.Body.String(), compare_string) || !strings.Contains(response.Body.String(), "Keep my draft") {
					t.Error("invalid submission should preserve the draft and profile navigation")
				}
				continue
			}
			location := response.Header().Get("Location")
			if !strings.HasPrefix(location, "/posts?id=") {
				t.Fatalf("unexpected redirect: %q", location)
			}
			detailRequest := httptest.NewRequest(http.MethodGet, location, nil)

			detailRequest.AddCookie(fresh_cookies.RefreshToken)
			detailRequest.AddCookie(fresh_cookies.AccessToken)

			detail := httptest.NewRecorder()
			router.ServeHTTP(detail, detailRequest)
			if detail.Code != http.StatusOK || !strings.Contains(detail.Body.String(), "Created after merging main") || !strings.Contains(detail.Body.String(), compare_string) {
				t.Error("new post detail should render the saved content and profile navigation")
			}
		}
	})
}
