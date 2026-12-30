# README: pip install "scrapling[shell]", then `scrapling install` for the browsers.
FROM python:3.13-slim-bookworm
ARG VERSION
ENV PLAYWRIGHT_BROWSERS_PATH=/browsers
# The Node bundled with Patchright needs libatomic, which slim images leave out.
RUN apt-get update && apt-get install -y --no-install-recommends libatomic1 && rm -rf /var/lib/apt/lists/*
RUN pip install --no-cache-dir "scrapling[shell]==${VERSION#v}" && scrapling install && chmod -R a+rX /browsers
RUN useradd -m scraper
USER scraper
WORKDIR /home/scraper
