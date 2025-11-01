package repository

import (
	"context"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/rootcommunity"
	"github.com/janghanul090801/GitByeo/ent/subcommunity"
	"github.com/janghanul090801/GitByeo/entity"
	"strings"
)

type RootCommunityRepo struct {
	client *ent.Client
}

func (r *RootCommunityRepo) Get(ctx context.Context, ID *entity.ID) (*entity.RootCommunity, error) {
	rc, err := r.client.RootCommunity.Get(ctx, *ID)
	if err != nil {
		return nil, err
	}
	return &entity.RootCommunity{RootCommunity: *rc}, nil
}

func (r *RootCommunityRepo) List(ctx context.Context) ([]*entity.RootCommunity, error) {
	entRcs, err := r.client.RootCommunity.Query().All(ctx)
	if err != nil {
		return nil, err
	}

	rcs := make([]*entity.RootCommunity, len(entRcs))
	for i, entRc := range entRcs {
		rcs[i] = &entity.RootCommunity{RootCommunity: *entRc}
	}

	return rcs, nil
}

func (r *RootCommunityRepo) GetChildList(ctx context.Context, ID *entity.ID) ([]*entity.SubCommunity, error) {
	entScs, err := r.client.SubCommunity.
		Query().
		Where(
			subcommunity.HasRootCommunityWith(
				rootcommunity.IDEQ(*ID),
			),
		).
		All(ctx)

	if err != nil {
		return nil, err
	}

	rcs := make([]*entity.SubCommunity, len(entScs))
	for i, entSc := range entScs {
		rcs[i] = &entity.SubCommunity{SubCommunity: *entSc}
	}

	return rcs, nil
}

func (r *RootCommunityRepo) Create(ctx context.Context, root *entity.RootCommunity) (*entity.RootCommunity, error) {
	rc, err := r.client.RootCommunity.Create().
		SetLanguage(strings.TrimSpace(strings.ToLower(root.Language))).
		SetLanguageRealName(strings.TrimSpace(root.Language)).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return &entity.RootCommunity{RootCommunity: *rc}, nil

}

func (r *RootCommunityRepo) Update(ctx context.Context, root *entity.RootCommunity) (*entity.RootCommunity, error) {
	rc, err := r.client.RootCommunity.UpdateOneID(root.ID).
		SetLanguage(strings.TrimSpace(strings.ToLower(root.Language))).
		SetLanguageRealName(strings.TrimSpace(root.Language)).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return &entity.RootCommunity{RootCommunity: *rc}, nil
}

func (r *RootCommunityRepo) Delete(ctx context.Context, ID *entity.ID) error {
	return r.client.RootCommunity.DeleteOneID(*ID).Exec(ctx)
}

func (r *RootCommunityRepo) AddSubCommunity(ctx context.Context, ID *entity.ID, subID *entity.ID) (*entity.RootCommunity, error) {
	rc, err := r.client.RootCommunity.Get(ctx, *ID)
	if err != nil {
		return nil, err
	}

	sc, err := r.client.SubCommunity.Get(ctx, *subID)

	rc, err = rc.Update().AddSubCommunity(sc).Save(ctx)
	if err != nil {
		return nil, err
	}

	return &entity.RootCommunity{RootCommunity: *rc}, nil
}

func NewRootCommunityRepoEnt(client *ent.Client) *RootCommunityRepo {
	return &RootCommunityRepo{
		client: client,
	}
}
