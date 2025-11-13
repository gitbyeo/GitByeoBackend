package repository

import (
	"context"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/event"
	"github.com/janghanul090801/GitByeo/ent/user"
	"github.com/janghanul090801/GitByeo/entity"
	usecase "github.com/janghanul090801/GitByeo/usecase/event"
)

// eventRepoEnt ent repo
type eventRepoEnt struct {
	client *ent.Client
}

func (r *eventRepoEnt) SetIsAnalysed(ctx context.Context, id *entity.ID) error {
	_, err := r.client.Event.UpdateOneID(*id).SetIsAnalyzed(true).Save(ctx)
	return err
}

func NewEventRepoEnt(client *ent.Client) usecase.Repository {
	return &eventRepoEnt{
		client: client,
	}
}

func (r *eventRepoEnt) Get(ctx context.Context, id *entity.ID) (*entity.Event, error) {
	e, err := r.client.Event.Get(ctx, *id)
	if err != nil {
		return nil, err
	}
	return &entity.Event{Event: *e}, nil
}

func (r *eventRepoEnt) GetByEventID(ctx context.Context, eventID string) (*entity.Event, error) {
	e, err := r.client.Event.
		Query().
		Where(event.EventIDEQ(eventID)).
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return &entity.Event{Event: *e}, nil
}

func (r *eventRepoEnt) GetPushEventList(ctx context.Context) ([]*entity.Event, error) {
	entEvents, err := r.client.Event.Query().
		Where(
			event.TypeEQ("PushEvent"),
			event.IsAnalyzed(false),
		).WithActor().WithRepo().
		All(ctx)

	if err != nil {
		return nil, err
	}

	events := make([]*entity.Event, len(entEvents))
	for i, e := range entEvents {
		events[i] = &entity.Event{Event: *e}
	}

	return events, nil
}

func (r *eventRepoEnt) GetPushEventListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Event, error) {
	entEvents, err := r.client.Event.Query().
		Where(
			event.TypeEQ("PushEvent"),
			event.HasActorWith(
				user.IDEQ(*userID),
			),
			event.IsAnalyzed(false),
		).WithActor().WithRepo().
		All(ctx)

	if err != nil {
		return nil, err
	}

	events := make([]*entity.Event, len(entEvents))
	for i, e := range entEvents {
		events[i] = &entity.Event{Event: *e}
	}

	return events, nil
}

func (r *eventRepoEnt) List(ctx context.Context) ([]*entity.Event, error) {
	entEvents, err := r.client.Event.Query().WithActor().WithRepo().All(ctx)
	if err != nil {
		return nil, err
	}

	events := make([]*entity.Event, len(entEvents))
	for i, e := range entEvents {
		events[i] = &entity.Event{Event: *e}
	}

	return events, nil
}

func (r *eventRepoEnt) ListUser(ctx context.Context, userID *entity.ID) ([]*entity.Event, error) {
	entEvents, err := r.client.Event.Query().
		Where(event.HasActorWith(user.IDEQ(*userID))).Order(ent.Desc(event.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	events := make([]*entity.Event, len(entEvents))
	for i, e := range entEvents {
		events[i] = &entity.Event{Event: *e}
	}

	return events, nil
}

func (r *eventRepoEnt) Create(ctx context.Context, event_ *entity.Event, repoID *entity.ID, actorID *entity.ID) (*entity.Event, error) {

	exist, _ := r.client.Event.Query().Where(
		event.EventIDEQ(event_.EventID),
	).Only(ctx)
	if exist != nil {
		return &entity.Event{Event: *exist}, nil
	}

	id, err := r.client.Event.Create().
		SetEventID(event_.EventID).
		SetType(event_.Type).
		SetPayload(event_.Payload).
		SetCreatedAt(event_.CreatedAt).
		SetPublic(event_.Public).
		SetGithubCreatedAt(event_.GithubCreatedAt).
		SetRepoID(*repoID).
		SetActorID(*actorID).
		OnConflictColumns(
			event.FieldEventID,
		).DoNothing().
		ID(ctx)

	if err != nil {
		return nil, err
	}

	e, err := r.client.Event.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	return &entity.Event{Event: *e}, nil
}
