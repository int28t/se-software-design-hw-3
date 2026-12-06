FROM golang:1.27.1-trixie AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /bin/store ./cmd/store \
    && mkdir -p /state/artifacts

FROM scratch
COPY --from=build /bin/store /store
COPY --from=build --chown=65532:65532 /state/ /data/
USER 65532:65532
ENTRYPOINT ["/store"]
