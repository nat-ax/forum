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
	previousKeyFile := authConfig.JWT_KeyFile
	authConfig.JWT_KeyFile = filepath.Join(t.TempDir(), "jwt_ed25519.pem")
	t.Cleanup(func() { authConfig.JWT_KeyFile = previousKeyFile })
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

	previousKeyFile := authConfig.JWT_KeyFile
	authConfig.JWT_KeyFile = filepath.Join(t.TempDir(), "jwt_ed25519.pem")
	t.Cleanup(func() { authConfig.JWT_KeyFile = previousKeyFile })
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

	userProfileLink := fmt.Sprintf(`href="/user/%d"`, int(*fresh_cookies.UserID))

	cases := []struct {
		path     string
		status   int
		contains string
	}{
		{"/", http.StatusOK, "/posts?category=1"},
		{"/posts", http.StatusOK, "A reading note &lt;script&gt;alert(1)&lt;/script&gt;"},
		{"/posts/new", http.StatusSeeOther, ""},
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
			if tc.contains != "" && !strings.Contains(response.Body.String(), tc.contains) {
				t.Errorf("response missing %q", tc.contains)
			}
			if tc.path == "/posts/new" && response.Header().Get("Location") != "/login" {
				t.Errorf("unauthenticated /posts/new redirect = %q, want /login", response.Header().Get("Location"))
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

	attachAuthCookies := func(req *http.Request) {
		if fresh_cookies.AccessToken != nil {
			req.AddCookie(fresh_cookies.AccessToken)
		}
		if fresh_cookies.RefreshToken != nil {
			req.AddCookie(fresh_cookies.RefreshToken)
		}
	}

	t.Run("profile navigation on post pages", func(t *testing.T) {
		for _, path := range []string{"/posts", "/posts?id=1", "/posts/new"} {
			request := httptest.NewRequest(http.MethodGet, path, nil)
			attachAuthCookies(request)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), userProfileLink) {
				t.Errorf("GET %s should preserve profile navigation: status %d", path, response.Code)
			}
			if path == "/posts/new" && !strings.Contains(response.Body.String(), `action="/posts/new" method="POST"`) {
				t.Error("GET /posts/new should render form when authenticated")
			}
		}
	})

	t.Run("create post and preserve navigation", func(t *testing.T) {
		// Unauthenticated submission should be rejected with 401
		unauthReq := httptest.NewRequest(http.MethodPost, "/posts/new", strings.NewReader("title=Unauth&content=Should+fail&categories=1"))
		unauthReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		unauthRes := httptest.NewRecorder()
		router.ServeHTTP(unauthRes, unauthReq)
		if unauthRes.Code != http.StatusUnauthorized {
			t.Errorf("unauthenticated POST /posts/new status = %d, want %d", unauthRes.Code, http.StatusUnauthorized)
		}

		for _, tc := range []struct {
			body   string
			status int
		}{
			{"title=&content=Keep+my+draft", http.StatusBadRequest},
			{"title=Merged+post&content=Created+after+merging+main&categories=1", http.StatusSeeOther},
		} {
			request := httptest.NewRequest(http.MethodPost, "/posts/new", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			attachAuthCookies(request)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Fatalf("POST /posts/new status = %d, want %d", response.Code, tc.status)
			}
			if tc.status == http.StatusBadRequest {
				if !strings.Contains(response.Body.String(), userProfileLink) || !strings.Contains(response.Body.String(), "Keep my draft") {
					t.Error("invalid submission should preserve the draft and profile navigation")
				}
				continue
			}
			location := response.Header().Get("Location")
			if !strings.HasPrefix(location, "/posts?id=") {
				t.Fatalf("unexpected redirect: %q", location)
			}
			detailRequest := httptest.NewRequest(http.MethodGet, location, nil)
			attachAuthCookies(detailRequest)
			detail := httptest.NewRecorder()
			router.ServeHTTP(detail, detailRequest)
			if detail.Code != http.StatusOK || !strings.Contains(detail.Body.String(), "Created after merging main") || !strings.Contains(detail.Body.String(), userProfileLink) {
				t.Error("new post detail should render the saved content and profile navigation")
			}
		}
	})

	t.Run("voting authentication and active vote state", func(t *testing.T) {
		// Unauthenticated vote should fail with 401
		unauthReq := httptest.NewRequest(http.MethodPost, "/posts/1/vote", strings.NewReader("vote=1"))
		unauthReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		unauthRes := httptest.NewRecorder()
		router.ServeHTTP(unauthRes, unauthReq)
		if unauthRes.Code != http.StatusUnauthorized {
			t.Errorf("unauthenticated vote status = %d, want %d", unauthRes.Code, http.StatusUnauthorized)
		}

		// Authenticated vote should succeed and redirect
		authReq := httptest.NewRequest(http.MethodPost, "/posts/1/vote", strings.NewReader("vote=1"))
		authReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		attachAuthCookies(authReq)
		authRes := httptest.NewRecorder()
		router.ServeHTTP(authRes, authReq)
		if authRes.Code != http.StatusSeeOther {
			t.Fatalf("authenticated vote status = %d, want %d", authRes.Code, http.StatusSeeOther)
		}
		if authRes.Header().Get("Location") != "/posts?id=1" {
			t.Errorf("vote redirect location = %q, want %q", authRes.Header().Get("Location"), "/posts?id=1")
		}

		// Post page should show user logged in and active upvote
		detailReq := httptest.NewRequest(http.MethodGet, "/posts?id=1", nil)
		attachAuthCookies(detailReq)
		detailRes := httptest.NewRecorder()
		router.ServeHTTP(detailRes, detailReq)
		if detailRes.Code != http.StatusOK {
			t.Fatalf("GET /posts?id=1 status = %d, want %d", detailRes.Code, http.StatusOK)
		}
		if !strings.Contains(detailRes.Body.String(), userProfileLink) {
			t.Error("post detail should show user profile link")
		}
		if !strings.Contains(detailRes.Body.String(), `value="1" aria-pressed="true"`) {
			t.Error("post detail should show active upvote for the user")
		}
		if !strings.Contains(detailRes.Body.String(), `Like <span class="reaction-count">1</span>`) {
			t.Error("post detail should show 1 like")
		}

		// Posts list should also reflect updated like count for the post
		listReq := httptest.NewRequest(http.MethodGet, "/posts", nil)
		attachAuthCookies(listReq)
		listRes := httptest.NewRecorder()
		router.ServeHTTP(listRes, listReq)
		if listRes.Code != http.StatusOK {
			t.Fatalf("GET /posts status = %d, want %d", listRes.Code, http.StatusOK)
		}
		if !strings.Contains(listRes.Body.String(), `1 likes · 0 dislikes`) {
			t.Error("posts feed should show 1 likes for post 1")
		}
	})
}
