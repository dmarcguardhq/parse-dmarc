# Changelog

## [1.8.1](https://github.com/dmarcguardhq/parse-dmarc/compare/v1.8.0...v1.8.1) (2027-01-01)


### Build & Dependencies

* **deps:** update actions/create-github-app-token action to v3.4.0 ([#291](https://github.com/dmarcguardhq/parse-dmarc/issues/291)) ([60916a3](https://github.com/dmarcguardhq/parse-dmarc/commit/60916a3985e3816485d983de6542f5726c77629d))
* **deps:** update cachix/install-nix-action action to v32 ([#283](https://github.com/dmarcguardhq/parse-dmarc/issues/283)) ([26bdfdc](https://github.com/dmarcguardhq/parse-dmarc/commit/26bdfdcf9f31b12defefbbdd69b3bacef7d9b305))
* **deps:** update module github.com/coreos/go-oidc/v3 to v3.22.0 ([#292](https://github.com/dmarcguardhq/parse-dmarc/issues/292)) ([6b2ff9d](https://github.com/dmarcguardhq/parse-dmarc/commit/6b2ff9dece98d18b34011703adb896c96ba6b938))
* **deps:** update non-major dependencies ([#261](https://github.com/dmarcguardhq/parse-dmarc/issues/261)) ([7bafb5e](https://github.com/dmarcguardhq/parse-dmarc/commit/7bafb5e1d53e6f7af80843c6eea324f5e7eb9ac4))

## [1.8.0](https://github.com/dmarcguardhq/parse-dmarc/compare/v1.7.3...v1.8.0) (2026-12-20)


### Features

* **api:** liveness and readiness endpoints ([#265](https://github.com/dmarcguardhq/parse-dmarc/issues/265)) ([39f2ea4](https://github.com/dmarcguardhq/parse-dmarc/commit/39f2ea4f2762fcf1cc394a4954072680538c3ed5))
* **config:** add MAX_REPORT_SIZE_MB for reports over 16 MB ([#290](https://github.com/dmarcguardhq/parse-dmarc/issues/290)) ([95cb607](https://github.com/dmarcguardhq/parse-dmarc/commit/95cb6078d9d3d13a18a0c77385f4dbc5675ba474))
* **logger:** JSON log format ([#266](https://github.com/dmarcguardhq/parse-dmarc/issues/266)) ([0231bab](https://github.com/dmarcguardhq/parse-dmarc/commit/0231bab2d5ca7f4c3ae0bd4ffe67b35c3100d629))


### Bug Fixes

* **api:** send CORS headers only to configured origins ([#263](https://github.com/dmarcguardhq/parse-dmarc/issues/263)) ([d329c6a](https://github.com/dmarcguardhq/parse-dmarc/commit/d329c6ad64693577bf1bbc0b2a6b7faf403a6565))
* **docker:** the release image can write to a fresh data volume ([#280](https://github.com/dmarcguardhq/parse-dmarc/issues/280)) ([c62ce66](https://github.com/dmarcguardhq/parse-dmarc/commit/c62ce66899047dc77e1159d0807f581777cd67e6))
* drain the HTTP server before closing the database on shutdown ([#264](https://github.com/dmarcguardhq/parse-dmarc/issues/264)) ([6345fd9](https://github.com/dmarcguardhq/parse-dmarc/commit/6345fd9d7616994bd5fdb6e2be032a3c659fc8e8))
* **imap:** time out a connection the server stops answering ([#262](https://github.com/dmarcguardhq/parse-dmarc/issues/262)) ([4329118](https://github.com/dmarcguardhq/parse-dmarc/commit/43291180e9db98583554ae176b71851e93851a54))
* **parser:** normalize result words and read RFC 9990 fields ([#268](https://github.com/dmarcguardhq/parse-dmarc/issues/268)) ([2f8758a](https://github.com/dmarcguardhq/parse-dmarc/commit/2f8758ac3474def36f3da3e28b10838b819ca6e8))
* **parser:** read report dates written with decimals ([#289](https://github.com/dmarcguardhq/parse-dmarc/issues/289)) ([9a559f7](https://github.com/dmarcguardhq/parse-dmarc/commit/9a559f70ce71b7c76f8e6e4d759abb271890bff3))
* **storage:** keep different reports that share a report ID ([#288](https://github.com/dmarcguardhq/parse-dmarc/issues/288)) ([d4bf8cf](https://github.com/dmarcguardhq/parse-dmarc/commit/d4bf8cfdfc90b80c6282bd7f99e30b0c0674ed2c))
* **storage:** keep SQLite temporary tables and sorts in memory ([#267](https://github.com/dmarcguardhq/parse-dmarc/issues/267)) ([615141a](https://github.com/dmarcguardhq/parse-dmarc/commit/615141a99c98babfae0159518edb25464bd9e440))


### Build & Dependencies

* bun run store writes the directory-listing images ([#284](https://github.com/dmarcguardhq/parse-dmarc/issues/284)) ([407b92c](https://github.com/dmarcguardhq/parse-dmarc/commit/407b92cec734e8123c690e5800250a4cab406302))
* **deps:** pin dependencies ([#260](https://github.com/dmarcguardhq/parse-dmarc/issues/260)) ([ee1a178](https://github.com/dmarcguardhq/parse-dmarc/commit/ee1a1782e9a98cb92795239a756979f425af8925))
* **deps:** pin docker/dockerfile docker tag to 572cebb ([#271](https://github.com/dmarcguardhq/parse-dmarc/issues/271)) ([5bdcf90](https://github.com/dmarcguardhq/parse-dmarc/commit/5bdcf90cd8b279fa9904d97d23cf2187ab62042e))
* **deps:** update dependency @playwright/test to v1.65.2 ([#286](https://github.com/dmarcguardhq/parse-dmarc/issues/286)) ([6c59eaf](https://github.com/dmarcguardhq/parse-dmarc/commit/6c59eaf16caaeda0551cf65d4b436dcae42c75a6))
* **deps:** update dependency prettier to v3.10.1 ([#273](https://github.com/dmarcguardhq/parse-dmarc/issues/273)) ([ee26697](https://github.com/dmarcguardhq/parse-dmarc/commit/ee26697ae7deea226a199e21cb458afe6e766b59))
* **deps:** update module github.com/goccy/go-json to v0.12.0 ([#269](https://github.com/dmarcguardhq/parse-dmarc/issues/269)) ([33cb129](https://github.com/dmarcguardhq/parse-dmarc/commit/33cb1296947cf32d122416174d5bff46ed8bdb58))
* **deps:** update module modernc.org/sqlite to v1.62.0 ([#252](https://github.com/dmarcguardhq/parse-dmarc/issues/252)) ([c1b7953](https://github.com/dmarcguardhq/parse-dmarc/commit/c1b7953b4d68d1a70373f7cc0ac9a334856ad7b2))
* **deps:** update module modernc.org/sqlite to v1.63.0 ([#274](https://github.com/dmarcguardhq/parse-dmarc/issues/274)) ([86a816c](https://github.com/dmarcguardhq/parse-dmarc/commit/86a816cf603115904c43240733a506fa9e0bf4ff))
* **deps:** update nginx docker tag to v1.31.7 ([#253](https://github.com/dmarcguardhq/parse-dmarc/issues/253)) ([f85415c](https://github.com/dmarcguardhq/parse-dmarc/commit/f85415cdf3b273e8a590a9cacdd2f2ea30f45ae6))
* **deps:** update pre-commit hook reteps/dockerfmt to v1 ([#285](https://github.com/dmarcguardhq/parse-dmarc/issues/285)) ([020920a](https://github.com/dmarcguardhq/parse-dmarc/commit/020920a0a464fd706826017c0d8980cc3d57814b))
* **deps:** update pre-commit hooks ([#270](https://github.com/dmarcguardhq/parse-dmarc/issues/270)) ([51ce9ab](https://github.com/dmarcguardhq/parse-dmarc/commit/51ce9ab3bb4c6f7505e7befb57078308b8dbb6de))
* **deps:** update pre-commit hooks ([#282](https://github.com/dmarcguardhq/parse-dmarc/issues/282)) ([939b62c](https://github.com/dmarcguardhq/parse-dmarc/commit/939b62cba65ffc65194216d939039d0767c333f2))
* **release:** every platform the SQLite driver supports, SBOMs and signed checksums ([#275](https://github.com/dmarcguardhq/parse-dmarc/issues/275)) ([9fa2271](https://github.com/dmarcguardhq/parse-dmarc/commit/9fa2271043a7cb4f6f6dc6ad31a95e8535171131))


### Chores

* **deps:** lock file maintenance ([#251](https://github.com/dmarcguardhq/parse-dmarc/issues/251)) ([e862d64](https://github.com/dmarcguardhq/parse-dmarc/commit/e862d64f2c2435eb441ab905b0d5512e359e951f))
* prepare release 1.7.4 ([6fbebba](https://github.com/dmarcguardhq/parse-dmarc/commit/6fbebba116a6a5dc504e94298cf76a861bb69bc6))
* prepare release 1.8.0 ([4e75dcb](https://github.com/dmarcguardhq/parse-dmarc/commit/4e75dcb7e1958a33f4f6c2aaadab10eb241452e6))
* sponsor through GitHub Sponsors and Buy Me a Coffee only ([#279](https://github.com/dmarcguardhq/parse-dmarc/issues/279)) ([034cabf](https://github.com/dmarcguardhq/parse-dmarc/commit/034cabfec542e6315e0cf1d290c341791798a9b7))


### CI

* open the release PR with a GitHub App token, so CI runs on it ([#287](https://github.com/dmarcguardhq/parse-dmarc/issues/287)) ([24959a5](https://github.com/dmarcguardhq/parse-dmarc/commit/24959a5adc5cacab05248e5c326225a1477acdcb))
* pin pre-commit hooks and CI tool versions ([#257](https://github.com/dmarcguardhq/parse-dmarc/issues/257)) ([c264d8e](https://github.com/dmarcguardhq/parse-dmarc/commit/c264d8e664bc023fdbb8c63bc88636b0408f3338))
* **release:** publish the MCP manifest to the registry after each release ([#278](https://github.com/dmarcguardhq/parse-dmarc/issues/278)) ([a0ca5de](https://github.com/dmarcguardhq/parse-dmarc/commit/a0ca5def709e6f8d1805d78414fa5d339596801b))
* **release:** skip brew and nix when the tap token is missing ([#281](https://github.com/dmarcguardhq/parse-dmarc/issues/281)) ([7bba751](https://github.com/dmarcguardhq/parse-dmarc/commit/7bba75124f246731a67506c4eb84e7349177d745))

## [1.7.3](https://github.com/dmarcguardhq/parse-dmarc/compare/v1.7.2...v1.7.3) (2026-11-08)


### Features

* **dashboard:** show the running version in the footer ([#243](https://github.com/dmarcguardhq/parse-dmarc/issues/243)) ([66d1c27](https://github.com/dmarcguardhq/parse-dmarc/commit/66d1c2756afe7db8646bbd339e890e116606ca03)), closes [#241](https://github.com/dmarcguardhq/parse-dmarc/issues/241)
* **deps-security:** update module github.com/go-jose/go-jose/v4 to v4.1.6 [security] ([#242](https://github.com/dmarcguardhq/parse-dmarc/issues/242)) ([6baa8de](https://github.com/dmarcguardhq/parse-dmarc/commit/6baa8de18f917caa8360d6f80492349e95944bb1))
* **deps-security:** update module golang.org/x/text to v0.41.0 [security] ([#239](https://github.com/dmarcguardhq/parse-dmarc/issues/239)) ([a058c12](https://github.com/dmarcguardhq/parse-dmarc/commit/a058c129268fe75e2515064c1960ccddb5f45165))


### Bug Fixes

* **api:** bound the dashboard HTTP server timeouts ([#230](https://github.com/dmarcguardhq/parse-dmarc/issues/230)) ([467d601](https://github.com/dmarcguardhq/parse-dmarc/commit/467d6012d2534a6f1df7b85044b9efd41a36d94c))
* **ci:** label main-branch images "edge" instead of a git ref ([#249](https://github.com/dmarcguardhq/parse-dmarc/issues/249)) ([b01440c](https://github.com/dmarcguardhq/parse-dmarc/commit/b01440c05476998db30d8459e00df4e89e89422e)), closes [#245](https://github.com/dmarcguardhq/parse-dmarc/issues/245)
* **config:** bind the dashboard to loopback unless SERVER_HOST is set ([#233](https://github.com/dmarcguardhq/parse-dmarc/issues/233)) ([daff2af](https://github.com/dmarcguardhq/parse-dmarc/commit/daff2af754ed8c814a4f3f39fc87c94ebf368ff4))


### Build & Dependencies

* **deps:** update go module directive to v1.27.3 ([#237](https://github.com/dmarcguardhq/parse-dmarc/issues/237)) ([045cfa7](https://github.com/dmarcguardhq/parse-dmarc/commit/045cfa7b9fb252d0c7d1cd668b3590b59ba8d791))
* **deps:** update module github.com/prometheus/client_golang to v1.25.0 ([#238](https://github.com/dmarcguardhq/parse-dmarc/issues/238)) ([adae529](https://github.com/dmarcguardhq/parse-dmarc/commit/adae529f137737b444cf9ffbc457d2d146593c8e))
* **deps:** update non-major dependencies ([#247](https://github.com/dmarcguardhq/parse-dmarc/issues/247)) ([3af6ba7](https://github.com/dmarcguardhq/parse-dmarc/commit/3af6ba72123c0a2b8d226e5f0b2f3a7bf3c98510))


### Chores

* **ci:** fail build-prod when the release has no notes ([#235](https://github.com/dmarcguardhq/parse-dmarc/issues/235)) ([ab260b6](https://github.com/dmarcguardhq/parse-dmarc/commit/ab260b607c49532f6bb5be53a6b90ea21797f6d9))
* **deps:** do not wait for golang min age ([31a25ef](https://github.com/dmarcguardhq/parse-dmarc/commit/31a25ef914093d29b8ea098b9c7fcbd8fe240efb))
* **deps:** lock file maintenance ([#246](https://github.com/dmarcguardhq/parse-dmarc/issues/246)) ([5414de7](https://github.com/dmarcguardhq/parse-dmarc/commit/5414de736d8078f74d66cbb4455f9f24e5190004))
* prepare release 1.7.3, again ([88601ce](https://github.com/dmarcguardhq/parse-dmarc/commit/88601ce40b6421df1138ddc5aecf52d100e1fe2a))
* **renovate:** bump the go.mod go directive on new Go releases ([#236](https://github.com/dmarcguardhq/parse-dmarc/issues/236)) ([06f1576](https://github.com/dmarcguardhq/parse-dmarc/commit/06f1576cd0e1218e0c6debb624d767c21418bb8b))


### CI

* bump build-docker to the SHA-pinned release so build-docker runs under the pinning policy ([#244](https://github.com/dmarcguardhq/parse-dmarc/issues/244)) ([747abed](https://github.com/dmarcguardhq/parse-dmarc/commit/747abed3cc9ac24ed0a38d73758d9963ff4a6602))

## [1.7.2](https://github.com/dmarcguardhq/parse-dmarc/compare/v1.7.1...v1.7.2) (2026-10-23)


### Bug Fixes

* **api:** cap the reports pagination limit ([#221](https://github.com/dmarcguardhq/parse-dmarc/issues/221)) ([cf07c02](https://github.com/dmarcguardhq/parse-dmarc/commit/cf07c0206948d1cebf77b425db412a9570d0effd))
* **dashboard:** load assets and API relative to the page ([#226](https://github.com/dmarcguardhq/parse-dmarc/issues/226)) ([66dee65](https://github.com/dmarcguardhq/parse-dmarc/commit/66dee652e99922ee82c401b7c19567201d9d9cc1))
* **dashboard:** ship the favicons instead of the README images ([#227](https://github.com/dmarcguardhq/parse-dmarc/issues/227)) ([c6b59c7](https://github.com/dmarcguardhq/parse-dmarc/commit/c6b59c797a1eee166cb4b34ed6a1908bbaa3ff8c))
* declare module path github.com/dmarcguardhq/parse-dmarc ([#219](https://github.com/dmarcguardhq/parse-dmarc/issues/219)) ([a081972](https://github.com/dmarcguardhq/parse-dmarc/commit/a081972a738c75a291291de833fe4802265f2d08)), closes [#218](https://github.com/dmarcguardhq/parse-dmarc/issues/218)
* **security:** build with Go 1.26.10 so TLS rejects the compromised eMudhra CAs ([#232](https://github.com/dmarcguardhq/parse-dmarc/issues/232)) ([988b285](https://github.com/dmarcguardhq/parse-dmarc/commit/988b2857f155c4cdcafdfe5ca5b16f402f9e1506))


### Build & Dependencies

* **deps:** update module github.com/goccy/go-json to v0.11.2 ([#224](https://github.com/dmarcguardhq/parse-dmarc/issues/224)) ([2fc6a46](https://github.com/dmarcguardhq/parse-dmarc/commit/2fc6a469383a31ec5f1824c07171f6ff065adb14))
* **deps:** update module github.com/urfave/cli/v3 to v3.14.0 ([#225](https://github.com/dmarcguardhq/parse-dmarc/issues/225)) ([bcf436f](https://github.com/dmarcguardhq/parse-dmarc/commit/bcf436f1c96ce04dfbeed2e6b095bb1685399756))


### Chores

* **ci:** detect OS and arch in the release-notes install snippet ([#222](https://github.com/dmarcguardhq/parse-dmarc/issues/222)) ([beeaf9a](https://github.com/dmarcguardhq/parse-dmarc/commit/beeaf9ab5f979b6703b0e35eb59af005a433c47d))
* **ci:** run the nginx subpath e2e in ci-gate ([#228](https://github.com/dmarcguardhq/parse-dmarc/issues/228)) ([deac26e](https://github.com/dmarcguardhq/parse-dmarc/commit/deac26ed3ee1b6be5b9e27438283d46eff1e78d9))
* **docs:** use docker hub as default documented image ([30cec87](https://github.com/dmarcguardhq/parse-dmarc/commit/30cec87df5f9db3286cddb7ca8652e7d54fd52fa))


### Documentation

* cut CLAUDE.md to guardrails, drop ROADMAP.md, fix stale docs ([#229](https://github.com/dmarcguardhq/parse-dmarc/issues/229)) ([355ee0c](https://github.com/dmarcguardhq/parse-dmarc/commit/355ee0cbfeddef107c78300372ae87da3db305f7))

## [1.7.1](https://github.com/dmarcguardhq/parse-dmarc/compare/v1.7.0...v1.7.1) (2026-10-14)


### Features

* **ci:** publish a Nix package to dmarcguardhq/nur on release ([#211](https://github.com/dmarcguardhq/parse-dmarc/issues/211)) ([d24c446](https://github.com/dmarcguardhq/parse-dmarc/commit/d24c446757f7fc09a7cb494a620deb6b42f355c4))
* **maildir:** read reports from a local Maildir ([#217](https://github.com/dmarcguardhq/parse-dmarc/issues/217)) ([3f2fd5a](https://github.com/dmarcguardhq/parse-dmarc/commit/3f2fd5a33b4e43eff59f77d1a95679ce4101b4d6))


### Build & Dependencies

* **deps:** update module github.com/goccy/go-json to v0.11.1 ([#215](https://github.com/dmarcguardhq/parse-dmarc/issues/215)) ([376cc30](https://github.com/dmarcguardhq/parse-dmarc/commit/376cc307467c34dc2fbcd176fc707622f56c1add))
* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.8.0 ([#199](https://github.com/dmarcguardhq/parse-dmarc/issues/199)) ([1a17480](https://github.com/dmarcguardhq/parse-dmarc/commit/1a1748013aa30b4fcaadae9b54f09c4ece62f188))
* **deps:** update module github.com/urfave/cli/v3 to v3.13.0 ([#200](https://github.com/dmarcguardhq/parse-dmarc/issues/200)) ([679c0b4](https://github.com/dmarcguardhq/parse-dmarc/commit/679c0b46c801651c1b2613b46634de21329417c3))
* **deps:** update module modernc.org/sqlite to v1.60.1 ([#204](https://github.com/dmarcguardhq/parse-dmarc/issues/204)) ([b87bdcd](https://github.com/dmarcguardhq/parse-dmarc/commit/b87bdcd11adfe3df0800e1bc76387be8c72679ff))
* **deps:** update non-major dependencies ([#203](https://github.com/dmarcguardhq/parse-dmarc/issues/203)) ([a823154](https://github.com/dmarcguardhq/parse-dmarc/commit/a82315441356744773d26a3ed2d52eb8243ecf9c))


### Chores

* **ci:** append installation footer to GitHub release notes ([#210](https://github.com/dmarcguardhq/parse-dmarc/issues/210)) ([27bc537](https://github.com/dmarcguardhq/parse-dmarc/commit/27bc537c2329e526536fca862941b3792a5a94a4))
* **ci:** merge main through a merge queue gated by ci-gate ([#216](https://github.com/dmarcguardhq/parse-dmarc/issues/216)) ([3faa76b](https://github.com/dmarcguardhq/parse-dmarc/commit/3faa76b5a2da78bf5d9fccd5afb3cda71273a146))
* **deps:** lock file maintenance ([#209](https://github.com/dmarcguardhq/parse-dmarc/issues/209)) ([cb4a8b8](https://github.com/dmarcguardhq/parse-dmarc/commit/cb4a8b8ca6b5323aa80dd199a9e196de23e9f203))
* **deps:** lock file maintenance ([#214](https://github.com/dmarcguardhq/parse-dmarc/issues/214)) ([530956f](https://github.com/dmarcguardhq/parse-dmarc/commit/530956ff7407af0938776b451c5941bc2777e0d8))

## [1.7.0](https://github.com/dmarcguardhq/parse-dmarc/compare/v1.6.1...v1.7.0) (2026-09-18)


### Features

* log attachments rejected as non-DMARC ([#208](https://github.com/dmarcguardhq/parse-dmarc/issues/208)) ([31b6a23](https://github.com/dmarcguardhq/parse-dmarc/commit/31b6a230fe56c749296dcac7b487675651b852a6))


### Bug Fixes

* accept DMARC reports sent as inline MIME parts ([#207](https://github.com/dmarcguardhq/parse-dmarc/issues/207)) ([20b2be0](https://github.com/dmarcguardhq/parse-dmarc/commit/20b2be03d8a43197eabde63eff452e276eaf2b63))
* **docs:** update brew installation ref ([d62606e](https://github.com/dmarcguardhq/parse-dmarc/commit/d62606e99b80c5eddfe1b2d33c5aaed2631ee0aa))


### Chores

* **docs:** publish brew to the new org-wide repository ([432f010](https://github.com/dmarcguardhq/parse-dmarc/commit/432f010856838969b99a078339d72830421a9678))

## [1.6.1](https://github.com/dmarcguardhq/parse-dmarc/compare/v1.6.0...v1.6.1) (2026-09-15)


### Bug Fixes

* **CI:** publish the image to the new repo on main ([f89a9ec](https://github.com/dmarcguardhq/parse-dmarc/commit/f89a9ece752e3de0bf5c42f3583f41209cf46d55))
* **docker:** publish to the new repository ([c29118f](https://github.com/dmarcguardhq/parse-dmarc/commit/c29118feff7ce3b2cb4c045b6dabb2e621b7c050)), closes [#201](https://github.com/dmarcguardhq/parse-dmarc/issues/201)
* **docs:** remove report card ([6fc3871](https://github.com/dmarcguardhq/parse-dmarc/commit/6fc3871905dfb970558dfe28e30830aa72548c13))
* **docs:** update docker-run snippet to the new image repo ([38d8e59](https://github.com/dmarcguardhq/parse-dmarc/commit/38d8e59914b3cdef25165b667e8414cd5a71fa5d))


### Chores

* **deps:** lock file maintenance ([#198](https://github.com/dmarcguardhq/parse-dmarc/issues/198)) ([a4d5d96](https://github.com/dmarcguardhq/parse-dmarc/commit/a4d5d96a7b4e69392babefbe0541a25e4001a640))
* **docs:** rewrite README around Parse DMARC, split metrics and MCP docs, credit DMARCguard ([#196](https://github.com/dmarcguardhq/parse-dmarc/issues/196)) ([aed41c1](https://github.com/dmarcguardhq/parse-dmarc/commit/aed41c1f1a7bd37e13d1276bbc8b3db5d0a2299d))

## [1.6.0](https://github.com/dmarcguardhq/dmarcguard/compare/v1.5.7...v1.6.0) (2026-09-11)


### Features

* **imap:** support internal CA, skip-verify and STARTTLS ([#194](https://github.com/dmarcguardhq/dmarcguard/issues/194)) ([98abb52](https://github.com/dmarcguardhq/dmarcguard/commit/98abb526d856a2c560fabc090a383a206fcec2cc)), closes [#193](https://github.com/dmarcguardhq/dmarcguard/issues/193)

## [1.5.7](https://github.com/dmarcguardhq/dmarcguard/compare/v1.5.6...v1.5.7) (2026-09-05)


### Bug Fixes

* **dashboard:** judge health over delivered mail, in the backend ([#191](https://github.com/dmarcguardhq/dmarcguard/issues/191)) ([53d8944](https://github.com/dmarcguardhq/dmarcguard/commit/53d8944fdc95ed4199e3ad47505e461e74851d5a))
* **dashboard:** show null reports as EMPTY instead of FAIL ([#187](https://github.com/dmarcguardhq/dmarcguard/issues/187)) ([dcf9d98](https://github.com/dmarcguardhq/dmarcguard/commit/dcf9d98cff2ebda51c6157bcb603f0d9550941e2))
* **ingest:** bound report decompression to stop a gzip/zip bomb ([#189](https://github.com/dmarcguardhq/dmarcguard/issues/189)) ([f50ee41](https://github.com/dmarcguardhq/dmarcguard/commit/f50ee4129f8f56fd8a1647f9859978f73e778d41))
* **precommit:** run prettier on changed files only ([729f64d](https://github.com/dmarcguardhq/dmarcguard/commit/729f64db6044da83bd7bfc356b926a8e05d062cf))


### Build & Dependencies

* **deps:** update actions/setup-go action to v7 ([#175](https://github.com/dmarcguardhq/dmarcguard/issues/175)) ([99e4a48](https://github.com/dmarcguardhq/dmarcguard/commit/99e4a48f9e04e854c09b2ecd906ed543131c6432))
* **deps:** update golang docker tag to v1.27 ([#184](https://github.com/dmarcguardhq/dmarcguard/issues/184)) ([afdb202](https://github.com/dmarcguardhq/dmarcguard/commit/afdb202e842fcddaf88d6f54dcbeb779dd4ac9d8))
* **deps:** update module github.com/coreos/go-oidc/v3 to v3.21.0 ([#188](https://github.com/dmarcguardhq/dmarcguard/issues/188)) ([675492d](https://github.com/dmarcguardhq/dmarcguard/commit/675492dfb372adcb03b5b5b56db9c367e85ddcaa))
* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.7.0 ([#178](https://github.com/dmarcguardhq/dmarcguard/issues/178)) ([f10b023](https://github.com/dmarcguardhq/dmarcguard/commit/f10b0233751ebdaa1e9d94a28906fb69ac417672))
* **deps:** update module github.com/urfave/cli/v3 to v3.11.0 ([#181](https://github.com/dmarcguardhq/dmarcguard/issues/181)) ([e5d3fef](https://github.com/dmarcguardhq/dmarcguard/commit/e5d3fefa373a85687bae2e13421e04308e0a7f44))
* **deps:** update module modernc.org/sqlite to v1.58.0 ([#179](https://github.com/dmarcguardhq/dmarcguard/issues/179)) ([21daa5b](https://github.com/dmarcguardhq/dmarcguard/commit/21daa5b8c797968a5d3c9d51533cc41138082843))
* **deps:** update non-major dependencies ([#174](https://github.com/dmarcguardhq/dmarcguard/issues/174)) ([4bae98f](https://github.com/dmarcguardhq/dmarcguard/commit/4bae98f85398c2d160401c64c4f37a0bdab5f349))
* **deps:** upgrade JS dependencies (ky v2, pinia v4, sharp 0.35, vite 8.2.2) ([#192](https://github.com/dmarcguardhq/dmarcguard/issues/192)) ([d80f128](https://github.com/dmarcguardhq/dmarcguard/commit/d80f1289638e230e2193ab8e1f3b349341679411))


### Chores

* **CI:** enrich release changelog ([5f9f9e8](https://github.com/dmarcguardhq/dmarcguard/commit/5f9f9e85e69a0816176df62f2619e6291168d12b))
* **deps:** lock file maintenance ([#177](https://github.com/dmarcguardhq/dmarcguard/issues/177)) ([b3da7f2](https://github.com/dmarcguardhq/dmarcguard/commit/b3da7f2d067e413323580ef20f6eb4b17b99a64e))

## [1.5.6](https://github.com/dmarcguardhq/dmarcguard/compare/v1.5.5...v1.5.6) (2026-08-18)


### Bug Fixes

* **imap:** unwrap nested message/rfc822 report attachments ([c82f118](https://github.com/dmarcguardhq/dmarcguard/commit/c82f118c375481956cccd352ec00c3275aa01e0a))

## [1.5.5](https://github.com/dmarcguardhq/dmarcguard/compare/v1.5.4...v1.5.5) (2026-07-22)


### Bug Fixes

* **docker:** make /data writable under non-root runtimes ([#171](https://github.com/dmarcguardhq/dmarcguard/issues/171)) ([90a36d3](https://github.com/dmarcguardhq/dmarcguard/commit/90a36d3359edf9dd7e2529b412261c3ecbfe67f7))

## [1.5.4](https://github.com/dmarcguardhq/dmarcguard/compare/v1.5.3...v1.5.4) (2026-06-20)


### Bug Fixes

* accept fetch-interval without prefix ([06fd520](https://github.com/dmarcguardhq/dmarcguard/commit/06fd520d1a816795d8e35f6a7c9b1b5eed5c096c)), closes [#162](https://github.com/dmarcguardhq/dmarcguard/issues/162)
* **CI:** name docker repo explicitly ([0ebbf87](https://github.com/dmarcguardhq/dmarcguard/commit/0ebbf87a6aad51ad735434982734105d79a97893))
* **CI:** publish to ghcr.io as well ([9c0bf28](https://github.com/dmarcguardhq/dmarcguard/commit/9c0bf284a08c50487bb6e8fe475b0248a836cedc))
* **CI:** publish to new and old docker hub repo ([e7eda52](https://github.com/dmarcguardhq/dmarcguard/commit/e7eda52d98e7d3d7d127f199f0f06376007e5cb4))
* **CI:** remove docker repo from old ghcr.io ([d3f24c0](https://github.com/dmarcguardhq/dmarcguard/commit/d3f24c00961876ac7bd8a976a16ada168a59be28))
* **deps:** update module github.com/caarlos0/env/v11 to v11.4.1 ([#155](https://github.com/dmarcguardhq/dmarcguard/issues/155)) ([31398d3](https://github.com/dmarcguardhq/dmarcguard/commit/31398d31413b2c204fb4fd0946bc3d087a490b77))
* **deps:** update module github.com/mattn/go-sqlite3 to v1.14.38 ([#129](https://github.com/dmarcguardhq/dmarcguard/issues/129)) ([40fb4d4](https://github.com/dmarcguardhq/dmarcguard/commit/40fb4d4a9f2048af86f3cf77be12df5a16cf134b))
* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.6.1 ([#151](https://github.com/dmarcguardhq/dmarcguard/issues/151)) ([eb1fb95](https://github.com/dmarcguardhq/dmarcguard/commit/eb1fb953b6e91199a7de4df959802a2dffdeb9ef))
* move cli init to cmd/ and grab values using Destination syntax ([e04af1a](https://github.com/dmarcguardhq/dmarcguard/commit/e04af1aefd1c33c74780afd2b4e00805a951c1b0))

## [1.5.3](https://github.com/meysam81/parse-dmarc/compare/v1.5.2...v1.5.3) (2026-03-28)


### Bug Fixes

* **deps:** update module github.com/urfave/cli/v3 to v3.8.0 ([#135](https://github.com/meysam81/parse-dmarc/issues/135)) ([dc06765](https://github.com/meysam81/parse-dmarc/commit/dc06765f9d65c0dd67a2debcb12ed3499813ed05))
* **docker:** create DB parent dirs ([e8d6497](https://github.com/meysam81/parse-dmarc/commit/e8d6497227119e4e7e0d348f10386e4b657b630d)), closes [#138](https://github.com/meysam81/parse-dmarc/issues/138)

## [1.5.2](https://github.com/meysam81/parse-dmarc/compare/v1.5.1...v1.5.2) (2026-03-13)


### Bug Fixes

* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.4.1 ([#127](https://github.com/meysam81/parse-dmarc/issues/127)) ([ce63d91](https://github.com/meysam81/parse-dmarc/commit/ce63d9146a8865e1f1bf5869b6502b6f62c30dc5))
* use PEEK when mark-seen is set to false ([#125](https://github.com/meysam81/parse-dmarc/issues/125)) ([e54e269](https://github.com/meysam81/parse-dmarc/commit/e54e26900faed10f916afed47d23b3a2a1f65467))

## [1.5.1](https://github.com/meysam81/parse-dmarc/compare/v1.5.0...v1.5.1) (2026-03-13)


### Bug Fixes

* **CI:** remove mcp entry from goreleaser altogether ([1d769a4](https://github.com/meysam81/parse-dmarc/commit/1d769a45d05ea5afc5340e87fb60cec3fe3514ce))

## [1.5.0](https://github.com/meysam81/parse-dmarc/compare/v1.4.8...v1.5.0) (2026-03-13)


### Features

* allow customizing SEEN & move-folder behavior after processing ([80346df](https://github.com/meysam81/parse-dmarc/commit/80346dfddc56844dd59c9474fb788ca1d0d9312c)), closes [#118](https://github.com/meysam81/parse-dmarc/issues/118)


### Bug Fixes

* **CI:** disable publishing to mcp registry ([c2e3969](https://github.com/meysam81/parse-dmarc/commit/c2e3969e90554479921437be4df0d011b4214a89))
* **CI:** use oxc the default vite minifier ([2cc92e1](https://github.com/meysam81/parse-dmarc/commit/2cc92e1d85734bc1cc34b91b209eb66b13336b5d))
* **deps:** update module github.com/caarlos0/env/v11 to v11.4.0 ([#104](https://github.com/meysam81/parse-dmarc/issues/104)) ([e14e6d2](https://github.com/meysam81/parse-dmarc/commit/e14e6d2d7e8ecbfd8d7e5564c600b165b4135946))
* **deps:** update module github.com/goccy/go-json to v0.10.6 ([#119](https://github.com/meysam81/parse-dmarc/issues/119)) ([7ad51d3](https://github.com/meysam81/parse-dmarc/commit/7ad51d3a0b0395d99b542293ae5dd2a0b1e7ad32))
* **deps:** update module github.com/mattn/go-sqlite3 to v1.14.34 ([#85](https://github.com/meysam81/parse-dmarc/issues/85)) ([5336d3a](https://github.com/meysam81/parse-dmarc/commit/5336d3a64e647c32f46ddeb7d08c76fabd2a1200))
* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1 ([#49](https://github.com/meysam81/parse-dmarc/issues/49)) ([58c0e79](https://github.com/meysam81/parse-dmarc/commit/58c0e79699392fe6661a8e6cce3092c4dd0d598f))
* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.3.1 ([#102](https://github.com/meysam81/parse-dmarc/issues/102)) ([68a80a4](https://github.com/meysam81/parse-dmarc/commit/68a80a4ab077af0ce4f45046211aaa77288de42b))
* **deps:** update module github.com/modelcontextprotocol/go-sdk to v1.4.0 ([#107](https://github.com/meysam81/parse-dmarc/issues/107)) ([39f1fcb](https://github.com/meysam81/parse-dmarc/commit/39f1fcb833098df1e2b3ab9d89c47350475055e6))
* **deps:** update module github.com/urfave/cli/v3 to v3.6.2 ([#25](https://github.com/meysam81/parse-dmarc/issues/25)) ([955e4e0](https://github.com/meysam81/parse-dmarc/commit/955e4e04d4d1d40617721ac4ec4aa70eaabad4ca))
* **deps:** update module github.com/urfave/cli/v3 to v3.7.0 ([#110](https://github.com/meysam81/parse-dmarc/issues/110)) ([8ce7090](https://github.com/meysam81/parse-dmarc/commit/8ce7090ce717ce25b563d2532b6a1a4abe7555b0))
* **deps:** update module modernc.org/sqlite to v1.45.0 ([#27](https://github.com/meysam81/parse-dmarc/issues/27)) ([2daa3b4](https://github.com/meysam81/parse-dmarc/commit/2daa3b4177bd5298e0f04eea8405fede27446ac2))
* **deps:** update module modernc.org/sqlite to v1.46.1 ([#101](https://github.com/meysam81/parse-dmarc/issues/101)) ([087c4e7](https://github.com/meysam81/parse-dmarc/commit/087c4e79f1fe433f82e2245a654c4e09701b69de))
* **docs:** update imap-host env var ([#116](https://github.com/meysam81/parse-dmarc/issues/116)) ([6d5aa4f](https://github.com/meysam81/parse-dmarc/commit/6d5aa4f32a13956723138ed786f599ad81b229c8))
* **goreleaser:** take build arg for copying binary in dockerfile ([5fb9504](https://github.com/meysam81/parse-dmarc/commit/5fb9504f1d7a946edf0c7c0a62eed13c1abbeb8d))

## [1.4.8](https://github.com/meysam81/parse-dmarc/compare/v1.4.7...v1.4.8) (2026-02-11)


### Bug Fixes

* **CI:** remove incomplete mcp docker from goreleaser ([356bb7b](https://github.com/meysam81/parse-dmarc/commit/356bb7b8ead6c3b783811178e49e10145a876d29))
* do not overwrite release notes from goreleaser ([43bec10](https://github.com/meysam81/parse-dmarc/commit/43bec1038b8a4ee46c6a898c89d918596bab0fdc))
* **mcp:** handle json error ([d17a04f](https://github.com/meysam81/parse-dmarc/commit/d17a04f23994911118f30522ea3ca909fb203efd))
* propagate errors with context ([85014c8](https://github.com/meysam81/parse-dmarc/commit/85014c8aafaf03a6d6b512a7be7eaccab971a4b0))
* stay compliant with brew core version print contraint ([35f8261](https://github.com/meysam81/parse-dmarc/commit/35f826169b3864811cc7684e7c87190518c373a5))

## [1.4.7](https://github.com/meysam81/parse-dmarc/compare/v1.4.6...v1.4.7) (2026-02-01)


### Bug Fixes

* **CI:** update mcp registry version identifier ([a135890](https://github.com/meysam81/parse-dmarc/commit/a135890747ef5fc07e43a7c9ed16e4dc21ac592b))

## [1.4.6](https://github.com/meysam81/parse-dmarc/compare/v1.4.5...v1.4.6) (2026-02-01)


### Bug Fixes

* make linter happy ([900e314](https://github.com/meysam81/parse-dmarc/commit/900e314e9c32909475db562c5b6d4b038496550e))
* **UI:** handle no data in compliance score ([#90](https://github.com/meysam81/parse-dmarc/issues/90)) ([eced435](https://github.com/meysam81/parse-dmarc/commit/eced435ab7b08a73829d4b7b6e09ed31d324834b))

## [1.4.5](https://github.com/meysam81/parse-dmarc/compare/v1.4.4...v1.4.5) (2026-01-25)


### Bug Fixes

* address unhandled charset ([#87](https://github.com/meysam81/parse-dmarc/issues/87)) ([99c245a](https://github.com/meysam81/parse-dmarc/commit/99c245a670ce1cb44f5d08b24b5d0c99c502ec69))

## [1.4.4](https://github.com/meysam81/parse-dmarc/compare/v1.4.3...v1.4.4) (2026-01-17)


### Bug Fixes

* **CI:** remove changelog from release note ([127cb80](https://github.com/meysam81/parse-dmarc/commit/127cb800f3f285b2d5899561fa390e2894bd52de))
* switch env and json config parsing order ([#83](https://github.com/meysam81/parse-dmarc/issues/83)) ([12afcd2](https://github.com/meysam81/parse-dmarc/commit/12afcd2e295c31b60a4696ba5c80edac1ae424e2)), closes [#84](https://github.com/meysam81/parse-dmarc/issues/84)

## [1.4.3](https://github.com/meysam81/parse-dmarc/compare/v1.4.2...v1.4.3) (2025-12-21)


### Features

* allow changing api endpoint from the settings modal ([#76](https://github.com/meysam81/parse-dmarc/issues/76)) ([e6cb48b](https://github.com/meysam81/parse-dmarc/commit/e6cb48be538e5c3e997d86dda9250068a2fb377e))


### Miscellaneous Chores

* prepare next release 1.4.3 ([141e2ed](https://github.com/meysam81/parse-dmarc/commit/141e2ed8c97a34e3d24d359645c0aa67237a47eb))

## [1.4.2](https://github.com/meysam81/parse-dmarc/compare/v1.4.1...v1.4.2) (2025-12-20)


### Bug Fixes

* **CI:** change mcp auth type to gh oidc ([1132b50](https://github.com/meysam81/parse-dmarc/commit/1132b5038c16fda2c83fe90a83f9f6e802c06af4))
* **dev:** minify html with vite plugin ([10eb4f7](https://github.com/meysam81/parse-dmarc/commit/10eb4f73ce936cc7def91d5aa633f2398b19fa33))

## [1.4.1](https://github.com/meysam81/parse-dmarc/compare/v1.4.0...v1.4.1) (2025-12-18)


### Features

* add DigitalOcean Droplet and Dokploy deployment options ([#67](https://github.com/meysam81/parse-dmarc/issues/67)) ([21d494f](https://github.com/meysam81/parse-dmarc/commit/21d494f60d7b7450d29cfd9a50fa25a914b100e8))
* **CI:** add mcp registry publishing to goreleaser ([a0d6f88](https://github.com/meysam81/parse-dmarc/commit/a0d6f88eb54df004c3b35ef7e256bb8d7be36cc9))


### Bug Fixes

* **docs:** add the missing png ([c9937ce](https://github.com/meysam81/parse-dmarc/commit/c9937cea0649a48ed92c973f223a25f8ef112f0f))
* use png for favicon ([4704ad7](https://github.com/meysam81/parse-dmarc/commit/4704ad7c23fbd31913adf677e50f001393a1adda))

## [1.4.0](https://github.com/meysam81/parse-dmarc/compare/v1.3.10...v1.4.0) (2025-12-17)


### Features

* **docs:** add 1-click deployment at the top of README ([#41](https://github.com/meysam81/parse-dmarc/issues/41)) ([50d2ff2](https://github.com/meysam81/parse-dmarc/commit/50d2ff2c54a506801e802daa6b5d375b79d1281d))
* **docs:** add northflank deployment button ([81215a5](https://github.com/meysam81/parse-dmarc/commit/81215a5b5e8cd87aa5f601f22fb460b4929d8d15))
* **docs:** add the self-hosted options to deployments ([42ab966](https://github.com/meysam81/parse-dmarc/commit/42ab966218b9e875ed438a9cb4a4b4ac3adb9b33))
* **docs:** add zeabur deployment template ([4abaa36](https://github.com/meysam81/parse-dmarc/commit/4abaa36d9b077f71a3e6da841af056dffbe046ba))
* **UI:** revamp the dashboard for actionable insights ([#68](https://github.com/meysam81/parse-dmarc/issues/68)) ([dbe073d](https://github.com/meysam81/parse-dmarc/commit/dbe073d35a7f349770e9fab6df4923e221c350f2))


### Bug Fixes

* **deps:** update module github.com/coreos/go-oidc/v3 to v3.17.0 ([#64](https://github.com/meysam81/parse-dmarc/issues/64)) ([306583c](https://github.com/meysam81/parse-dmarc/commit/306583cc37ba2c4fc7e7fffd542cdbab3edd119d))
* **docs:** clean up the providers ([6879ca7](https://github.com/meysam81/parse-dmarc/commit/6879ca70d2a9e5d1adc7f7732d2a85869aecdd2e))
* **docs:** reference dockerhub image ([b2d2b06](https://github.com/meysam81/parse-dmarc/commit/b2d2b0627dbf423d760b5ee9598060334b13f290))
* update docker image reference to dockerhub ([6afcb3a](https://github.com/meysam81/parse-dmarc/commit/6afcb3abe19beda674d19ab7911019c384ba54b1))

## [1.3.10](https://github.com/meysam81/parse-dmarc/compare/v1.3.9...v1.3.10) (2025-12-13)


### Bug Fixes

* **CI:** reverse the digest conditional for provenance ([9c0e165](https://github.com/meysam81/parse-dmarc/commit/9c0e165ec1cfeb58c7c535ec02bd0c81e60ba501))

## [1.3.9](https://github.com/meysam81/parse-dmarc/compare/v1.3.8...v1.3.9) (2025-12-13)


### Bug Fixes

* **CI:** perform keyless docker sign ([1f322d3](https://github.com/meysam81/parse-dmarc/commit/1f322d33999d3586880d82c5ce3570b60157cd21))
* **CI:** update the digest name for attestation ([eb692a8](https://github.com/meysam81/parse-dmarc/commit/eb692a81fb08205990e639ab6c54c8998c705cd0))

## [1.3.8](https://github.com/meysam81/parse-dmarc/compare/v1.3.7...v1.3.8) (2025-12-13)


### Bug Fixes

* **CI:** set up buildx action for multi platform build ([a36e41c](https://github.com/meysam81/parse-dmarc/commit/a36e41c02e6af54297275042e269c66b85545a78))

## [1.3.7](https://github.com/meysam81/parse-dmarc/compare/v1.3.6...v1.3.7) (2025-12-13)


### Bug Fixes

* **CI:** remove annotations from docker build ([b5d0cd6](https://github.com/meysam81/parse-dmarc/commit/b5d0cd650ba0dd780ea95ec35c82940620aad6bb))

## [1.3.6](https://github.com/meysam81/parse-dmarc/compare/v1.3.5...v1.3.6) (2025-12-13)


### Bug Fixes

* **CI:** disable sbom via config ([6b0f3be](https://github.com/meysam81/parse-dmarc/commit/6b0f3be7d79cafe1eeb0930d2f30bf02f53c56af))

## [1.3.5](https://github.com/meysam81/parse-dmarc/compare/v1.3.4...v1.3.5) (2025-12-13)


### Bug Fixes

* **CI:** disable attestation digest for docker build ([95d6665](https://github.com/meysam81/parse-dmarc/commit/95d666543f59b3a890ea8921275f840eebb32f8e))

## [1.3.4](https://github.com/meysam81/parse-dmarc/compare/v1.3.3...v1.3.4) (2025-12-13)


### Bug Fixes

* **CI:** disable sbom on docker ([36e5cc4](https://github.com/meysam81/parse-dmarc/commit/36e5cc4d829efa633fc75879e0a132d076866318))

## [1.3.3](https://github.com/meysam81/parse-dmarc/compare/v1.3.2...v1.3.3) (2025-12-13)


### Bug Fixes

* **CI:** add current dir to docker build context ([254cc6a](https://github.com/meysam81/parse-dmarc/commit/254cc6a6b0b88afc67af8a1cdc4a41d1b71ff1a6))

## [1.3.2](https://github.com/meysam81/parse-dmarc/compare/v1.3.1...v1.3.2) (2025-12-13)


### Features

* **CI:** build docker via goreleaser ([8555265](https://github.com/meysam81/parse-dmarc/commit/855526505aa48c9ab1cdc946f10370a875ee47d8))

## [1.3.1](https://github.com/meysam81/parse-dmarc/compare/v1.3.0...v1.3.1) (2025-12-13)


### Bug Fixes

* **CI:** publish to casks for a change ([0e8346b](https://github.com/meysam81/parse-dmarc/commit/0e8346b3e1c3dcc557445370f59ea7c93588c1fd))

## [1.3.0](https://github.com/meysam81/parse-dmarc/compare/v1.2.2...v1.3.0) (2025-12-12)


### Features

* add MCP server integration to project ([#46](https://github.com/meysam81/parse-dmarc/issues/46)) ([807b8d6](https://github.com/meysam81/parse-dmarc/commit/807b8d677c81aef6ac39605bffb7125680841d4a))
* **CI:** add man page and shell completion to brew ([0e45ed2](https://github.com/meysam81/parse-dmarc/commit/0e45ed2a10d26a06fadc6a2fdfe3b81ad5a01197))
* **CI:** add prettier job ([39af52d](https://github.com/meysam81/parse-dmarc/commit/39af52d186fcf75dba2f8ac05ef313808f1e01b4))
* **CI:** install pandoc and use official goreleaser action ([0d0a307](https://github.com/meysam81/parse-dmarc/commit/0d0a3077395a9879a9d036166b4afbab43ee164e))
* **mcp:** add OAuth2 authentication for MCP HTTP server ([361f078](https://github.com/meysam81/parse-dmarc/commit/361f0782e2f20b7160873a085e600adc68988432))

## [1.2.2](https://github.com/meysam81/parse-dmarc/compare/v1.2.1...v1.2.2) (2025-12-05)


### Bug Fixes

* **CI:** add the brew token ([4081621](https://github.com/meysam81/parse-dmarc/commit/4081621ae9d1771185712512a912aa350a2e0305))

## [1.2.1](https://github.com/meysam81/parse-dmarc/compare/v1.2.0...v1.2.1) (2025-12-05)


### Bug Fixes

* **CI:** move bundled dist to server directory ([59dabf1](https://github.com/meysam81/parse-dmarc/commit/59dabf1becfc22fddda4bfdab6dd22188396b4c3))
* **docs:** pin to full version for now ([2060e45](https://github.com/meysam81/parse-dmarc/commit/2060e451a3b7322d933ad4b8f389f28474f85fb1))
* **docs:** update quickstart command with volume ([617c258](https://github.com/meysam81/parse-dmarc/commit/617c2584402cb309e1a652630f5f75de92df0b2e))

## [1.2.0](https://github.com/meysam81/parse-dmarc/compare/v1.1.0...v1.2.0) (2025-12-05)


### Features

* add production-ready Grafana dashboard ([6f857fe](https://github.com/meysam81/parse-dmarc/commit/6f857fe660144093b8766f529c15b17a21edc3b2))
* add production-ready Prometheus metrics ([#39](https://github.com/meysam81/parse-dmarc/issues/39)) ([17f6968](https://github.com/meysam81/parse-dmarc/commit/17f69681b23eee92ff1bc908fde7da2de11b8a52))
* **frontend:** add DMARC DNS record generator ([34491ba](https://github.com/meysam81/parse-dmarc/commit/34491ba244f9af48a25e3a0d6b09979661678c0d))
* **frontend:** implement dark mode with theme toggle ([#35](https://github.com/meysam81/parse-dmarc/issues/35)) ([569fd36](https://github.com/meysam81/parse-dmarc/commit/569fd3649931f94fa4f39845d0f141afacd6fbc0))


### Bug Fixes

* **CI:** build on major version as well ([fdff51d](https://github.com/meysam81/parse-dmarc/commit/fdff51d2c77d55e890e5b6d9c12ce316ddec2542))
* **CI:** only pin main with latest ([f120b2e](https://github.com/meysam81/parse-dmarc/commit/f120b2e7b7985adbaa815b6104f8aaee44e8e9ce))
* **CI:** reverse the conditional for build-dev job ([ce8b417](https://github.com/meysam81/parse-dmarc/commit/ce8b417c65c62563886787df3871200679c8de66))
* **CI:** update dockerignore after main.go change ([1241b2f](https://github.com/meysam81/parse-dmarc/commit/1241b2f22b8138348b7bf087ba00659e0b1f6fe8))
* **CI:** update version of the binary ([0a8f023](https://github.com/meysam81/parse-dmarc/commit/0a8f0230b30229349db270aa065e3332da63990a))
* **CI:** use go version file when setting up go ([40fbcb1](https://github.com/meysam81/parse-dmarc/commit/40fbcb1dfbe962c7d48ef2c821ee32d997e7c78c))
* **dev:** remove extra compose file ([eb71b09](https://github.com/meysam81/parse-dmarc/commit/eb71b097005bb9d024454ee6d84c2ce5fbb59d7b))
* **dev:** remove user from compose ([e9fbf73](https://github.com/meysam81/parse-dmarc/commit/e9fbf73b72a2a9958d62ed6f6ffea4bad2f2771f))
* make github star non-intrusive ([831047b](https://github.com/meysam81/parse-dmarc/commit/831047b88394cd468ff57bc08c53907880e0feee))
* move main.go to the root ([0dd5787](https://github.com/meysam81/parse-dmarc/commit/0dd57878ec5f7d6707faca0189834a6d91c266e5))
* publish to grafana community dashboards instead ([86f40b0](https://github.com/meysam81/parse-dmarc/commit/86f40b052607861de3d1a843f9e9c9e08ba57481))
* remove broken dns generator ([df39352](https://github.com/meysam81/parse-dmarc/commit/df393527710b487bc0bdbe7d67d9a3f909623b92))

## [1.1.0](https://github.com/meysam81/parse-dmarc/compare/v1.0.2...v1.1.0) (2025-11-08)


### Features

* **docs:** add nerdy badges to README ([#23](https://github.com/meysam81/parse-dmarc/issues/23)) ([5026a45](https://github.com/meysam81/parse-dmarc/commit/5026a45da22a9fa0a3c831945da4afaa05c2dd7c))


### Bug Fixes

* **CI:** update goreleaser after moving FE to root ([357d37e](https://github.com/meysam81/parse-dmarc/commit/357d37ed69d9cd7400c05c2f7ca2667072f4d46d))

## [1.0.2](https://github.com/meysam81/parse-dmarc/compare/v1.0.1...v1.0.2) (2025-11-07)


### Bug Fixes

* **dev:** bring the frontend to the root and simplify docker ([edc64e7](https://github.com/meysam81/parse-dmarc/commit/edc64e7417c910b7200bb1d727f0ba200c1a787d))

## [1.0.1](https://github.com/meysam81/parse-dmarc/compare/v1.0.0...v1.0.1) (2025-11-07)


### Bug Fixes

* **docs:** simplify README for first-time viewers ([#15](https://github.com/meysam81/parse-dmarc/issues/15)) ([7341b7b](https://github.com/meysam81/parse-dmarc/commit/7341b7bb022e5e96798e6d8d3523a377e282cf6f))

## 1.0.0 (2025-11-05)


### Features

* add CI and goreleaser with optimized distroless docker ([66c6828](https://github.com/meysam81/parse-dmarc/commit/66c682807d5ed12328349e2713c9d814d6337e78))
* add sort and refresh to UI ([9d6853e](https://github.com/meysam81/parse-dmarc/commit/9d6853e95319529c40958ae60d95d05d8cb5a675))
* clean up the cli and optimize the docker ([db23ba4](https://github.com/meysam81/parse-dmarc/commit/db23ba4ff2fd80ad1c016daa73a57519998dd271))
* **docs:** update readme to the latest changes ([c20e0cf](https://github.com/meysam81/parse-dmarc/commit/c20e0cf837b91b05e61153e4e55e7315fb09d396))
* ensure db path exists and add demo screenshot ([42d6d14](https://github.com/meysam81/parse-dmarc/commit/42d6d14fd96f2818830c73ad4e23b8f97719c497))
* Implement DMARC report parser with Vue.js dashboard ([#1](https://github.com/meysam81/parse-dmarc/issues/1)) ([23b8ac0](https://github.com/meysam81/parse-dmarc/commit/23b8ac0cc63a81aad7dfa2385ed24f6d74915775))
* update the UI footer with OS friendly text ([5008fdf](https://github.com/meysam81/parse-dmarc/commit/5008fdf5e59e5b4af1fc12ccafc644d27ccdbdfc))
* update UI footer & readme and optimize vite ([9578d05](https://github.com/meysam81/parse-dmarc/commit/9578d0530adab10334ad1a8a20c563abdc589854))


### Bug Fixes

* **CI:** ensure a fake dist exists before golangci-lint ([4e01983](https://github.com/meysam81/parse-dmarc/commit/4e01983f13a16ab0a8ea7cb880e43b39c285ba1f))
* **CI:** make linter happy ([cd04dfc](https://github.com/meysam81/parse-dmarc/commit/cd04dfc8beae30b0405d38834680011cd7d14fe5))
* make server context aware and do not fail UI on empty result ([588c466](https://github.com/meysam81/parse-dmarc/commit/588c4660534d4111cf24738a952cbad56ebbf345))
* update the UI on reports API parsing ([b85b59e](https://github.com/meysam81/parse-dmarc/commit/b85b59ef577ffeb6b4dacd1188e6e55d549b1b5a))
* use app for static config ([3820862](https://github.com/meysam81/parse-dmarc/commit/3820862f8fffe26fd3dad7c004d1c0b04fc8be9e))
