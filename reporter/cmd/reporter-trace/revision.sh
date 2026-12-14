#!/bin/sh
#
# The revision a build is stamped with (SR_97), for REVISION in the header of
# docker-compose.yml and of deploy/container/Dockerfile:
#
#	REVISION=$(./revision.sh)
#
#	The library - the tag on the commit checked out - where the build is made
#	of exactly that library, and the commit otherwise: during development a
#	build is commit-reporter.count-viewer at the foot of the viewer, and a
#	release has its library at the same place. Since 2026-12-09; it was
#	`git describe --always --dirty --abbrev=7` before, which names a tag only
#	as "tag-3-gabc1234" and the commit only where there is no tag at all.
#
#	A tree that differs from its commit is no library and no commit: it is
#	the commit with "-dirty", as before. Files git does not track count for
#	neither, as for describe --dirty.
#
#	Run from anywhere in the repository; the first argument is a directory in
#	another one, which the test uses.
#
# @implements SR_97@2.1.1
cd "${1:-.}" || exit 1

if git diff --quiet HEAD 2>/dev/null && tag=$(git describe --tags --exact-match HEAD 2>/dev/null); then
	echo "$tag"
else
	git describe --always --dirty --abbrev=7 --exclude='*'
fi
