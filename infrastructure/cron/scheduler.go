package cron

import (
	"context"
	"github.com/GitByeo/GitByeoBackend/infrastructure/cron/jobs"
	"github.com/GitByeo/GitByeoBackend/usecase/analysis"
	"github.com/GitByeo/GitByeoBackend/usecase/farm"
	"github.com/GitByeo/GitByeoBackend/usecase/github"
	"github.com/GitByeo/GitByeoBackend/usecase/user"
	"github.com/robfig/cron/v3"
	"log"
)

type Scheduler struct {
	c               *cron.Cron
	ctx             context.Context
	githubService   github.UseCase
	userService     user.UseCase
	farmService     farm.UseCase
	analysisService analysis.UseCase
}

func NewScheduler(ctx context.Context, githubService github.UseCase, userService user.UseCase, farmService farm.UseCase, analysisService analysis.UseCase) *Scheduler {
	return &Scheduler{
		c:               cron.New(),
		githubService:   githubService,
		userService:     userService,
		farmService:     farmService,
		analysisService: analysisService,
		ctx:             ctx,
	}
}

func (s *Scheduler) RegisterJobs() {
	_, err := s.c.AddFunc("0 0 * * *", func() {
		log.Println("start to load github events")
		jobs.LoadEventsFromGithub(s.ctx, s.githubService, s.userService, s.farmService, s.analysisService)
	})
	if err != nil {
		log.Fatalf("failed to register cron jobs: %v", err)
	}
}

func (s *Scheduler) Run() {
	s.c.Start()
}
