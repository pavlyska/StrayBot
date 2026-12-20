FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY main.go commands.go sync.go ./
COPY cogs ./cogs
COPY internal ./internal
COPY assets ./assets
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o /stray .
FROM alpine:3.23
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /stray .
COPY lang ./lang
COPY emojis.conf ./
USER 65532
ENTRYPOINT ["/app/stray"]
