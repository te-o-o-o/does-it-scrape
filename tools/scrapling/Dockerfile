# README: pip install "scrapling[shell]", then `scrapling install` for the browsers.
FROM python:3.13-slim-bookworm
ARG VERSION
ENV PLAYWRIGHT_BROWSERS_PATH=/browsers
RUN pip install --no-cache-dir "scrapling[shell]==${VERSION#v}" && scrapling install && chmod -R a+rX /browsers
RUN useradd -m scraper
USER scraper
WORKDIR /home/scraper
