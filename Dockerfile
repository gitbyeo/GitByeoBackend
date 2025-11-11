# Dockerfile

# 1. 빌드 스테이지
# Go 소스 코드를 빌드하여 실행 파일을 생성합니다.
FROM golang:1.24-alpine AS builder

# 작업 디렉토리 설정
WORKDIR /app

# 의존성 관리를 위해 go.mod와 go.sum을 먼저 복사합니다.
# 소스 코드가 변경되지 않으면 Docker는 이 레이어를 캐시하여 빌드 시간을 단축합니다.
COPY go.mod go.sum ./
RUN go mod tidy
RUN go mod download

# 나머지 소스 코드를 복사합니다.
COPY . .

# 애플리케이션을 빌드합니다.
# CGO_ENABLED=0: CGo 비활성화 (정적 바이너리 생성에 도움)
# GOOS=linux: Linux 환경용으로 빌드
# -o /app/main: 빌드 결과물(실행 파일)의 경로와 이름 지정
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/main ./api/main.go

# 2. 실행 스테이지
# 빌드된 실행 파일을 가벼운 이미지로 옮겨 최종 이미지를 생성합니다.
FROM alpine:latest

# 작업 디렉토리 설정
WORKDIR /app

# 빌드 스테이지에서 생성된 실행 파일을 복사합니다.
COPY --from=builder /app/main .

# 애플리케이션이 8000번 포트를 사용하도록 설정합니다.
EXPOSE 8000

# 컨테이너가 시작될 때 실행될 명령어를 지정합니다.
ENTRYPOINT ["./main"]
