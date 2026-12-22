// Package social adds social login providers to a Laravel for Go
// application. Laravel ships Google, GitHub, and Microsoft; this package
// adds GitLab, Discord, LINE, and Amazon in one module.
//
// Install it in bootstrap/app.go:
//
//	laravel.Options{
//		Packages: []laravel.Package{social.New()},
//		// ...
//	}
//
// Then set each provider's credentials in .env, such as
// GITLAB_CLIENT_ID and GITLAB_CLIENT_SECRET, register
// https://example.com/auth/{provider}/callback as the callback URL in
// the provider's developer console, and link to /auth/{provider}/redirect
// as the social login guide describes.
//
// To register only some providers, set the fields of the value New
// returns, or call the GitLab, Discord, Line, and Amazon functions from the
// application's own Register function. A provider the application
// registers under the same name replaces this package's.
package social

import (
	laravel "go.laravel.com"
)

// Providers registers this package's social login providers. Install it
// with laravel.Options.Packages.
type Providers struct {
	// GitLab registers the gitlab provider.
	GitLab bool
	// Discord registers the discord provider.
	Discord bool
	// Line registers the line provider.
	Line bool
	// Amazon registers the amazon provider.
	Amazon bool
}

// New returns the package with every provider enabled.
func New() *Providers {
	return &Providers{GitLab: true, Discord: true, Line: true, Amazon: true}
}

// Register installs the enabled providers in an application.
func (p *Providers) Register(app *laravel.Registrar) error {
	if p.GitLab {
		app.SocialProvider("gitlab", GitLab(app))
	}
	if p.Discord {
		app.SocialProvider("discord", Discord(app))
	}
	if p.Line {
		app.SocialProvider("line", Line(app))
	}
	if p.Amazon {
		app.SocialProvider("amazon", Amazon(app))
	}

	return nil
}
