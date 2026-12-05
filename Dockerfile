# syntax=docker/dockerfile:1

# ---- Build stage ----
FROM golang:1.23-alpine AS build
WORKDIR /src

# Copy module files first so dependency download is cached separately from
# source changes (no third-party deps today, but this keeps it cheap later).
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# ---- Runtime stage ----
# Static, non-root image with CA certs and tzdata; no shell or package manager.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server

# Render injects PORT at runtime (default 10000); main.go reads it.
# This default only applies when running the image locally.
ENV PORT=8099
EXPOSE 8099

USER nonroot:nonroot
ENTRYPOINT ["/server"]
