package jobs

import (
	"context"
	"github.com/janghanul090801/GitByeo/usecase/event"
	"github.com/janghanul090801/GitByeo/usecase/user"
	"log"
)

func LoadEventsFromGithub(ctx context.Context, eventService event.UseCase, userService user.UseCase) {
	users, _ := userService.List(ctx)
	for _, user := range users {
		err := eventService.LoadFromGithub(ctx, user)
		if err != nil {
			log.Printf("Failed to load events: %v", err)
		}
	}

	err := eventService.SaveCommitDetail(ctx)
	if err != nil {
		log.Printf("Failed to save commit: %v", err)
	}
}
