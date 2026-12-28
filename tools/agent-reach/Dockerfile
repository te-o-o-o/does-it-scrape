# Follows docs/install.md of the project: uv, then `agent-reach setup`.
FROM ghcr.io/astral-sh/uv:python3.13-bookworm-slim
ARG VERSION
# Reddit and X need a browser, and the Node it downloads needs libatomic.
RUN apt-get update && apt-get install -y --no-install-recommends chromium chromium-sandbox libatomic1 && rm -rf /var/lib/apt/lists/*
RUN useradd -m scraper
USER scraper
# The uv image installs tools in /usr/local/bin, which only root can write to.
ENV PATH=/home/scraper/.local/bin:$PATH UV_TOOL_BIN_DIR=/home/scraper/.local/bin
WORKDIR /home/scraper
RUN uv tool install "https://github.com/Panniantong/Agent-Reach/releases/download/${VERSION}/agent-reach.zip"
RUN agent-reach setup && agent-reach add reddit && agent-reach add twitter \
  && rm -f .agent-reach/browser/profile/Singleton* # the lock of the build container would stop the browser from opening
