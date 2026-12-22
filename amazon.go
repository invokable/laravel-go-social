package social

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth/social"
	"go.laravel.com/httpclient"
)

// Amazon returns the Login with Amazon provider. It reads AMAZON_CLIENT_ID
// and AMAZON_CLIENT_SECRET.
func Amazon(app *laravel.Registrar) social.OAuth2 {
	env := app.Env()

	return social.OAuth2{
		AuthorizeURL: "https://www.amazon.com/ap/oa",
		TokenURL:     "https://api.amazon.com/auth/o2/token",
		Scopes:       []string{"profile"},
		ClientID:     env.String("AMAZON_CLIENT_ID", ""),
		ClientSecret: env.String("AMAZON_CLIENT_SECRET", ""),
		User:         amazonUser,
	}
}

func amazonUser(ctx context.Context, token social.Token) (*social.Profile, error) {
	res, err := httpclient.Token(token.Access).
		EnsureSuccessful().
		Get(ctx, "https://api.amazon.com/user/profile")
	if err != nil {
		return nil, err
	}

	user, err := res.JSON[map[string]any]()
	if err != nil {
		return nil, err
	}

	return amazonProfile(user), nil
}

// amazonProfile maps Amazon's customer profile response onto a profile.
func amazonProfile(user map[string]any) *social.Profile {
	id, _ := user["user_id"].(string)
	name, _ := user["name"].(string)
	email, _ := user["email"].(string)

	return &social.Profile{
		ID:    id,
		Name:  name,
		Email: email,
		Raw:   user,
	}
}
