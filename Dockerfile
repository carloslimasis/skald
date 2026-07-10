# Minimal runtime image for skald.
# goreleaser builds the static binary and passes it in as build context;
# this Dockerfile only packages the prebuilt `skald` binary.
FROM gcr.io/distroless/static:nonroot

LABEL org.opencontainers.image.source="https://github.com/carloslimasis/skald"
LABEL org.opencontainers.image.description="Um brag document de linha de comando com TUI elegante."
LABEL org.opencontainers.image.licenses="MIT"

COPY skald /usr/local/bin/skald

USER nonroot:nonroot

ENTRYPOINT ["/usr/local/bin/skald"]
