package jobs

import (
	"context"
	"github.com/janghanul090801/GitByeo/usecase/github"
	"github.com/janghanul090801/GitByeo/usecase/user"
	"log"
)

func LoadEventsFromGithub(ctx context.Context, githubService github.UseCase, userService user.UseCase) {
	users, _ := userService.List(ctx)
	for _, u := range users {
		err := githubService.LoadFromGithub(ctx, u)
		if err != nil {
			log.Printf("Failed to load events: %v", err)
		}
	}

	err := githubService.SaveCommitDetail(ctx)
	if err != nil {
		log.Printf("Failed to save commit: %v", err)
	}
}
