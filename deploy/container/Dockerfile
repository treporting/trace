#
# One image with viewer-trace, reporter-trace and mcp-trace in it, for one
# demo at one address. From the root of trace, the build context:
#
#	docker image build -t trace-demo -f deploy/container/Dockerfile \
#	  --build-arg REVISION=$(sh reporter/cmd/reporter-trace/revision.sh) \
#	  --build-arg TAG=$(sh reporter/cmd/reporter-trace/tag.sh) \
#	  --build-arg BUILT=$(date -u +%Y-%m-%dT%H:%MZ) \
#	  --build-arg VIEWER_BUILD=$(git rev-list --count HEAD) .
#
#	and run, e.g. with the memory of a free instance:
#
#	docker run --rm -p 8187:80 --memory 512m trace-demo
#
#	The four build args say what is running, as in reporter/docker-compose.yml:
#	/api/v1/version answers the first three, the viewer shows the fourth.
#	TAG is empty where the build is made of no library.
#
#	The context is the root of trace, because go.mod is there. The
#	.dockerignore of the root keeps the viewer out, which this image needs;
#	Dockerfile.dockerignore beside this file is the one docker reads for it.
#
#	The three stages are viewer/Dockerfile, reporter/Dockerfile and
#	mcp/Dockerfile put end to end. Their comments say why each line is as it
#	is and are not repeated here; what is written below is what differs.
#

#
# stage: build the viewer
#
#	viewer/Dockerfile, with the paths moved because the context is the root
#
FROM node:24-alpine AS viewer

WORKDIR /app
ENV PATH /app/node_modules/.bin:$PATH

COPY viewer/package*.json .
COPY viewer/webpack.config.js .
RUN npm ci --no-audit --no-fund

COPY viewer/src ./src
COPY viewer/dist ./dist
ARG VIEWER_BUILD=
ENV VIEWER_BUILD=$VIEWER_BUILD
RUN npm run build
RUN gzip -9 dist/trace.js

#
# stage: build the reporter and the mcp server
#
#	CGO off, unlike reporter/Dockerfile: the demo answers from data generated
#	at start (-synthetic), and the sqlite driver, the one thing that needs C,
#	is never opened. A static binary needs no libc of its own beside nginx.
#
FROM golang:1.25-alpine AS api

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG REVISION=unknown
ARG TAG=
ARG BUILT=unknown
ENV CGO_ENABLED=0 GOOS=linux
RUN go build \
	-ldflags="-s -w \
		-X github.com/treporting/trace/reporter/routers.revision=${REVISION} \
		-X github.com/treporting/trace/reporter/routers.tag=${TAG} \
		-X github.com/treporting/trace/reporter/routers.built=${BUILT}" \
	-o /bin/server ./reporter/cmd/reporter-trace
RUN go build -ldflags="-s -w" -o /bin/mcp-trace ./mcp/cmd/mcp-trace

#
# stage: nginx with the reporter and the mcp server beside it
#
#	The nginx of viewer/Dockerfile. busybox mkpasswd is in it, which the
#	password of entrypoint.sh needs.
#
FROM nginx:1.30-alpine-slim

COPY deploy/container/nginx.conf /etc/nginx/
COPY deploy/container/entrypoint.sh /entrypoint.sh

#	the file nginx.conf includes for the password, written by the entrypoint
#	on every start; here as well, because an include of a missing file stops
#	nginx, and a container started with another entrypoint would not serve
RUN : > /etc/nginx/auth.conf

#	the timezone and the certificates, which the nginx image does not carry
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app
COPY --from=api /bin/server .
COPY --from=api /bin/mcp-trace .

WORKDIR /usr/share/nginx/html
RUN rm -rf ./*
COPY --from=viewer /app/dist .

#	the port nginx listens on; the reporter and mcp-trace are on the loopback
EXPOSE 80

ENTRYPOINT ["/entrypoint.sh"]
