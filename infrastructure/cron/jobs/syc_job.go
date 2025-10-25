package jobs

import (
	"context"
	"errors"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/usecase/event"
	"github.com/janghanul090801/GitByeo/usecase/user"
	"log"
)

func LoadEventsFromGithub(ctx context.Context, eventService event.UseCase, userService user.UseCase) {
	users, _ := userService.ListUsers(ctx)
	for _, user := range users {
		err := eventService.LoadEventsFromGithub(ctx, user)
		if err != nil && !errors.Is(err, entity.ErrNotFound) {
			log.Printf("Failed to load events: %v", err)
		}
	}

}
