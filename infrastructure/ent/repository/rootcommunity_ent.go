package repository

import (
	"context"

	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/rootcommunity"
	"github.com/janghanul090801/GitByeo/entity"
	usecase "github.com/janghanul090801/GitByeo/usecase/community"
)

// rootCommunityRepoEnt ent repo
type rootCommunityRepoEnt struct {
	client *ent.Client
}

// NewRootCommunityRepoEnt create new repository
func NewRootCommunityRepoEnt(client *ent.Client) usecase.RootCommunityRepository {
	return &rootCommunityRepoEnt{
		client: client,
	}
}

// Get a root community
func (r *rootCommunityRepoEnt) Get(ctx context.Context, id *entity.ID) (*entity.RootCommunity, error) {
	rc, err := r.client.RootCommunity.Query().Where(
		rootcommunity.IDEQ(*id),
	).WithPosts().WithSubCommunities().Only(ctx)
	if err != nil {
		return nil, err
	}
	return &entity.RootCommunity{RootCommunity: *rc}, nil
}

// GetByLanguage get root community by language
func (r *rootCommunityRepoEnt) GetByLanguage(ctx context.Context, language string) (*entity.RootCommunity, error) {
	rc, err := r.client.RootCommunity.
		Query().
		Where(rootcommunity.LanguageEQ(language)).WithPosts().WithSubCommunities().
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return &entity.RootCommunity{RootCommunity: *rc}, nil
}

// List all root communities
func (r *rootCommunityRepoEnt) List(ctx context.Context) ([]*entity.RootCommunity, error) {
	rcs, err := r.client.RootCommunity.
		Query().
		Order(ent.Desc(rootcommunity.FieldCreatedAt)).WithPosts().WithSubCommunities().
		All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*entity.RootCommunity, len(rcs))
	for i, rc := range rcs {
		result[i] = &entity.RootCommunity{RootCommunity: *rc}
	}
	return result, nil
}

// Create a root community
func (r *rootCommunityRepoEnt) Create(ctx context.Context, e *entity.RootCommunity) (*entity.RootCommunity, error) {
	rc, err := r.client.RootCommunity.
		Create().
		SetLanguage(e.Language).
		Save(ctx)

	if err != nil {
		return nil, err
	}
	return &entity.RootCommunity{RootCommunity: *rc}, nil
}

// Update a root community
func (r *rootCommunityRepoEnt) Update(ctx context.Context, e *entity.RootCommunity) (*entity.RootCommunity, error) {
	rc, err := r.client.RootCommunity.
		UpdateOneID(e.ID).
		SetLanguage(e.Language).
		Save(ctx)

	if err != nil {
		return nil, err
	}
	return &entity.RootCommunity{RootCommunity: *rc}, nil
}

// Delete a root community
func (r *rootCommunityRepoEnt) Delete(ctx context.Context, id *entity.ID) error {
	err := r.client.RootCommunity.DeleteOneID(*id).Exec(ctx)
	if err != nil {
		return err
	}
	return nil
}
