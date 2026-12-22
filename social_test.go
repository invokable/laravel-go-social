package social

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/httpclient"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type amazonTransport func(*http.Request) (*http.Response, error)

func (f amazonTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestAmazonProvider(t *testing.T) {
	var provider social.OAuth2
	status, body := http.StatusOK, `{"user_id":"id","name":"Jane","email":"jane@example.com"}`
	app, err := laravel.New(laravel.Options{
		Config: config.Default(),
		Env: config.NewEnv(map[string]string{
			"AMAZON_CLIENT_ID":     "example-client",
			"AMAZON_CLIENT_SECRET": "example-secret",
		}),
		Register: func(app *laravel.Registrar) error {
			provider = Amazon(app)
			return nil
		},
		HTTP: func(client *httpclient.Client) *httpclient.Client {
			return client.Transport(amazonTransport(func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.String() != "https://api.amazon.com/user/profile" || req.Header.Get("Authorization") != "Bearer "+"test-access" {
					t.Errorf("unexpected request: %s %s", req.Method, req.URL)
				}
				return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			}))
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	if provider.AuthorizeURL != "https://www.amazon.com/ap/oa" || provider.TokenURL != "https://api.amazon.com/auth/o2/token" || !slices.Equal(provider.Scopes, []string{"profile"}) {
		t.Errorf("unexpected provider: %+v", provider)
	}
	if provider.ClientID != "example-client" || provider.ClientSecret != "example-secret" {
		t.Error("provider did not read Amazon credentials")
	}

	profile, err := provider.User(app.Context(t.Context()), social.Token{Access: "test-access"})
	if err != nil {
		t.Fatal(err)
	}
	if profile.ID != "id" || profile.Name != "Jane" || profile.Email != "jane@example.com" || profile.EmailVerified {
		t.Errorf("unexpected profile: %+v", profile)
	}
	for _, response := range []struct {
		status int
		body   string
	}{{http.StatusUnauthorized, ""}, {http.StatusOK, "{"}} {
		status, body = response.status, response.body
		if _, err := provider.User(app.Context(t.Context()), social.Token{Access: "test-access"}); err == nil {
			t.Errorf("expected an error for status %d and body %q", status, body)
		}
	}
}

func TestAmazonRegistration(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		t.Run(map[bool]string{true: "enabled", false: "disabled"}[enabled], func(t *testing.T) {
			providers := New()
			if !providers.Amazon {
				t.Fatal("Amazon should be enabled by default")
			}
			providers.Amazon = enabled
			cfg := config.Default()
			cfg.App.Key = crypt.GenerateKey(cfg.App.Cipher)
			cfg.Session.Driver = "memory"
			app, err := laravel.New(laravel.Options{
				Config:   cfg,
				Env:      config.NewEnv(map[string]string{"AMAZON_CLIENT_ID": "example-client", "AMAZON_CLIENT_SECRET": "example-secret"}),
				Packages: []laravel.Package{providers},
				Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
					route.Get("/auth/amazon", func(r *web.Request) *web.Response {
						return social.Redirect(r, "amazon")
					})
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			defer app.Close()
			res := httptest.NewRecorder()
			app.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "http://localhost/auth/amazon", nil))
			if !enabled {
				if res.Code != http.StatusNotFound {
					t.Errorf("status = %d, want 404", res.Code)
				}
				return
			}
			if res.Code != http.StatusFound {
				t.Fatalf("status = %d, want 302: %s", res.Code, res.Body)
			}
			location, err := url.Parse(res.Header().Get("Location"))
			if err != nil {
				t.Fatal(err)
			}
			if location.Scheme != "https" || location.Host != "www.amazon.com" || location.Path != "/ap/oa" || location.Query().Get("scope") != "profile" || location.Query().Get("client_id") != "example-client" {
				t.Errorf("unexpected redirect: %s", location)
			}
		})
	}
}

func TestAmazonProfile(t *testing.T) {
	var user map[string]any
	err := json.Unmarshal([]byte(`{"user_id":"amzn1.account.example","name":"Jane Doe","email":"jane@example.com","postal_code":"98101"}`), &user)
	if err != nil {
		t.Fatal(err)
	}

	profile := amazonProfile(user)
	if profile.ID != "amzn1.account.example" || profile.Name != "Jane Doe" || profile.Email != "jane@example.com" {
		t.Errorf("unexpected profile: %+v", profile)
	}
	if profile.EmailVerified || profile.VerifiedEmail() != "" {
		t.Errorf("Amazon email must not be treated as verified: %+v", profile)
	}
	if profile.Nickname != "" || profile.Avatar != "" || profile.Raw["postal_code"] != "98101" {
		t.Errorf("unexpected profile: %+v", profile)
	}
}

func TestAmazonProfileOptionalFields(t *testing.T) {
	profile := amazonProfile(map[string]any{"user_id": "amzn1.account.example"})
	if profile.ID != "amzn1.account.example" || profile.Name != "" || profile.Email != "" || profile.EmailVerified {
		t.Errorf("unexpected profile: %+v", profile)
	}
}

func TestDiscordProfile(t *testing.T) {
	profile := discordProfile{
		ID:       "80351110224678912",
		Username: "nelly",
		Name:     "Nelly",
		Avatar:   "8342729096ea3675442027381ff50dfe",
		Email:    "nelly@example.com",
		Verified: true,
	}.profile()

	if profile.ID != "80351110224678912" || profile.Name != "Nelly" || profile.Nickname != "nelly" {
		t.Errorf("unexpected profile: %+v", profile)
	}
	want := "https://cdn.discordapp.com/avatars/80351110224678912/8342729096ea3675442027381ff50dfe.png"
	if profile.Avatar != want {
		t.Errorf("Avatar = %q, want %q", profile.Avatar, want)
	}
	if profile.Email != "nelly@example.com" || !profile.EmailVerified {
		t.Errorf("unexpected email: %q verified=%v", profile.Email, profile.EmailVerified)
	}
}

func TestDiscordProfileWithoutAvatar(t *testing.T) {
	profile := discordProfile{ID: "1", Username: "nelly"}.profile()

	if profile.Avatar != "" {
		t.Errorf("Avatar = %q, want empty", profile.Avatar)
	}
}

func TestLineProfile(t *testing.T) {
	profile := lineProfile{
		UserID:      "U1234567890abcdef1234567890abcdef",
		DisplayName: "Brown",
		PictureURL:  "https://profile.line-scdn.net/abcdefghijklmn",
	}.profile()

	if profile.ID != "U1234567890abcdef1234567890abcdef" || profile.Name != "Brown" {
		t.Errorf("unexpected profile: %+v", profile)
	}
	if profile.Avatar != "https://profile.line-scdn.net/abcdefghijklmn" {
		t.Errorf("Avatar = %q", profile.Avatar)
	}
	if profile.Email != "" {
		t.Errorf("Email = %q, want empty", profile.Email)
	}
}
