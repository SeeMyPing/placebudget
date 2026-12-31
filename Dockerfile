# Production image: the program alone, without a shell or root.
# Digests make builds reproducible; Dependabot keeps them up to date.
FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /placebudget ./cmd/placebudget

# Static distroless brings what the binary lacks: CA certificates and time zones.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /placebudget /placebudget
# Numeric, so that an orchestrator can verify that it is not root.
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/placebudget"]
