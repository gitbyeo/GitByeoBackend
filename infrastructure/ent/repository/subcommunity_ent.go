package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/rootcommunity"
	"github.com/janghanul090801/GitByeo/ent/subcommunity"
	"github.com/janghanul090801/GitByeo/entity"
	usecase "github.com/janghanul090801/GitByeo/usecase/community"
)

// subCommunityRepoEnt ent repo
type subCommunityRepoEnt struct {
	client *ent.Client
}

// NewSubCommunityRepoEnt create new repository
func NewSubCommunityRepoEnt(client *ent.Client) usecase.SubCommunityRepository {
	return &subCommunityRepoEnt{
		client: client,
	}
}

// Get a sub community
func (r *subCommunityRepoEnt) Get(ctx context.Context, id uuid.UUID) (*entity.SubCommunity, error) {
	sc, err := r.client.SubCommunity.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, entity.ErrNotFound
		}
		return nil, err
	}
	return &entity.SubCommunity{SubCommunity: *sc}, nil
}

// GetByLanguageAndSubject get sub community
func (r *subCommunityRepoEnt) GetByLanguageAndSubject(ctx context.Context, language, subject string) (*entity.SubCommunity, error) {
	sc, err := r.client.SubCommunity.
		Query().
		Where(
			subcommunity.SubjectEQ(subject),
			subcommunity.HasRootCommunityWith(rootcommunity.LanguageEQ(language)),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, entity.ErrNotFound
		}
		return nil, err
	}
	return &entity.SubCommunity{SubCommunity: *sc}, nil
}

// ListByLanguage list sub communities by language
func (r *subCommunityRepoEnt) ListByLanguage(ctx context.Context, language string) ([]*entity.SubCommunity, error) {
	scs, err := r.client.SubCommunity.
		Query().
		Where(subcommunity.HasRootCommunityWith(rootcommunity.LanguageEQ(language))).
		WithRootCommunity().
		Order(ent.Desc(subcommunity.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*entity.SubCommunity, len(scs))
	for i, sc := range scs {
		result[i] = &entity.SubCommunity{SubCommunity: *sc}
	}
	return result, nil
}

// Create a sub community
func (r *subCommunityRepoEnt) Create(ctx context.Context, e *entity.SubCommunity) (*entity.SubCommunity, error) {
	if e.Edges.RootCommunity == nil {
		return nil, entity.ErrInvalidEntity
	}

	sc, err := r.client.SubCommunity.
		Create().
		SetSubject(e.Subject).
		SetRootCommunityID(e.Edges.RootCommunity.ID).
		Save(ctx)

	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, entity.ErrInvalidEntity
		}
		if ent.IsNotFound(err) {
			return nil, entity.ErrNotFound
		}
		return nil, err
	}
	return &entity.SubCommunity{SubCommunity: *sc}, nil
}

// Update a sub community
func (r *subCommunityRepoEnt) Update(ctx context.Context, e *entity.SubCommunity) (*entity.SubCommunity, error) {
	sc, err := r.client.SubCommunity.
		UpdateOneID(e.ID).
		SetSubject(e.Subject).
		Save(ctx)

	if err != nil {
		return nil, entity.ErrInvalidEntity
	}
	return &entity.SubCommunity{SubCommunity: *sc}, nil
}

// Delete a sub community
func (r *subCommunityRepoEnt) Delete(ctx context.Context, id uuid.UUID) error {
	err := r.client.SubCommunity.DeleteOneID(id).Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return entity.ErrNotFound
		}
		return err
	}
	return nil
}
