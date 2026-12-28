# How we test

One question for every scraper: **does it bring back what we know is on the page?**

## The same steps for every tool

1. **Read its README and docs.** We note how to install it, what it promises, and which sites it says need an account.
2. **Install it as its docs say**, in its own container, at a fixed version. When something is missing in our container, we fix the container: that is our problem, not the tool's.
3. **Point it at public pages we know.** For each page we wrote down a few exact facts in advance: a title, an author, a sentence. They are in [`sites.json`](../sites.json).
4. **Run it five times per site**, each time in a new container, with a short pause in between. No account, no paid key, no proxy.
5. **Look for the facts in its output.** All of them must be there. Case, spacing and formatting do not matter. A program does the comparison, not an AI.
6. **Read the logs of the failures**, to know what stood in the way and to rule out a mistake of ours.

A page can answer "200 OK" and contain only a captcha. That is why we look for facts and not for status codes.

## What each verdict means

| Verdict | Meaning |
|---|---|
| Works | All five attempts brought back every fact |
| Unreliable | Some attempts did, not all |
| Incomplete | No attempt found everything, but at least one found part of it |
| Needs your login | No attempt worked, and its docs ask for an account on this site |
| Blocked | No attempt worked, but its README never named this site |
| Broken | No attempt worked on a site announced in its README |

If the installation fails, or if we cannot check an answer, we publish nothing.

## How we ran each tool

| Tool | What we ran | How it reads pages |
|---|---|---|
| **curl** 8.24.0 | `curl -sL --compressed <url>` | One HTTP request, no browser. It is our yardstick: if curl gets the page, the site is easy |
| **agent-reach** v1.6.3 | Its GitHub, YouTube, Reddit and X commands, and `agent-reach read` for the other sites | GitHub's API, yt-dlp for YouTube, its own browser for Reddit and X, and Jina Reader, an outside service, for the rest |
| **crawl4ai** v0.9.7 | `crwl crawl <url>` | A headless browser. On Reddit, X, Amazon, TikTok and Cloudflare, we turned on its stealth and "magic" options and an 8-second wait |
| **scrapling** v0.5.4 | `scrapling extract get` for the control page and GitHub, `scrapling extract fetch` for the others | `get` is an HTTP request that imitates a browser. `fetch` opens a stealth browser. We waited for the network to go quiet, or used its Cloudflare option on the Cloudflare demo |
| **last30days** v5.1.2 | A search for "Claude Code" on one site at a time | GitHub's API, and yt-dlp for YouTube |

The exact command is shown on the page when you click a site, and kept in `tools/<tool>/recipe.json`.

**last30days is a special case.** It searches instead of reading a page we choose, so we cannot know the answer in advance. We take a link from its results, ask the site for the real title behind it, and check that the tool gave that title.

## Safety

We run code we did not write, so it runs in a virtual machine that sees neither our files nor our local network. Each container has no special rights and is deleted after use.

We do not publish the pages the tools bring back. Only the verdicts, the times, the sizes, our own facts and the reason for a failure are public.

## What these results do not say

- **They are a snapshot.** One computer, one internet connection, a few days. From another connection, a site may answer differently.
- **One page per site, or two.** "Works on Reddit" means it read our Reddit thread, not all of Reddit. We did not test large volumes.
- **We are not experts in every tool.** Another option might get through where ours did not. The settings are not identical either, since each tool has its own.
- **Some results are missing on purpose.** last30days has none for Reddit and TikTok, because the free sources it relies on were not answering, and none for X and Amazon, which need a key, an account or a paid service.

## Check it yourself

```sh
./does-it-scrape run scrapling -site reddit
```

If you maintain one of these tools and think we used it wrong, [open an issue](https://github.com/te-o-o-o/does-it-scrape/issues) with the command we should have run. We will test again.
