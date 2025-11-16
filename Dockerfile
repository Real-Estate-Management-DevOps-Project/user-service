FROM golang:1.24-bookworm AS build
WORKDIR /src

# Copy dependency files first to leverage build cache
COPY go.mod go.sum ./

# Update system packages, install git only for downloading modules, then remove it
RUN apk update && apk upgrade --no-cache && \
    apk add --no-cache git && \
    go mod download && \
    apk del git

# Copy the rest of the source and build a statically linked binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags='-s -w' -o /user-service ./

FROM scratch
COPY --from=build /user-service /user-service
EXPOSE 8080
ENTRYPOINT ["/user-service"]
