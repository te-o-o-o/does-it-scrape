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
| Blocked | No attempt worked: its README never named this site, or the site itself refused every attempt |
| Broken | No attempt worked on a site announced in its README, and the site did not refuse them all |

If the installation fails, or if we cannot check an answer, we publish nothing.

## Several cases on one site

Reading a post and reading its comments are not equally hard, so each case has its own five attempts and its own verdict. The first case gives the site its verdict on the home page. A harder one that fails never changes it.

- **Comments and lists change every hour**, so no sentence in them is a lasting fact. We ask for at least three different links to a comment or a post, in the shape the site gives them.
- **Incomplete** on a harder case means the page came back without that part. curl brings back an Instagram post, but not its comments.
- **Not meant for it** is not a failure: the tool never offered that. A search tool is not asked to read a page.
- Reddit and Instagram have harder cases so far. They are in [`sites.json`](../sites.json).

## When we test again

We test a tool again when it has a new release, or when its results are more than 7 days old, 30 for the harder cases. If a verdict changes with a new release, we test the old version again on the same day: if it now gets the same verdict, the site or the connection changed, not the tool. A person reads the logs before a changed verdict is published.

Each time, we install the tool from scratch as its docs say, so it gets what a new user gets that day. **We never choose a version for its parts**: agent-reach asks for one exact yt-dlp, last30days takes the latest, and we test each one like that. We note the versions of the main parts (yt-dlp, the browser or what drives it, Python) with the results. When a verdict changes, they tell whether the tool, one of its parts or the site moved.

## How each tool reads pages

- **curl**: one HTTP request, no browser. It is our yardstick: if curl gets the page, the site is easy.
- **curl-cffi**: one HTTP request too, but it imitates the way a browser opens the connection. We asked for Chrome everywhere, and Safari on TikTok, which refused Chrome.
- **agent-reach**: GitHub's API, yt-dlp for YouTube, its own browser for Reddit and X, and Jina Reader, an outside service, for the rest.
- **crawl4ai**: a headless browser. On Reddit, X, Amazon, TikTok, Instagram and Cloudflare, we turned on its stealth and "magic" options and an 8-second wait.
- **scrapling**: an HTTP request that imitates a browser for the control page and GitHub, a stealth browser for the others. We waited for the network to go quiet, or used its Cloudflare option on the Cloudflare demo.
- **last30days**: GitHub's API, yt-dlp for YouTube, Reddit's own search then free web search engines, and those same engines for TikTok and Instagram when it has no key. On X, Amazon and LinkedIn it does not start without an account, a key or a paid service.

The commands are in the [README](../README.md#how-we-test), and on the page when you click a site.

**last30days is a special case.** It searches instead of reading a page we choose, so we cannot know the answer in advance. We take a link from its results, ask the site for the real title behind it, and check that the tool gave that title.

## Safety

We run code we did not write, so it runs in a virtual machine that sees neither our files nor our local network. Each container has no special rights and is deleted after use.

We do not publish the pages the tools bring back. Only the verdicts, the times, the sizes, our own facts and the reason for a failure are public.

## What these results do not say

- **They are a snapshot.** One computer, one internet connection, a few days. From another connection, a site may answer differently.
- **A page or two per case.** "Works on Reddit" means it read our Reddit thread, not all of Reddit. We did not test large volumes.
- **We are not experts in every tool.** Another option might get through where ours did not. The settings are not identical either, since each tool has its own.
- **last30days is tested on eight sites, not ten.** It searches, so the control page and the Cloudflare demo make no sense for it. Its README says Reddit is free, but Reddit refused its searches from our connection: from another one, it may work.

## Check it yourself

```sh
./does-it-scrape run scrapling -site reddit
./does-it-scrape run scrapling -site reddit -cases
```

If you maintain one of these tools and think we used it wrong, [open an issue](https://github.com/te-o-o-o/does-it-scrape/issues) with the command we should have run. We will test again.
