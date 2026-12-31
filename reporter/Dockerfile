#
# docker compose -f docker-compose.yml build
#
#	or by hand, from the root of trace, because that is the build context:
#	docker build -f reporter/Dockerfile -t reporter-trace .
#
#	The context is the root, not this directory: go.mod lives there and
#	reporter-trace imports the storage and the generator of trace from it.
#	.dockerignore at the root keeps the viewer and .git out.
#
#	reporter-trace answers its api under /api/v1 from one source, chosen by
#	the command docker-compose.yml or an overlay gives it: data generated at
#	startup (-synthetic), the json file they were written to (-fd), a sqlite
#	file (-sqlite) or a gel branch (-fo).
#
# @implements SR_48@2.2.1, SR_97@2.1.1
#

#
# stage: build the api
#
#	Pinned to the go directive of go.mod. The image sets GOTOOLCHAIN=local, so
#	unlike a developer machine it cannot fetch the toolchain go.mod asks for;
#	a base that is too old stops at `go mod download`. Raising the go line
#	means raising this too.
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git ca-certificates gcc musl-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
#
#	CGO for the sqlite driver
#
#	The driver of -sqlite is C, compiled with gcc and musl-dev above. A binary
#	built without CGO starts and fails only when it opens the file.
#
#	-s -w drops the symbol table and the DWARF info.
#
#	-X stamps the revision, the tag and the build time into the binary, which
#	/api/v1/version answers and the viewer shows at its foot. The revision
#	and the time are "unknown" where nothing is passed, so a build without
#	them says so; the tag is empty, as for a build made of no library.
#
#	They have to be passed in: .git is not in the context, so go's own vcs
#	stamping finds no repository here. docker-compose.yml reads them from the
#	environment; the command is in its header.
ARG REVISION=unknown
ARG TAG=
ARG BUILT=unknown
ENV CGO_ENABLED=1 GOOS=linux
RUN go build \
	-ldflags="-s -w \
		-X github.com/treporting/trace/reporter/routers.revision=${REVISION} \
		-X github.com/treporting/trace/reporter/routers.tag=${TAG} \
		-X github.com/treporting/trace/reporter/routers.built=${BUILT}" \
	-o /bin/server ./reporter/cmd/reporter-trace

#
# stage: the image, the binary alone
#
#	Pinned to the alpine release the builder is built on - golang:1.25-alpine
#	is alpine 3.24: the server is linked with CGO_ENABLED=1 and carries the
#	builder's musl, so these two have to agree.
FROM alpine:3.24

WORKDIR /app
COPY --from=builder /bin/server .
# the timezone and the CA certificates
RUN apk --no-cache add ca-certificates tzdata
EXPOSE 8080
CMD ["/app/server"]
