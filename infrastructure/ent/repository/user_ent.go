package repository

import (
	"context"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/user"
	"github.com/janghanul090801/GitByeo/entity"
	usecase "github.com/janghanul090801/GitByeo/usecase/user"
)

// userRepoEnt Ent repo
type userRepoEnt struct {
	client *ent.Client
}

// NewUserRepoEnt is a specific implementation of the interface
func NewUserRepoEnt(client *ent.Client) usecase.Repository {
	return &userRepoEnt{
		client: client,
	}
}

// Create a user
func (r *userRepoEnt) Create(ctx context.Context, e *entity.User) (*entity.User, error) {
	u, err := r.client.User.Create().
		SetGithubID(e.GithubID).
		SetGithubLogin(e.GithubLogin).
		SetNillableGithubName(e.GithubName).
		SetNillableGithubEmail(e.GithubEmail).
		SetGithubAvatarURL(e.GithubAvatarURL).
		SetGithubAccessToken(e.GithubAccessToken).
		SetNillableGithubBio(e.GithubBio).
		SetGithubHTMLURL(e.GithubHTMLURL).
		SetGithubCreatedAt(e.GithubCreatedAt).
		Save(ctx)

	if err != nil {
		return nil, entity.ErrCannotBeCreated
	}

	user_ := &entity.User{User: *u}

	return user_, nil
}

// Get a user
func (r *userRepoEnt) Get(ctx context.Context, id *entity.ID) (*entity.User, error) {
	u, err := r.client.User.
		Query().
		Where(user.IDEQ(*id)).
		Only(ctx) // `Only` fails if no user found, or more than 1 user returned.

	if err != nil {
		return nil, entity.ErrNotFound
	}
	return &entity.User{User: *u}, nil
}

// GetByGithubID a user
func (r *userRepoEnt) GetByGithubID(ctx context.Context, id int) (*entity.User, error) {
	u, err := r.client.User.
		Query().
		Where(user.GithubIDEQ(id)).
		Only(ctx)

	if err != nil {
		return nil, err
	}

	return &entity.User{User: *u}, nil
}

// Update a user
func (r *userRepoEnt) Update(ctx context.Context, e *entity.User) (*entity.User, error) {

	u, err := r.client.User.UpdateOneID(e.ID).
		SetGithubID(e.GithubID).
		SetGithubLogin(e.GithubLogin).
		SetNillableGithubName(e.GithubName).
		SetNillableGithubEmail(e.GithubEmail).
		SetGithubAvatarURL(e.GithubAvatarURL).
		SetGithubAccessToken(e.GithubAccessToken).
		SetNillableGithubBio(e.GithubBio).
		SetGithubHTMLURL(e.GithubHTMLURL).
		SetGithubCreatedAt(e.GithubCreatedAt).
		Save(ctx)

	if err != nil {
		return nil, entity.ErrInvalidEntity
	}
	return &entity.User{User: *u}, nil
}

// Delete a user
func (r *userRepoEnt) Delete(ctx context.Context, id *entity.ID) error {
	err := r.client.User.
		DeleteOneID(*id).
		Exec(ctx)

	if err != nil {
		return entity.ErrCannotBeDeleted
	}
	return nil
}

// List users
func (r *userRepoEnt) List(ctx context.Context) ([]*entity.User, error) {
	entUsers, err := r.client.User.
		Query().
		All(ctx)

	if err != nil {
		return nil, entity.ErrNotFound
	}

	users := make([]*entity.User, len(entUsers))
	for i, u := range entUsers {
		users[i] = &entity.User{User: *u}
	}

	return users, nil
}
