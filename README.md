<h1 align="center">does-it-scrape</h1>

<p align="center">We install the scrapers GitHub is excited about, point them at the sites they promise, and show what comes back.</p>

<p align="center"><sub>Go · zero dependencies · tested on macOS (Apple silicon) · MIT</sub></p>

<p align="center"><a href="#not-a-competition">Thanks</a> · <a href="#features">Features</a> · <a href="#install">Install</a> · <a href="#run-a-test">Run a test</a> · <a href="#add-a-scraper">Add a scraper</a> · <a href="docs/notes.md">Notes</a></p>

> [!NOTE]
> No logged-in account has been used so far, so the data is not complete yet: some scrapers need one to read sites like Reddit or X.

<p align="center"><img src="docs/preview.webp" width="880" alt="crawl4ai is tested on eight sites drawn as small spheres. Seven unlock. A click on YouTube brings its sphere forward with what came back in five attempts, then the Cloudflare demo shows what blocked it."></p>

## Not a competition

Scraping is a very complex field: sites change all the time and defend themselves. This project is not here to pit scrapers against each other, but to give an overall picture of the open-source ones people use today.

Thank you to each of them, and to everyone who maintains them:

- [agent-reach](https://github.com/Panniantong/Agent-Reach)
- [crawl4ai](https://github.com/unclecode/crawl4ai)
- [curl](https://github.com/curl/curl)
- [last30days](https://github.com/mvanhorn/last30days-skill)
- [scrapling](https://github.com/D4Vinci/Scrapling)

## Features

- **Facts, not status codes.** A test passes only if the output contains facts we know are on the page. A captcha served with a 200 is a failure.
- **Five attempts per site.** Works, unreliable, incomplete, needs your login, blocked or broken: one lucky try is not enough.
- **Fair verdicts.** "Broken" is kept for sites announced in the README. No account is used, and `curl` runs as the yardstick.
- **Sandboxed.** Each check runs in a new container, in a VM that sees neither your files nor your local network.
- **One HTML page.** The results become a single animated page that opens from disk.

Tested so far: agent-reach, scrapling, crawl4ai, last30days and curl, on up to eight sites: a control page, YouTube, GitHub, Reddit, X, Amazon, TikTok and a Cloudflare demo.

## Install

You need Go 1.23+, [Colima](https://github.com/abiosoft/colima) and the Docker CLI.

```sh
brew install go colima docker
git clone https://github.com/te-o-o-o/does-it-scrape
cd does-it-scrape
go build
```

## Run a test

```sh
./does-it-scrape run scrapling                  # every site, 5 attempts each
./does-it-scrape run scrapling -site reddit     # one site
./does-it-scrape run scrapling -site x -n 1     # a quick try, left out of the page
./does-it-scrape page                           # write index.html from the results
open index.html
```

The first run starts the VM and builds the image, so it takes a while. Verdicts go to `results/`, raw outputs to `logs/`. A new series replaces the previous one for that tool, version and site.

Results depend on the day and the connection: read the logs before calling a tool broken.

## Add a scraper

1. `tools/<name>/Dockerfile` installs it, following its own README.
2. `tools/<name>/recipe.json` gives the repo, the version and the command for each site.
3. `web/cards/<name>.json` holds its stars, its promise and our notes.
4. Thank it in this README. The page does it by itself.

The expected facts are in `sites.json`.

## Development

```sh
go vet ./... && go test ./...
```

Decisions, traps and the results format are in [docs/notes.md](docs/notes.md).

## License

[MIT](LICENSE). Site logos come from Simple Icons (CC0) and belong to their owners.
