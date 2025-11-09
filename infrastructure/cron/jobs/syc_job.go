package jobs

import (
	"context"
	"github.com/janghanul090801/GitByeo/usecase/analysis"
	"github.com/janghanul090801/GitByeo/usecase/farm"
	"github.com/janghanul090801/GitByeo/usecase/github"
	"github.com/janghanul090801/GitByeo/usecase/user"
	"log"
	"time"
)

func LoadEventsFromGithub(ctx context.Context, githubService github.UseCase, userService user.UseCase, farmService farm.UseCase, analysisService analysis.UseCase) {
	var score uint8
	now := time.Now()

	users, _ := userService.List(ctx)
	for _, u := range users {
		err := githubService.LoadFromGithub(ctx, u)
		if err != nil {
			log.Printf("Failed to load events: %v", err)
		}

		analyses, err := githubService.SaveCommitDetail(ctx, &u.ID)
		if err != nil {
			log.Printf("Failed to save commit: %v", err)
		}

		for _, a := range analyses {
			f, err := farmService.GetByUserIDAndYearAndMonth(ctx, &u.ID, now.Year(), int8(now.Month()))
			if err != nil {
				log.Printf("Failed to get farm: %v", err)
				continue
			}
			score, err = analysisService.GetScore(ctx, &a.ID)
			_, err = farmService.UpdateDay(ctx, &f.ID, uint8(now.Day()), score)

		}
	}
}
