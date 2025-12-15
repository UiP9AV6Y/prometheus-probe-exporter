#!/bin/sh -eu

: "${GO_LDFLAGS:=-s -w}"
: "${GO_BUILD_DIR:=./build}"
: "${GO_BUILD_TAGS:=probedefaults}"
: "${GO_GENERATE:=false}"

SELF=$(basename "$0")


print_usage() {
    cat <<EOF
Usage: ${SELF} [-g] [TARGET...]

Options:
  -g        Run 'go generate' prior to building
EOF
}


while getopts go:CFHMTW opt; do
    case $opt in
    g)
        GO_GENERATE=true
        ;;
    o)
        GO_BUILD_DIR="$OPTARG"
        ;;
    C)
        GO_BUILD_TAGS="${GO_BUILD_TAGS},probefcgi"
        ;;
    F)
        GO_BUILD_TAGS="${GO_BUILD_TAGS},probefile"
        ;;
    H)
        GO_BUILD_TAGS="${GO_BUILD_TAGS},probehttp"
        ;;
    M)
        GO_BUILD_TAGS="${GO_BUILD_TAGS},probemock"
        ;;
    T)
        GO_BUILD_TAGS="${GO_BUILD_TAGS},probetcp"
        ;;
    W)
        GO_BUILD_TAGS="${GO_BUILD_TAGS},probewebsocket"
        ;;
    ?)
        print_usage
        exit 1
        ;;
    esac
done
shift $(($OPTIND - 1))

export CGO_ENABLED=0

if test "${GO_BUILD_TAGS}" = "probedefaults"; then
    GO_BUILD_TAGS="probefcgi,probefile,probehttp,probemock,probetcp,probewebsocket"
fi

if test "$GO_GENERATE" = "true"; then
    echo "Running go generate"
    go generate ./...
fi

if ! test -d "$GO_BUILD_DIR"; then
    mkdir -p "$GO_BUILD_DIR"
fi

if test $# -gt 0; then
    GO_BUILD_TARGETS="$@"
else
    GO_BUILD_TARGETS=$(ls -1 ./cmd/)
fi

for CMD in ${GO_BUILD_TARGETS}; do
    set -x
    go build -v -ldflags "${GO_LDFLAGS}" -tags "$GO_BUILD_TAGS" -o "${GO_BUILD_DIR}/${CMD}" "./cmd/${CMD}"
done
