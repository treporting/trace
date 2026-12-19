#
# docker image build --build-arg VIEWER_BUILD=$(git rev-list --count HEAD) -t viewer-trace .
#

#
# stage: build react-app
#
FROM node:24-alpine AS builder

WORKDIR /app
# add `/app/node_modules/.bin` to $PATH
ENV PATH /app/node_modules/.bin:$PATH
# install dependencies
#
#	package*.json is both files: package.json and the committed lock.
#
#	npm ci, not npm install. It installs exactly the tree package-lock.json
#	records and fails when the two disagree, so the image is the same one on
#	any day and any machine. `npm install` resolved the caret ranges afresh
#	every build - that is how a build with no change on our side broke, see
#	.gitignore next to this file.
#
#	Not --silent: it hid the actual npm error and left "exit code: 1" as the
#	whole diagnosis.
COPY package*.json .
COPY webpack.config.js .
RUN npm ci --no-audit --no-fund
# copy source and static files
COPY ./src ./src
COPY ./dist ./dist
# build
#	the build's own number, into the bundle
#
#	VIEWER_BUILD is `git rev-list --count HEAD`, read by webpack's DefinePlugin
#	and shown in the band and at the foot. It was written into app-maturity.js
#	by hand until 2026-10-10. An empty one leaves "unknown" in the page, which
#	is what the api answers for an unstamped build - a number nobody set is
#	worse than none.
#
#	git cannot be read in here: the context is this directory, and .git is one
#	level above it. The command at the head of this file passes the value.
ARG VIEWER_BUILD=
ENV VIEWER_BUILD=$VIEWER_BUILD
RUN npm run build

#	the source map is for the object code report and not for the page
RUN rm -f dist/*.map

#	the bundle is shipped packed, and only packed - see nginx.conf for
#	gzip_static
RUN gzip -9 dist/maturity.js
# tells Docker which network port your container listens on 
# also defined at starting webpack
#EXPOSE 3000
# start app
#CMD ["npm", "run", "dev"] 

#
# stage: copy *.js to served by nginx
#
#	Pinned to a stable minor, not to the "stable" tag, which moves. 1.19.0 was
#	from June 2020 and stood here until 2026-08-25; this container is the only
#	thing in the stack that opens a port outward.
#
#	-alpine because this stage only copies static files in and serves them, so
#	nothing here needs a debian base - and the image drops from ~97 MB to a
#	fraction of it.
#
#	-slim on top of that, since 2026-10-09: 12.7 MB against 62.3 MB, and
#	`nginx -V` prints the same sixteen http modules in both. The difference is
#	four packages of dynamic modules - xslt, geoip, image-filter, njs - and
#	nothing here loads a module.
FROM nginx:1.30-alpine-slim

# copy Nginx configuration file to the container
COPY nginx.conf /etc/nginx/
#
WORKDIR /usr/share/nginx/html
RUN rm -rf ./*
# copy hosted files from build stage before
COPY --from=builder /app/dist .

EXPOSE 80
ENTRYPOINT ["nginx", "-g", "daemon off;"]
