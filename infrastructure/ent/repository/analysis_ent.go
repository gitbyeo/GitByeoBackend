package repository

import (
	"context"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/analysis"
	"github.com/janghanul090801/GitByeo/ent/commitfile"
	"github.com/janghanul090801/GitByeo/ent/user"
	"github.com/janghanul090801/GitByeo/entity"
)

type Repository struct {
	client *ent.Client
}

func (r *Repository) Get(ctx context.Context, ID *entity.ID) (*entity.Analysis, error) {
	a, err := r.client.Analysis.Get(ctx, *ID)
	if err != nil {
		return nil, err
	}

	return &entity.Analysis{Analysis: *a}, nil
}

func (r *Repository) List(ctx context.Context) ([]*entity.Analysis, error) {
	entAnals, err := r.client.Analysis.Query().All(ctx)
	if err != nil {
		return nil, err
	}

	anals := make([]*entity.Analysis, len(entAnals))
	for i := range entAnals {
		anals[i] = &entity.Analysis{Analysis: *entAnals[i]}
	}

	return anals, nil
}

func (r *Repository) GetByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Analysis, error) {
	entAnals, err := r.client.Analysis.Query().
		Where(
			analysis.HasUserWith(
				user.IDEQ(*userID),
			),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}

	anals := make([]*entity.Analysis, len(entAnals))
	for i := range entAnals {
		anals[i] = &entity.Analysis{Analysis: *entAnals[i]}
	}

	return anals, nil
}

func (r *Repository) Create(ctx context.Context, anal *entity.Analysis, eventID *entity.ID, fileIDs []entity.ID) (*entity.Analysis, error) {

	e, err := r.client.Event.Get(ctx, *eventID)
	if err != nil {
		return nil, err
	}

	entFiles, err := r.client.CommitFile.Query().
		Where(
			commitfile.IDIn(fileIDs...),
		).All(ctx)

	if err != nil {
		return nil, err
	}

	a, err := r.client.Analysis.Create().
		SetContext(anal.Context).
		SetAdditions(anal.Additions).
		SetDeletions(anal.Deletions).
		SetIsPublic(anal.IsPublic).
		SetEvent(e).
		AddFiles(entFiles...).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return &entity.Analysis{
		Analysis: *a,
	}, nil
}

func (r *Repository) Delete(ctx context.Context, ID entity.ID) error {
	err := r.client.Analysis.DeleteOneID(ID).Exec(ctx)
	return err
}

func NewRepository(client *ent.Client) Repository {
	return Repository{
		client: client,
	}
}
