# syntax=docker/dockerfile:1

FROM golang:1.26-bookworm AS builder

WORKDIR /src/go
COPY go/go.mod go/go.sum ./
RUN go mod download

COPY go/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/biblemate-server ./cmd/server


FROM debian:bookworm-slim

ARG USER=biblemate
ARG UID=1000

ENV HOME="/home/${USER}" \
    BIBLEMATE_HOME="/home/${USER}/biblemate" \
    CLAUDE_CONFIG_DIR="/home/${USER}/.claude" \
    PATH="/home/${USER}/.local/bin:/home/${USER}/.grok/bin:${PATH}"

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
      bash \
      ca-certificates \
      curl \
      git \
      iproute2 \
      procps \
      sudo && \
    rm -rf /var/lib/apt/lists/*

RUN groupadd -g "${UID}" "${USER}" && \
    useradd -m -u "${UID}" -g "${USER}" -s /bin/bash "${USER}"

COPY --from=builder /out/biblemate-server /usr/local/bin/biblemate-server

USER ${USER}

RUN mkdir -p \
    "/home/${USER}/biblemate" \
    "/home/${USER}/.gemini/antigravity-cli" \
    "/home/${USER}/.gemini/antigravity" \
    "/home/${USER}/.config/antigravity" \
    "/home/${USER}/.claude" \
    "/home/${USER}/.grok" \
    "/home/${USER}/.codex"

WORKDIR /home/${USER}/biblemate

# Install AI CLIs (Antigravity, Claude Code, Grok Build, Codex)
RUN curl -fsSL https://antigravity.google/cli/install.sh | bash && \
    curl -fsSL https://claude.ai/install.sh | bash && \
    curl -fsSL https://x.ai/cli/install.sh | bash && \
    curl -fsSL https://chatgpt.com/codex/install.sh | sh

EXPOSE 33356

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD curl -fsS http://127.0.0.1:33356/health || exit 1

CMD ["biblemate-server", "--addr", "0.0.0.0:33356"]
