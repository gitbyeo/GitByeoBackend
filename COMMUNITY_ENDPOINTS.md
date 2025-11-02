# Community API Endpoints

All endpoints have been tested and are working correctly after removing comment functionality.

## Base URL
`/api/community`

## Endpoints

### 1. Root Community (Language) Routes - READ ONLY

#### List all languages
- **GET** `/languages`
- **Response**: List of all programming languages
- **Status**: ✅ Working

#### Get specific language
- **GET** `/languages/:id`
- **Response**: Language details with subcommunities
- **Status**: ✅ Working

---

### 2. SubCommunity (Framework/Library) Routes

#### Create subcommunity
- **POST** `/languages/:rootId/subjects`
- **Body**: `{"subject": "Framework Name"}`
- **Response**: Created subcommunity
- **Status**: ✅ Working

#### Update subcommunity
- **PUT** `/languages/:rootId/subjects/:id`
- **Body**: `{"subject": "Updated Name"}`
- **Response**: Updated subcommunity
- **Status**: ✅ Working

#### Delete subcommunity
- **DELETE** `/languages/:rootId/subjects/:id`
- **Response**: Success message
- **Status**: ✅ Working

---

### 3. Post Routes

#### List posts by subcommunity
- **GET** `/languages/:rootId/subjects/:subjectId/posts`
- **Query Params**: `limit` (default: 20), `offset` (default: 0)
- **Response**: List of posts in the subcommunity
- **Status**: ✅ Working

#### Create post
- **POST** `/languages/:rootId/subjects/:subjectId/posts`
- **Body**: 
  ```json
  {
    "name": "Post Title",
    "context": "Post Content",
    "author_id": "user-uuid"
  }
  ```
- **Response**: Created post
- **Status**: ✅ Working

#### Get specific post
- **GET** `/posts/:id`
- **Response**: Post details with author and subcommunity
- **Note**: Increments view count on each request
- **Status**: ✅ Working

#### Update post
- **PUT** `/posts/:id`
- **Body**: 
  ```json
  {
    "name": "Updated Title",
    "context": "Updated Content",
    "author_id": "user-uuid"
  }
  ```
- **Response**: Updated post
- **Authorization**: Only post author can update
- **Status**: ✅ Working

#### Delete post
- **DELETE** `/posts/:id`
- **Body**: 
  ```json
  {
    "author_id": "user-uuid"
  }
  ```
- **Response**: Success message
- **Authorization**: Only post author can delete
- **Status**: ✅ Working

---

## Test Results

All 10 endpoint tests passed successfully:

```
✅ TestListRootCommunities
✅ TestGetRootCommunity
✅ TestCreateSubCommunity
✅ TestUpdateSubCommunity
✅ TestDeleteSubCommunity
✅ TestListPostsBySubCommunity
✅ TestGetPost
✅ TestCreatePost
✅ TestUpdatePost
✅ TestDeletePost
```

## Changes Made

- ✅ Removed all comment/answer functionality
- ✅ Cleaned up presenter to remove comment references
- ✅ Removed comment operations from repository
- ✅ Deleted ent comment schema and generated files
- ✅ Updated test script to remove comment tests
- ✅ All endpoints compile and pass unit tests

## Notes

- Language (RootCommunity) creation/deletion should be done by admins via database seeding
- Post and subcommunity operations require proper authorization (author_id verification)
- View count is automatically incremented when getting a post
