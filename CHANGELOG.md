# Changelog

## [0.0.5](https://github.com/meysam81/scry/compare/v0.0.4...v0.0.5) (2026-12-28)


### Build & Dependencies

* **deps:** move to lipgloss v2 and keep non-terminal output plain ([#74](https://github.com/meysam81/scry/issues/74)) ([6eafe45](https://github.com/meysam81/scry/commit/6eafe45b2c4c5265750b3e7aacebdd4e353307e4))
* **deps:** pin golang docker tag to 3e9fdd8 ([#75](https://github.com/meysam81/scry/issues/75)) ([cbebc42](https://github.com/meysam81/scry/commit/cbebc4282e36e989e9b2768ec818183fc173a98a))
* **deps:** update non-major dependencies ([#72](https://github.com/meysam81/scry/issues/72)) ([da2455f](https://github.com/meysam81/scry/commit/da2455f33f2776614ecd5c00ccf797f274204754))
* **deps:** update non-major dependencies ([#76](https://github.com/meysam81/scry/issues/76)) ([4376b16](https://github.com/meysam81/scry/commit/4376b16220a39bbd1465073149f30f882a596ce4))
* **deps:** update pre-commit hook oxc-project/mirrors-oxlint to v1.97.0 ([#73](https://github.com/meysam81/scry/issues/73)) ([312d0aa](https://github.com/meysam81/scry/commit/312d0aa24ed6c892c10ddb2432245a5cb1728363))


### CI

* run go test on pull requests and pushes again ([#70](https://github.com/meysam81/scry/issues/70)) ([beaa941](https://github.com/meysam81/scry/commit/beaa94144f5a663c8b54bbf3668cf3c696d2eb8f))


### Documentation

* re-record the README screencast on v0.0.4 ([#68](https://github.com/meysam81/scry/issues/68)) ([c39b089](https://github.com/meysam81/scry/commit/c39b089bc714434836220f5f120082ced8948145))
* show the screencast's report within three seconds ([#71](https://github.com/meysam81/scry/issues/71)) ([0c96bba](https://github.com/meysam81/scry/commit/0c96bbae10c62bc1c3bff1e676cdd48f6c63a5ee))

## [0.0.4](https://github.com/meysam81/scry/compare/v0.0.3...v0.0.4) (2026-12-14)


### Bug Fixes

* stop false positives on orphan pages, resource hints, HEAD-only 404 and bare-host URLs ([#67](https://github.com/meysam81/scry/issues/67)) ([3c329d2](https://github.com/meysam81/scry/commit/3c329d28fae6f8ec95c70483cbd199d3d1c51df5))


### Documentation

* add a screencast of a real crawl to the README ([#64](https://github.com/meysam81/scry/issues/64)) ([544e01e](https://github.com/meysam81/scry/commit/544e01e1b2454c0197f12a348e4186e9e1709ef5))


### Tests

* make go test ./... pass from any checkout ([#65](https://github.com/meysam81/scry/issues/65)) ([e65bf84](https://github.com/meysam81/scry/commit/e65bf8478d939373a6e8c39022fda4ec8a28d17c))

## [0.0.3](https://github.com/meysam81/scry/compare/v0.0.2...v0.0.3) (2026-12-14)


### Features

* add deep structured-data inspection ([f84d59a](https://github.com/meysam81/scry/commit/f84d59adedc74778c2a4bf2c932d3d2333e1f19e))


### Bug Fixes

* **CI:** disable always-failing job ([ac3dbad](https://github.com/meysam81/scry/commit/ac3dbad8a4ee6e667bb110859226e4ca63f92866))
* **CI:** make sec happy ([8dd0435](https://github.com/meysam81/scry/commit/8dd04356b1a5d0b89ad677c8dd9e0a0b0477abd7))
* **ci:** pin golangci-lint to v2.15.0 and name the repeated strings ([#44](https://github.com/meysam81/scry/issues/44)) ([e3cd87c](https://github.com/meysam81/scry/commit/e3cd87ca87ab95ece64ce734b6d372bbf02bc520))
* **deps-security:** update module github.com/google/cel-go to v0.30.0 [security] ([#35](https://github.com/meysam81/scry/issues/35)) ([c9e6827](https://github.com/meysam81/scry/commit/c9e68278f22668fd2a1f1db005d05c1ec4eca137))
* **deps-security:** update module golang.org/x/net to v0.62.0 [security] ([#36](https://github.com/meysam81/scry/issues/36)) ([ff7d28b](https://github.com/meysam81/scry/commit/ff7d28be5600a2b9390594b6a29224bbee08b78d))
* **deps-security:** update module golang.org/x/net to v0.64.0 [security] ([0135838](https://github.com/meysam81/scry/commit/0135838a8177c7879c978ee288c63a6febbd286a))
* **deps:** update module github.com/urfave/cli/v3 to v3.8.0 ([#11](https://github.com/meysam81/scry/issues/11)) ([8f9b4c5](https://github.com/meysam81/scry/commit/8f9b4c50d750129abdfe0a13ce9ff4cd8878578f))
* stop false positives on external-links/broken and accessibility/empty-link ([#63](https://github.com/meysam81/scry/issues/63)) ([3ebc784](https://github.com/meysam81/scry/commit/3ebc784b55a00c08c20416703059ca9404c151d2))
* stop false positives on redirect-loop, missing-charset and no-http2 ([#62](https://github.com/meysam81/scry/issues/62)) ([5f41a17](https://github.com/meysam81/scry/commit/5f41a17662694e4b5dc2985780d32352c038f018))


### Build & Dependencies

* add a just store recipe for directory-listing images ([9eb139b](https://github.com/meysam81/scry/commit/9eb139b05ce22b516644d9ea8d18c5a3be2b18b1))
* **deps:** pin dependencies ([#49](https://github.com/meysam81/scry/issues/49)) ([cbed587](https://github.com/meysam81/scry/commit/cbed5874a5fca2fdfc9cd85125d6840418306647))
* **deps:** update actions/checkout action to v7 ([#45](https://github.com/meysam81/scry/issues/45)) ([1c05e8a](https://github.com/meysam81/scry/commit/1c05e8a7c6d28910f03abc0f1799beeefee2ac92))
* **deps:** update actions/setup-go action to v7 ([#46](https://github.com/meysam81/scry/issues/46)) ([c93bb2c](https://github.com/meysam81/scry/commit/c93bb2c5102e9fd696a919e268af95906f09dc44))
* **deps:** update cachix/install-nix-action action to v32 ([#61](https://github.com/meysam81/scry/issues/61)) ([a1c2924](https://github.com/meysam81/scry/commit/a1c2924f19e68038d275776a5cb855d5660a1592))
* **deps:** update dependency prettier to v3.10.1 ([#53](https://github.com/meysam81/scry/issues/53)) ([5760271](https://github.com/meysam81/scry/commit/5760271a3dd9d95fa4f76dbee1b9204e6cb2308c))
* **deps:** update dependency typescript to v7 ([#47](https://github.com/meysam81/scry/issues/47)) ([b9a7c40](https://github.com/meysam81/scry/commit/b9a7c4072e21830424825b5d701b433528690659))
* **deps:** update docker/login-action action to v4.8.0 ([#51](https://github.com/meysam81/scry/issues/51)) ([1d0d115](https://github.com/meysam81/scry/commit/1d0d115488380642384d48b355cc69c4034be32a))
* **deps:** update go module directive to v1.27.5 ([#40](https://github.com/meysam81/scry/issues/40)) ([a6e614c](https://github.com/meysam81/scry/commit/a6e614caa6ba360dd1fad02524fb2e0e949298a9))
* **deps:** update golang docker tag to v1.27 ([#31](https://github.com/meysam81/scry/issues/31)) ([359c7d4](https://github.com/meysam81/scry/commit/359c7d44a478983e4efd4aa8fe24e0b775ad6695))
* **deps:** update module github.com/jedib0t/go-pretty/v6 to v6.9.3 ([#26](https://github.com/meysam81/scry/issues/26)) ([c58afc9](https://github.com/meysam81/scry/commit/c58afc9f3833a4511619276836dc681cf7909ae7))
* **deps:** update module github.com/prometheus/client_golang to v1.25.0 ([#30](https://github.com/meysam81/scry/issues/30)) ([d45b70b](https://github.com/meysam81/scry/commit/d45b70b37abf3a2c42a11cbb445ad6875e3baadd))
* **deps:** update module github.com/rs/zerolog to v1.35.1 ([#32](https://github.com/meysam81/scry/issues/32)) ([d763d84](https://github.com/meysam81/scry/commit/d763d84e8899308418b207ded54791c961b3941c))
* **deps:** update module github.com/urfave/cli/v3 to v3.14.0 ([#41](https://github.com/meysam81/scry/issues/41)) ([741682d](https://github.com/meysam81/scry/commit/741682d3fa6ae54be47df9a4592048a099336e89))
* **deps:** update module golang.org/x/time to v0.16.0 ([#42](https://github.com/meysam81/scry/issues/42)) ([95bb055](https://github.com/meysam81/scry/commit/95bb055481461661fd202f75601ae957d2c6267f))
* **deps:** update non-major dependencies ([#25](https://github.com/meysam81/scry/issues/25)) ([11caa56](https://github.com/meysam81/scry/commit/11caa567d427571fcc999915612d50259b4638ea))
* **deps:** update pre-commit hook reteps/dockerfmt to v1 ([#54](https://github.com/meysam81/scry/issues/54)) ([c4952f8](https://github.com/meysam81/scry/commit/c4952f8550b0ab1476a1c4daee2c155f2de35c2d))
* **deps:** update pre-commit hooks ([#50](https://github.com/meysam81/scry/issues/50)) ([2d30077](https://github.com/meysam81/scry/commit/2d30077391e34efc586b9a10a2e99cee152a8d57))
* **deps:** update sigstore/cosign-installer action to v3.10.1 ([#43](https://github.com/meysam81/scry/issues/43)) ([926b450](https://github.com/meysam81/scry/commit/926b450246b53da61d700eedadb0b56a34112822))
* **deps:** update sigstore/cosign-installer action to v4 ([5d79407](https://github.com/meysam81/scry/commit/5d79407d6505b7a490b381dda199682f174d7502))
* **release:** every platform, SBOMs, signed checksums, brew and nix ([#56](https://github.com/meysam81/scry/issues/56)) ([bcf428a](https://github.com/meysam81/scry/commit/bcf428a20929dadcc76cc238afda0be49614af58))


### Chores

* **deps:** lock file maintenance ([#22](https://github.com/meysam81/scry/issues/22)) ([f5f3bfd](https://github.com/meysam81/scry/commit/f5f3bfd88aa2efb77aa5446ddc044132f546f4d5))
* **deps:** update dependency typescript to v6 ([#9](https://github.com/meysam81/scry/issues/9)) ([09aaef0](https://github.com/meysam81/scry/commit/09aaef0cfefcc8603917f9ea3b13f62d27843c70))
* **deps:** update docker/login-action action to v4 ([#10](https://github.com/meysam81/scry/issues/10)) ([1092eec](https://github.com/meysam81/scry/commit/1092eec96931e598947a65792b1820bdc0248fe4))
* **deps:** update docker/setup-buildx-action action to v4 ([#12](https://github.com/meysam81/scry/issues/12)) ([9802513](https://github.com/meysam81/scry/commit/98025131a064f9ae566b178040aa4bff512d7d06))
* **deps:** update docker/setup-qemu-action action to v4 ([#13](https://github.com/meysam81/scry/issues/13)) ([5fce510](https://github.com/meysam81/scry/commit/5fce5102c799ab6a0802f5d7719618f4e5a5809c))
* **deps:** update goreleaser/goreleaser-action action to v7 ([#14](https://github.com/meysam81/scry/issues/14)) ([29710f0](https://github.com/meysam81/scry/commit/29710f0f9be6e9ea7adfe8309e85bc3894791d51))
* **renovate:** inherit from org base ([922af08](https://github.com/meysam81/scry/commit/922af0890e433e7bfa104b28c829cfcbf6bbe888))


### CI

* pin actions to commit SHAs, release-please manifest config ([#39](https://github.com/meysam81/scry/issues/39)) ([7955394](https://github.com/meysam81/scry/commit/7955394fa55e3ce4e9fddbdb8d6c2fc55ada59b3))
* pin pre-commit hooks and CI tool versions ([#48](https://github.com/meysam81/scry/issues/48)) ([ff00f98](https://github.com/meysam81/scry/commit/ff00f98e67671125ebe8c217c5ee9b27d00ce478))
* **release:** skip brew and nix when the tap token is missing ([#58](https://github.com/meysam81/scry/issues/58)) ([9c5f83b](https://github.com/meysam81/scry/commit/9c5f83b1c3d36f5d0c7e83f41354daee7a92ea34))


### Documentation

* add the logo above the README title ([ee9ac4e](https://github.com/meysam81/scry/commit/ee9ac4e7f3f7bb24527c67ec48f883668d842f2f))
* rewrite the README against the code, add CONTRIBUTING and SECURITY ([#55](https://github.com/meysam81/scry/issues/55)) ([1f81e26](https://github.com/meysam81/scry/commit/1f81e2618c2065dd25abe383be601879c714bc1e))

## [0.0.2](https://github.com/meysam81/scry/compare/v0.0.1...v0.0.2) (2026-03-25)


### Bug Fixes

* **CI:** create windows assets in zip ([584a14b](https://github.com/meysam81/scry/commit/584a14bc6027ec15736cc8423386d36686757b92))

## 0.0.1 (2026-03-13)


### Features

* add golangci config with a list of static and vuln checks ([980e426](https://github.com/meysam81/scry/commit/980e426bdd70e84ed61826e783b9c667c2d2ff81))
* add pre-commit and renovate ([d0a6d2d](https://github.com/meysam81/scry/commit/d0a6d2d9a20dc98e814e7080591198d4e60a52b0))
* complete audit with SEO power tools and CI/CD integrations ([d9ed4e0](https://github.com/meysam81/scry/commit/d9ed4e0117dd75275cb8fb72ff17600c00f61297))
* initial commit ([7c036af](https://github.com/meysam81/scry/commit/7c036af5dadd41735506ecb6728e9d3241c193df))
* initial setup ([80a83fa](https://github.com/meysam81/scry/commit/80a83fa21d0b33bea7c25efe3d12eca3a5258356))
* move logger to its own module ([8c1efe9](https://github.com/meysam81/scry/commit/8c1efe961047fc7c2fe7cbdbe1ae85945cdfde4d))


### Bug Fixes

* apply more idiomatic arg parsing through urfave destination ([4dcd93f](https://github.com/meysam81/scry/commit/4dcd93fd87e5f232d6ef07eeafd81fd6d30788e1))
* **CI:** add normal dockerfile ([2fcb706](https://github.com/meysam81/scry/commit/2fcb706456dd43b4642b855bac26a701d99b27aa))
* **CI:** comment broken jobs ([f4c07c0](https://github.com/meysam81/scry/commit/f4c07c0c982c670944c2e367fff3b1c27886eb26))
* **CI:** run on GH ubuntu ([c301aa3](https://github.com/meysam81/scry/commit/c301aa3a7ecd19e7064fc6d79225b8a5f586468a))
* **CLI:** add the allowed output to the help ([63aa2c3](https://github.com/meysam81/scry/commit/63aa2c3e3b440c14c2a6798b24005f15955a2799))
* **docs:** remove duplicate dashes ([a4fcdee](https://github.com/meysam81/scry/commit/a4fcdee8b4a42f04eebe94af75a1a73855f21bf7))
* update README and add CEL & baseline to cli ([33ec233](https://github.com/meysam81/scry/commit/33ec23377b405149f0ae369ecca6e3ffd626e1e4))
