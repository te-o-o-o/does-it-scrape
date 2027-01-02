# Notes

Verified on macOS (Apple silicon) only.

- **"The tool failed" can mean "our container failed".** The first agent-reach series on Reddit scored 0/5 because Chromium never opened: `chromium-sandbox` was missing, and a profile lock from the build was baked into the image. Read `logs/` before publishing any 0/5.
- **Tests don't run on GitHub Actions.** Its terms limit hosted runners to work related to the repository's own project.
- **The control page must be public.** Agent Reach reads pages through Jina Reader, which cannot reach a local server.
- **Don't test a tool on its own test pages.** Agent Reach checks itself on example.com and the video "Me at the zoo".
- **Reddit facts** (title and author) were checked with Reddit's oEmbed endpoint. Its `.json` pages answer 403 to a plain request from the same connection.
- **A 200 is not a success.** Scrapling reports "Content successfully saved" for Reddit's "Prove your humanity" page. Only the expected facts count.
- **On a page we don't know, "works" needs evidence.** Until 2026-12-30 `try` called a success whatever held no refusal we knew. Now at least half of the words of the address must be in the text (`refusal.go`), without counting addresses, which refusals repeat. Otherwise it says "To check", and a chain goes on. Known refusals, words like "access denied" in a short answer and almost no text are "Blocked".
- **How that was measured.** 48 sites, four scrapers, one visit each on 2026-12-30, 192 answers read by hand from their first lines. The old rule called 37 refusals a success, the new one none. No real page was called blocked. 16 good answers are only "To check", mostly because their address has no telling word. The rules were adjusted on the first 26 sites, the other 22 were only used to check. One "works" had the right title and no content (curl on Instagram): matching the address does not prove that the page is complete.
- **On the sites we present, the site has the last word** (`proof.go`). YouTube, Reddit and X have an oEmbed address, GitHub and TikTok say it in their page, and Amazon, which answers nobody, shows the product number that is in the link. No confirmation means "To check", never "Works". Found on 2026-12-30: a TikTok video without a caption came back as a bare menu holding the name of the account, and the words of the address were enough to call it a success. Channels, profiles, subreddits, files and searches have nothing to confirm them, so they stay "To check".
- **oEmbed can name an author the page does not.** YouTube says "LuisFonsiVEVO" where the page says "Luis Fonsi": only the title counts there. crawl4ai then passes with a page that holds the title and the player, without the description.
- **LinkedIn is tested on a company page, not on a job offer.** Offers expire. That leaves agent-reach out: it only opens `/jobs/view/` links. A job search is confirmed in `try` by three offers or more, with their links, and the words searched for: LinkedIn answered 429 when we asked it. On 2026-12-30 crawl4ai passed on one with 60 links, and Scrapling once too. After about ten tries in an hour, LinkedIn refused all of them: a failure there can be our doing.
- **More options can make a tool worse.** With its stealth and "magic" options, crawl4ai stays on the cookie window of a LinkedIn job search and brings back no offer. With its plain command it gets them, so LinkedIn uses the plain one.
- **Three containers at once, no more** (`atOnce`). Ten sites meant ten browsers in a VM of 4 GB: on 2026-12-30 crawl4ai timed out everywhere, with 43 MB left. A series of timeouts on every site is our fault until proven otherwise.
- **A refusal can take four minutes.** Scrapling tries for up to 232 s before it gives up on Cloudflare. Our limit was 150 s, so on 2026-12-30 a site that said no read as a broken tool. `checkTimeout` is now five minutes.
- **Nothing opens the Cloudflare demo any more.** Scrapling v0.5.4 passed 5/5 on 2026-12-28 and 0/5 on 2026-12-31. Cloudflare says "Verification successful", then the real page never comes. Its Patchright changed in between, but the older one (1.64.4) fails too, 3 times out of 3. It can be Cloudflare, our connection or Scrapling: we don't know. Someone met the same messages on the same page in September (their issue #422).
- **An image that is there hides a broken install.** Scrapling's Dockerfile stopped building when its Patchright went to 1.66.1, which needs libatomic. Nobody saw it before a fresh install, on 2026-12-30.
- **Parts are noted, never pinned.** Pinning yt-dlp would test an install nobody has, and an old one ends up failing on YouTube. `update` installs from scratch (`--pull --no-cache`) before it tests, and `parts` in each result says what the tool got. The old version tested again keeps its old image, so its old parts. Results from before 2026-12-31 have no `parts`: the first change after them says so. `run` and `try` keep the install that is there.
- **One series per case, and the page does not draw them yet.** `tools[].cases[site]` in the data of the page lists them in order: `id`, `name`, `facts`, `command`, `result`, or `notMeant`. A case without a result was not tested. `recipe.json` keeps in `sites` the commands a visitor's link goes through, and in `cases` the others, so `try` did not change.
- **The first fact of the comments case is the post itself.** That is what tells "the page came without its comments" (incomplete) from "nothing came" (blocked). A word that is also in the address of a page would make a refusal look incomplete.
- **Instagram shows about ten comments without an account**, always the latest ones (2026-12-30, one connection). Profiles come and go: behind the login page for every tool in the evening, open to crawl4ai and curl an hour later, same versions. Its first check had links only, so curl's profile without posts looked like an unknown failure: a list needs a word of the page that its address does not hold.
- **An Instagram post opens without an account**, even with plain curl (2026-12-30, one connection). Its caption and author are in the page.
- **A scraper's own messages are not the page.** crawl4ai prints its ad and Scrapling its log on stderr, so `try` judges and shows stdout only. Refusals are still looked for in both.
- **Our own checks can fail too.** Confirming GitHub results through its API used up the 60 anonymous calls an hour, and last30days looked unreliable. The runner now saves nothing when it cannot confirm a result.
- **Compare tools on a hard site back to back.** Reddit on 2026-12-29, same connection, no login: crawl4ai 5/5, agent-reach 0/5, scrapling 0/5.
- **last30days on Reddit depends on the connection.** 0/5 on 2026-12-29 with two topics: Reddit answered its search with 403, and the three free web search engines it falls back on throttled it, maybe because of our own tests that day. To run again from another connection.
- **GitHub tests share 60 anonymous API calls an hour.** agent-reach (20 calls a series) and last30days both use them. Check the quota before a series: RATE_LIMITED after a day of testing is our doing.
- **curl is the yardstick.** Plain `curl -sL`, no browser identity. If it passes, the site is easy and a pass there says little about a scraper: control page, GitHub, YouTube and TikTok on 2026-12-29.
- **A disguise can be worse than none.** On 2027-01-02 TikTok gave plain curl the page, and curl-cffi as Chrome a JavaScript challenge, 5 times out of 5. As Safari or Firefox it passed, 2 out of 2 each. Those two did not help on Reddit, X or the Cloudflare demo, one try each, so only TikTok uses Safari.
- **Give every tool the same patience.** crawl4ai looked blocked on TikTok until it got a wait time (`delay_before_return_html=8`), as Scrapling had with `--network-idle`. With it, the Cloudflare demo still fails.
- **agent-reach on TikTok answers `ok: true` with an empty text.** Two series, 0/5 each. A trial just before did bring back the caption, without the author. The five answers may all come from Jina's cache.
- **last30days does not start on X and Amazon** without a login, a key or a paid service. On TikTok its README asks for a key and calls the free way best effort: it found no web search to use. All three are `needs-login`. We could not confirm a result on X or Amazon either: `search.go` has no lookup for them yet.
- **The VM disk (20 GB) fills up with old images.** `update` cleans up after each tool, since a fresh install sits next to the old one until then: it keeps the image of each recipe and of each pending review, and removes everything else in our VM, base images included. A failed build also leaves a stopped container that holds its layers (5 GB after two days), so containers go first. A lock on the VM folder keeps it from running during a test.
- **`update` reads the latest version from the redirect of `/releases/latest`**, not from the API: the 60 anonymous calls an hour are for the tests.
- **`update` only tests sites that already have a result.** The first series on a site is run and read by hand.
- **`update` keeps the old results** when the install fails, an answer cannot be checked or the control page fails: the problem may be ours. A failure with no known reason in `wall.go` waits for a review even if the verdict is the same.
- **Amazon answers plain curl from time to time**: 2/5, 1/5, then 0/5 within minutes on 2026-12-29. A verdict that moves there is not always news.
- **`try` and the tests share the same code and commands.** A site without a command of its own gets the one for the control page.
- **An address can be public and still point to the local network** (`192.168.1.1.nip.io`). Checking the link is only for a clear message, the firewall of the VM does the work. Checked on 2026-12-29 with the router and the VM's host: no answer, after 2 min 16 s.
- **`serve` runs scrapers from the page, on 127.0.0.1 only.** Any site open in the browser can post to that port, so a request must carry our own `Origin`. One scraper at a time; closing the request removes its container. In the page, Stop, Escape and choosing another scraper do just that.
- **A chain orders the scrapers by our results, never by stars.** On 2026-12-29 an unknown site gets crawl4ai, scrapling, curl, then agent-reach. curl and agent-reach work on as many sites, and the faster one goes first. last30days is left out: it takes a topic, not a link.
- **Scrapling saves a 403 page and calls it a success**, like Reddit's captcha: `wall.go` reads the status in its log. curl says nothing either, but it only passes here if the error page has some text.

- **The local page and the public one are the same page.** `DATA.live` only adds the field and lets the stage hold the visitor's link. Checked on 2026-12-29 on macOS in Chromium and Firefox against a stand-in server, plus one real run (crawl4ai on example.com). Not checked: Safari, Zen, a real phone.
- **The sites of the graph keep their places.** They used to be drawn again for each window height, so any change of spacing moved them all.

## Results format

`results/<tool>/<version>/<site>.json`, one file per series:

- `verdict`: `works` (all attempts), `unreliable` (some), and with none: `incomplete` (some of the facts, never all), `needs-login` (its README asks for an account, we use none), `blocked` (its README never names this site, or the site refused every attempt) or `broken` (a promise not kept).
- `checks`: what was asked: `page`, `post`, `thread`, `repo`, `info`, `subtitles`, `product`, `video`, or `search` (one of its results was confirmed by the site).
- `attempts[]`: `outcome` (`pass`, `partial`, `missing`, `error`, `timeout`), `seconds`, and `missing` for the facts that were not found.

Site names are in `sites.json`; the repo and version of each tool in `tools/<tool>/recipe.json`.

## Page

`does-it-scrape page` writes `index.html` from `web/index.html`, `sites.json`, the recipes and the results. Run it after each series.

Every push to `main` runs the Go tests, then builds the page and publishes it on https://te-o-o-o.github.io/does-it-scrape/. New results show up there once they are pushed.

- Only the version in the recipe is shown, and only series of at least 5 attempts: one try is not enough to call a project broken.
- `web/cards/<tool>.json` holds the stars, a quote from the README or GitHub description, and notes. The portrait is drawn: it is as complete as the share of sites where the tool works. Update `counted` in `web/cards.json` with the stars.
- A new site needs its logo in `ICON` (Simple Icons, CC0), or it gets a plain page icon.
- `web/index.html` is the only page to edit: `index.html` is generated.

Each attempt also has `bytes` (size of everything the tool printed) and, when it failed for a reason we recognise, `wall`: one of our own sentences from `wall.go`, never the site's text. A failure without one makes `go test` fail: read the log, then add the refusal to `wall.go`. How a tool reads each site is written by hand in `web/cards/<tool>.json` (`how`, with `*` for the other sites) after checking its code or its log: check it again when the recipe or the version changes.
