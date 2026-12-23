# laravel-go-social

Additional social login providers for [Laravel for Go](https://laravel.com/go),
in one module. Laravel ships Google, GitHub, and Microsoft; this package
adds the rest, so applications don't each write their own providers.

| Provider | Name | Credentials | Notes |
| --- | --- | --- | --- |
| GitLab | `gitlab` | `GITLAB_CLIENT_ID` / `GITLAB_CLIENT_SECRET` | gitlab.com and self-hosted (`GITLAB_URL`) |
| Discord | `discord` | `DISCORD_CLIENT_ID` / `DISCORD_CLIENT_SECRET` | |
| LINE | `line` | `LINE_CLIENT_ID` / `LINE_CLIENT_SECRET` | No email (LINE only issues it in the ID token) |
| Amazon | `amazon` | `AMAZON_CLIENT_ID` / `AMAZON_CLIENT_SECRET` | `profile` includes email, which is treated as unverified |

Try the live demo at [laravel-go-social.invokable.net](https://laravel-go-social.invokable.net/) — GitLab, Discord, LINE, and Amazon logins are all verified working (Amazon verified on 2026-12-23; its button is currently disabled in the demo because an unused Amazon Developer account can be deleted).

## Installation

```shell
go get github.com/invokable/laravel-go-social
```

List the package in `bootstrap/app.go`:

```go
package bootstrap

import (
	social "github.com/invokable/laravel-go-social"

	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{social.New()},

		// ...
	}
}
```

To register only some providers, turn fields off:

```go
providers := social.New()
providers.Discord = false
```

## Usage

Set the provider's credentials in `.env`, register
`https://example.com/auth/{provider}/callback` as the callback URL in the
provider's developer console, and link to `/auth/{provider}/redirect`.
Everything else — routes, finding or creating the user, account linking,
testing with `FakeSocial` — works exactly as the
[social login guide](https://github.com/laravel/go-framework/blob/0.x/docs/social-login.md)
describes, because these are ordinary providers registered under their names.

An application can override any provider here by registering its own
under the same name in `Options.SocialProviders` or its `Register`
function, which take priority over package providers.

### Amazon

Create a security profile with a privacy notice URL in the
[Login with Amazon console](https://developer.amazon.com/loginwithamazon/console/site/lwa/overview.html).
Under **Manage → Web Settings → Edit**, add your application's HTTPS callback
URL (for example, `https://example.com/auth/amazon/callback`) to **Allowed Return
URLs**, then save. Copy the client ID and secret into `.env`:

```ini
AMAZON_CLIENT_ID=
AMAZON_CLIENT_SECRET=
```

Link to `/auth/amazon/redirect`. The default `profile` scope provides the
user ID, name, and email. Amazon does not document email verification in its
[customer profile](https://developer.amazon.com/docs/login-with-amazon/customer-profile.html),
so the email is treated as unverified and `VerifiedEmail()` returns an empty
string. Verify it separately before linking accounts or using it in flows that
require a verified email.

## License

MIT
