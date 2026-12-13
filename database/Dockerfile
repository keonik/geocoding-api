# postgres:17 ships gosu built with an old Go (stdlib CVEs); rebuild the same release with the Go the API image uses
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS gosu
ARG TARGETOS TARGETARCH
# Cross-compiled installs land in bin/<os>_<arch>/, native ones in bin/
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go install -trimpath -ldflags='-s -w' github.com/tianon/gosu@29b939aa5bd4dc588af765b8248f6e39150d2565 \
  && mkdir /out && find "$(go env GOPATH)/bin" -name gosu -type f -exec mv {} /out/ \;

FROM postgres:17
COPY --from=gosu /out/gosu /usr/local/bin/gosu

# Pick up Debian security fixes the base image doesn't have yet, then install PostGIS and pgvector
RUN apt-get update && apt-get upgrade -y && apt-get install -y \
  postgresql-17-postgis-3 \
  postgresql-17-pgvector \
  && rm -rf /var/lib/apt/lists/*

# Enable extensions and configure PostgreSQL for better performance with large updates
COPY <<EOF /docker-entrypoint-initdb.d/init-extensions.sql
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS vector;
EOF

# Increase max_wal_size for better performance during large migrations
# Default is 1GB, increasing to 4GB reduces checkpoint frequency
RUN echo "max_wal_size = 4GB" >> /usr/share/postgresql/postgresql.conf.sample
RUN echo "checkpoint_completion_target = 0.9" >> /usr/share/postgresql/postgresql.conf.sample