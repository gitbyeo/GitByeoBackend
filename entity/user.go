package entity

import (
	"github.com/janghanul090801/GitByeo/ent"
	"time"
)

type User struct {
	ent.User
}

func NewUser(
	githubID int,
	githubLogin string,
	githubName *string,
	githubEmail *string,
	githubAvatarURL string,
	githubAccessToken string,
	githubBio *string,
	githubHTMLURL string,
	githubCreatedAt time.Time,
) *User {
	return &User{
		User: ent.User{
			GithubID:          githubID,
			GithubLogin:       githubLogin,
			GithubName:        githubName,
			GithubEmail:       githubEmail,
			GithubAvatarURL:   githubAvatarURL,
			GithubAccessToken: githubAccessToken,
			GithubBio:         githubBio,
			GithubHTMLURL:     githubHTMLURL,
			GithubCreatedAt:   githubCreatedAt,
		},
	}
}
