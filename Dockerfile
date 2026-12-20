FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY vendor/ vendor/
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -o /miberty ./cmd/miberty

RUN mkdir -p /data/whisper && chmod 700 /data/whisper

FROM build AS poll-build
RUN CGO_ENABLED=0 go build -trimpath -o /miberty-poll ./cmd/miberty-poll

FROM alpine:3.23 AS collector
RUN apk add --no-cache net-snmp-tools
COPY vendor/github.com/go-graphite/go-whisper/LICENCE.txt /licenses/go-whisper.txt
COPY --from=poll-build /miberty-poll /miberty-poll
COPY --from=build --chown=65532:65532 /data/ /data/
USER 65532:65532
ENTRYPOINT ["/miberty-poll"]

FROM scratch
COPY --from=build --chown=65532:65532 /data/ /data/
COPY vendor/github.com/go-graphite/go-whisper/LICENCE.txt /licenses/go-whisper.txt
COPY --from=build /miberty /miberty
USER 65532:65532
EXPOSE 8161
ENTRYPOINT ["/miberty"]
CMD ["-listen", ":8161"]
