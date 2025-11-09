package github

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/janghanul090801/GitByeo/entity"
	"github.com/janghanul090801/GitByeo/pkg/util"
	"github.com/janghanul090801/GitByeo/usecase/ai"
	"github.com/janghanul090801/GitByeo/usecase/analysis"
	"github.com/janghanul090801/GitByeo/usecase/commitfile"
	"github.com/janghanul090801/GitByeo/usecase/event"
	"github.com/janghanul090801/GitByeo/usecase/repository"
	"github.com/janghanul090801/GitByeo/usecase/user"
	"log"
	"net/http"
)

type Service struct {
	repo           event.Repository
	repoRepo       repository.Repository
	userRepo       user.Repository
	analysisRepo   analysis.Repository
	commitFileRepo commitfile.Repository
	aiService      ai.UseCase
}

func (s *Service) LoadFromGithub(ctx context.Context, user *entity.User) error {
	url := fmt.Sprintf("https://api.github.com/users/%s/events?per_page=100&page=1", user.GithubLogin)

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
	for _, githubEvent := range githubEvents {
		repo, _ = s.repoRepo.Create(ctx, entity.NewRepository(githubEvent.Repo.ID, githubEvent.Repo.Name, util.ToStringPtr(githubEvent.Repo.URL)))

		u, err := s.userRepo.GetByGithubID(ctx, githubEvent.Actor.ID)
		if err != nil {
			return err
		}
		_, err = s.repo.Create(ctx, entity.NewEvent(githubEvent.ID, githubEvent.Type, githubEvent.Payload, githubEvent.Public, githubEvent.CreatedAt), &repo.ID, &u.ID)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) SaveCommitDetail(ctx context.Context, userID *entity.ID) ([]*entity.Analysis, error) {

	events, err := s.repo.GetPushEventListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	analyses := make([]*entity.Analysis, len(events))

	for i, event := range events {

		// /repos/{owner}/{repo}/commits/{commit_sha}
		url := fmt.Sprintf(
			"https://api.github.com/repos/%s/commits/%s",
			event.Edges.Repo.Name,
			event.Payload["head"].(string),
		)

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			log.Fatal(err)
		}

		req.Header.Set("Authorization", "token "+event.Edges.Actor.GithubAccessToken)
		req.Header.Set("Accept", "application/vnd.github+json")

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			log.Fatal(err)
		}
		defer resp.Body.Close()

		var commitDetail entity.CommitDetail

		json.NewDecoder(resp.Body).Decode(&commitDetail)

		anal := entity.NewAnalysis("tmp", commitDetail.Commit.Message, event.Edges.Repo.Name, event.Payload["ref"].(string), commitDetail.Stats.Additions, commitDetail.Stats.Deletions, commitDetail.Commit.Committer.Date)

		anal, err = s.analysisRepo.Create(ctx, anal, &event.ID, &event.Edges.Actor.ID)
		if err != nil {
			return nil, err
		}

		patches := ""

		for _, f := range commitDetail.Files {
			_, err := s.commitFileRepo.Create(ctx, entity.NewCommitFile(f.Filename, f.Status, f.Additions, f.Deletions, f.Patch), &anal.ID)
			if err != nil {
				return nil, err
			}
			patches += f.Patch + "\n"
		}
		result, err := s.aiService.GetCommitAnalyze(patches)
		if err != nil {
			return nil, err
		}
		anal.Context = result
		anal, err = s.analysisRepo.Update(ctx, anal)

		analyses[i] = anal
	}
	return analyses, nil
}

func NewService(
	repo event.Repository,
	repoRepo repository.Repository,
	userRepo user.Repository,
	analysisRepo analysis.Repository,
	commitFileRepo commitfile.Repository,
	aiService ai.UseCase,
) UseCase {
	return &Service{
		repo:           repo,
		repoRepo:       repoRepo,
		userRepo:       userRepo,
		analysisRepo:   analysisRepo,
		commitFileRepo: commitFileRepo,
		aiService:      aiService,
	}
}
