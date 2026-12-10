<img src="assets/logo.svg" alt="Shipfolio logo" width="64" height="64">

# shipfolio

The command-line client for [Shipfolio](https://shipfolio.ai): Search Console and GA4 numbers for every product you run, in your terminal, in scripts and in CSV.

```console
$ shipfolio overview --period 7d
2026-11-15 to 2026-11-21 (7 days), against 2026-11-08 to 2026-11-14

PRODUCT              CLICKS  CHANGE  IMPRESSIONS  CHANGE  CTR   POSITION  SESSIONS  CHANGE  KEY EVENTS  BING CLICKS  CHANGE
formcraft.example    2,700   -40.0%  56,632       -41.9%  4.8%  10.7      4,517     -40.0%  348         212          -12.4%
fontpair.example     4,566   +7.3%   75,512       +5.7%   6.0%  8.2       —         —       —           —            —
unitwise.example     19,046  +0.4%   229,949      +2.2%   8.3%  5.1       31,859    +0.4%   195         1,480        +3.1%
```

A dash means nothing was reported for that number (here, FontPair has neither a GA4 property nor Bing Webmaster Tools connected). It is never shown as 0.

## Install

With Go 1.25 or later:

```sh
go install github.com/Cognivex-Lab/shipfolio-cli/cmd/shipfolio@latest
```

Prebuilt binaries for macOS, Linux and Windows are attached to each [release](https://github.com/Cognivex-Lab/shipfolio-cli/releases).

## Sign in

Create an API key in the dashboard on the **API** page, then:

```sh
shipfolio login            # paste the key at the prompt; it is not echoed
shipfolio whoami
```

The key is saved in `~/.config/shipfolio/config.json`, readable only by you. In CI or scripts, set `SHIPFOLIO_API_KEY` instead. `shipfolio logout` removes the saved key; revoke it in the dashboard to stop it working.

To only read, you can sign in through the browser instead of making a key:

```sh
shipfolio login --browser  # opens the dashboard to approve; prints the address too
```

The CLI signs in with OAuth (PKCE, answered on `127.0.0.1`) and saves the tokens in the same file. They refresh on their own; `shipfolio logout` ends the sign-in on the server too. A browser sign-in can only read (`metrics:read`): commands that add, change or delete need an API key with `sync:write`. You can also disconnect it in the dashboard under Account, Connected apps.

## Commands

```sh
shipfolio overview [--period 7d|28d|90d|365d] [--compare previous|year]
shipfolio metrics PRODUCT... [--metrics clicks,ctr,sessions] [--granularity day|week|month] [--period 28d | --start 2026-10-01 --end 2026-10-31] [--csv]
shipfolio breakdown PRODUCT query|page|country|device|channel|landing_page|bing_query|bing_page [--metric clicks] [--limit 25] [--csv]
shipfolio movers PRODUCT DIMENSION [--metric clicks] [--period 28d] [--compare year] [--limit 10] [--csv]
shipfolio alerts [--product PRODUCT]

shipfolio notes [--product PRODUCT] [--start 2026-11-01 --end 2026-11-30]
shipfolio note add [--product PRODUCT] DATE|today TEXT
shipfolio note rm ID [--yes]

shipfolio tasks [--product PRODUCT] [--status open|done|dismissed|all] [--fix]
shipfolio tasks show ID
shipfolio tasks done|dismiss|reopen ID...
shipfolio tasks add PRODUCT TITLE [--url URL] [--query QUERY] [--fix TEXT]
shipfolio audit PRODUCT [--run] [--all]
shipfolio suggest PRODUCT URL [--lang en|es|zh-CN]
shipfolio digest [--lang en|es|zh-CN]
shipfolio alerts explain ID [--lang en|es|zh-CN]
shipfolio opportunities PRODUCT [--period 7d|28d|90d] [--type TYPE] [--limit N]
shipfolio search brand PRODUCT | overlap | cannibalization PRODUCT
shipfolio index PRODUCT [--run] [--all]
shipfolio coverage PRODUCT [--run]
shipfolio sitemaps PRODUCT
shipfolio sitemaps submit PRODUCT URL
shipfolio vitals PRODUCT [--run]
shipfolio ai-traffic [PRODUCT] [--period 7d|28d|90d]
shipfolio visibility [PRODUCT] [--period 28d|90d]
shipfolio gaps PRODUCT [--advise] [--lang en|es|zh-CN]
shipfolio prompts PRODUCT
shipfolio prompts add PRODUCT QUESTION... [--check]
shipfolio prompts rm PROMPT_ID... [--yes]
shipfolio prompts check PRODUCT
shipfolio prompts suggest PRODUCT [--lang en|es|zh-CN]
shipfolio seo-data
shipfolio ranks PRODUCT [--check]
shipfolio keywords PRODUCT SEED... [--market MARKET] [--limit N]
shipfolio research PRODUCT [DOMAIN] [--market MARKET] [--refresh]
shipfolio backlinks PRODUCT [DOMAIN] [--refresh]

shipfolio products                      # list, with data sources
shipfolio products add NAME DOMAIN [--tags a,b]
shipfolio products rename PRODUCT [--name NAME] [--domain DOMAIN] [--tags a,b]
shipfolio products import --gsc CONN [--ga4 CONN] [--all | SITE...] [--yes]
shipfolio products rm PRODUCT [--yes]
shipfolio sources list PRODUCT
shipfolio sources add PRODUCT --connection CONN --external-id sc-domain:example.com
shipfolio sources rm PRODUCT SOURCE [--yes]
shipfolio sync PRODUCT                  # re-import the last few days now
shipfolio google connections
shipfolio google resources CONN

shipfolio api /v1/overview?period=last_7_days     # any endpoint, raw JSON
shipfolio mcp                                     # connect an AI agent
```

`PRODUCT` is a product id, its domain (`example.com`, `https://www.example.com/` both work) or its name.

`--period` takes `7d`, `28d` (the default), `90d` or `365d` (also `1y`). `--compare year` sets the period against the same days a year earlier instead of the days just before.

Bing Webmaster Tools numbers appear as `bing_clicks`, `bing_impressions`, `bing_ctr` and `bing_avg_position`, and break down by `bing_query` and `bing_page`.

`movers` lists the values of a dimension that gained and lost the most of a count (`clicks`, `impressions`, `sessions`, `users`, `key_events`, `bing_clicks` or `bing_impressions`), with the previous and current value, the difference and the relative change.

`notes` are annotations on the dashboard's charts, such as launches. A note without `--product` applies to every product.

`products import` turns the Search Console sites a Google connection can read into products, each matched with the GA4 property on the same domain when `--ga4` is given. Without `--all` or sites it only shows what it would create.

Every command takes `--json` to print the API response unchanged, which is the stable format for scripts. The table output may change between versions.

Days Google may still revise are marked with `*` in `metrics`, and carry `"is_final": false` in JSON. In `--csv`, a number Google did not report is an empty cell.

Commands that delete data ask first. In a script, pass `--yes`.

## Examples

Daily clicks for two products into a spreadsheet:

```sh
shipfolio metrics example.com other.app --metrics clicks,impressions --period 90d --csv > clicks.csv
```

What lost the most clicks against the same 28 days last year:

```sh
shipfolio movers example.com query --compare year --limit 5
```

Mark a launch on the charts, from a deploy script:

```sh
shipfolio note add --product example.com today "Released v2.0"
```

Create a product for every Search Console site at once, with GA4 attached:

```sh
shipfolio google connections                              # find the connection ids
shipfolio products import --gsc con_… --ga4 con_…         # preview
shipfolio products import --gsc con_… --ga4 con_… --all --yes
```

Fail a nightly job when any product has a new alert:

```sh
test "$(shipfolio alerts --json | jq '.data | length')" -eq 0
```

## AI agents

Shipfolio serves the same data over MCP at `https://api.shipfolio.ai/mcp`. Clients that support MCP authorization (OAuth), such as Claude, Cursor and VS Code, need only that URL: they open a browser where you sign in and approve read-only access. Other clients send an API key: `shipfolio mcp` prints a config block for clients that read an `mcpServers` file. Give agents a key with only the `metrics:read` scope.

The REST API is described in OpenAPI 3.1 at <https://api.shipfolio.ai/openapi.json>.

## Reports

`shipfolio digest` prints this week's report as the Monday email reads, with Claude's summary when the server has Claude; it sends nothing. `shipfolio alerts explain ID` shows why a traffic-drop alert fired.

The other reports read what Shipfolio already holds: `opportunities`, `search brand|overlap|cannibalization`, `index`, `coverage`, `sitemaps`, `vitals`, `ai-traffic`, `visibility` and `gaps`. `--run` on `index`, `coverage` and `vitals` asks Google again now, `gaps --advise` asks Claude, and `sitemaps submit` writes to Search Console; these need a key with the `sync:write` scope, and submitting needs the Google account to have allowed it in the dashboard.

`prompts` manages the questions `visibility` is measured on. `prompts add stash.ws "best app to save links"` tracks a question; every configured assistant is then asked it once a week, each a paid question, so plans limit how many a workspace tracks. `--check` or `prompts check` asks now instead of waiting for the weekly pass (an assistant answers a prompt at most once a day), `prompts suggest` lists questions worth tracking without adding any, and `prompts rm` stops tracking one and asks first. Adding, removing, checking and suggesting need a key with `sync:write`.

`ranks --check`, `keywords`, `research PRODUCT DOMAIN` and `backlinks PRODUCT DOMAIN` buy data from DataForSEO out of the plan's monthly allowance. Each prints what it cost, and `shipfolio seo-data` shows what is left. `research PRODUCT` and `backlinks PRODUCT` without a domain list what is already kept, for free.

## SEO and GEO tasks

Shipfolio audits each product's site the way search engines and AI assistants' crawlers read it, checks which pages Google has indexed, and turns what it finds (and what you add from opportunities and suggestions) into tasks, each with how to fix it.

```console
$ shipfolio tasks --product alpha.com
ID          PRODUCT    LEVEL  TASK                                    WHERE                          STATUS
tsk_25c7…   alpha.com  fail   OAI-SearchBot is blocked in robots.txt  https://alpha.com/robots.txt   open
tsk_ec7f…   alpha.com  fail   Only 38 words without JavaScript        https://alpha.com/merge-pdf    open

$ shipfolio tasks show tsk_25c7…     # with the fix, e.g. the robots.txt lines to add
$ shipfolio tasks done tsk_25c7…     # Shipfolio compares the 28 days after with the 28 before
```

`shipfolio tasks --fix` prints every open task with its fix, which is a good brief for a coding agent working in the site's repository. `shipfolio audit PRODUCT` shows the latest audit (`--run` audits now), and `shipfolio suggest PRODUCT URL` asks Claude for a page's new title, description, sections, FAQ and structured data. Agents connected over MCP get the same through `get_tasks`.

## Configuration

| Variable | Meaning |
| --- | --- |
| `SHIPFOLIO_API_KEY` | API key; used instead of the saved key or browser sign-in |
| `SHIPFOLIO_API_URL` | API base URL, default `https://api.shipfolio.ai` |
| `SHIPFOLIO_CONFIG` | Config file path |

`--api-url` on any command overrides `SHIPFOLIO_API_URL`; `shipfolio login --api-url URL` saves it.

## Limits

Each key may make 120 requests a minute, and each workspace has a monthly allowance set by its plan. The CLI waits and retries briefly when rate limited; it does not retry when the monthly allowance is used up.

## Development

```sh
go test ./...
go run ./cmd/shipfolio help
```

The CLI uses only the Go standard library. Releases are built by GoReleaser when a `v*` tag is pushed.

## License

[MIT](LICENSE)
