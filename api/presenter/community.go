package presenter

import (
	"time"

	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/ent"
)

// RootCommunityResponse represents a root community (language)
type RootCommunityResponse struct {
	ID             int                     `json:"id"`
	Language       string                  `json:"language"`
	SubCommunities []SubCommunityResponse  `json:"sub_communities,omitempty"`
	CreatedAt      time.Time               `json:"created_at"`
	UpdatedAt      time.Time               `json:"updated_at"`
}

// SubCommunityResponse represents a sub community (framework/library)
type SubCommunityResponse struct {
	ID              int                `json:"id"`
	Subject         string             `json:"subject"`
	RootCommunityID int                `json:"root_community_id,omitempty"`
	Posts           []PostListResponse `json:"posts,omitempty"`
	PostCount       int                `json:"post_count"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
}

// PostResponse represents a community post
type PostResponse struct {
	ID            int            `json:"id"`
	Name          string         `json:"name"`
	Context       string         `json:"context"`
	ViewCount     int            `json:"view_count"`
	Author        *UserResponse  `json:"author,omitempty"`
	SubCommunity  *SubCommunityResponse `json:"sub_community,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// PostListResponse represents a simplified post for list views
type PostListResponse struct {
	ID            int       `json:"id"`
	Name          string    `json:"name"`
	ViewCount     int       `json:"view_count"`
	AuthorName    string    `json:"author_name"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// UserResponse represents minimal user info for community features
type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Login     string    `json:"login"`
	AvatarURL string    `json:"avatar_url"`
}

// ToRootCommunityResponse converts ent.RootCommunity to response
func ToRootCommunityResponse(rc *ent.RootCommunity) RootCommunityResponse {
	resp := RootCommunityResponse{
		ID:        rc.ID,
		Language:  rc.Language,
		CreatedAt: rc.CreatedAt,
		UpdatedAt: rc.UpdatedAt,
	}

	if edges := rc.Edges.SubCommunity; edges != nil {
		resp.SubCommunities = make([]SubCommunityResponse, len(edges))
		for i, sc := range edges {
			resp.SubCommunities[i] = ToSubCommunityResponse(sc)
		}
	}

	return resp
}

// ToSubCommunityResponse converts ent.SubCommunity to response
func ToSubCommunityResponse(sc *ent.SubCommunity) SubCommunityResponse {
	resp := SubCommunityResponse{
		ID:        sc.ID,
		Subject:   sc.Subject,
		CreatedAt: sc.CreatedAt,
		UpdatedAt: sc.UpdatedAt,
	}

	if edges := sc.Edges.Posts; edges != nil {
		resp.PostCount = len(edges)
		resp.Posts = make([]PostListResponse, len(edges))
		for i, p := range edges {
			resp.Posts[i] = ToPostListResponse(p)
		}
	}

	if rc := sc.Edges.RootCommunity; rc != nil {
		resp.RootCommunityID = rc.ID
	}

	return resp
}

// ToPostResponse converts ent.Post to detailed response
func ToPostResponse(p *ent.Post) PostResponse {
	resp := PostResponse{
		ID:        p.ID,
		Name:      p.Name,
		Context:   p.Context,
		ViewCount: p.ViewCount,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}

	if author := p.Edges.Author; author != nil {
		userResp := ToUserResponseFromEnt(author)
		resp.Author = &userResp
	}

	if sc := p.Edges.Subject; sc != nil {
		scResp := ToSubCommunityResponse(sc)
		resp.SubCommunity = &scResp
	}

	return resp
}

// ToPostListResponse converts ent.Post to simplified list response
func ToPostListResponse(p *ent.Post) PostListResponse {
	resp := PostListResponse{
		ID:        p.ID,
		Name:      p.Name,
		ViewCount: p.ViewCount,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}

	if author := p.Edges.Author; author != nil {
		if author.GithubName != nil && *author.GithubName != "" {
			resp.AuthorName = *author.GithubName
		} else {
			resp.AuthorName = author.GithubLogin
		}
	}

	return resp
}

// ToUserResponseFromEnt converts ent.User to minimal user response
func ToUserResponseFromEnt(u *ent.User) UserResponse {
	name := u.GithubLogin
	if u.GithubName != nil && *u.GithubName != "" {
		name = *u.GithubName
	}

	return UserResponse{
		ID:        u.ID,
		Name:      name,
		Login:     u.GithubLogin,
		AvatarURL: u.GithubAvatarURL,
	}
}
