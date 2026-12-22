# syntax=docker/dockerfile:1.7
# TODO Service image (CI-4). Build context: repository root, so the go.work
# workspace and the shared contracts module are available.
#   docker build -f services/todo/Dockerfile -t todo-management/todo:dev .

FROM golang:1.25-bookworm AS build
ENV GOTOOLCHAIN=local CGO_ENABLED=0 GOOS=linux
WORKDIR /src
# Module files first, so dependency downloads are cached separately from source.
COPY go.work go.work.sum ./
COPY contracts/go.mod contracts/go.sum* contracts/
COPY services/auth/go.mod services/auth/go.sum services/auth/
COPY services/todo/go.mod services/todo/go.sum services/todo/
COPY tests/e2e/go.mod tests/e2e/go.sum* tests/e2e/
COPY tools/agent-token/go.mod tools/agent-token/go.sum* tools/agent-token/
RUN --mount=type=cache,target=/go/pkg/mod \
    cd services/todo && go mod download
COPY contracts/ contracts/
COPY services/todo/ services/todo/
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd services/todo && go build -trimpath -ldflags="-s -w" -o /out/todo ./cmd/todo
# Writable data directory for the SQLite file, owned by the distroless nonroot user.
RUN mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
LABEL org.opencontainers.image.source="https://github.com/sohamnagare17/todo-management" \
      org.opencontainers.image.description="TODO Service"
COPY --from=build --chown=65532:65532 /out/data /data
COPY --from=build /out/todo /usr/local/bin/todo
ENV DB_PATH=/data/todo.db PORT=8080
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/todo"]
