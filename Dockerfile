# Build static binary (SQLite via pure Go driver; no CGO).
FROM golang:1.22-alpine AS build
RUN apk add --no-cache git
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /hub ./cmd/hub

FROM alpine:3.20
RUN adduser -D -H -u 10001 hub
USER hub
COPY --from=build /hub /hub
EXPOSE 8080
ENTRYPOINT ["/hub"]
