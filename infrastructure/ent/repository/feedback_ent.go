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

func (r *FeedbackRepo) Get(ctx context.Context, ID *entity.ID) (*entity.Feedback, error) {
	f, err := r.client.Feedback.Query().Where(feedback.IDEQ(*ID)).
		WithAuthor().
		WithMention().
		WithParent(func(pq *ent.FeedbackQuery) {
			pq.WithAuthor()
		}).
		Only(ctx)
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

func (r *FeedbackRepo) GetListByAnalysisID(ctx context.Context, analysisID *entity.ID) ([]*entity.Feedback, error) {
	entFeedbacks, err := r.client.Feedback.Query().Where(
		feedback.HasAnalysisWith(
			analysis.IDEQ(*analysisID),
		),
	).WithParent().WithMention().WithAuthor().WithReplies().All(ctx)

	if err != nil {
		return nil, err
	}

	feedbacks := make([]*entity.Feedback, len(entFeedbacks))
	for i, entFeedback := range entFeedbacks {
		feedbacks[i] = &entity.Feedback{Feedback: *entFeedback}
	}

	return feedbacks, nil
}

func (r *FeedbackRepo) GetMentionedListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Feedback, error) {
	entFBs, err := r.client.Feedback.Query().
		Where(
			feedback.HasMentionWith(
				user.IDEQ(*userID),
			),
		).All(ctx)
	if err != nil {
		return nil, err
	}

	feedbacks := make([]*entity.Feedback, len(entFBs))
	for i, entFB := range entFBs {
		feedbacks[i] = &entity.Feedback{Feedback: *entFB}
	}

	return feedbacks, nil
}

func (r *FeedbackRepo) Create(ctx context.Context, feedback *entity.Feedback, mentionID, parentID, userID, analysisID *entity.ID) (*entity.Feedback, error) {

	u, err := r.client.User.Get(ctx, *userID)
	if err != nil {
		return nil, err
	}

	a, err := r.client.Analysis.Get(ctx, *analysisID)
	if err != nil {
		return nil, err
	}

	fb, err := r.client.Feedback.Create().
		SetContent(feedback.Content).
		SetAuthor(u).
		SetAnalysis(a).
		SetNillableMentionID(mentionID).
		SetNillableParentID(parentID).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return &entity.Feedback{Feedback: *fb}, err
}

func (r *FeedbackRepo) Update(ctx context.Context, content string) (*entity.Feedback, error) {
	fb, err := r.client.Feedback.Create().
		SetContent(content).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return &entity.Feedback{Feedback: *fb}, err
}

func (r *FeedbackRepo) Delete(ctx context.Context, ID *entity.ID) error {
	return r.client.Feedback.DeleteOneID(*ID).Exec(ctx)
}

func NewFeedbackRepo(client *ent.Client) *FeedbackRepo {
	return &FeedbackRepo{
		client: client,
	}
}
