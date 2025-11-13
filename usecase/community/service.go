package community

import (
	"context"

	"github.com/janghanul090801/GitByeo/entity"
)

// Service service
type Service struct {
	rootRepo RootCommunityRepository
	subRepo  SubCommunityRepository
	postRepo PostRepository
	commRepo CommentRepository
}

// NewService create new service
func NewService(
	rootRepo RootCommunityRepository,
	subRepo SubCommunityRepository,
	postRepo PostRepository,
	commRepo CommentRepository,
) *Service {
	return &Service{
		rootRepo: rootRepo,
		subRepo:  subRepo,
		postRepo: postRepo,
		commRepo: commRepo,
	}
}

// ListRootCommunities list root communities
func (s *Service) ListRootCommunities(ctx context.Context) ([]*entity.RootCommunity, error) {
	return s.rootRepo.List(ctx)
}

// CreateRootCommunity create root community
func (s *Service) CreateRootCommunity(ctx context.Context, language string) (*entity.RootCommunity, error) {
	_, err := s.rootRepo.GetByLanguage(ctx, language)
	if err == nil {
		return nil, err
	}
	e := &entity.RootCommunity{}
	e.Language = language
	e, err = s.rootRepo.Create(ctx, e)
	if err != nil {
		return nil, err
	}

	_, err = s.CreateSubCommunity(ctx, language, language)
	if err != nil {
		return nil, err
	}

	return e, nil
}

// ListSubCommunitiesByLanguage list sub communities
func (s *Service) ListSubCommunitiesByLanguage(ctx context.Context, language string) ([]*entity.SubCommunity, error) {
	_, err := s.rootRepo.GetByLanguage(ctx, language)
	if err != nil {
		return nil, err
	}
	return s.subRepo.ListByLanguage(ctx, language)
}

// CreateSubCommunity create sub community
func (s *Service) CreateSubCommunity(ctx context.Context, language, subject string) (*entity.SubCommunity, error) {
	root, err := s.rootRepo.GetByLanguage(ctx, language)
	if err != nil {
		return nil, err
	}
	_, err = s.subRepo.GetByLanguageAndSubject(ctx, language, subject)
	if err == nil {
		return nil, err
	}
	e := &entity.SubCommunity{}
	e.Subject = subject
	e.Edges.RootCommunity = &root.RootCommunity
	return s.subRepo.Create(ctx, e)
}

// GetPostsByRootCommunity get posts by root community
func (s *Service) GetPostsByRootCommunity(ctx context.Context, language string) ([]*entity.Post, error) {
	_, err := s.rootRepo.GetByLanguage(ctx, language)
	if err != nil {
		return nil, err
	}
	return s.postRepo.ListByRootCommunity(ctx, language)
}

// GetPostsBySubCommunity get posts by sub community
func (s *Service) GetPostsBySubCommunity(ctx context.Context, language, subject string) ([]*entity.Post, error) {
	_, err := s.subRepo.GetByLanguageAndSubject(ctx, language, subject)
	if err != nil {
		return nil, err
	}
	return s.postRepo.ListBySubCommunity(ctx, language, subject)
}

// CreatePostInRootCommunity create post in root community
func (s *Service) CreatePostInRootCommunity(ctx context.Context, language, content string, authorID entity.ID) (*entity.Post, error) {
	root, err := s.rootRepo.GetByLanguage(ctx, language)
	if err != nil {
		return nil, err
	}
	e := &entity.Post{}
	e.Content = content
	e.Edges.RootCommunity = &root.RootCommunity
	author := &entity.User{}
	author.ID = authorID
	e.Edges.Author = &author.User
	return s.postRepo.Create(ctx, e)
}

// CreatePostInSubCommunity create post in sub community
func (s *Service) CreatePostInSubCommunity(ctx context.Context, language, subject, content string, authorID entity.ID) (*entity.Post, error) {
	sub, err := s.subRepo.GetByLanguageAndSubject(ctx, language, subject)
	if err != nil {
		return nil, err
	}
	e := &entity.Post{}
	e.Content = content
	e.Edges.SubCommunity = &sub.SubCommunity
	author := &entity.User{}
	author.ID = authorID
	e.Edges.Author = &author.User
	return s.postRepo.Create(ctx, e)
}

// CreateComment create comment
func (s *Service) CreateComment(ctx context.Context, postID *entity.ID, content string, authorID entity.ID) (*entity.Comment, error) {
	_, err := s.postRepo.Get(ctx, postID)
	if err != nil {
		return nil, err
	}
	e := &entity.Comment{}
	e.Content = content
	post := &entity.Post{}
	post.ID = *postID
	e.Edges.Post = &post.Post
	author := &entity.User{}
	author.ID = authorID
	e.Edges.Author = &author.User
	return s.commRepo.Create(ctx, e)
}

func (s *Service) SetIsSelectedToTrue(ctx context.Context, id *entity.ID) (*entity.Comment, error) {
	return s.commRepo.IsSelectedToTrue(ctx, id)
}

// CreateReply create reply to a comment
func (s *Service) CreateReply(ctx context.Context, commentID entity.ID, content string, authorID entity.ID) (*entity.Comment, error) {
	parentComment, err := s.commRepo.Get(ctx, &commentID)
	if err != nil {
		return nil, err
	}

	// Prevent nested replies: only allow replies to top-level comments
	if parentComment.Edges.Parent != nil {
		return nil, err
	}

	e := &entity.Comment{}
	e.Content = content
	e.Edges.Post = parentComment.Edges.Post
	e.Edges.Parent = &parentComment.Comment
	author := &entity.User{}
	author.ID = authorID
	e.Edges.Author = &author.User
	return s.commRepo.Create(ctx, e)
}

// GetPost get post
func (s *Service) GetPost(ctx context.Context, postID *entity.ID) (*entity.Post, error) {
	return s.postRepo.Get(ctx, postID)
}

func (s *Service) GetComment(ctx context.Context, commentID *entity.ID) (*entity.Comment, error) {
	return s.commRepo.Get(ctx, commentID)
}
