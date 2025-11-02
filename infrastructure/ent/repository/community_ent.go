package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/post"
	"github.com/janghanul090801/GitByeo/ent/rootcommunity"
	"github.com/janghanul090801/GitByeo/ent/subcommunity"
	"github.com/janghanul090801/GitByeo/usecase/community"
)

type communityRepoEnt struct {
	client *ent.Client
}

// NewCommunityRepoEnt creates a new community repository
func NewCommunityRepoEnt(client *ent.Client) community.Repository {
	return &communityRepoEnt{client: client}
}

// RootCommunity operations - READ ONLY for users
// Note: Language creation should be done via database seeding/migration
func (r *communityRepoEnt) GetRootCommunity(ctx context.Context, id int) (*ent.RootCommunity, error) {
	return r.client.RootCommunity.
		Query().
		Where(rootcommunity.ID(id)).
		WithSubCommunity(func(q *ent.SubCommunityQuery) {
			q.WithPosts(func(pq *ent.PostQuery) {
				pq.WithAuthor().Order(ent.Desc(post.FieldCreatedAt))
			})
		}).
		First(ctx)
}

func (r *communityRepoEnt) GetRootCommunityByLanguage(ctx context.Context, language string) (*ent.RootCommunity, error) {
	return r.client.RootCommunity.
		Query().
		Where(rootcommunity.Language(language)).
		WithSubCommunity(func(q *ent.SubCommunityQuery) {
			q.WithPosts(func(pq *ent.PostQuery) {
				pq.WithAuthor().Order(ent.Desc(post.FieldCreatedAt))
			})
		}).
		First(ctx)
}

func (r *communityRepoEnt) ListRootCommunities(ctx context.Context) ([]*ent.RootCommunity, error) {
	return r.client.RootCommunity.
		Query().
		WithSubCommunity(func(q *ent.SubCommunityQuery) {
			q.WithPosts(func(pq *ent.PostQuery) {
				pq.WithAuthor().Order(ent.Desc(post.FieldCreatedAt))
			})
		}).
		All(ctx)
}

// SubCommunity operations
func (r *communityRepoEnt) CreateSubCommunity(ctx context.Context, rootCommunityID int, subject string) (*ent.SubCommunity, error) {
	return r.client.SubCommunity.
		Create().
		SetSubject(subject).
		SetRootCommunityID(rootCommunityID).
		Save(ctx)
}

func (r *communityRepoEnt) GetSubCommunity(ctx context.Context, id int) (*ent.SubCommunity, error) {
	return r.client.SubCommunity.
		Query().
		Where(subcommunity.ID(id)).
		WithRootCommunity().
		WithPosts().
		First(ctx)
}

func (r *communityRepoEnt) ListSubCommunitiesByRoot(ctx context.Context, rootCommunityID int) ([]*ent.SubCommunity, error) {
	return r.client.SubCommunity.
		Query().
		Where(subcommunity.HasRootCommunityWith(rootcommunity.ID(rootCommunityID))).
		WithPosts().
		All(ctx)
}

func (r *communityRepoEnt) UpdateSubCommunity(ctx context.Context, id int, subject string) (*ent.SubCommunity, error) {
	return r.client.SubCommunity.
		UpdateOneID(id).
		SetSubject(subject).
		Save(ctx)
}

func (r *communityRepoEnt) DeleteSubCommunity(ctx context.Context, id int) error {
	return r.client.SubCommunity.
		DeleteOneID(id).
		Exec(ctx)
}

// Post operations
func (r *communityRepoEnt) CreatePost(ctx context.Context, authorID uuid.UUID, subCommunityID int, name, context string) (*ent.Post, error) {
	return r.client.Post.
		Create().
		SetName(name).
		SetContext(context).
		SetAuthorID(authorID).
		SetSubjectID(subCommunityID).
		Save(ctx)
}

func (r *communityRepoEnt) GetPost(ctx context.Context, id int) (*ent.Post, error) {
	return r.client.Post.
		Query().
		Where(post.ID(id)).
		WithAuthor().
		WithSubject().
		First(ctx)
}

func (r *communityRepoEnt) ListPostsBySubCommunity(ctx context.Context, subCommunityID int, limit, offset int) ([]*ent.Post, error) {
	query := r.client.Post.
		Query().
		Where(post.HasSubjectWith(subcommunity.ID(subCommunityID))).
		WithAuthor().
		WithSubject().
		Order(ent.Desc(post.FieldCreatedAt))

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	return query.All(ctx)
}

func (r *communityRepoEnt) UpdatePost(ctx context.Context, id int, name, context string) (*ent.Post, error) {
	return r.client.Post.
		UpdateOneID(id).
		SetName(name).
		SetContext(context).
		Save(ctx)
}

func (r *communityRepoEnt) DeletePost(ctx context.Context, id int) error {
	return r.client.Post.
		DeleteOneID(id).
		Exec(ctx)
}

func (r *communityRepoEnt) IncrementViewCount(ctx context.Context, id int) error {
	p, err := r.client.Post.Get(ctx, id)
	if err != nil {
		return err
	}

	return r.client.Post.
		UpdateOneID(id).
		SetViewCount(p.ViewCount + 1).
		Exec(ctx)
}

