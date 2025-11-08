package repository

import (
	"context"
	"fmt"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/farm"
	"github.com/janghanul090801/GitByeo/ent/user"
	"github.com/janghanul090801/GitByeo/entity"
)

func setBit(b *byte, pos uint, value bool) {
	pos = 7 - pos
	if value {
		*b |= 1 << pos
	} else {
		*b &^= 1 << pos
	}
}

type FarmRepo struct {
	client *ent.Client
}

func (r *FarmRepo) Get(ctx context.Context, ID *entity.ID) (*entity.Farm, error) {
	f, err := r.client.Farm.Get(ctx, *ID)
	if err != nil {
		return nil, err
	}

	return &entity.Farm{Farm: *f}, nil
}

func (r *FarmRepo) GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.Farm, error) {
	entFarms, err := r.client.Farm.Query().Where(
		farm.HasUserWith(
			user.IDEQ(*userID),
		),
	).All(ctx)

	if err != nil {
		return nil, err
	}

	farms := make([]*entity.Farm, len(entFarms))
	for i, entFarm := range entFarms {
		farms[i] = &entity.Farm{Farm: *entFarm}
	}
	return farms, nil
}

func (r *FarmRepo) GetListByUserIDAndYear(ctx context.Context, userID *entity.ID, year int) ([]*entity.Farm, error) {
	entFarms, err := r.client.Farm.Query().
		Where(
			farm.HasUserWith(
				user.IDEQ(*userID),
			),
			farm.YearEQ(year),
		).
		WithUser().
		All(ctx)

	if err != nil {
		return nil, err
	}

	farms := make([]*entity.Farm, len(entFarms))
	for i, entFarm := range entFarms {
		farms[i] = &entity.Farm{Farm: *entFarm}
	}

	return farms, nil
}

func (r *FarmRepo) GetByUserIDAndYearAndMonth(ctx context.Context, userID *entity.ID, year int, month int8) (*entity.Farm, error) {
	f, err := r.client.Farm.Query().
		Where(
			farm.HasUserWith(
				user.IDEQ(*userID),
			),
			farm.YearEQ(year),
			farm.MonthEQ(month),
		).
		WithUser().
		Only(ctx)

	if err != nil {
		return nil, err
	}

	return &entity.Farm{Farm: *f}, nil
}

func (r *FarmRepo) GetOldYearByUserID(ctx context.Context, userID *entity.ID) (int, error) {
	year, err := r.client.Farm.Query().
		Where(farm.HasUserWith(user.ID(*userID))).
		Order(ent.Asc(farm.FieldYear)).
		Select(farm.FieldYear).
		First(ctx)

	if err != nil {
		return 0, err
	}

	return year.Year, nil
}

func (r *FarmRepo) List(ctx context.Context) ([]*entity.Farm, error) {
	entFarms, err := r.client.Farm.Query().All(ctx)
	if err != nil {
		return nil, err
	}

	farms := make([]*entity.Farm, len(entFarms))
	for i, entFarm := range entFarms {
		farms[i] = &entity.Farm{Farm: *entFarm}
	}
	return farms, nil
}

func (r *FarmRepo) Create(ctx context.Context, farm *entity.Farm, userID *entity.ID) (*entity.Farm, error) {

	f, err := r.client.Farm.Create().
		SetRices(farm.Rices).
		SetYear(farm.Year).
		SetMonth(farm.Month).
		SetUserID(*userID).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return &entity.Farm{Farm: *f}, nil
}

func (r *FarmRepo) Update(ctx context.Context, farm *entity.Farm) (*entity.Farm, error) {
	f, err := r.client.Farm.UpdateOneID(farm.ID).
		SetRices(farm.Rices).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return &entity.Farm{Farm: *f}, nil
}

func (r *FarmRepo) Delete(ctx context.Context, ID *entity.ID) error {
	return r.client.Farm.DeleteOneID(*ID).Exec(ctx)
}

func (r *FarmRepo) UpdateDay(ctx context.Context, ID *entity.ID, day, grade uint8) (*entity.Farm, error) {

	// day : 0~34

	f, err := r.client.Farm.Get(ctx, *ID)
	if err != nil {
		return nil, err
	}

	bitStr := fmt.Sprintf("%03b", grade)
	fmt.Println(bitStr)

	bitIndex := day * 3
	byteIndex := bitIndex / 8
	bitOffset := bitIndex % 8

	for i := 0; i < 3; i++ {
		setBit(&f.Rices[byteIndex], uint(bitOffset), bitStr[i] == '1')
		bitIndex++
		byteIndex = bitIndex / 8
		bitOffset = bitIndex % 8
	}

	f, err = r.client.Farm.UpdateOneID(*ID).SetRices(f.Rices).Save(ctx)
	if err != nil {
		return nil, err
	}

	return &entity.Farm{Farm: *f}, nil
}

func NewFarmRepo(client *ent.Client) *FarmRepo {
	return &FarmRepo{
		client: client,
	}
}
