package repository

import (
	"context"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/analysis"
	"github.com/janghanul090801/GitByeo/ent/commitfile"
	"github.com/janghanul090801/GitByeo/ent/user"
	"github.com/janghanul090801/GitByeo/entity"
)

type CommitFileRepo struct {
	client *ent.Client
}

func (r *CommitFileRepo) Get(ctx context.Context, ID *entity.ID) (*entity.CommitFile, error) {
	c, err := r.client.CommitFile.Get(ctx, *ID)
	if err != nil {
		return nil, err
	}

	return &entity.CommitFile{CommitFile: *c}, nil
}

func (r *CommitFileRepo) List(ctx context.Context) ([]*entity.CommitFile, error) {
	entCFs, err := r.client.CommitFile.Query().All(ctx)
	if err != nil {
		return nil, err
	}

	cfs := make([]*entity.CommitFile, len(entCFs))
	for i, entCF := range entCFs {
		cfs[i] = &entity.CommitFile{CommitFile: *entCF}
	}

	return cfs, nil
}

func (r *CommitFileRepo) GetListByAnalysisID(ctx context.Context, ID *entity.ID) ([]*entity.CommitFile, error) {
	entCFs, err := r.client.CommitFile.Query().Where(
		commitfile.HasAnalysisWith(
			analysis.IDEQ(*ID),
		),
	).All(ctx)
	if err != nil {
		return nil, err
	}

	cfs := make([]*entity.CommitFile, len(entCFs))
	for i, entCF := range entCFs {
		cfs[i] = &entity.CommitFile{CommitFile: *entCF}
	}

	return cfs, nil
}

func (r *CommitFileRepo) GetListByUserID(ctx context.Context, userID *entity.ID) ([]*entity.CommitFile, error) {
	entCFs, err := r.client.CommitFile.Query().Where(
		commitfile.HasAnalysisWith(
			analysis.HasUserWith(
				user.IDEQ(*userID),
			),
		),
	).All(ctx)
	if err != nil {
		return nil, err
	}

	cfs := make([]*entity.CommitFile, len(entCFs))
	for i, entCF := range entCFs {
		cfs[i] = &entity.CommitFile{CommitFile: *entCF}
	}

	return cfs, nil
}

func (r *CommitFileRepo) Create(ctx context.Context, commitFile *entity.CommitFile, analID *entity.ID) (*entity.CommitFile, error) {

	a, err := r.client.Analysis.Get(ctx, *analID)
	if err != nil {
		return nil, err
	}

	exist, _ := r.client.CommitFile.Query().
		Where(
			commitfile.FilenameEQ(commitFile.Filename),
			commitfile.HasAnalysisWith(
				analysis.IDEQ(a.ID),
			),
		).Only(ctx)
	if exist != nil {
		return &entity.CommitFile{CommitFile: *exist}, nil
	}

	cf, err := r.client.CommitFile.Create().
		SetFilename(commitFile.Filename).
		SetStatus(commitFile.Status).
		SetAddition(commitFile.Addition).
		SetDeletion(commitFile.Deletion).
		SetPatch(commitFile.Patch).
		SetAnalysis(a).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return &entity.CommitFile{CommitFile: *cf}, nil
}

func (r *CommitFileRepo) Delete(ctx context.Context, ID *entity.ID) error {
	return r.client.CommitFile.DeleteOneID(*ID).Exec(ctx)
}

func NewCommitFileRepoEnt(client *ent.Client) *CommitFileRepo {
	return &CommitFileRepo{
		client: client,
	}
}
