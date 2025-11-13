package repository

import (
	"context"
	"errors"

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

func (r *commentRepoEnt) IsSelectedToTrue(ctx context.Context, id *entity.ID) (*entity.Comment, error) {
	c, err := r.client.Comment.UpdateOneID(*id).SetIsSelected(true).Save(ctx)
	if err != nil {
		return nil, err
	}

	return &entity.Comment{Comment: *c}, nil
}

// NewCommentRepoEnt create new repository
func NewCommentRepoEnt(client *ent.Client) usecase.CommentRepository {
	return &commentRepoEnt{
		client: client,
	}
}

// Get a comment
func (r *commentRepoEnt) Get(ctx context.Context, id *entity.ID) (*entity.Comment, error) {
	c, err := r.client.Comment.
		Query().
		Where(comment.IDEQ(*id)).
		WithAuthor().
		WithPost().
		WithParent().
		Where(comment.IDEQ(*id)).
		WithAuthor().WithPost(func(pq *ent.PostQuery) {
		pq.WithAuthor()
	}).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, err
		}
		return nil, err
	}
	return &entity.Comment{Comment: *c}, nil
}

// ListByPost list comments by post (only top-level comments with their replies)
func (r *commentRepoEnt) ListByPost(ctx context.Context, postID entity.ID) ([]*entity.Comment, error) {
	comments, err := r.client.Comment.
		Query().
		Where(
			comment.HasPostWith(entpost.IDEQ(postID)),
			comment.Not(comment.HasParent()), // Only top-level comments
		).
		WithAuthor().
		WithReplies(func(q *ent.CommentQuery) {
			q.WithAuthor().Order(ent.Asc(comment.FieldCreatedAt))
		}).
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
		return nil, errors.New("failed to create")
	}

	builder := r.client.Comment.
		Create().
		SetContent(e.Content).
		SetPostID(e.Edges.Post.ID).
		SetAuthorID(e.Edges.Author.ID)

	// If parent comment exists, set it (for replies)
	if e.Edges.Parent != nil {
		builder.SetParent(e.Edges.Parent)
	}

	c, err := builder.Save(ctx)

	if err != nil {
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
		return nil, err
	}
	return &entity.Comment{Comment: *c}, nil
}

// Delete a comment
func (r *commentRepoEnt) Delete(ctx context.Context, id *entity.ID) error {
	err := r.client.Comment.DeleteOneID(*id).Exec(ctx)
	if err != nil {
		return err
	}
	return nil
}
