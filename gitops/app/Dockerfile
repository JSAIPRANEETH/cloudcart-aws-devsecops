# syntax=docker/dockerfile:1.7
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/cloudcart ./cmd/server

FROM scratch
COPY --from=build /out/cloudcart /cloudcart
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/cloudcart"]
