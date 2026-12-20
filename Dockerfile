FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -o /miberty ./cmd/miberty

FROM scratch
COPY --from=build /miberty /miberty
USER 65532:65532
EXPOSE 8161
ENTRYPOINT ["/miberty"]
CMD ["-listen", ":8161"]
