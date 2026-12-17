#!/bin/sh
#
#	Three processes in one container: reporter-trace, mcp-trace that asks
#	it, and the nginx in front of both - one address and one thing to start.
#	The reporter and mcp-trace bind the loopback, so neither is on the public
#	port; in docker compose they bind 0.0.0.0, because there nginx is another
#	container.
#
set -eu

#	the port nginx listens on, from PORT where the host names one
#
#	nginx reads no environment from its configuration, so it is written in
#	before nginx starts. render, for one, hands the port in PORT.
PORT="${PORT:-80}"
sed -i "s/^\( *\)listen  *80;/\1listen ${PORT};/" /etc/nginx/nginx.conf
echo "entrypoint: nginx listens on ${PORT}"

#	a password in front of the pages, only where the host asks for one
#
#	Off unless both DEMO_USER and DEMO_PASSWORD are set: the data are
#	synthetic, so it is a choice and not a default.
#
#	busybox mkpasswd, which this image has, writes the crypt(3) hash nginx
#	reads. The password reaches it on stdin and not as an argument, so it
#	does not stand in the process list.
if [ -n "${DEMO_USER:-}" ] && [ -n "${DEMO_PASSWORD:-}" ]; then

	hash=$(printf '%s' "$DEMO_PASSWORD" | mkpasswd -P 0 -m sha512)
	printf '%s:%s\n' "$DEMO_USER" "$hash" > /etc/nginx/htpasswd

	#	readable by the workers, which do not run as root
	chown root:nginx /etc/nginx/htpasswd
	chmod 640 /etc/nginx/htpasswd

	cat > /etc/nginx/auth.conf <<-CONF
		auth_basic           "treporting demo";
		auth_basic_user_file /etc/nginx/htpasswd;
	CONF
	echo "entrypoint: password on for user ${DEMO_USER}"
else
	: > /etc/nginx/auth.conf
	echo "entrypoint: no password - set DEMO_USER and DEMO_PASSWORD for one"
fi

#	the memory of the container, told to the go runtime
#
#	Without it the runtime does not know the container has a limit, and a
#	burst of requests passes the limit before it collects. Three quarters,
#	because nginx, mcp-trace and the os share the container. A soft limit:
#	it guards against bursts, it does not fit data bigger than the limit.
#
#	GOMEMLIMIT from the environment wins. No limit - "max", or the number near
#	2^63 a cgroup v1 host writes - leaves it off.
if [ -n "${GOMEMLIMIT:-}" ]; then
	echo "entrypoint: GOMEMLIMIT=${GOMEMLIMIT} from the environment"
else
	limit=""
	if [ -r /sys/fs/cgroup/memory.max ]; then
		limit=$(cat /sys/fs/cgroup/memory.max)
	elif [ -r /sys/fs/cgroup/memory/memory.limit_in_bytes ]; then
		limit=$(cat /sys/fs/cgroup/memory/memory.limit_in_bytes)
	fi
	case "$limit" in
	"" | *[!0-9]*) limit="" ;;
	esac
	if [ -n "$limit" ] && [ "$limit" -gt 0 ] && [ "$limit" -le 68719476736 ]; then
		GOMEMLIMIT="$((limit / 4 * 3))B"
		export GOMEMLIMIT
		echo "entrypoint: GOMEMLIMIT=${GOMEMLIMIT}, three quarters of the container's ${limit}B"
	else
		echo "entrypoint: no memory limit of the container to read - GOMEMLIMIT stays off"
	fi
fi

#	the reporter, with data generated at start: small unless SYNTHETIC
#	names another size
SERVER_ADDRESS=127.0.0.1:8080 /app/server -synthetic "${SYNTHETIC:-small}" &
api=$!

#	mcp-trace, over http on the loopback, reached through nginx at /mcp
#
#	organization-1 is the organization of every size the generator makes.
#	The container does not know its public address: VIEWER_URL names the
#	viewer for the assistant, or the external url the host hands in, as render
#	does in RENDER_EXTERNAL_URL; with neither, the assistant is told so.
if [ -z "${VIEWER_URL:-}" ] && [ -n "${RENDER_EXTERNAL_URL:-}" ]; then
	VIEWER_URL="${RENDER_EXTERNAL_URL}/app-trace.html"
fi
echo "entrypoint: the assistant is told the viewer is at ${VIEWER_URL:-nowhere}"
/app/mcp-trace -http 127.0.0.1:8090 -host http://127.0.0.1:8080 -organization organization-1 \
	-viewer "${VIEWER_URL:-}" &
mcp=$!

nginx -g 'daemon off;' &
web=$!

#	whichever ends first takes the container with it
#
#	Otherwise nginx would serve pages whose reporter is gone, and every table
#	would say there are no data. The exit code is not zero, so the host
#	restarts the container. A loop and not `wait -n`, which busybox ash does
#	not have everywhere.
while kill -0 "$api" 2>/dev/null && kill -0 "$mcp" 2>/dev/null && kill -0 "$web" 2>/dev/null; do
	sleep 2
done

kill "$api" "$mcp" "$web" 2>/dev/null || true
echo "entrypoint: reporter=$api mcp=$mcp nginx=$web - one of them ended, so this container does too"

exit 1
