# Development environment the Software Factory builds for the Works of this repository (not a production image). It meets the
# Environment contract of the Factory and carries everything `make check` needs, so the Builder installs nothing but the checkout's
# modules (go mod download). It builds for linux/amd64 and linux/arm64: the Sandbox may be either, and each download picks its own sha256.
# go.mod asks for go 1.26.3 exactly: the official image of that version, so GOTOOLCHAIN=auto (Makefile) never downloads another toolchain.
FROM golang:1.26.3-trixie

# The Environment contract (git, gh, docker CLI and daemon, sshd, python3, bash, CA bundle). make runs the gates; `script` (bsdutils,
# already in the base) gives the terminal scenarios of `go test ./e2e` their pseudo-terminal.
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      bash ca-certificates docker-cli docker.io gh git make openssh-server python3 \
 && rm -rf /var/lib/apt/lists/*

# The Factory gives every command a fixed PATH without /usr/local/go/bin, and runs them as the user builder: link go and gofmt into it.
RUN ln -s /usr/local/go/bin/go /usr/local/go/bin/gofmt /usr/local/bin/

# `make mutate` runs gremlins 0.6.0 (the version whose float64 flags .gremlins.yaml works around); the official release build, checked
# against the release's checksums.txt.
RUN set -eu; \
    case "$(dpkg --print-architecture)" in \
      arm64) arch=arm64; sha=686542674e54559afb7e86d6994d342c19a856cfd970c315748989537936664c ;; \
      amd64) arch=amd64; sha=b02a42e47935f891c9a411d68c07e211c7082609e79c2435b67c85ee9658c538 ;; \
      *) echo "unsupported architecture: $(dpkg --print-architecture)" >&2; exit 1 ;; \
    esac; \
    curl -fsSLo /tmp/gremlins.tgz "https://github.com/go-gremlins/gremlins/releases/download/v0.6.0/gremlins_0.6.0_linux_$arch.tar.gz"; \
    echo "$sha  /tmp/gremlins.tgz" | sha256sum -c -; \
    tar -xzf /tmp/gremlins.tgz -C /usr/local/bin gremlins; \
    rm /tmp/gremlins.tgz
