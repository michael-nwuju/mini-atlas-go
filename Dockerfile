# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS base
WORKDIR /app
COPY go.mod .
RUN go mod download
COPY . .

FROM base AS router
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/router ./cmd/router

FROM base AS shard
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/shard ./cmd/shard

FROM base AS controlplane
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/controlplane ./cmd/controlplane

FROM gcr.io/distroless/base-debian12 AS router-run
COPY --from=router /out/router /router
USER nonroot:nonroot
ENTRYPOINT ["/router"]

FROM gcr.io/distroless/base-debian12 AS shard-run
COPY --from=shard /out/shard /shard
USER nonroot:nonroot
ENTRYPOINT ["/shard"]

FROM gcr.io/distroless/base-debian12 AS controlplane-run
COPY --from=controlplane /out/controlplane /controlplane
USER nonroot:nonroot
ENTRYPOINT ["/controlplane"]


