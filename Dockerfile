FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY vendor/ vendor/
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -o /miberty ./cmd/miberty

FROM scratch
COPY vendor/github.com/go-graphite/go-whisper/LICENCE.txt /licenses/go-whisper.txt
COPY --from=build /miberty /miberty
USER 65532:65532
EXPOSE 8161
ENTRYPOINT ["/miberty"]
CMD ["-listen", ":8161"]
