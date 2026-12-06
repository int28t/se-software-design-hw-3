FROM golang:1.27.1-trixie AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /bin/analyze ./cmd/analyze \
    && mkdir -p /state/reports

FROM scratch
COPY --from=build /bin/analyze /analyze
COPY --from=build --chown=65532:65532 /state/ /data/
USER 65532:65532
ENTRYPOINT ["/analyze"]
