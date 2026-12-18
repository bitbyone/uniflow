# syntax=docker/dockerfile:1
# The ACP adapters Claude Code and Codex need, as single binaries, so the
# sandbox needs no Node.js; Claude's with the Claude Code it comes with,
# for a sandbox whose own is too old for it.

FROM --platform=$BUILDPLATFORM alpine:3.21 AS claude-agent-acp
ARG TARGETARCH
ARG CLAUDE_AGENT_ACP=0.118.1
RUN apk add --no-cache curl tar && mkdir /out && \
    arch=$([ "$TARGETARCH" = arm64 ] && echo arm64 || echo x64) && \
    curl -fsSL "https://github.com/agentclientprotocol/claude-agent-acp/releases/download/v$CLAUDE_AGENT_ACP/claude-agent-acp-linux-$arch.tar.gz" | \
    tar xz -C /out claude-agent-acp claude

FROM --platform=$BUILDPLATFORM oven/bun:1.2 AS codex-acp
ARG TARGETARCH
ARG CODEX_ACP=2.16.1
WORKDIR /build
RUN bun add "@agentclientprotocol/codex-acp@$CODEX_ACP" && \
    arch=$([ "$TARGETARCH" = arm64 ] && echo arm64 || echo x64-baseline) && \
    bun build node_modules/@agentclientprotocol/codex-acp/dist/index.js --compile --minify \
      --target="bun-linux-$arch" --outfile /out/codex-acp

FROM scratch
COPY --from=claude-agent-acp /out/ /opt/uniflow/acp/
COPY --from=codex-acp /out/ /opt/uniflow/acp/
COPY --chmod=0755 bin/ /usr/local/bin/
