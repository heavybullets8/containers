# syntax=docker/dockerfile:1

FROM public.ecr.aws/aws-cli/aws-cli:2.44.8@sha256:907b541299a1205cec6fb80ac7c4aec3c7bff7159b1cf5e2241a03fe253e60a1 AS aws-cli

FROM ghcr.io/home-operations/actions-runner:2.339.1@sha256:134b7ee276b3f4aa1dc2b5284355605110fea03d3517a21d9b14838b1e52a1dc

USER root

ADD --checksum=sha256:0144068502a1eddd2a0280ede10ef607d1ec592ce819940991203941564e8e76 \
    https://www.postgresql.org/media/keys/ACCC4CF8.asc /usr/share/keyrings/postgresql.asc

RUN printf '%s\n' \
    'deb [signed-by=/usr/share/keyrings/postgresql.asc] https://apt.postgresql.org/pub/repos/apt noble-pgdg main' \
    > /etc/apt/sources.list.d/pgdg.list \
    && chmod 644 /usr/share/keyrings/postgresql.asc

RUN apt-get update \
    && apt-get install --yes --no-install-recommends \
    age build-essential lftp poppler-utils postgresql-client-17 \
    && rm -rf /var/lib/apt/lists/*

COPY --from=aws-cli /usr/local/aws-cli/ /usr/local/aws-cli/
RUN ln -s /usr/local/aws-cli/v2/current/bin/aws /usr/local/bin/aws

USER runner
