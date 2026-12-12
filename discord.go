package social

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/auth/social"
	"go.laravel.com/httpclient"
)

// Discord returns the Discord provider. It reads DISCORD_CLIENT_ID and
// DISCORD_CLIENT_SECRET.
func Discord(app *laravel.Registrar) social.OAuth2 {
	env := app.Env()

	return social.OAuth2{
		AuthorizeURL: "https://discord.com/oauth2/authorize",
		TokenURL:     "https://discord.com/api/oauth2/token",
		Scopes:       []string{"identify", "email"},
		ClientID:     env.String("DISCORD_CLIENT_ID", ""),
		ClientSecret: env.String("DISCORD_CLIENT_SECRET", ""),
		User:         discordUser,
	}
}

type discordProfile struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"global_name"`
	Avatar   string `json:"avatar"`
	Email    string `json:"email"`
	Verified bool   `json:"verified"`
}

func discordUser(ctx context.Context, token social.Token) (*social.Profile, error) {
	res, err := httpclient.Token(token.Access).
		EnsureSuccessful().
		Get(ctx, "https://discord.com/api/users/@me")
	if err != nil {
		return nil, err
	}

	user, err := res.JSON[discordProfile]()
	if err != nil {
		return nil, err
	}

	return user.profile(), nil
}

// profile maps Discord's /users/@me response onto a profile.
func (u discordProfile) profile() *social.Profile {
	avatar := ""
	if u.Avatar != "" {
		avatar = fmt.Sprintf("https://cdn.discordapp.com/avatars/%s/%s.png", u.ID, u.Avatar)
	}

	return &social.Profile{
		ID:            u.ID,
		Name:          u.Name,
		Nickname:      u.Username,
		Email:         u.Email,
		EmailVerified: u.Verified,
		Avatar:        avatar,
	}
}
