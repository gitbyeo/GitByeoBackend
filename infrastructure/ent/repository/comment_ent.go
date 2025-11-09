package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/janghanul090801/GitByeo/ent/comment"
	entpost "github.com/janghanul090801/GitByeo/ent/post"
	"github.com/janghanul090801/GitByeo/entity"
	usecase "github.com/janghanul090801/GitByeo/usecase/community"
)

// commentRepoEnt ent repo
type commentRepoEnt struct {
	client *ent.Client
}

// NewCommentRepoEnt create new repository
func NewCommentRepoEnt(client *ent.Client) usecase.CommentRepository {
	return &commentRepoEnt{
		client: client,
	}
}

// Get a comment
func (r *commentRepoEnt) Get(ctx context.Context, id uuid.UUID) (*entity.Comment, error) {
	c, err := r.client.Comment.
		Query().
		Where(comment.IDEQ(id)).
		WithAuthor().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, entity.ErrNotFound
		}
		return nil, err
	}
	return &entity.Comment{Comment: *c}, nil
}

// ListByPost list comments by post
func (r *commentRepoEnt) ListByPost(ctx context.Context, postID uuid.UUID) ([]*entity.Comment, error) {
	comments, err := r.client.Comment.
		Query().
		Where(comment.HasPostWith(entpost.IDEQ(postID))).
		WithAuthor().
		Order(ent.Desc(comment.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*entity.Comment, len(comments))
	for i, c := range comments {
		result[i] = &entity.Comment{Comment: *c}
	}
	return result, nil
}

// Create a comment
func (r *commentRepoEnt) Create(ctx context.Context, e *entity.Comment) (*entity.Comment, error) {
	if e.Edges.Post == nil || e.Edges.Author == nil {
		return nil, entity.ErrInvalidEntity
	}

	c, err := r.client.Comment.
		Create().
		SetContent(e.Content).
		SetPostID(e.Edges.Post.ID).
		SetAuthorID(e.Edges.Author.ID).
		Save(ctx)

	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, entity.ErrInvalidEntity
		}
		if ent.IsNotFound(err) {
			return nil, entity.ErrNotFound
		}
		return nil, err
	}
	return &entity.Comment{Comment: *c}, nil
}

// Update a comment
func (r *commentRepoEnt) Update(ctx context.Context, e *entity.Comment) (*entity.Comment, error) {
	c, err := r.client.Comment.
		UpdateOneID(e.ID).
		SetContent(e.Content).
		Save(ctx)

	if err != nil {
		return nil, entity.ErrInvalidEntity
	}
	return &entity.Comment{Comment: *c}, nil
}

// Delete a comment
func (r *commentRepoEnt) Delete(ctx context.Context, id uuid.UUID) error {
	err := r.client.Comment.DeleteOneID(id).Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return entity.ErrNotFound
		}
		return err
	}
	return nil
}
