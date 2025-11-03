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
		).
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
		Where(event.HasActorWith(user.IDEQ(*userID))).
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

func (r *eventRepoEnt) Create(ctx context.Context, event *entity.Event, repoID *entity.ID, actorID *entity.ID) (*entity.Event, error) {

	e, err := r.client.Event.Create().
		SetEventID(event.EventID).
		SetType(event.Type).
		SetPayload(event.Payload).
		SetCreatedAt(event.CreatedAt).
		SetPublic(event.Public).
		SetGithubCreatedAt(event.GithubCreatedAt).
		SetRepoID(*repoID).
		SetActorID(*actorID).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return &entity.Event{Event: *e}, nil
}
