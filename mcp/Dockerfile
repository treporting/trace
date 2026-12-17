#
# docker compose -f docker-compose.yml -f docker-compose.sqlite.yml build, from reporter/
#
#	or by hand, from the root of trace, because that is the build context:
#	docker build -f mcp/Dockerfile -t mcp-trace .
#
#	The context is the root, not this directory: go.mod lives there.
#	.dockerignore at the root keeps the viewer and .git out.
#
#	mcp-trace answers over http in its container, at the address -http names;
#	the command of the compose file gives it, with the reporter it asks and
#	the organization and viewer it names.
#
# @implements SR_18@1.1.1
#

#
# stage: build the server
#
#	Pinned to the go directive of go.mod, as reporter/Dockerfile is. No CGO:
#	mcp-trace reads no database, only the reporter over http.
FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=0 GOOS=linux
RUN go build -ldflags="-s -w" -o /bin/mcp-trace ./mcp/cmd/mcp-trace

#
# stage: the image, the binary alone
#
FROM alpine:3.24

WORKDIR /app
COPY --from=builder /bin/mcp-trace .
EXPOSE 8080
CMD ["/app/mcp-trace"]
