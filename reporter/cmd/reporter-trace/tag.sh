#!/bin/sh
#
# The tag a build is stamped with (SR_122), for TAG in the header of
# docker-compose.yml and of deploy/container/Dockerfile:
#
#	TAG=$(./tag.sh)
#
#	The library - the tag on the commit checked out - where the build is made
#	of exactly that library, and nothing otherwise. revision.sh answers the
#	same library in the one case and the commit in the other, so the two
#	cannot be told apart from the revision alone; the tag is empty where the
#	build is made of no library, and the viewer shows the version of its own
#	with the revision then.
#
#	A tree that differs from its commit is no library, as for revision.sh.
#
#	Run from anywhere in the repository; the first argument is a directory in
#	another one, which the test uses.
#
# @implements SR_122@1.1.1
cd "${1:-.}" || exit 1

if git diff --quiet HEAD 2>/dev/null; then
	git describe --tags --exact-match HEAD 2>/dev/null
fi
exit 0
