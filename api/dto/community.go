package dto

// CreateRootCommunityRequest request body
type CreateRootCommunityRequest struct {
	Language string `json:"language"`
}

// CreateSubCommunityRequest request body
type CreateSubCommunityRequest struct {
	Subject string `json:"subject"`
}

// CreatePostRequest request body
type CreatePostRequest struct {
	Content string `json:"content"`
}

// CreateCommentRequest request body
type CreateCommentRequest struct {
	Content string `json:"content"`
}

// CreateReplyRequest request body for creating a reply to a comment
type CreateReplyRequest struct {
	Content string `json:"content"`
}
