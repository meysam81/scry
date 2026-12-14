<p align="center">
  <img src="assets/logo/scry.svg" alt="" width="120" height="120">
</p>

<h1 align="center">Scry</h1>

<p align="center">
  <strong>Your website has problems you can't see. Scry crawls it from your terminal and lists them: SEO, security headers, performance, accessibility, structured data and TLS, in one Go binary with SARIF and JUnit output for CI.</strong>
</p>

<p align="center">
  <a href="https://github.com/meysam81/scry/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/meysam81/scry/ci.yml?branch=main&label=CI&logo=githubactions&logoColor=white&style=flat-square"></a>
  <a href="https://github.com/meysam81/scry/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/meysam81/scry?label=release&logo=github&style=flat-square"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/github/license/meysam81/scry?style=flat-square"></a>
  <a href="https://developer.mend.io/github/meysam81/scry"><img alt="Renovate" src="https://img.shields.io/badge/renovate-enabled-1f8b4c?logo=renovatebot&logoColor=white&style=flat-square"></a>
  <br>
  <a href="go.mod"><img alt="Go version" src="https://img.shields.io/github/go-mod/go-version/meysam81/scry?logo=go&logoColor=white&style=flat-square"></a>
  <a href="https://github.com/meysam81/scry/releases/latest"><img alt="Binaries for Linux, macOS and Windows" src="https://img.shields.io/badge/binaries-linux%20%7C%20macOS%20%7C%20windows-2496ED?style=flat-square"></a>
  <a href="#verify-the-image"><img alt="Image signed with cosign" src="https://img.shields.io/badge/image-signed%20with%20cosign-5b3cc4?logo=sigstore&logoColor=white&style=flat-square"></a>
</p>

<p align="center">
  <img src="assets/demo.gif" alt="scry crawls 30 pages of meysam.io in under two seconds and opens the report in less: a summary by severity and category, then a search jumps to the missing Content-Security-Policy findings">
</p>

A page can return `200` and still ship without a canonical link, a Content-Security-Policy header,
a skip-navigation link or a valid JSON-LD block, and nobody notices until rankings or a security
review say so. Scry follows the links on your site, fetches each page, runs its checks against
every one and prints what it found, sorted by severity. This is a shortened real run against
`example.com` (the full report also lists the remaining info-level findings):

```text
$ scry crawl https://example.com

=== Scry Audit Report ===

URL:      https://example.com
Pages:    1
Duration: 0.4s

┌──────────┬───────┐
│ SEVERITY │ COUNT │
├──────────┼───────┤
│ Critical │     0 │
│ Warning  │    10 │
│ Info     │    11 │
└──────────┴───────┘

-- Warning Issues (10) --

  [security/missing-content-security-policy] https://example.com
  -> page is missing the Content-Security-Policy header

  [seo/missing-canonical] https://example.com
  -> page is missing a canonical link

  [seo/missing-meta-description] https://example.com
  -> page is missing a meta description

  [seo/title-length] https://example.com
  -> title length is 14 characters, expected 30-60
  ...
```

Scry fetches plain HTML over HTTP and obeys `robots.txt`. It needs no browser, account or API key
for a normal audit (see [what needs a browser](#what-needs-a-browser)).

## Quick start

Install it with Go, or take a binary from the
[releases](https://github.com/meysam81/scry/releases/latest):

```sh
go install github.com/meysam81/scry@latest
```

```sh
curl -sSL https://github.com/meysam81/scry/releases/latest/download/scry_linux_amd64.tar.gz | tar xz scry
```

Releases have archives for Linux (`amd64`, `arm64`, `i386`), macOS (`amd64`, `arm64`) and Windows
(`amd64`, `arm64`, `i386`, as `.zip`). Each release lists SHA-256 sums in `checksums.txt`. Or run
the container image (release images are distroless and run as a non-root user):

```sh
docker run --rm ghcr.io/meysam81/scry:v<version> crawl https://example.com
```

Then audit your own site:

```sh
scry crawl https://your-site.example
```

A crawl follows links from the URL you give it, up to 5 levels deep and 500 pages by default
(`--depth`, `--max-pages`). To audit one page, use `scry check <url>`.

## Commands

| Command                 | What it does                                                             |
| ----------------------- | ------------------------------------------------------------------------ |
| `scry crawl <url>`      | Crawl a site from a seed URL and audit every page it finds               |
| `scry check <url>`      | Audit a single page; `--watch` re-runs it every `--watch-interval` (30s) |
| `scry lighthouse <url>` | Run Lighthouse through the PageSpeed Insights API; takes `--psi-key`     |
| `scry validate`         | Print the configuration scry resolved from flags, env and `scry.yml`     |

Options worth knowing:

| Flag                                     | Command      | Meaning                                                    |
| ---------------------------------------- | ------------ | ---------------------------------------------------------- |
| `--depth`, `--max-pages`                 | crawl        | How far and how many pages (defaults 5 and 500)            |
| `--include`, `--exclude`                 | crawl        | Glob patterns for URLs to crawl or skip, repeatable        |
| `--rate-limit`, `--concurrency`          | crawl        | Requests per second (50) and parallel fetchers (10)        |
| `--ignore-robots`                        | crawl        | Crawl paths that `robots.txt` disallows                    |
| `--filter-category`, `--filter-severity` | crawl, check | Only report some categories (`seo,security`) or severities |
| `--rules`                                | crawl, check | A YAML file of [custom rules](#custom-rules)               |
| `--save-baseline`, `--compare-baseline`  | crawl        | See [baselines](#baselines)                                |
| `--metrics-push`                         | crawl        | Push results to a [Prometheus Pushgateway](#prometheus)    |
| `--output`, `-o`                         | all          | One or more [output formats](#output-formats)              |
| `--output-file`                          | all          | Where to write non-terminal output                         |
| `--fail-on`                              | all          | Exit 1 at `critical`, `warning` or `any` finding           |
| `--config`                               | all          | Path to a `scry.yml`                                       |

`scry <command> --help` lists the rest.

## What it checks

Every finding has a check name (`seo/missing-canonical`), a severity (critical, warning or info), a
URL and a message. The categories are `seo`, `health`, `performance`, `security`, `accessibility`,
`images`, `links`, `external-links`, `hreflang`, `structured-data` and `tls`, and
`--filter-category` takes those names. [docs/checks-catalog.md](docs/checks-catalog.md) lists every
check with its severity.

Beyond one-page checks, some run across the whole crawl: duplicate titles, orphan pages, pages deep
in the link graph, and hreflang return links and `x-default`. The structured-data checks parse
JSON-LD and validate it against bundled Schema.org type definitions and Google's Rich Results
requirements, and flag microdata they do not validate.

## Output formats

`--output` takes a comma-separated list of `terminal`, `json`, `csv`, `markdown`, `html`, `sarif`,
`junit`, `jsonl` and `pdf`.

```sh
scry crawl https://your-site.example --output terminal,json,html --output-file report
```

With more than one format, scry appends the extension (`report.json`, `report.html`) and prints
the `terminal` report to stdout. With a single format, `--output-file` is used exactly as written,
so name it `results.sarif` yourself.

## In CI

`--fail-on critical` (or `warning`, or `any`) makes scry exit with status 1 when a finding meets
the threshold. SARIF goes to GitHub code scanning, JUnit to GitLab and Jenkins test reports:

```yaml
- name: Audit the site
  run: |
    go install github.com/meysam81/scry@latest
    scry crawl ${{ vars.SITE_URL }} --output sarif,terminal --output-file results --fail-on critical

- name: Upload SARIF
  if: always()
  uses: github/codeql-action/upload-sarif@v4
  with:
    sarif_file: results.sarif
```

The upload job needs the `security-events: write` permission.
[examples/gitlab-ci.yml](examples/gitlab-ci.yml) is the GitLab equivalent.

### Baselines

A baseline lets CI fail only on what a change introduced:

```sh
scry crawl https://your-site.example --save-baseline baseline.json
scry crawl https://your-site.example --compare-baseline baseline.json
```

The second run reports only issues that are not in the baseline, matched by check name and URL.
Resolved and unchanged issues are counted in the log, not listed in the report.

## Custom rules

A rules file adds your own checks as [CEL](https://cel.dev) expressions over a `page` with `url`,
`status_code`, `content_type`, `headers`, `body`, `links`, `assets`, `depth`, `fetch_duration_ms`
and `in_sitemap`:

```yaml
rules:
  - name: "custom/missing-csp"
    severity: warning
    condition: |
      page.status_code == 200 && !('content-security-policy' in page.headers)
    message: "Missing Content-Security-Policy header"
```

```sh
scry crawl https://your-site.example --rules rules.yml
```

[rules/examples/security-headers.yml](rules/examples/security-headers.yml) has more, including a
`match` glob to limit a rule to some URLs.

## Prometheus

`--metrics-push http://pushgateway:9091` pushes the result of a crawl to a Pushgateway under the
job `scry`: crawl duration, issue counts by category and severity, and a 0 to 100 health score
(100 minus 10 per critical, 3 per warning and 1 per info finding).

## Configuration

Settings come from, highest first: command-line flags, `SCRY_*` environment variables, a
`scry.yml` (`--config`, else the current directory, else your home directory), then defaults.

```yaml
# scry.yml
crawl:
  max_depth: 3
  max_pages: 200
  exclude:
    - "/admin/*"
output:
  formats: [terminal, json]
  file: report
  fail_on: critical
```

`scry validate` prints what scry resolved. Every variable and key is in
[docs/configuration.md](docs/configuration.md).

## What needs a browser

Nothing in a default run does. Scry reads the HTML your server returns, so a page built entirely by
JavaScript looks empty to it. Three options bring in a browser:

- `--browser` renders pages through a headless Chromium. It connects to the Browserless endpoint
  named by `--browserless-url` (default `http://localhost:3000`), so you run that yourself.
- `--output pdf` launches a headless browser to print the HTML report to PDF.
- `scry lighthouse` calls Google's PageSpeed Insights API, not a local browser. Google rate-limits
  calls without a key (a keyless run got HTTP 429), so pass `--psi-key`. `--mode browserless`
  uses a Browserless endpoint instead (`SCRY_BROWSERLESS_URL`).

## Verify the image

Release images are published for `linux/amd64` and `linux/arm64`, signed with
[cosign](https://docs.sigstore.dev/cosign/system_config/installation/) without a long-lived key:

```sh
cosign verify ghcr.io/meysam81/scry:v<version> \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity https://github.com/meysam81/scry/.github/workflows/ci.yml@refs/heads/main
```

`ghcr.io/meysam81/scry:latest` is the newest CI build of `main`, not the newest release. Pin a
release tag in production.

## Contributing and security

Bug reports and fixes are welcome: see [CONTRIBUTING.md](CONTRIBUTING.md). Please report
vulnerabilities privately, as [SECURITY.md](SECURITY.md) describes.

## License

[Apache-2.0](LICENSE).

---

If Scry found something on your site you did not know about, a
[star](https://github.com/meysam81/scry) helps other people find it.
