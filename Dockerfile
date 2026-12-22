# --- build ---
FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/...

# --- goose миграции ---
FROM golang:1.26-alpine AS goose
ARG GOOSE_VERSION=v3.30.2
RUN CG0_ENABLED=0 go install github.com/pressly/goose/v3/cmd/goose@${GOOSE_VERSION}

FROM alpine:3.22 AS migrate
COPY --from=goose /go/bin/goose /usr/local/bin/goose
COPY db/migrations /migrations
ENTRYPOINT ["goose", "-dir", "/migrations", "up"]

# --- runtime ---
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/ /app/
ENV HTTP_ADDR=:8081
EXPOSE 8081
ENTRYPOINT ["/app/server"]
