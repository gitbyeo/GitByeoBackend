package repository

import (
	"context"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/analysis"
	"github.com/janghanul090801/GitByeo/ent/feedback"
	"github.com/janghanul090801/GitByeo/ent/user"
	"github.com/janghanul090801/GitByeo/entity"
)

type FeedbackRepo struct {
	client *ent.Client
}

func (r *FeedbackRepo) Get(ctx context.Context, ID entity.ID) (*entity.Feedback, error) {
	f, err := r.client.Feedback.Get(ctx, ID)
	if err != nil {
		return nil, err
	}

	return &entity.Feedback{Feedback: *f}, nil
}

func (r *FeedbackRepo) GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Feedback, error) {
	entFeedbacks, err := r.client.Feedback.Query().Where(
		feedback.HasAuthorWith(
			user.IDEQ(*userID),
		),
	).All(ctx)

	if err != nil {
		return nil, err
	}

	feedbacks := make([]*entity.Feedback, len(entFeedbacks))
	for i, entFeedback := range entFeedbacks {
		feedbacks[i] = &entity.Feedback{Feedback: *entFeedback}
	}

	return feedbacks, nil
}

func (r *FeedbackRepo) GetListByAnalysisID(ctx context.Context, analysisID entity.ID) ([]*entity.Feedback, error) {
	entFeedbacks, err := r.client.Feedback.Query().Where(
		feedback.HasAnalysisWith(
			analysis.IDEQ(analysisID),
		),
	).All(ctx)

	if err != nil {
		return nil, err
	}

	feedbacks := make([]*entity.Feedback, len(entFeedbacks))
	for i, entFeedback := range entFeedbacks {
		feedbacks[i] = &entity.Feedback{Feedback: *entFeedback}
	}

	return feedbacks, nil
}

func (r *FeedbackRepo) Create(ctx context.Context, feedback *entity.Feedback, userID *entity.ID, analysisID *entity.ID) (*entity.Feedback, error) {
	//TODO implement me
	panic("implement me")
}

func (r *FeedbackRepo) Update(ctx context.Context, feedback *entity.Feedback) (*entity.Feedback, error) {
	//TODO implement me
	panic("implement me")
}

func (r *FeedbackRepo) Delete(ctx context.Context, ID entity.ID) error {
	//TODO implement me
	panic("implement me")
}

func NewFeedbackRepo(client *ent.Client) *FeedbackRepo {
	return &FeedbackRepo{
		client: client,
	}
}
