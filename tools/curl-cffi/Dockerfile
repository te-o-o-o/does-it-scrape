# README: pip install curl_cffi. Its command line needs the cli extra.
FROM python:3.13-slim-bookworm
ARG VERSION
RUN pip install --no-cache-dir "curl_cffi[cli]==${VERSION#v}"
RUN useradd -m scraper
USER scraper
WORKDIR /home/scraper
