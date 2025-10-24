package entity

import (
	"time"

	"github.com/janghanul090801/GitByeo/ent"
)

// User is the model entity for the User schema.
type User struct {
	ent.User
}

// NewUser create a new user
func NewUser(githubID int, githubLogin, githubAvatarUrl, githubAccessToken, githubHtmlUrl string, githubName, githubEmail, githubBio *string, githubCreatedAt time.Time) (*User, error) {
	u := &User{
		ent.User{
			GithubID:          githubID,
			GithubLogin:       githubLogin,
			GithubName:        githubName,
			GithubEmail:       githubEmail,
			GithubAvatarURL:   githubAvatarUrl,
			GithubAccessToken: githubAccessToken,
			GithubBio:         githubBio,
			GithubHTMLURL:     githubHtmlUrl,
			GithubCreatedAt:   githubCreatedAt,
			CreatedAt:         time.Now(),
		},
	}

	return u, nil
}
