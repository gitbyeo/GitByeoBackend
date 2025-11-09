package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/comment"
	"github.com/janghanul090801/GitByeo/ent/post"
	"github.com/janghanul090801/GitByeo/ent/rootcommunity"
	"github.com/janghanul090801/GitByeo/ent/subcommunity"
	"github.com/janghanul090801/GitByeo/entity"
	usecase "github.com/janghanul090801/GitByeo/usecase/community"
)

// postRepoEnt ent repo
type postRepoEnt struct {
	client *ent.Client
}

// NewPostRepoEnt create new repository
func NewPostRepoEnt(client *ent.Client) usecase.PostRepository {
	return &postRepoEnt{
		client: client,
	}
}

// Get a post
func (r *postRepoEnt) Get(ctx context.Context, id uuid.UUID) (*entity.Post, error) {
	p, err := r.client.Post.
		Query().
		Where(post.IDEQ(id)).
		WithAuthor().
		WithComments(func(q *ent.CommentQuery) {
			q.WithAuthor()
		}).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, entity.ErrNotFound
		}
		return nil, err
	}
	return &entity.Post{Post: *p}, nil
}

// ListByRootCommunity list posts by root community
func (r *postRepoEnt) ListByRootCommunity(ctx context.Context, language string) ([]*entity.Post, error) {
	posts, err := r.client.Post.
		Query().
		Where(post.HasRootCommunityWith(rootcommunity.LanguageEQ(language))).
		WithAuthor().
		WithComments(func(q *ent.CommentQuery) {
			q.WithAuthor().Order(ent.Desc(comment.FieldCreatedAt))
		}).
		Order(ent.Desc(post.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*entity.Post, len(posts))
	for i, p := range posts {
		result[i] = &entity.Post{Post: *p}
	}
	return result, nil
}

// ListBySubCommunity list posts by sub community
func (r *postRepoEnt) ListBySubCommunity(ctx context.Context, language, subject string) ([]*entity.Post, error) {
	posts, err := r.client.Post.
		Query().
		Where(post.HasSubCommunityWith(
			subcommunity.SubjectEQ(subject),
			subcommunity.HasRootCommunityWith(rootcommunity.LanguageEQ(language)),
		)).
		WithAuthor().
		WithComments(func(q *ent.CommentQuery) {
			q.WithAuthor().Order(ent.Desc(comment.FieldCreatedAt))
		}).
		Order(ent.Desc(post.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*entity.Post, len(posts))
	for i, p := range posts {
		result[i] = &entity.Post{Post: *p}
	}
	return result, nil
}

// Create a post
func (r *postRepoEnt) Create(ctx context.Context, e *entity.Post) (*entity.Post, error) {
	hasRoot := e.Edges.RootCommunity != nil
	hasSub := e.Edges.SubCommunity != nil

	if !hasRoot && !hasSub {
		return nil, entity.ErrInvalidEntity
	}
	if hasRoot && hasSub {
		return nil, entity.ErrInvalidEntity
	}

	creator := r.client.Post.
		Create().
		SetContent(e.Content).
		SetAuthorID(e.Edges.Author.ID)

	if hasRoot {
		creator.SetRootCommunityID(e.Edges.RootCommunity.ID)
	} else {
		creator.SetSubCommunityID(e.Edges.SubCommunity.ID)
	}

	p, err := creator.Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, entity.ErrInvalidEntity
		}
		if ent.IsNotFound(err) {
			return nil, entity.ErrNotFound
		}
		return nil, err
	}
	return &entity.Post{Post: *p}, nil
}

// Update a post
func (r *postRepoEnt) Update(ctx context.Context, e *entity.Post) (*entity.Post, error) {
	p, err := r.client.Post.
		UpdateOneID(e.ID).
		SetContent(e.Content).
		Save(ctx)

	if err != nil {
		return nil, entity.ErrInvalidEntity
	}
	return &entity.Post{Post: *p}, nil
}

// Delete a post
func (r *postRepoEnt) Delete(ctx context.Context, id uuid.UUID) error {
	err := r.client.Post.DeleteOneID(id).Exec(ctx)
	if err != nil {
		return entity.ErrNotFound
	}
	return nil
}
