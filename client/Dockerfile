# Builds the patched Stremio UI. ../build.sh prepares the files this needs.
FROM node:24-alpine AS build
RUN apk add --no-cache git && npm install --global pnpm@11.8.0
WORKDIR /app
COPY source/package.json source/pnpm-lock.yaml source/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY source/ ./
COPY overlay/ ./
COPY patches/ /patches/
COPY tests/ ./better-torrentio-tests/
# A strict patch: stop instead of guessing when Stremio's code has changed.
RUN for file in /patches/*.patch; do git apply --check "$file" && git apply "$file" || exit 1; done \
    && grep -q '<StreamFilters ' src/routes/Details/Streams/Streams.tsx
RUN node --test better-torrentio-tests/*.test.mts
RUN pnpm exec eslint src/routes/Details/Streams
# Stremio puts the commit id in its file addresses. A commit that includes the patch gives each build its own id.
RUN printf 'node_modules\nbuild\n' > .gitignore && git init -q && git add -A \
    && git -c user.name=build -c user.email=build@localhost commit -qm build
# A service worker would keep showing the previous UI after an update. The UI is always local, so it is not needed.
ENV SERVICE_WORKER_DISABLED=true
RUN pnpm build

FROM scratch
COPY --from=build /app/build /
