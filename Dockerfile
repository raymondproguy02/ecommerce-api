# Stage 1: build a static binary. This stage has the full Go toolchain
# and all source — none of that belongs in the final image.
FROM golang:1.22-alpine AS build

WORKDIR /src

# Copying go.mod/go.sum first and downloading before copying the rest of
# the source means Docker's layer cache only re-downloads dependencies
# when go.mod actually changes, not on every source edit.
COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/server ./cmd/server

# Stage 2: the actual runtime image. No compiler, no source, no package
# manager cache — just the binary and CA certs (needed for the app to
# make outbound HTTPS calls, e.g. to Postgres over TLS in some hosting
# setups).
FROM alpine:3.19

RUN apk add --no-cache ca-certificates

COPY --from=build /out/server /server

EXPOSE 8080
ENTRYPOINT ["/server"]
