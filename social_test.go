package social

import "testing"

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
