package repository

import (
	"context"
	"fmt"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/event"
	"github.com/janghanul090801/GitByeo/ent/repository"
	"github.com/janghanul090801/GitByeo/ent/user"
	"github.com/janghanul090801/GitByeo/entity"
	usecase "github.com/janghanul090801/GitByeo/usecase/repository"
)

type RepoRepositoryEnt struct {
	client *ent.Client
}

func NewRepoRepositoryEnt(client *ent.Client) usecase.Repository {
	return &RepoRepositoryEnt{
		client: client,
	}
}

func (r *RepoRepositoryEnt) Get(ctx context.Context, id *entity.ID) (*entity.Repository, error) {
	repo, err := r.client.Repository.Get(ctx, *id)
	if err != nil {
		return nil, err
	}

	return &entity.Repository{Repository: *repo}, nil
}

func (r *RepoRepositoryEnt) GetByGithubRepoID(ctx context.Context, GithubRepoID int) (*entity.Repository, error) {
	repo, err := r.client.Repository.
		Query().
		Where(
			repository.GithubIDEQ(GithubRepoID),
		).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return &entity.Repository{Repository: *repo}, nil
}

func (r *RepoRepositoryEnt) List(ctx context.Context) ([]*entity.Repository, error) {
	repos, err := r.client.Repository.Query().All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*entity.Repository, len(repos))
	for i, repo := range repos {
		result[i] = &entity.Repository{Repository: *repo}
	}
	return result, nil
}

func (r *RepoRepositoryEnt) ListUser(ctx context.Context, userID *entity.ID) ([]*entity.Repository, error) {
	repos, err := r.client.Repository.Query().
		Where(
			repository.HasEventsWith(event.HasActorWith(user.IDEQ(*userID))),
		).All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*entity.Repository, len(repos))
	for i, repo := range repos {
		result[i] = &entity.Repository{Repository: *repo}
	}
	return result, nil
}

func (r *RepoRepositoryEnt) Create(ctx context.Context, repo *entity.Repository) (*entity.Repository, error) {

	exist, _ := r.client.Repository.Query().Where(
		repository.GithubIDEQ(repo.GithubID),
	).Only(ctx)
	if exist != nil {
		return &entity.Repository{Repository: *exist}, nil
	}

	entRepoID, err := r.client.Repository.Create().
		SetName(repo.Name).
		SetNillableURL(repo.URL).
		SetGithubID(repo.GithubID).
		OnConflictColumns(
			repository.FieldGithubID,
		).
		UpdateNewValues().
		ID(ctx)

	if err != nil {
		return nil, err
	}

	entRepo, err := r.client.Repository.Get(ctx, entRepoID)
	if err != nil {
		return nil, err
	}

	fmt.Println("im a live - in repo")

	return &entity.Repository{Repository: *entRepo}, nil
}
