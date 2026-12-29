# syntax=docker/dockerfile:1

FROM docker.io/library/rust:1.101.0-slim-bookworm@sha256:caa025454039d15b7ee1b7b546feda744fd691614fb9a9299c92b33459e0d7de AS rust
# renovate: datasource=crate depName=cargo-nextest
ARG NEXTEST_VERSION=0.9.154
ARG NEXTEST_SHA256=4168dffaa1d41dd9490c7027e4f59fe654d0a139cebcc96bf418d42c7c4b0e31
ADD --checksum=sha256:${NEXTEST_SHA256} \
    https://github.com/nextest-rs/nextest/releases/download/cargo-nextest-${NEXTEST_VERSION}/cargo-nextest-${NEXTEST_VERSION}-x86_64-unknown-linux-gnu.tar.gz /tmp/cargo-nextest.tar.gz
RUN tar xzf /tmp/cargo-nextest.tar.gz -C /usr/local/cargo/bin cargo-nextest

FROM ghcr.io/astral-sh/uv:0.13.10@sha256:a3ea1357342c1a4bf9a0c53a3deb1b55379aefa037338d8113d5771efa01774f AS uv

FROM ghcr.io/home-operations/actions-runner:2.339.1@sha256:134b7ee276b3f4aa1dc2b5284355605110fea03d3517a21d9b14838b1e52a1dc

USER root

ADD --checksum=sha256:54dea5f6c2a26091578cf52a999cebc6b64df478d37ad4dce96376b711e3b27c \
    https://dl.google.com/linux/linux_signing_key.pub /usr/share/keyrings/google-chrome.asc

ADD --checksum=sha256:0144068502a1eddd2a0280ede10ef607d1ec592ce819940991203941564e8e76 \
    https://www.postgresql.org/media/keys/ACCC4CF8.asc /usr/share/keyrings/postgresql.asc

RUN printf '%s\n' \
    'deb [arch=amd64 signed-by=/usr/share/keyrings/google-chrome.asc] https://dl.google.com/linux/chrome/deb/ stable main' \
    > /etc/apt/sources.list.d/google-chrome.list \
    && printf '%s\n' \
    'deb [signed-by=/usr/share/keyrings/postgresql.asc] https://apt.postgresql.org/pub/repos/apt noble-pgdg main' \
    > /etc/apt/sources.list.d/pgdg.list \
    && chmod 644 /usr/share/keyrings/google-chrome.asc /usr/share/keyrings/postgresql.asc

RUN apt-get update \
    && apt-get install --yes --no-install-recommends \
    build-essential fonts-inter fonts-liberation fonts-noto-color-emoji google-chrome-stable postgresql-19 \
    && rm -rf /var/lib/apt/lists/*

COPY --from=uv /uv /uvx /usr/local/bin/
COPY --from=rust --chown=runner:runner /usr/local/rustup /home/runner/.rustup
COPY --from=rust --chown=runner:runner /usr/local/cargo /home/runner/.cargo

USER runner

ENV CHROMIUM=/usr/bin/google-chrome \
    PATH="/home/runner/.cargo/bin:/home/runner/.local/bin:${PATH}"

RUN rustup component add clippy rustfmt \
    && uv python install --no-cache 3.14
