#!/bin/bash

# 커뮤니티 API 테스트 스크립트
BASE_URL="http://localhost:3030/api/community"

echo "=== 커뮤니티 API 테스트 시작 ==="
echo ""

# 색상 정의
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 1. 모든 언어 조회 (마이그레이션 시 자동 생성됨)
echo -e "${BLUE}1. 언어(Language) 조회 테스트${NC}"
echo "언어는 마이그레이션 시 자동으로 생성되며, 사용자가 생성/삭제할 수 없습니다."
echo "모든 언어 조회 중..."
LANGUAGES_RESPONSE=$(curl -s $BASE_URL/languages)
echo $LANGUAGES_RESPONSE | jq '.'

# Go 언어 ID 찾기
GO_LANG_ID=$(echo $LANGUAGES_RESPONSE | jq -r '.data[] | select(.language == "Go") | .id')
if [ -z "$GO_LANG_ID" ] || [ "$GO_LANG_ID" == "null" ]; then
  echo -e "${RED}✗ Go 언어를 찾을 수 없습니다. 마이그레이션을 먼저 실행하세요.${NC}"
  exit 1
fi
echo -e "${GREEN}✓ Go 언어 발견 (ID: $GO_LANG_ID)${NC}"
echo ""

# JavaScript 언어 ID 찾기
JS_LANG_ID=$(echo $LANGUAGES_RESPONSE | jq -r '.data[] | select(.language == "JavaScript") | .id')
if [ -z "$JS_LANG_ID" ] || [ "$JS_LANG_ID" == "null" ]; then
  echo -e "${RED}✗ JavaScript 언어를 찾을 수 없습니다.${NC}"
  exit 1
fi
echo -e "${GREEN}✓ JavaScript 언어 발견 (ID: $JS_LANG_ID)${NC}"
echo ""

# 2. 특정 언어 조회
echo -e "${BLUE}2. 특정 언어 조회${NC}"
curl -s $BASE_URL/languages/$GO_LANG_ID | jq '.'
echo ""

# 3. 서브커뮤니티 (프레임워크/라이브러리) 생성
echo -e "${BLUE}3. 서브커뮤니티 생성 테스트${NC}"
echo "Go에 Gin 프레임워크 추가 중..."
RESPONSE=$(curl -s -X POST $BASE_URL/languages/$GO_LANG_ID/subjects \
  -H "Content-Type: application/json" \
  -d '{"subject": "Gin"}')
echo $RESPONSE | jq '.'
GIN_SUB_ID=$(echo $RESPONSE | jq -r '.data.id')
echo -e "${GREEN}✓ Gin 서브커뮤니티 생성됨 (ID: $GIN_SUB_ID)${NC}"
echo ""

echo "Go에 Fiber 프레임워크 추가 중..."
RESPONSE=$(curl -s -X POST $BASE_URL/languages/$GO_LANG_ID/subjects \
  -H "Content-Type: application/json" \
  -d '{"subject": "Fiber"}')
echo $RESPONSE | jq '.'
FIBER_SUB_ID=$(echo $RESPONSE | jq -r '.data.id')
echo -e "${GREEN}✓ Fiber 서브커뮤니티 생성됨 (ID: $FIBER_SUB_ID)${NC}"
echo ""

echo "JavaScript에 React 추가 중..."
RESPONSE=$(curl -s -X POST $BASE_URL/languages/$JS_LANG_ID/subjects \
  -H "Content-Type: application/json" \
  -d '{"subject": "React"}')
echo $RESPONSE | jq '.'
REACT_SUB_ID=$(echo $RESPONSE | jq -r '.data.id')
echo -e "${GREEN}✓ React 서브커뮤니티 생성됨 (ID: $REACT_SUB_ID)${NC}"
echo ""

# 4. Go 언어 조회 - 모든 서브커뮤니티와 게시글 포함
echo -e "${BLUE}4. Go 언어의 모든 정보 조회 (서브커뮤니티 + 게시글)${NC}"
echo "서브커뮤니티는 언어 조회 시 자동으로 포함됩니다."
curl -s $BASE_URL/languages/$GO_LANG_ID | jq '.'
echo ""

# 5. 서브커뮤니티 수정
echo -e "${BLUE}5. 서브커뮤니티 수정 테스트${NC}"
echo "Gin → Gin Framework로 변경 중..."
RESPONSE=$(curl -s -X PUT $BASE_URL/languages/$GO_LANG_ID/subjects/$GIN_SUB_ID \
  -H "Content-Type: application/json" \
  -d '{"subject": "Gin Framework"}')
echo $RESPONSE | jq '.'
echo -e "${GREEN}✓ 서브커뮤니티 수정됨${NC}"
echo ""

# 6. 사용자 확인 (게시글 작성을 위해)
echo -e "${BLUE}6. 사용자 확인${NC}"
echo "게시글을 작성하려면 실제 사용자 UUID가 필요합니다."
echo "사용자 목록 조회 중..."
USER_RESPONSE=$(curl -s http://localhost:3030/api/users)
echo $USER_RESPONSE | jq '.'

# 사용자가 있는지 확인
USER_COUNT=$(echo $USER_RESPONSE | jq '.data | length')
if [ "$USER_COUNT" -eq 0 ]; then
  echo -e "${RED}✗ 사용자가 없습니다. 게시글 테스트를 건너뜁니다.${NC}"
  echo -e "${RED}  GitHub OAuth 인증을 통해 먼저 사용자를 생성하세요.${NC}"
  echo ""
else
  USER_UUID=$(echo $USER_RESPONSE | jq -r '.data[0].id')
  echo -e "${GREEN}✓ 사용자 발견 (UUID: $USER_UUID)${NC}"
  echo ""

  # 7. 게시글 작성
  echo -e "${BLUE}7. 게시글 작성 테스트${NC}"
  echo "Gin 커뮤니티에 게시글 작성 중..."
  RESPONSE=$(curl -s -X POST $BASE_URL/languages/$GO_LANG_ID/subjects/$GIN_SUB_ID/posts \
    -H "Content-Type: application/json" \
    -d "{
      \"name\": \"Gin에서 미들웨어 사용 방법\",
      \"context\": \"Gin 프레임워크에서 커스텀 미들웨어를 구현하고 싶습니다. 어떻게 해야 하나요?\",
      \"author_id\": \"$USER_UUID\"
    }")
  echo $RESPONSE | jq '.'
  POST_ID=$(echo $RESPONSE | jq -r '.data.id')

  if [ "$POST_ID" != "null" ]; then
    echo -e "${GREEN}✓ 게시글 작성됨 (ID: $POST_ID)${NC}"
    echo ""

    # 8. 게시글 조회 (조회수 증가)
    echo -e "${BLUE}8. 게시글 조회 (조회수 증가)${NC}"
    curl -s $BASE_URL/posts/$POST_ID | jq '.'
    echo ""

    # 9. 게시글 목록 조회
    echo -e "${BLUE}9. 게시글 목록 조회${NC}"
    curl -s "$BASE_URL/languages/$GO_LANG_ID/subjects/$GIN_SUB_ID/posts?limit=10&offset=0" | jq '.'
    echo ""

    # 10. 게시글 수정
    echo -e "${BLUE}10. 게시글 수정 테스트${NC}"
    RESPONSE=$(curl -s -X PUT $BASE_URL/posts/$POST_ID \
      -H "Content-Type: application/json" \
      -d '{
        "name": "Gin에서 미들웨어 사용 방법 (수정됨)",
        "context": "Gin 프레임워크에서 커스텀 미들웨어를 구현하는 방법입니다. 예제 코드를 추가했습니다."
      }')
    echo $RESPONSE | jq '.'
    echo -e "${GREEN}✓ 게시글 수정됨${NC}"
    echo ""
  else
    echo -e "${RED}✗ 게시글 작성 실패${NC}"
    echo ""
  fi
fi

# 11. 전체 언어 및 서브커뮤니티 구조 확인
echo -e "${BLUE}11. 전체 커뮤니티 구조 확인${NC}"
curl -s $BASE_URL/languages | jq '.'
echo ""

echo -e "${GREEN}=== 테스트 완료! ===${NC}"
