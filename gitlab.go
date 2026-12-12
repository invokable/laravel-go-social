package social

import (
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth/social"
)

// GitLab returns the GitLab provider, through OpenID Connect. It reads
// GITLAB_CLIENT_ID and GITLAB_CLIENT_SECRET, and GITLAB_URL points it at
// a self-hosted instance instead of gitlab.com.
func GitLab(app *laravel.Registrar) social.OAuth2 {
	env := app.Env()
	base := strings.TrimRight(env.String("GITLAB_URL", "https://gitlab.com"), "/")

	return social.OAuth2{
		AuthorizeURL: base + "/oauth/authorize",
		TokenURL:     base + "/oauth/token",
		Scopes:       []string{"openid", "profile", "email"},
		ClientID:     env.String("GITLAB_CLIENT_ID", ""),
		ClientSecret: env.String("GITLAB_CLIENT_SECRET", ""),
		User:         social.UserInfo(base + "/oauth/userinfo"),
	}
}
