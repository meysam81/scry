build:
  go build

test:
  go test -race ./...

run-example:
  go run . crawl https://httpbin.org --output terminal

check:
  golangci-lint run ./...
  go test ./...

# Directory-listing images in store/ (git-ignored): the logo, a share image and
# terminal captures of scry auditing the fixture site in test/fixtures/site,
# which this serves on localhost. Needs nix and python3.
store:
  #!/usr/bin/env bash
  set -euo pipefail
  port="${STORE_PORT:-19601}"
  url="http://localhost:${port}/"
  out="$PWD/store"
  work="$(mktemp -d)"
  trap 'kill "${server:-}" 2>/dev/null || true; rm -rf "$work"' EXIT
  nixbin() { echo "$(nix build "nixpkgs#$1" --no-link --print-out-paths | head -n1)"; }
  freeze="$(nixbin charm-freeze)/bin/freeze"
  rsvg="$(nixbin librsvg)/bin/rsvg-convert"
  mono="$(nixbin jetbrains-mono)/share/fonts/truetype"
  sans="$(nixbin inter)/share/fonts/truetype"
  rm -rf "$out"; mkdir -p "$out" "$work/bin" "$work/fc"
  cat > "$work/fc/fonts.conf" <<CONF
  <?xml version="1.0"?><!DOCTYPE fontconfig SYSTEM "fonts.dtd"><fontconfig>
  <dir>$mono</dir><dir>$sans</dir><cachedir>$work/fc/cache</cachedir></fontconfig>
  CONF
  FONTCONFIG_FILE="$work/fc/fonts.conf" fc-match "JetBrains Mono" | grep -q JetBrains || { echo "JetBrains Mono not found" >&2; exit 1; }
  render() { FONTCONFIG_FILE="$work/fc/fonts.conf" "$rsvg" "$@"; }

  render -w 512 -h 512 assets/logo/scry.svg -o "$out/logo-512.png"

  # Share image: the README's own claims, no address.
  cat > "$work/og.svg" <<SVG
  <svg xmlns="http://www.w3.org/2000/svg" width="1200" height="630" viewBox="0 0 1200 630">
  <rect width="1200" height="630" fill="#0F172A"/>
  <g transform="translate(80 72) scale(0.14)">$(sed -e '1s/<svg[^>]*>//' -e '$s/<\/svg>//' assets/logo/scry.svg)</g>
  <text x="168" y="124" font-family="Inter" font-weight="700" font-size="44" fill="#F8FAFC">Scry</text>
  <text x="80" y="330" font-family="Inter" font-weight="700" font-size="76" letter-spacing="-1.5" fill="#F8FAFC">Your website has problems</text>
  <text x="80" y="418" font-family="Inter" font-weight="700" font-size="76" letter-spacing="-1.5" fill="#F59E0B">you can't see.</text>
  <text x="80" y="498" font-family="Inter" font-size="30" fill="#CBD5E1">Scry crawls it from your terminal and lists them: SEO, security</text>
  <text x="80" y="538" font-family="Inter" font-size="30" fill="#CBD5E1">headers, performance, accessibility, structured data and TLS.</text>
  </svg>
  SVG
  render "$work/og.svg" -o "$out/og.png"

  # The binary is called scry in every capture, and logs stay out of them.
  go build -o "$work/bin/scry.real" .
  printf '#!/bin/sh\nexec "%s/bin/scry.real" --log-level error "$@"\n' "$work" > "$work/bin/scry"
  chmod +x "$work/bin/scry"
  python3 -m http.server "$port" --bind 127.0.0.1 --directory test/fixtures/site >/dev/null 2>&1 &
  server=$!
  for _ in $(seq 50); do curl -fs -o /dev/null "$url" && break; sleep 0.1; done

  # shot <file> <lines> <command...>: runs the command in a scratch dir and
  # captures it, truncated to <lines> lines so it fits the 16:10 frame.
  shot() {
    local file="$1" lines="$2"; shift 2
    printf '%s\n' 'echo "$ ${CMD//; /$'"'"'\n$ '"'"'}"' 'eval "$CMD" 2>&1 | head -n "$LINES_MAX"' > "$work/shot.sh"
    ( cd "$work" && CMD="$*" LINES_MAX="$lines" CLICOLOR_FORCE=1 PATH="$work/bin:$PATH" "$freeze" --execute "bash shot.sh" -o "$work/shot.svg" \
        --font.family "JetBrains Mono" --font.size 16 --line-height 1.25 -W 1280 -H 800 --padding 28 --margin 0 \
        --window --theme dracula --background "#0F172A" --border.radius 10 </dev/null >/dev/null )
    render "$work/shot.svg" -o "$out/$file"
  }
  shot 01-report.png 33 "scry crawl $url"
  shot 02-security.png 36 "scry crawl $url --filter-category security --filter-severity warning"
  shot 03-sarif.png 34 "scry crawl $url --output sarif --output-file results.sarif; sed -n '/\"results\"/,\$p' results.sarif | sed 's/^      //'"
  shot 04-ci-exit.png 36 "scry crawl $url --fail-on critical --filter-category links --filter-severity critical;echo \"exit: \$?\""
  ls -l "$out"

# README screencast (assets/demo.gif) plus store/demo.mp4 and store/demo.png,
# from demo/scry.tape: a real crawl of meysam.io. Run it after `just store`,
# which empties store/. Needs nix and network access.
demo:
  #!/usr/bin/env bash
  set -euo pipefail
  work="$(mktemp -d)"
  trap 'rm -rf "$work"' EXIT
  nixbin() { echo "$(nix build "nixpkgs#$1" --no-link --print-out-paths | head -n1)"; }
  mono="$(nixbin jetbrains-mono)/share/fonts/truetype"
  mkdir -p store "$work/bin" "$work/fc"
  cat > "$work/fc/fonts.conf" <<CONF
  <?xml version="1.0"?><!DOCTYPE fontconfig SYSTEM "fonts.dtd"><fontconfig>
  <dir>$mono</dir><cachedir>$work/fc/cache</cachedir></fontconfig>
  CONF
  go build -trimpath -o "$work/bin/scry" .
  FONTCONFIG_FILE="$work/fc/fonts.conf" DEMO_BIN="$work/bin" "$(nixbin vhs)/bin/vhs" demo/scry.tape
