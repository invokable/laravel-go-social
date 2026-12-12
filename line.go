package social

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth/social"
	"go.laravel.com/httpclient"
)

// Line returns the LINE provider, through LINE Login. It reads
// LINE_CLIENT_ID and LINE_CLIENT_SECRET (the channel ID and secret).
//
// The profile comes from the LINE profile API, which has no email
// address: LINE only issues email in the ID token, which Laravel does
// not pass to custom providers. Profiles therefore have an empty Email.
func Line(app *laravel.Registrar) social.OAuth2 {
	env := app.Env()

	return social.OAuth2{
		AuthorizeURL: "https://access.line.me/oauth2/v2.1/authorize",
		TokenURL:     "https://api.line.me/oauth2/v2.1/token",
		Scopes:       []string{"profile", "openid"},
		ClientID:     env.String("LINE_CLIENT_ID", ""),
		ClientSecret: env.String("LINE_CLIENT_SECRET", ""),
		User:         lineUser,
	}
}

type lineProfile struct {
	UserID      string `json:"userId"`
	DisplayName string `json:"displayName"`
	PictureURL  string `json:"pictureUrl"`
}

func lineUser(ctx context.Context, token social.Token) (*social.Profile, error) {
	res, err := httpclient.Token(token.Access).
		EnsureSuccessful().
		Get(ctx, "https://api.line.me/v2/profile")
	if err != nil {
		return nil, err
	}

	user, err := res.JSON[lineProfile]()
	if err != nil {
		return nil, err
	}

	return user.profile(), nil
}

// profile maps LINE's profile API response onto a profile.
func (u lineProfile) profile() *social.Profile {
	return &social.Profile{
		ID:     u.UserID,
		Name:   u.DisplayName,
		Avatar: u.PictureURL,
	}
}
