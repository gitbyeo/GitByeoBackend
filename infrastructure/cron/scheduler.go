package cron

import (
	"context"
	"github.com/janghanul090801/GitByeo/infrastructure/cron/jobs"
	"github.com/janghanul090801/GitByeo/usecase/event"
	"github.com/janghanul090801/GitByeo/usecase/user"
	"github.com/robfig/cron/v3"
	"log"
)

type Scheduler struct {
	c            *cron.Cron
	ctx          context.Context
	eventService event.UseCase
	userService  user.UseCase
}

func NewScheduler(ctx context.Context, eventService event.UseCase, userService user.UseCase) *Scheduler {
	return &Scheduler{
		c:            cron.New(),
		eventService: eventService,
		userService:  userService,
		ctx:          ctx,
	}
}

func (s *Scheduler) RegisterJobs() {
	_, err := s.c.AddFunc("0 0 * * *", func() {
		log.Println("start to load github events")
		jobs.LoadEventsFromGithub(s.ctx, s.eventService, s.userService)
	})
	if err != nil {
		log.Fatalf("failed to register cron jobs: %v", err)
	}
}

func (s *Scheduler) Run() {
	s.c.Start()
}
