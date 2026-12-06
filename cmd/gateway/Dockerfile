FROM golang:1.27.1-trixie AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /bin/gateway ./cmd/gateway \
    && mkdir -p /runtime/uploads

FROM scratch
COPY --from=build /bin/gateway /gateway
COPY --from=build --chown=65532:65532 /runtime/ /tmp/
USER 65532:65532
ENV TMPDIR=/tmp/uploads
ENTRYPOINT ["/gateway"]
