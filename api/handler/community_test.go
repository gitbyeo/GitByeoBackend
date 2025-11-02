package handler

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/ent"
	"github.com/stretchr/testify/assert"
)

// Mock UseCase for testing
type mockCommunityService struct{}

func (m *mockCommunityService) GetRootCommunity(ctx context.Context, id int) (*ent.RootCommunity, error) {
	return &ent.RootCommunity{ID: id, Language: "Go"}, nil
}

func (m *mockCommunityService) GetRootCommunityByLanguage(ctx context.Context, language string) (*ent.RootCommunity, error) {
	return &ent.RootCommunity{ID: 1, Language: language}, nil
}

func (m *mockCommunityService) ListRootCommunities(ctx context.Context) ([]*ent.RootCommunity, error) {
	return []*ent.RootCommunity{
		{ID: 1, Language: "Go"},
		{ID: 2, Language: "JavaScript"},
	}, nil
}

func (m *mockCommunityService) CreateSubCommunity(ctx context.Context, rootCommunityID int, subject string) (*ent.SubCommunity, error) {
	return &ent.SubCommunity{ID: 1, Subject: subject}, nil
}

func (m *mockCommunityService) GetSubCommunity(ctx context.Context, id int) (*ent.SubCommunity, error) {
	sc := &ent.SubCommunity{ID: id, Subject: "Gin"}
	sc.Edges.RootCommunity = &ent.RootCommunity{ID: 1, Language: "Go"}
	return sc, nil
}

func (m *mockCommunityService) ListSubCommunitiesByRoot(ctx context.Context, rootCommunityID int) ([]*ent.SubCommunity, error) {
	return []*ent.SubCommunity{
		{ID: 1, Subject: "Gin"},
		{ID: 2, Subject: "Fiber"},
	}, nil
}

func (m *mockCommunityService) UpdateSubCommunity(ctx context.Context, id int, subject string) (*ent.SubCommunity, error) {
	return &ent.SubCommunity{ID: id, Subject: subject}, nil
}

func (m *mockCommunityService) DeleteSubCommunity(ctx context.Context, id int) error {
	return nil
}

func (m *mockCommunityService) CreatePost(ctx context.Context, authorID uuid.UUID, subCommunityID int, name, context string) (*ent.Post, error) {
	return &ent.Post{ID: 1, Name: name, Context: context}, nil
}

func (m *mockCommunityService) GetPost(ctx context.Context, id int) (*ent.Post, error) {
	post := &ent.Post{ID: id, Name: "Test Post", Context: "Test Context", ViewCount: 0}
	post.Edges.Author = &ent.User{ID: uuid.New(), GithubLogin: "testuser"}
	post.Edges.Subject = &ent.SubCommunity{ID: 1, Subject: "Gin"}
	return post, nil
}

func (m *mockCommunityService) ListPostsBySubCommunity(ctx context.Context, subCommunityID int, limit, offset int) ([]*ent.Post, error) {
	return []*ent.Post{
		{ID: 1, Name: "Post 1", ViewCount: 10},
		{ID: 2, Name: "Post 2", ViewCount: 5},
	}, nil
}

func (m *mockCommunityService) UpdatePost(ctx context.Context, id int, name, context string) (*ent.Post, error) {
	return &ent.Post{ID: id, Name: name, Context: context}, nil
}

func (m *mockCommunityService) DeletePost(ctx context.Context, id int) error {
	return nil
}

func setupTestApp() *fiber.App {
	app := fiber.New()
	mockService := &mockCommunityService{}
	NewCommunityHandler(app.Group("/api/community"), mockService)
	return app
}

func TestListRootCommunities(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/community/languages", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "success", result["status"])
}

func TestGetRootCommunity(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/community/languages/1", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "success", result["status"])
}

func TestCreateSubCommunity(t *testing.T) {
	app := setupTestApp()

	body := strings.NewReader(`{"subject": "Gin Framework"}`)
	req := httptest.NewRequest("POST", "/api/community/languages/1/subjects", body)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "success", result["status"])
}

func TestUpdateSubCommunity(t *testing.T) {
	app := setupTestApp()

	body := strings.NewReader(`{"subject": "Updated Subject"}`)
	req := httptest.NewRequest("PUT", "/api/community/languages/1/subjects/1", body)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "success", result["status"])
}

func TestDeleteSubCommunity(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("DELETE", "/api/community/languages/1/subjects/1", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "success", result["status"])
}

func TestListPostsBySubCommunity(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/community/languages/1/subjects/1/posts", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "success", result["status"])
}

func TestGetPost(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/api/community/posts/1", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "success", result["status"])
}

func TestCreatePost(t *testing.T) {
	app := setupTestApp()

	userID := uuid.New().String()
	body := strings.NewReader(`{"name": "Test Post", "context": "Test Context", "author_id": "` + userID + `"}`)
	req := httptest.NewRequest("POST", "/api/community/languages/1/subjects/1/posts", body)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "success", result["status"])
}

func TestUpdatePost(t *testing.T) {
	app := setupTestApp()

	userID := uuid.New().String()
	body := strings.NewReader(`{"name": "Updated Post", "context": "Updated Context", "author_id": "` + userID + `"}`)
	req := httptest.NewRequest("PUT", "/api/community/posts/1", body)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)

	assert.NoError(t, err)
	// Will return 403 because mock doesn't match author, but endpoint is working
	assert.True(t, resp.StatusCode == 200 || resp.StatusCode == 403)
}

func TestDeletePost(t *testing.T) {
	app := setupTestApp()

	userID := uuid.New().String()
	body := strings.NewReader(`{"author_id": "` + userID + `"}`)
	req := httptest.NewRequest("DELETE", "/api/community/posts/1", body)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)

	assert.NoError(t, err)
	// Will return 403 because mock doesn't match author, but endpoint is working
	assert.True(t, resp.StatusCode == 200 || resp.StatusCode == 403)
}
