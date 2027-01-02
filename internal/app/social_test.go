package app

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"github.com/fastygo/adminity/internal/testutil"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	laravel "go.laravel.com"
)

type socialTestClient struct {
	t       *testing.T
	h       http.Handler
	cookies map[string]*http.Cookie
	csrf    string
}

func (c *socialTestClient) do(method, path, body string) (*httptest.ResponseRecorder, map[string]any) {
	c.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = "127.0.0.1:12345"
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, ck := range c.cookies {
		req.AddCookie(ck)
	}
	if c.csrf != "" {
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	w := httptest.NewRecorder()
	testutil.Serve(c.h, w, req)
	for _, ck := range w.Result().Cookies() {
		if ck.MaxAge < 0 || ck.Value == "" {
			delete(c.cookies, ck.Name)
		} else {
			c.cookies[ck.Name] = ck
		}
	}
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

func (c *socialTestClient) redirect(w *httptest.ResponseRecorder, want string) string {
	c.t.Helper()
	loc := w.Header().Get("Location")
	u, _ := url.Parse(loc)
	match := loc == want
	if u != nil && u.Host == "" && strings.HasPrefix(want, "/admin") {
		match = u.RequestURI() == want
	}
	if w.Code != http.StatusFound || (want != "" && !match) {
		c.t.Fatalf("want redirect %q, got %d %q %s", want, w.Code, loc, w.Body)
	}
	return loc
}

func writeSocialConfig(t *testing.T, path, idp string, builtin bool) {
	t.Helper()
	providers := []map[string]any{{
		"name": "authfly", "kind": "oidc",
		"clientIdEnv": "FASTYGO_AUTH_SOCIAL_ADMINITY_TEST_OAUTH_ID", "clientSecretEnv": "FASTYGO_AUTH_SOCIAL_ADMINITY_TEST_OAUTH_SECRET",
		"authorizeUrl": idp + "/authorize", "tokenUrl": idp + "/token", "userinfoUrl": idp + "/userinfo",
	}}
	if builtin {
		providers = append(providers, map[string]any{
			"name": "google", "kind": "builtin",
			"clientIdEnv": "FASTYGO_AUTH_SOCIAL_ADMINITY_TEST_OAUTH_ID", "clientSecretEnv": "FASTYGO_AUTH_SOCIAL_ADMINITY_TEST_OAUTH_SECRET",
		})
	}
	data, _ := json.Marshal(map[string]any{"version": 1, "social": map[string]any{"providers": providers}})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSocialAuthConfiguration(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(t.TempDir())
	t.Setenv("ADMINITY_AUTH_CONFIG", "")
	s, err := loadSocialAuth(dir)
	if err != nil || s.Enabled() {
		t.Fatalf("no config: %v %v", s, err)
	}
	writeSocialConfig(t, filepath.Join(dir, "auth.config.json"), "http://127.0.0.1:1", false)
	t.Setenv("ADMINITY_ENV", "production")
	if s, err = loadSocialAuth(dir); err == nil {
		t.Fatal("production accepted a loopback HTTP provider")
	}
	t.Setenv("ADMINITY_ENV", "dev")
	s, err = loadSocialAuth(dir)
	if err != nil || !s.Enabled() {
		t.Fatalf("data directory config: %v %v", s, err)
	}
	if err := os.WriteFile("auth.config.json", []byte("{\"version\":1,\"social\":{\"providers\":[]}}"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err = loadSocialAuth(dir)
	if err != nil || s.Enabled() {
		t.Fatalf("working directory config: %v %v", s, err)
	}
	t.Setenv("ADMINITY_AUTH_CONFIG", filepath.Join(dir, "missing.json"))
	if _, err := loadSocialAuth(dir); err == nil {
		t.Fatal("missing explicit config accepted")
	}
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ADMINITY_AUTH_CONFIG", bad)
	if _, err := loadSocialAuth(dir); err == nil {
		t.Fatal("invalid config accepted")
	}
}

func TestSocialSignInIntegration(t *testing.T) {
	for _, mainApp := range []bool{false, true} {
		name := "runtime"
		if mainApp {
			name = "main"
		}
		t.Run(name, func(t *testing.T) {
			dir := devEnv(t)
			t.Chdir(t.TempDir())
			t.Setenv("ADMINITY_AUTH_DSN", "")
			t.Setenv("ADMINITY_AUTH_CONFIG", "")
			t.Setenv("FASTYGO_AUTH_SOCIAL_ADMINITY_TEST_OAUTH_ID", "adminity-client")
			t.Setenv("FASTYGO_AUTH_SOCIAL_ADMINITY_TEST_OAUTH_SECRET", "adminity-secret")

			var mu sync.Mutex
			challenge := ""
			idp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/token":
					_ = r.ParseForm()
					sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
					if r.PostForm.Get("client_id") != "adminity-client" || r.PostForm.Get("client_secret") != "adminity-secret" ||
						r.PostForm.Get("code") != "valid" || base64.RawURLEncoding.EncodeToString(sum[:]) != challenge {
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "token", "token_type": "Bearer", "expires_in": 3600})
				case "/userinfo":
					if r.Header.Get("Authorization") != "Bearer token" {
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"sub": "adminity-social-1", "name": "Fake User", "email": "social@example.com", "email_verified": true})
				default:
					http.NotFound(w, r)
				}
			}))
			defer idp.Close()
			writeSocialConfig(t, filepath.Join(dir, "auth.config.json"), idp.URL, true)

			var h http.Handler
			if mainApp {
				a, err := laravel.New(Options(nil))
				if err != nil {
					t.Fatal(err)
				}
				defer a.Close()
				h = a
			} else {
				rt, err := Open(context.Background(), nil)
				if err != nil {
					t.Fatal(err)
				}
				defer rt.Close()
				h = appHandler(rt)
			}
			c := &socialTestClient{t: t, h: h, cookies: map[string]*http.Cookie{}}
			callback := func(location string) *httptest.ResponseRecorder {
				t.Helper()
				u, err := url.Parse(location)
				if err != nil || u.Path != "/authorize" {
					t.Fatalf("authorization URL %q: %v", location, err)
				}
				q := u.Query()
				mu.Lock()
				challenge = q.Get("code_challenge")
				mu.Unlock()
				cb, err := url.Parse(q.Get("redirect_uri"))
				if err != nil {
					t.Fatal(err)
				}
				w, _ := c.do("GET", cb.Path+"?"+url.Values{"code": {"valid"}, "state": {q.Get("state")}}.Encode(), "")
				return w
			}

			w, out := c.do("GET", "/admin/api/auth/options", "")
			if list, _ := out["social"].([]any); w.Code != 200 || len(list) != 2 {
				t.Fatalf("options: %d %s", w.Code, w.Body)
			}
			w, _ = c.do("GET", "/admin/api/auth/social/authfly/redirect", "")
			c.redirect(callback(c.redirect(w, "")), "/admin/login?socialError=social_registration_disabled")
			w, _ = c.do("GET", "/admin/api/auth/social/google/redirect", "")
			google, _ := url.Parse(c.redirect(w, ""))
			if google.Host != "accounts.google.com" || google.Query().Get("client_id") != "adminity-client" {
				t.Fatalf("google redirect: %s", google)
			}

			w, out = c.do("POST", "/admin/api/auth/login", "{\"username\":\"admin\",\"password\":\"admin@123\"}")
			if w.Code != 200 {
				t.Fatalf("login: %d %s", w.Code, w.Body)
			}
			_, out = c.do("GET", "/admin/api/auth/me", "")
			c.csrf, _ = out["csrf"].(string)
			w, _ = c.do("POST", "/admin/api/profile/social/authfly/connect", "")
			if w.Code != 403 {
				t.Fatalf("connect before confirmation: %d %s", w.Code, w.Body)
			}
			w, _ = c.do("POST", "/admin/api/auth/confirm", "{\"password\":\"admin@123\"}")
			if w.Code != 200 {
				t.Fatalf("confirm: %d %s", w.Code, w.Body)
			}
			w, out = c.do("POST", "/admin/api/profile/social/authfly/connect", "")
			if w.Code != 200 {
				t.Fatalf("connect: %d %s", w.Code, w.Body)
			}
			location, _ := out["url"].(string)
			c.redirect(callback(location), "/admin/profile?socialLinked=1")
			_, out = c.do("GET", "/admin/api/profile/social", "")
			if out["linked"] != "authfly" {
				t.Fatalf("linked: %v", out)
			}
			c.do("POST", "/admin/api/auth/logout", "")

			w, _ = c.do("GET", "/admin/api/auth/social/authfly/redirect", "")
			c.redirect(callback(c.redirect(w, "")), "/admin/")
			w, out = c.do("GET", "/admin/api/auth/me", "")
			if w.Code != 200 {
				t.Fatalf("social session: %d %s", w.Code, w.Body)
			}
			c.csrf, _ = out["csrf"].(string)
			w, _ = c.do("POST", "/admin/api/auth/confirm", "{\"password\":\"admin@123\"}")
			if w.Code != 200 {
				t.Fatalf("confirm unlink: %d %s", w.Code, w.Body)
			}
			w, _ = c.do("POST", "/admin/api/profile/social/disconnect", "")
			if w.Code != 200 {
				t.Fatalf("disconnect: %d %s", w.Code, w.Body)
			}
			c.do("POST", "/admin/api/auth/logout", "")
			w, _ = c.do("GET", "/admin/api/auth/social/authfly/redirect", "")
			c.redirect(callback(c.redirect(w, "")), "/admin/login?socialError=social_registration_disabled")
		})
	}
}

func TestSocialSignInDisabledByDefault(t *testing.T) {
	devEnv(t)
	t.Chdir(t.TempDir())
	t.Setenv("ADMINITY_AUTH_CONFIG", "")
	rt, err := Open(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	c := &socialTestClient{t: t, h: appHandler(rt), cookies: map[string]*http.Cookie{}}
	w, out := c.do("GET", "/admin/api/auth/options", "")
	if list, ok := out["social"].([]any); w.Code != 200 || !ok || len(list) != 0 {
		t.Fatalf("options: %d %s", w.Code, w.Body)
	}
}
