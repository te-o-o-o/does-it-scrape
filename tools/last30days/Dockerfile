# An agent skill with no dependency of its own; yt-dlp is what its docs ask for to read YouTube,
# and yt-dlp itself asks for Deno.
FROM python:3.13-slim-bookworm
ARG VERSION
RUN pip install --no-cache-dir "yt-dlp[default]" deno && useradd -m scraper
USER scraper
WORKDIR /home/scraper
RUN python3 -c "import io,sys,tarfile,urllib.request as u; tarfile.open(fileobj=io.BytesIO(u.urlopen('https://github.com/mvanhorn/last30days-skill/archive/refs/tags/'+sys.argv[1]+'.tar.gz').read())).extractall('src',filter='data')" "${VERSION}" && mv src/* skill
