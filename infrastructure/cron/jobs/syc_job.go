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

		err = githubService.SaveCommitDetail(ctx, &u.ID)
		if err != nil {
			log.Printf("Failed to save commit: %v", err)
		}

		f, err := farmService.GetByUserIDAndYearAndMonth(ctx, &u.ID, now.Year(), int8(now.Month()))
		if err != nil {
			log.Printf("Failed to get farm: %v", err)
			continue
		}
		score, err = analysisService.GetScore(ctx, &u.ID, now)
		_, err = farmService.UpdateDay(ctx, &f.ID, uint8(now.Day())-1, score)
		if err != nil {
			log.Printf("Failed to update day: %v", err)
		}

		threeDays := []time.Time{
			now,
			now.AddDate(0, 0, -1),
			now.AddDate(0, 0, -2),
		}
		allCommitted := true
		for _, d := range threeDays {
			hasCommit, err := analysisService.HasCommitOnDate(ctx, &u.ID, d)
			if err != nil {
				log.Printf("Failed to check commits for %v: %v", d, err)
				allCommitted = false
				break
			}
			if !hasCommit {
				allCommitted = false
			}
		}

		if allCommitted {
			if u.Badge < 5 {
				u.Badge++
				_, err = userService.Update(ctx, u)
				if err != nil {
					log.Printf("Failed to update user: %v", err)
				}
			}
		}
	}
}
