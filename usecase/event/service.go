package event

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/pkg/util"
	"github.com/janghanul090801/GitByeo/usecase/repository"
	"github.com/janghanul090801/GitByeo/usecase/user"
	"net/http"
)

type Service struct {
	repo     Repository
	repoRepo repository.Repository
	userRepo user.Repository
}

func NewService(repo Repository, repoRepo repository.Repository, userRepo user.Repository) UseCase {
	return &Service{
		repo:     repo,
		repoRepo: repoRepo,
		userRepo: userRepo,
	}
}

func (s *Service) GetEvent(ctx context.Context, id *entity.ID) (*entity.Event, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) GetByEventID(ctx context.Context, eventID string) (*entity.Event, error) {
	return s.repo.GetByEventID(ctx, eventID)
}

func (s *Service) ListEvents(ctx context.Context) ([]*entity.Event, error) {
	return s.repo.List(ctx)
}

func (s *Service) ListUserEvents(ctx context.Context, userID *entity.ID) ([]*entity.Event, error) {
	return s.repo.ListUser(ctx, userID)
}

func (s *Service) LoadEventsFromGithub(ctx context.Context, user *entity.User) error {
	url := fmt.Sprintf("https://api.github.com/users/%s/events", user.GithubLogin)

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+user.GithubAccessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("status code error: %d %s", resp.StatusCode, resp.Status)
	}

	var githubEvents []*entity.GithubEvent
	if err := json.NewDecoder(resp.Body).Decode(&githubEvents); err != nil {
		return err
	}

	return s.saveGithubEvents(ctx, githubEvents)
}

func (s *Service) saveGithubEvents(ctx context.Context, githubEvents []*entity.GithubEvent) error {
	repo := &entity.Repository{}
	var err error
	for _, githubEvent := range githubEvents {
		repo, err = s.repoRepo.Create(ctx, entity.NewRepository(githubEvent.Repo.ID, githubEvent.Repo.Name, util.ToStringPtr(githubEvent.Repo.URL)))
		if err != nil {
			return err
		}
		u, err := s.userRepo.GetByGithubID(ctx, githubEvent.Actor.ID)
		if err != nil {
			return err
		}
		_, err = s.repo.Create(ctx, entity.NewEvent(githubEvent.ID, githubEvent.Type, githubEvent.Payload, githubEvent.CreatedAt, githubEvent.Public), &repo.ID, &u.ID)
		if err != nil {
			return err
		}
	}

	return nil
}
