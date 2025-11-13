package repository

import (
	"context"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/analysis"
	"github.com/janghanul090801/GitByeo/ent/event"
	"github.com/janghanul090801/GitByeo/ent/user"
	"github.com/janghanul090801/GitByeo/entity"
	"time"
)

type AnalysisRepo struct {
	client *ent.Client
}

func (r *AnalysisRepo) GetListByUserIDAndDay(ctx context.Context, userID *entity.ID, day time.Time) ([]*entity.Analysis, error) {
	date := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.Local)
	next := date.AddDate(0, 0, 1)

	entAnals, err := r.client.Analysis.Query().Where(
		analysis.HasUserWith(
			user.IDEQ(*userID),
		),
		analysis.CreatedAtGTE(date),
		analysis.CreatedAtLT(next),
	).Order(ent.Desc(analysis.FieldGithubCreatedAt)).All(ctx)
	if err != nil {
		return nil, err
	}

	anals := make([]*entity.Analysis, len(entAnals))
	for i := range entAnals {
		anals[i] = &entity.Analysis{Analysis: *entAnals[i]}
	}

	return anals, nil
}

func (r *AnalysisRepo) SetIsPublic(ctx context.Context, ID *entity.ID, isPublic bool) error {
	_, err := r.client.Analysis.UpdateOneID(*ID).SetIsPublic(isPublic).Save(ctx)
	return err
}

func (r *AnalysisRepo) GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Analysis, error) {

	entAnals, err := r.client.Analysis.Query().
		Where(
			analysis.HasUserWith(
				user.IDEQ(*userID),
			),
		).Order(ent.Desc(analysis.FieldGithubCreatedAt)).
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

func (r *AnalysisRepo) GetListByUserIDAndIsPublic(ctx context.Context, userID *entity.ID) ([]*entity.Analysis, error) {
	entAnals, err := r.client.Analysis.Query().
		Where(
			analysis.HasUserWith(
				user.IDEQ(*userID),
			),
			analysis.IsPublicEQ(true),
		).Order(ent.Desc(analysis.FieldGithubCreatedAt)).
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

func (r *AnalysisRepo) GetListByUserIDAndIsNotEnd(ctx context.Context, userID *entity.ID) ([]*entity.Analysis, error) {
	entAnals, err := r.client.Analysis.Query().
		Where(
			analysis.HasUserWith(
				user.IDEQ(*userID),
			),
			analysis.IsEnd(false),
		).Order(ent.Desc(analysis.FieldGithubCreatedAt)).WithUser().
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

func (r *AnalysisRepo) Get(ctx context.Context, ID *entity.ID) (*entity.Analysis, error) {
	a, err := r.client.Analysis.Query().Where(
		analysis.IDEQ(*ID),
	).WithUser().Only(ctx)
	if err != nil {
		return nil, err
	}

	return &entity.Analysis{Analysis: *a}, nil
}

func (r *AnalysisRepo) List(ctx context.Context) ([]*entity.Analysis, error) {
	entAnals, err := r.client.Analysis.Query().Order(ent.Desc(analysis.FieldGithubCreatedAt)).All(ctx)
	if err != nil {
		return nil, err
	}

	anals := make([]*entity.Analysis, len(entAnals))
	for i := range entAnals {
		anals[i] = &entity.Analysis{Analysis: *entAnals[i]}
	}

	return anals, nil
}

func (r *AnalysisRepo) Create(ctx context.Context, anal *entity.Analysis, eventID *entity.ID, userID *entity.ID) (*entity.Analysis, error) {

	exists, err := r.client.Analysis.
		Query().
		Where(analysis.HasEventWith(event.IDEQ(*eventID))).
		Only(ctx)
	if err == nil {
		return &entity.Analysis{Analysis: *exists}, nil
	}

	e, err := r.client.Event.Get(ctx, *eventID)
	if err != nil {
		return nil, err
	}

	id, err := r.client.Analysis.Create().
		SetContext(anal.Context).
		SetAdditions(anal.Additions).
		SetDeletions(anal.Deletions).
		SetIsPublic(anal.IsPublic).
		SetCommitMessage(anal.CommitMessage).
		SetGithubCreatedAt(anal.GithubCreatedAt).
		SetBranchName(anal.BranchName).
		SetRepositoryName(anal.RepositoryName).
		SetEvent(e).
		SetUserID(*userID).
		OnConflictColumns(
			analysis.FieldID,
		).DoNothing().
		ID(ctx)

	if err != nil {
		return nil, err
	}

	a, err := r.client.Analysis.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	return &entity.Analysis{
		Analysis: *a,
	}, nil
}

func (r *AnalysisRepo) Update(ctx context.Context, anal *entity.Analysis) (*entity.Analysis, error) {
	a, err := r.client.Analysis.UpdateOneID(anal.ID).SetContext(anal.Context).Save(ctx)
	if err != nil {
		return nil, err
	}

	return &entity.Analysis{Analysis: *a}, nil
}

func (r *AnalysisRepo) Delete(ctx context.Context, ID *entity.ID) error {
	return r.client.Analysis.DeleteOneID(*ID).Exec(ctx)
}

func (r *AnalysisRepo) SetIsEnd(ctx context.Context, ID *entity.ID, isEnd bool) error {
	return r.client.Analysis.UpdateOneID(*ID).SetIsEnd(isEnd).Exec(ctx)
}

func NewAnalysisRepoEnt(client *ent.Client) *AnalysisRepo {
	return &AnalysisRepo{
		client: client,
	}
}
