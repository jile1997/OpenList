# Preserve the deployed release's entrypoint, user and runtime libraries.
FROM openlistteam/openlist@sha256:3b9e56330ebf4aa40192e566bbbd79567591bb13c0ac252db02c41616cd75d1d
ARG SOURCE_REVISION
ARG FRONTEND_REVISION
LABEL org.opencontainers.image.source="https://github.com/jile1997/OpenList" \
      org.opencontainers.image.revision="${SOURCE_REVISION}" \
      org.opencontainers.image.version="v4.2.5-115-status-fix.2" \
      io.browsercopilot.frontend.revision="${FRONTEND_REVISION}"
COPY --chown=1001:1001 --chmod=755 openlist /opt/openlist/openlist
