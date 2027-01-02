<h1 align="center"><img src="docs/logo.svg" width="56" align="absmiddle" alt=""> does-it-scrape</h1>

<p align="center">Every site has its lock. Find the open-source scraper that has the key.</p>

<p align="center"><a href="https://te-o-o-o.github.io/does-it-scrape/"><img src="docs/title.svg" width="520" alt="A Game Boy title screen: DOES IT SCRAPE? PRESS START. A zombie robot walks towards a locked door, at night, between two graves."></a></p>

<p align="center"><sub>Go · zero dependencies · tested on macOS (Apple silicon) · MIT</sub></p>

<p align="center"><a href="https://te-o-o-o.github.io/does-it-scrape/"><b>Open the live page</b></a></p>

<p align="center"><a href="#thanks">Thanks</a> · <a href="#features">Features</a> · <a href="#how-we-test">How we test</a> · <a href="#install">Install</a> · <a href="#run-a-test">Run a test</a> · <a href="#add-a-scraper">Add a scraper</a> · <a href="docs/notes.md">Notes</a></p>

> [!NOTE]
> No logged-in account has been used so far, so the data is not complete yet: some scrapers need one to read sites like Reddit or X.

<!-- All four are 1270 x 919 windows, so the rows line up. -->
<p align="center">
  <img src="docs/home.png" width="48%" alt="The home page after a test of crawl4ai: ten sites drawn as small spheres around the scraper. Nine are green and unlocked, the Cloudflare demo is blocked.">
  &nbsp;
  <img src="docs/site.png" width="48%" alt="The view of one site, scrapling on Instagram: it passed 3 of 3 tests (a post, its comments, the posts of a profile), with the text it brought back, the command and the time of each attempt.">
</p>
<p align="center">
  <img src="docs/scraper.png" width="48%" alt="The view of one scraper, agent-reach: a list of sites on the left, each logo in the colour of its result, the result for Amazon on the right, and below it a link to scrape with the command to copy.">
  &nbsp;
  <img src="docs/run.png" width="48%" alt="A real run on the local page: crawl4ai opens this project's GitHub page in 6.4 seconds, the expected data came back, the text it brought back is on the right, and the three other scrapers were not needed.">
</p>

## Thanks

Scraping is a very complex field: sites change all the time and defend themselves. This project gives an overall picture of the open-source scrapers people use today.

Thank you to each of them, and to everyone who maintains them:

- [agent-reach](https://github.com/Panniantong/Agent-Reach)
- [crawl4ai](https://github.com/unclecode/crawl4ai)
- [curl](https://github.com/curl/curl)
- [curl_cffi](https://github.com/lexiforest/curl_cffi)
- [last30days](https://github.com/mvanhorn/last30days-skill)
- [scrapling](https://github.com/D4Vinci/Scrapling)

This product includes software developed by UncleCode (https://x.com/unclecode) as part of the Crawl4AI project (https://github.com/unclecode/crawl4ai).

## Features

- **Facts, not status codes.** A test passes only if the output contains facts we know are on the page. A captcha served with a 200 is a failure.
- **Five attempts per site.** Works, unreliable, incomplete, needs your login, blocked or broken: one lucky try is not enough.
- **Fair verdicts.** "Broken" is kept for sites announced in the README, when the site itself did not refuse. No account is used, and `curl` runs as the yardstick.
- **Sandboxed.** Each check runs in a new container, in a VM that sees neither your files nor your local network.
- **One HTML page.** The results become a single animated page that opens from disk.

Tested so far: agent-reach, scrapling, crawl4ai, last30days, curl-cffi and curl, on up to ten sites: a control page, YouTube, GitHub, Reddit, X, Amazon, TikTok, Instagram, LinkedIn and a Cloudflare demo.

## How we test

One question for every scraper: **does it bring back what we know is on the page?**

1. **Install** it as its docs say, in its own container, at a fixed version.
2. **Point it** at public pages where we already know a few exact facts: a title, an author, a sentence.
3. **Run it** five times per site, in a new container each time. No account, no paid key, no proxy.
4. **Compare** its output with the facts. All of them must be there. A program decides, not an AI.
5. **Read the logs** of the failures, to see what stood in the way and rule out a mistake of ours.

These are the commands we ran:

| Tool | Sites | Command |
|---|---|---|
| **curl** 8.24.0 | All | `curl -sL --compressed <url>` |
| **curl-cffi** v0.18.0 | All but TikTok | `curl-cffi get <url> --impersonate chrome --body` |
| | TikTok | `curl-cffi get <url> --impersonate safari --body` |
| **agent-reach** v1.6.3 | GitHub | `agent-reach github read <repo or url>` |
| | YouTube | `agent-reach youtube read <url>`<br>`agent-reach youtube subtitle <url>` |
| | Reddit | `agent-reach reddit read <url>` |
| | X | `agent-reach twitter thread <url>` |
| | Control page, Amazon, TikTok, Instagram, Cloudflare demo | `agent-reach read <url>` |
| **crawl4ai** v0.9.7 | Control page, GitHub, YouTube | `crwl crawl <url> -o markdown` |
| | Reddit, X, Amazon, TikTok, Instagram, Cloudflare demo | `crwl crawl <url> -b enable_stealth=true -c magic=true,delay_before_return_html=8 -o markdown` |
| **scrapling** v0.5.4 | Control page, GitHub | `scrapling extract get <url> out.md` |
| | YouTube, Reddit, X, Amazon, TikTok, Instagram, LinkedIn | `scrapling extract fetch <url> out.md --network-idle` |
| | Cloudflare demo | `scrapling extract fetch <url> out.md --solve-cloudflare` |
| **last30days** v5.1.2 | GitHub, YouTube, Reddit, TikTok, X, Amazon, Instagram, LinkedIn | `python3 last30days.py "Claude Code" --search <site> --emit json --no-browser-cookies` |

> [!TIP]
> Did we get a command wrong, or miss a better way to use a tool? [Open an issue](https://github.com/te-o-o-o/does-it-scrape/issues/new) with the command we should have run, and we will test again.

last30days searches instead of reading a given page, so we ask the site itself whether one of its results is real.

The results are a snapshot from one computer and one connection, on one or two pages per site. What each verdict means, how each tool reads pages and the other limits are in [docs/method.md](docs/method.md).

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
./does-it-scrape run scrapling -site reddit -cases  # and its harder cases: comments, lists
./does-it-scrape run scrapling -site x -n 1     # a quick try, left out of the page
./does-it-scrape page                           # write index.html from the results
open index.html
```

The first run starts the VM and builds the image, so it takes a while. Verdicts go to `results/`, raw outputs to `logs/`. A new series replaces the previous one for that tool, version and site.

Results depend on the day and the connection: read the logs before calling a tool broken.

## Try your own link

```sh
./does-it-scrape serve    # then open http://127.0.0.1:4173
```

Same page, with a field for your own link at the top. **Run** sends the scrapers for real, on your computer: **Each in turn**, until one gets the page, or only the one you chose. The stage shows who is at work, why the others failed, and what came back. **Stop** brings you back to the scraper you were looking at. The public page can only give you the command to copy.

Or without the page:

```sh
./does-it-scrape try scrapling https://example.com           # any public page
./does-it-scrape try last30days "web scraping" -site github  # this one searches a topic
./does-it-scrape try all https://example.com                 # one after the other, until one gets the page
```

One attempt, in the same sandbox, with the command we use for that site. You get the page as the scraper printed it, the time, the size, and what stood in the way when we recognise it. On the page, the scraper gets **Works** when the text matches the words of the address, **To check** when nothing shows that it is the right page, and **Blocked** when it was refused or came back empty, with the reason. On the sites we present, we ask the site itself what the page must hold, such as the title of a video or the text of a post, and nothing less counts as **Works**. We don't know your page, so check that nothing is missing. Nothing is saved: these never change the published results.

`try all`, or **Each in turn** on the page, starts with the scrapers that work on that site in our tests, then goes by how many sites each one works on. It moves on after an error, a timeout, an empty answer, a refusal, or a text that does not match the address. That last one is kept, and shown if no other scraper does better. An address without words, like a home page, leaves nothing to compare: the first answer is shown, to check, with a button to try the next one.

Use public links only: some scrapers send them to an outside service, like agent-reach with Jina Reader.

## Keep the results fresh

```sh
./does-it-scrape update          # test again what has a new release or results older than 7 days
./does-it-scrape approve curl    # publish the changed verdicts, once you have read the logs
```

If every verdict stays the same, `update` publishes the new results, the version and the page by itself. If one changes, it publishes nothing for that tool: it tests the old version again to find out whether the tool or the site changed, and keeps the results in `pending/` for you to approve. Delete the file there to refuse them.

It then removes the images we no longer test from the project's own VM. Your other Docker images are never touched.

## Add a scraper

1. `tools/<name>/Dockerfile` installs it, following its own README.
2. `tools/<name>/recipe.json` gives the repo, the version and the command for each site. `parts` prints the versions of what it installs for itself. Harder cases go in `cases`; an empty command means the tool was never made for it.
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
