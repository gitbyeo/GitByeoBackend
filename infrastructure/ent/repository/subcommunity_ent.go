package repository

import (
	"context"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/entity"
	"strings"
)

type SubCommunityRepo struct {
	client *ent.Client
}

func NewSubCommunityRepoEnt(client *ent.Client) *SubCommunityRepo {
	return &SubCommunityRepo{
		client: client,
	}
}

func (r *SubCommunityRepo) Get(ctx context.Context, ID *entity.ID) (*entity.SubCommunity, error) {
	sc, err := r.client.SubCommunity.Get(ctx, *ID)
	if err != nil {
		return nil, err
	}

	return &entity.SubCommunity{SubCommunity: *sc}, nil
}

func (r *SubCommunityRepo) List(ctx context.Context) ([]*entity.SubCommunity, error) {
	entScs, err := r.client.SubCommunity.Query().All(ctx)
	if err != nil {
		return nil, err
	}

	scs := make([]*entity.SubCommunity, len(entScs))
	for i, entSc := range entScs {
		scs[i] = &entity.SubCommunity{SubCommunity: *entSc}
	}

	return scs, nil
}

func (r *SubCommunityRepo) Create(ctx context.Context, sub *entity.SubCommunity) (*entity.SubCommunity, error) {
	sc, err := r.client.SubCommunity.Create().
		SetSubject(strings.TrimSpace(strings.ToLower(sub.Subject))).
		SetSubjectRealName(strings.TrimSpace(sub.Subject)).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return &entity.SubCommunity{SubCommunity: *sc}, nil
}

func (r *SubCommunityRepo) Update(ctx context.Context, sub *entity.SubCommunity) (*entity.SubCommunity, error) {
	sc, err := r.client.SubCommunity.Create().
		SetSubject(strings.TrimSpace(strings.ToLower(sub.Subject))).
		SetSubjectRealName(strings.TrimSpace(sub.Subject)).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return &entity.SubCommunity{SubCommunity: *sc}, nil
}

func (r *SubCommunityRepo) Delete(ctx context.Context, ID *entity.ID) error {
	return r.client.SubCommunity.DeleteOneID(*ID).Exec(ctx)
}
