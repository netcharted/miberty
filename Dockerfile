FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY vendor/ vendor/
COPY cmd/ cmd/
COPY internal/ internal/
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags "-X main.version=$VERSION" -o /miberty ./cmd/miberty
RUN mkdir -p /data/whisper && chmod 700 /data/whisper

FROM scratch
COPY --from=build --chown=65532:65532 /data/ /data/
COPY vendor/github.com/go-graphite/go-whisper/LICENCE.txt /licenses/go-whisper.txt
COPY vendor/github.com/gosnmp/gosnmp/LICENSE /licenses/gosnmp.txt
COPY --from=build /miberty /miberty
USER 65532:65532
EXPOSE 8161
ENTRYPOINT ["/miberty"]
CMD ["-listen", ":8161", "-config", "/config", "-db", "/data/whisper"]
