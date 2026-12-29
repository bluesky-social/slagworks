# Changelog

## [0.7.5](https://github.com/bluesky-social/slagworks/compare/v0.7.4...v0.7.5) (2026-12-29)


### Bug Fixes

* **deps:** update container image digests ([#211](https://github.com/bluesky-social/slagworks/issues/211)) ([05bee5b](https://github.com/bluesky-social/slagworks/commit/05bee5b26bcfd3e1c4dfcc50c53144ff5164889a))

## [0.7.4](https://github.com/bluesky-social/slagworks/compare/v0.7.3...v0.7.4) (2026-12-29)


### Bug Fixes

* update Go security dependencies and stabilize snapshot dispatch ([#213](https://github.com/bluesky-social/slagworks/issues/213)) ([8d5541e](https://github.com/bluesky-social/slagworks/commit/8d5541eb6da9a499e2b38ace0287cd6d4902e09c))

## [0.7.3](https://github.com/bluesky-social/slagworks/compare/v0.7.2...v0.7.3) (2026-12-08)


### Bug Fixes

* **deps:** update redis:8-alpine docker digest to 87c6160 ([#206](https://github.com/bluesky-social/slagworks/issues/206)) ([53d1996](https://github.com/bluesky-social/slagworks/commit/53d1996d154acf8f4cec78ef15beb8520200ca7b))

## [0.7.2](https://github.com/bluesky-social/slagworks/compare/v0.7.1...v0.7.2) (2026-12-08)


### Bug Fixes

* **upgrade:** stop a hung apt update or download instead of waiting forever ([#204](https://github.com/bluesky-social/slagworks/issues/204)) ([9a3c350](https://github.com/bluesky-social/slagworks/commit/9a3c35068c5817ffdef478bdc83883c8a6c05ace))

## [0.7.1](https://github.com/bluesky-social/slagworks/compare/v0.7.0...v0.7.1) (2026-12-07)


### Bug Fixes

* **deps:** update postgres:18-alpine docker digest to 0115267 ([#199](https://github.com/bluesky-social/slagworks/issues/199)) ([8ff6f63](https://github.com/bluesky-social/slagworks/commit/8ff6f63697a45869c100ac9e15db24193eecf22c))
* **deps:** update redis:8-alpine docker digest to 5af8010 ([#201](https://github.com/bluesky-social/slagworks/issues/201)) ([f5040a3](https://github.com/bluesky-social/slagworks/commit/f5040a3eabb549332fc7c7cab086d95e8be32cbe))
* **image:** log baked recovery key fingerprints; document key rotation ([#202](https://github.com/bluesky-social/slagworks/issues/202)) ([184cd1e](https://github.com/bluesky-social/slagworks/commit/184cd1e680626047d3fcfa3a0061acaec8898b72))

## [0.7.0](https://github.com/bluesky-social/slagworks/compare/v0.6.2...v0.7.0) (2026-11-20)


### ⚠ BREAKING CHANGES

* **slagctl:** bind the cached token to the server it was issued for

### Bug Fixes

* **agent:** keep MAILADDR in the generated mdadm.conf so mdmonitor starts ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **api:** ping idle operator streams so proxy idle timeouts do not close them ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **api:** push a snapshot to every site when an image row is deleted ([a6cfbd7](https://github.com/bluesky-social/slagworks/commit/a6cfbd72063056cdede48c8ef97d55ac795cc9b6))
* **api:** refuse unmodeled PDU/AMT transports with 422, not 503 ([a7077dc](https://github.com/bluesky-social/slagworks/commit/a7077dcc5314d25cb480cc673f117ce769ba3245))
* **api:** say a locked machine is locked when refusing a deploy or commission ([a7077dc](https://github.com/bluesky-social/slagworks/commit/a7077dcc5314d25cb480cc673f117ce769ba3245))
* **boot:** renew the deploy environment's DHCP lease instead of letting its address expire ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **clientauth:** refresh a token issued without expires_in once its JWT exp passes ([1599af0](https://github.com/bluesky-social/slagworks/commit/1599af07070f3068f3e9a782ea42aea3349ad97d))
* **cli:** stop device login at once when the provider's device page is missing ([1599af0](https://github.com/bluesky-social/slagworks/commit/1599af07070f3068f3e9a782ea42aea3349ad97d))
* **commission:** carry the phone-home latch to global's op row and hold it there ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **dhcp:** give each site worker its own share of the fabric dynamic ranges ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **dhcp:** stop the initrd's own DHCP from rewinding ops to dhcp_ack ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **global:** bound the database pool so an outbox replay queues instead of exhausting connections ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **httpboot:** boot the image the site's image rows pin, not a directory by name ([a6cfbd7](https://github.com/bluesky-social/slagworks/commit/a6cfbd72063056cdede48c8ef97d55ac795cc9b6))
* **imagepull:** keep one image version per boot across a re-pin ([a6cfbd7](https://github.com/bluesky-social/slagworks/commit/a6cfbd72063056cdede48c8ef97d55ac795cc9b6))
* **imagepull:** keep syncing other images after one image fails ([a6cfbd7](https://github.com/bluesky-social/slagworks/commit/a6cfbd72063056cdede48c8ef97d55ac795cc9b6))
* **imagepull:** keep the previous image when a tarball lacks a boot file ([a6cfbd7](https://github.com/bluesky-social/slagworks/commit/a6cfbd72063056cdede48c8ef97d55ac795cc9b6))
* **imagepull:** let a duplicate tar entry replace the earlier file ([a6cfbd7](https://github.com/bluesky-social/slagworks/commit/a6cfbd72063056cdede48c8ef97d55ac795cc9b6))
* **imagepull:** refuse an image named after the bootloader in the images dir ([a6cfbd7](https://github.com/bluesky-social/slagworks/commit/a6cfbd72063056cdede48c8ef97d55ac795cc9b6))
* **imagepull:** remove temp files left by an image sync killed mid-pull ([a6cfbd7](https://github.com/bluesky-social/slagworks/commit/a6cfbd72063056cdede48c8ef97d55ac795cc9b6))
* **imagepull:** sync an image whose sha256 is pinned in upper case ([a6cfbd7](https://github.com/bluesky-social/slagworks/commit/a6cfbd72063056cdede48c8ef97d55ac795cc9b6))
* **netbox:** clear a replaced module's serial and firmware when the new part reports none ([a7077dc](https://github.com/bluesky-social/slagworks/commit/a7077dcc5314d25cb480cc673f117ce769ba3245))
* **netbox:** keep location-scoped prefixes out of a whole-site config ([a7077dc](https://github.com/bluesky-social/slagworks/commit/a7077dcc5314d25cb480cc673f117ce769ba3245))
* **netbox:** keep one module bay per PSU and DIMM when firmware repeats a name ([a7077dc](https://github.com/bluesky-social/slagworks/commit/a7077dcc5314d25cb480cc673f117ce769ba3245))
* **netbox:** leave a refused asset tag unchanged instead of failing the commission ([a7077dc](https://github.com/bluesky-social/slagworks/commit/a7077dcc5314d25cb480cc673f117ce769ba3245))
* **netbox:** recognise the BMC's own row by MAC on commission, adopt a MAC-less ipmi row ([a7077dc](https://github.com/bluesky-social/slagworks/commit/a7077dcc5314d25cb480cc673f117ce769ba3245))
* **site:** report READY=1 once site services run, not once global accepts the hello ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **site:** skip a malformed fabric DNS server instead of failing service start ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **site:** start without the fabric pool when the snapshot DHCP config does not parse ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **slagctl:** answer a 401 with one token refresh, and name the fix when that fails ([1599af0](https://github.com/bluesky-social/slagworks/commit/1599af07070f3068f3e9a782ea42aea3349ad97d))
* **slagctl:** bind the cached token to the server it was issued for ([1599af0](https://github.com/bluesky-social/slagworks/commit/1599af07070f3068f3e9a782ea42aea3349ad97d))
* **slagctl:** give up on an identity provider that does not answer instead of hanging ([1599af0](https://github.com/bluesky-social/slagworks/commit/1599af07070f3068f3e9a782ea42aea3349ad97d))
* **slagctl:** name `slagctl auth login` when auth whoami finds no session ([1599af0](https://github.com/bluesky-social/slagworks/commit/1599af07070f3068f3e9a782ea42aea3349ad97d))
* **slagctl:** pass doctor's token check when a refresh token is cached ([1599af0](https://github.com/bluesky-social/slagworks/commit/1599af07070f3068f3e9a782ea42aea3349ad97d))
* **slagctl:** read operator stream messages up to ws.MaxMessageBytes ([1599af0](https://github.com/bluesky-social/slagworks/commit/1599af07070f3068f3e9a782ea42aea3349ad97d))
* **slagctl:** redial the watch TUI console stream after a drop ([1599af0](https://github.com/bluesky-social/slagworks/commit/1599af07070f3068f3e9a782ea42aea3349ad97d))
* **slagctl:** refresh the access token during long watches instead of reusing the startup one ([1599af0](https://github.com/bluesky-social/slagworks/commit/1599af07070f3068f3e9a782ea42aea3349ad97d))
* **slagctl:** resume machine logs -f from last_seen_id after a dropped stream ([1599af0](https://github.com/bluesky-social/slagworks/commit/1599af07070f3068f3e9a782ea42aea3349ad97d))
* **slagctl:** show the pinned sha256 in image list ([a6cfbd7](https://github.com/bluesky-social/slagworks/commit/a6cfbd72063056cdede48c8ef97d55ac795cc9b6))
* **snapshot:** count a rebuild that fails in Build under error_netbox ([a7077dc](https://github.com/bluesky-social/slagworks/commit/a7077dcc5314d25cb480cc673f117ce769ba3245))
* **snapshot:** leave out an ambiguous OOB reservation instead of failing the site ([a7077dc](https://github.com/bluesky-social/slagworks/commit/a7077dcc5314d25cb480cc673f117ce769ba3245))
* **snapshot:** prefer an interface's own address over a shared-role one ([a7077dc](https://github.com/bluesky-social/slagworks/commit/a7077dcc5314d25cb480cc673f117ce769ba3245))
* **snapshot:** serve the fabric DHCP subnet from the prefix holding the ephemeral pool ([a7077dc](https://github.com/bluesky-social/slagworks/commit/a7077dcc5314d25cb480cc673f117ce769ba3245))
* **store:** refuse power and BMC ops during another op with an actionable message ([a7077dc](https://github.com/bluesky-social/slagworks/commit/a7077dcc5314d25cb480cc673f117ce769ba3245))
* **worker:** complete the deploy op a phone-home names, not the machine's first ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **worker:** do not answer 410 for an unknown op while disconnected from global ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **worker:** do not revive a deploy the agent failed while its claim was out ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **worker:** download snapshot images off the WebSocket read loop ([a6cfbd7](https://github.com/bluesky-social/slagworks/commit/a6cfbd72063056cdede48c8ef97d55ac795cc9b6))
* **worker:** keep the reconnect backoff climbing when global drops each accepted hello ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **worker:** retry a boot-image download that failed to fetch ([a6cfbd7](https://github.com/bluesky-social/slagworks/commit/a6cfbd72063056cdede48c8ef97d55ac795cc9b6))
* **worker:** stop actuating boots from an op set frozen by a long disconnect ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **worker:** stop workers dropped together from redialing in lockstep ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **ws:** answer a cold hello from the cache when its rebuild wait fails ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **ws:** detect a silent site-worker link at both ends ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **ws:** handle a worker's dhcp_lease observations in arrival order ([b6e4b12](https://github.com/bluesky-social/slagworks/commit/b6e4b12015a91a371a31b402d46b862ae4b29ef7))
* **ws:** say why a worker connection was refused, on both ends ([1599af0](https://github.com/bluesky-social/slagworks/commit/1599af07070f3068f3e9a782ea42aea3349ad97d))

## [0.6.2](https://github.com/bluesky-social/slagworks/compare/v0.6.1...v0.6.2) (2026-11-20)


### Bug Fixes

* **snapshot:** choose one address for a multi-address interface instead of failing the site ([#178](https://github.com/bluesky-social/slagworks/issues/178)) ([037c36c](https://github.com/bluesky-social/slagworks/commit/037c36c1c6439f50733cb4506b329ab8b1e13f01))

## [0.6.1](https://github.com/bluesky-social/slagworks/compare/v0.6.0...v0.6.1) (2026-11-20)


### Bug Fixes

* **image-build:** download from a build mirror separate from the baked one ([#176](https://github.com/bluesky-social/slagworks/issues/176)) ([34a53d7](https://github.com/bluesky-social/slagworks/commit/34a53d7ee1a8a2d35189ff62a9b632dab11ec58b))
* **worker:** acknowledge a phone-home retry only for a deploy whose phone-home is settled ([#163](https://github.com/bluesky-social/slagworks/issues/163)) ([adca284](https://github.com/bluesky-social/slagworks/commit/adca2846989bac0a83e71cbaa75e3f103362fcf3))
* **worker:** don't claim an op whose machine left the view mid-pass ([#170](https://github.com/bluesky-social/slagworks/issues/170)) ([9a05dc1](https://github.com/bluesky-social/slagworks/commit/9a05dc1e69f5a5cc3b442f5d5271ed8222145845))
* **worker:** report an outbox table read failure instead of an empty outbox ([#173](https://github.com/bluesky-social/slagworks/issues/173)) ([00ebb5d](https://github.com/bluesky-social/slagworks/commit/00ebb5d64761f5ffda9bb725a3f90797cc7cb8ec))

## [0.6.0](https://github.com/bluesky-social/slagworks/compare/v0.5.0...v0.6.0) (2026-11-20)


### ⚠ BREAKING CHANGES

* a site worker now sends its token only in the Authorization header and global no longer reads it from the URL, so global and every site worker must be upgraded together. A worker on an older build cannot connect to a newer global, cannot learn its version, and will not auto-upgrade across this release: upgrade the worker packages by hand, then rotate the worker tokens. The MAC-only phone-home route is removed. Image names, kernel parameters, hostname templates and device names that fail the new validation are refused; see the rollout notes in the pull request.

### Bug Fixes

* **agent:** assemble only the layout's md arrays on the installed system ([#30](https://github.com/bluesky-social/slagworks/issues/30)) ([2105c4c](https://github.com/bluesky-social/slagworks/commit/2105c4c07cb54cbc76a174b90d3c8ad20a17d646))
* **agent:** bound the CPU socket count read from lscpu ([#160](https://github.com/bluesky-social/slagworks/issues/160)) ([60448a8](https://github.com/bluesky-social/slagworks/commit/60448a8f0c855b27afbdd8c43cf518f9518fadea))
* **agent:** classify NIC interface types from the labels ethtool prints ([#72](https://github.com/bluesky-social/slagworks/issues/72)) ([23bf00e](https://github.com/bluesky-social/slagworks/commit/23bf00e50658b50fd414a6851af5c183a6da993c))
* **agent:** fail the disk safety check closed and probe with wipefs ([#26](https://github.com/bluesky-social/slagworks/issues/26)) ([4c1d118](https://github.com/bluesky-social/slagworks/commit/4c1d118a9f87f3914d3ce9991ba0f28fec86d29e))
* **agent:** honour the unit in dmidecode DIMM sizes ([#69](https://github.com/bluesky-social/slagworks/issues/69)) ([7a5a587](https://github.com/bluesky-social/slagworks/commit/7a5a58725598d62f7eb1b7192349c851c995e48c))
* **agentlog:** keep the drop count when the POST carrying it fails ([#95](https://github.com/bluesky-social/slagworks/issues/95)) ([f8b09ef](https://github.com/bluesky-social/slagworks/commit/f8b09ef9245277f1427bf3f24ac6c9e8ec77a5bf))
* **agent:** refuse a deploy when a stale member carries a pinned array UUID ([#28](https://github.com/bluesky-social/slagworks/issues/28)) ([68e0a15](https://github.com/bluesky-social/slagworks/commit/68e0a1575b140dcecc4f9069dc3024bb954bc5b7))
* **agent:** refuse a deploy whose md node is held by an array outside the layout ([#151](https://github.com/bluesky-social/slagworks/issues/151)) ([a0c0cb8](https://github.com/bluesky-social/slagworks/commit/a0c0cb891adbc73748911c7e89de7fb7fd7957c6))
* **agent:** run the network script before touching any disk ([#14](https://github.com/bluesky-social/slagworks/issues/14)) ([2b5d2ac](https://github.com/bluesky-social/slagworks/commit/2b5d2ac9253269cf3bbe21c92e5f238be765a10a))
* **agent:** set BootNext only after deploy_complete is accepted ([#126](https://github.com/bluesky-social/slagworks/issues/126)) ([19d0e21](https://github.com/bluesky-social/slagworks/commit/19d0e2144186d1ce35af2f2e1e7099d34ed72c51))
* **agent:** start every grub-install run without a module directory ([#35](https://github.com/bluesky-social/slagworks/issues/35)) ([5568d97](https://github.com/bluesky-social/slagworks/commit/5568d978797b75d1fd023c149c6009cef775cd0d))
* **agent:** stop classifying 400G NICs as a 40G interface type ([#74](https://github.com/bluesky-social/slagworks/issues/74)) ([db435a2](https://github.com/bluesky-social/slagworks/commit/db435a216b1cc18eaf6ba4c8d19870897b280fb6))
* **agent:** stop cloud-init growing the root and installing packages at first boot ([#33](https://github.com/bluesky-social/slagworks/issues/33)) ([c647cb9](https://github.com/bluesky-social/slagworks/commit/c647cb913c58c776db76a25548431ae78705514e))
* **agent:** stop only arrays of preserve members on a deploy without --destructive ([#166](https://github.com/bluesky-social/slagworks/issues/166)) ([81c50e6](https://github.com/bluesky-social/slagworks/commit/81c50e67b8f942be87f90c7b0e026614d68e3c2d))
* **agent:** stop when the site worker reports the operation is over ([#125](https://github.com/bluesky-social/slagworks/issues/125)) ([b4bf307](https://github.com/bluesky-social/slagworks/commit/b4bf307ab2b28972811c7a0a1b71258c199536b3))
* **agent:** surface config-script stderr in the deploy failure and logs ([#13](https://github.com/bluesky-social/slagworks/issues/13)) ([a2bf589](https://github.com/bluesky-social/slagworks/commit/a2bf5893ef96a67658c4988a21e8cc53b336b5ba))
* **agent:** unmount the target root before reboot, or fail the deploy ([#29](https://github.com/bluesky-social/slagworks/issues/29)) ([25df393](https://github.com/bluesky-social/slagworks/commit/25df393b79c3cd286026e9f628d345d8e8fdcaa3))
* **api:** answer 404, not 500, when aborting a machine that does not exist ([#115](https://github.com/bluesky-social/slagworks/issues/115)) ([607077a](https://github.com/bluesky-social/slagworks/commit/607077a2b1453cacd8854b542a840f6e44375cd6))
* **api:** apply the logs stream's since bound the same way on every query ([#140](https://github.com/bluesky-social/slagworks/issues/140)) ([a55592c](https://github.com/bluesky-social/slagworks/commit/a55592cd67130151fe6e91ff2ddd07909b8b7911))
* **api:** apply the reorder watermark to log stream backfill ([#96](https://github.com/bluesky-social/slagworks/issues/96)) ([a55352f](https://github.com/bluesky-social/slagworks/commit/a55352f05064e644ea0ceafd86be0362b2fa9398))
* **api:** bound console snapshot memory by one page, not cast history ([#103](https://github.com/bluesky-social/slagworks/issues/103)) ([09cc780](https://github.com/bluesky-social/slagworks/commit/09cc780c4e7301437bd3ab8f67aa8ecf49f79de8))
* **api:** make the site-config overlap check atomic with the write ([#149](https://github.com/bluesky-social/slagworks/issues/149)) ([54779ad](https://github.com/bluesky-social/slagworks/commit/54779ad3899b75b71afa56417b97c70e07aef0e1))
* **api:** publish op_removed for ops a sweep or abort failed before erroring ([#22](https://github.com/bluesky-social/slagworks/issues/22)) ([b229b7d](https://github.com/bluesky-social/slagworks/commit/b229b7d8bd7f4c793671393665f0ae3a1edd3b36))
* **api:** rebuild site snapshots on script create, update and delete ([#161](https://github.com/bluesky-social/slagworks/issues/161)) ([ec4dbb2](https://github.com/bluesky-social/slagworks/commit/ec4dbb2b692423d574b4c9e76b5dc290ebb19ff9))
* **api:** refuse a deploy or commission body that does not bind as JSON ([#121](https://github.com/bluesky-social/slagworks/issues/121)) ([166cfb4](https://github.com/bluesky-social/slagworks/commit/166cfb4bd49aa468da115fcaaf75c5d0246bdb1d))
* **api:** refuse a device name that several NetBox devices share ([#113](https://github.com/bluesky-social/slagworks/issues/113)) ([f051f53](https://github.com/bluesky-social/slagworks/commit/f051f53968e428052d8210cd86a749a08530f1ef))
* **api:** refuse a PDU outlet whose cable feeds more than one device ([#162](https://github.com/bluesky-social/slagworks/issues/162)) ([8402436](https://github.com/bluesky-social/slagworks/commit/840243697092bfc4c07a069cc4781e99b309d577))
* **api:** resolve PDU outlets without a secret store instead of panicking ([#118](https://github.com/bluesky-social/slagworks/issues/118)) ([14425c5](https://github.com/bluesky-social/slagworks/commit/14425c575327efe7fb26e1d3943820a44dfc1446))
* **api:** stop answering 500 to a NUL byte or a reused image id ([#122](https://github.com/bluesky-social/slagworks/issues/122)) ([1ce4145](https://github.com/bluesky-social/slagworks/commit/1ce4145de93ee74f3f3ab65b4143a71c9d85ac98))
* **api:** stop the logs stream handler when its client disconnects ([#129](https://github.com/bluesky-social/slagworks/issues/129)) ([cc885b5](https://github.com/bluesky-social/slagworks/commit/cc885b5c1d929e3f425a8aae91ae2e237fa3b9e6))
* **api:** stream live log lines from emitters whose clock runs behind ([#97](https://github.com/bluesky-social/slagworks/issues/97)) ([a58f663](https://github.com/bluesky-social/slagworks/commit/a58f66377b120afd2071a755be19ecf4ac740881))
* **api:** write only desired_os on PATCH /machines/:id ([#23](https://github.com/bluesky-social/slagworks/issues/23)) ([0c576ed](https://github.com/bluesky-social/slagworks/commit/0c576ede0f52f4427bd002e34a14d78a77edee06))
* **api:** write only operator-owned columns on PATCH /site-configs/:slug ([#63](https://github.com/bluesky-social/slagworks/issues/63)) ([471d0b1](https://github.com/bluesky-social/slagworks/commit/471d0b14d85bf78c2c052a7abdaeda5bc26631d3))
* **bmcreconcile:** drop a slot to NO ACCESS before naming a new account ([#94](https://github.com/bluesky-social/slagworks/issues/94)) ([1a268ec](https://github.com/bluesky-social/slagworks/commit/1a268ec3980b435c8c95fc3d7b9a693b47190995))
* **bmcreconcile:** enable a monitor account the in-band path finds listed as compliant ([#157](https://github.com/bluesky-social/slagworks/issues/157)) ([734ca08](https://github.com/bluesky-social/slagworks/commit/734ca08421d5b324796c3626af5c59328c52cad7))
* **bmcreconcile:** expand TABs in the ipmitool user list header ([#102](https://github.com/bluesky-social/slagworks/issues/102)) ([be0f5f8](https://github.com/bluesky-social/slagworks/commit/be0f5f880920d7eb4a464faba0513c0690282eb9))
* **bmcreconcile:** keep a generated password whose write may have been applied ([#155](https://github.com/bluesky-social/slagworks/issues/155)) ([57f5858](https://github.com/bluesky-social/slagworks/commit/57f5858983d9390be9c168bd8366bac944ba67bb))
* **bmcreconcile:** re-enable NTP after a clock-step disable that got no response ([#90](https://github.com/bluesky-social/slagworks/issues/90)) ([09ee06a](https://github.com/bluesky-social/slagworks/commit/09ee06a762efb4a4dc0cb3ef8929305882c9a059))
* **bmcreconcile:** require LAN channel access before skipping an in-band monitor ([#92](https://github.com/bluesky-social/slagworks/issues/92)) ([4c6ec41](https://github.com/bluesky-social/slagworks/commit/4c6ec4167781c21e54ca3a4a324706b468de4ddf))
* **bmcreconcile:** take over a leftover's slot when no empty slot is left ([#104](https://github.com/bluesky-social/slagworks/issues/104)) ([8e650d2](https://github.com/bluesky-social/slagworks/commit/8e650d2bd76ebddd0f0939d6e9b36628ec32fa58))
* **bmcreconcile:** test the slot after a failed password write before retrying ([#98](https://github.com/bluesky-social/slagworks/issues/98)) ([18d4966](https://github.com/bluesky-social/slagworks/commit/18d4966549d24a8c5e9d1300c5a6112a460ba00d))
* **cli:** take the token cache lock for login and logout ([#108](https://github.com/bluesky-social/slagworks/issues/108)) ([553b911](https://github.com/bluesky-social/slagworks/commit/553b9112d6ca2bc7eba2840f049c35530a636f13))
* **configscript:** reject mistyped slagworks: header directives ([#61](https://github.com/bluesky-social/slagworks/issues/61)) ([9098a61](https://github.com/bluesky-social/slagworks/commit/9098a614876a915d8cdae515a087ea889241b87c))
* **deps:** update charmbracelet libraries to v2 ([#9](https://github.com/bluesky-social/slagworks/issues/9)) ([f4709bf](https://github.com/bluesky-social/slagworks/commit/f4709bf4272d91c33044bdfbf49975e3da192d6f))
* **deps:** update dockertest to v4 ([#10](https://github.com/bluesky-social/slagworks/issues/10)) ([27928c1](https://github.com/bluesky-social/slagworks/commit/27928c136c3f563198594a4e943f17d2a0a55dce))
* **deps:** update module github.com/xo/terminfo to v1 ([#6](https://github.com/bluesky-social/slagworks/issues/6)) ([ac58eb7](https://github.com/bluesky-social/slagworks/commit/ac58eb75258e815bac141963d7bcb047035b6aa4))
* **deps:** update redis docker tag to v8 ([#8](https://github.com/bluesky-social/slagworks/issues/8)) ([bef3a40](https://github.com/bluesky-social/slagworks/commit/bef3a40fe2d5233584c3eca094ce925997ca0dde))
* **deps:** update the dev NetBox stack to Postgres 18 ([#11](https://github.com/bluesky-social/slagworks/issues/11)) ([8c9da21](https://github.com/bluesky-social/slagworks/commit/8c9da21de3a061de3e448f55a67da7bf570c25bd))
* **dhcp:** ignore packets whose BOOTP op is not BOOTREQUEST ([#49](https://github.com/bluesky-social/slagworks/issues/49)) ([c7c924c](https://github.com/bluesky-social/slagworks/commit/c7c924c3476daa42fbc12cee49c729637aabcb0f))
* **dhcp:** NAK a renew of a lease the resolved pool can no longer serve ([#54](https://github.com/bluesky-social/slagworks/issues/54)) ([48c2e0a](https://github.com/bluesky-social/slagworks/commit/48c2e0ab420d14647b27b4ea83d82b9147e737cf))
* **dhcp:** revoke another MAC's live lease when granting a reservation ([#52](https://github.com/bluesky-social/slagworks/issues/52)) ([af90444](https://github.com/bluesky-social/slagworks/commit/af90444559b0e0cc4a1727e283940cf7c27cb7b1))
* **dhcp:** set the broadcast bit on a DHCPNAK for a relayed REQUEST ([#50](https://github.com/bluesky-social/slagworks/issues/50)) ([0611278](https://github.com/bluesky-social/slagworks/commit/061127862b2d1f06a265d9239b7fcee20e532f46))
* **dhcp:** withdraw a declined address instead of offering it again ([#51](https://github.com/bluesky-social/slagworks/issues/51)) ([510a03f](https://github.com/bluesky-social/slagworks/commit/510a03fdf1541468ee37f0d16efa81fb9d0ec37e))
* generate the third-party license inventory ([#12](https://github.com/bluesky-social/slagworks/issues/12)) ([6e39164](https://github.com/bluesky-social/slagworks/commit/6e391649f7069c6b4d4b2c3825d39fd88719d73d))
* **httpboot:** refuse a boot whose kernel command line the kernel would truncate ([#159](https://github.com/bluesky-social/slagworks/issues/159)) ([6c3a086](https://github.com/bluesky-social/slagworks/commit/6c3a086dc020f378007bd2d60cb30572fcbd4dfd))
* **httpboot:** resolve an upper-case MAC to the machine it names ([#78](https://github.com/bluesky-social/slagworks/issues/78)) ([af3988b](https://github.com/bluesky-social/slagworks/commit/af3988bc236a0486b0110b211b6fa1dcec741b06))
* **httpboot:** walk drives 0x80-0x9f in the UEFI boot-local script ([#27](https://github.com/bluesky-social/slagworks/issues/27)) ([d3b9de2](https://github.com/bluesky-social/slagworks/commit/d3b9de21d5f9ca9e8bac8e717f60b18ecf583dc8))
* **image-build:** default to archive.ubuntu.com and use the Azure mirror in CI ([#4](https://github.com/bluesky-social/slagworks/issues/4)) ([007ff12](https://github.com/bluesky-social/slagworks/commit/007ff1251e0ef0ec22cc0a081abed427a461b790))
* **image:** bake raid456 into the deploy initrd for RAID 5 and 6 ([#32](https://github.com/bluesky-social/slagworks/issues/32)) ([12f1b16](https://github.com/bluesky-social/slagworks/commit/12f1b16acf0f23793b8f57f7ee661f24d86d77cd))
* **logs:** reject an unknown min_level instead of streaming every level ([#100](https://github.com/bluesky-social/slagworks/issues/100)) ([c1c078b](https://github.com/bluesky-social/slagworks/commit/c1c078b5d245a56f0e3ba7300bc8407de6177886))
* **mirror:** enroll a device that becomes enrollable through device.updated ([#67](https://github.com/bluesky-social/slagworks/issues/67)) ([2fd3bd0](https://github.com/bluesky-social/slagworks/commit/2fd3bd044b25d787f0c698cd06179e46f82f0515))
* **mirror:** keep a machine whose op is created while its NetBox delete runs ([#25](https://github.com/bluesky-social/slagworks/issues/25)) ([f0cbcdb](https://github.com/bluesky-social/slagworks/commit/f0cbcdb33531f12e3d43790a04da493d27197636))
* **model:** keep the gateway and network/broadcast out of relay pool ranges ([#119](https://github.com/bluesky-social/slagworks/issues/119)) ([2f55743](https://github.com/bluesky-social/slagworks/commit/2f5574339de8ecc92073fb8c507fc7f7dd5e9ceb))
* **model:** reject relay-pool subnets that are not IPv4 CIDRs ([#117](https://github.com/bluesky-social/slagworks/issues/117)) ([b2905aa](https://github.com/bluesky-social/slagworks/commit/b2905aae4cbad83dcb4fa84dd4566821efda38ae))
* **model:** treat the unprogrammed serial 0123456789 as a placeholder ([#70](https://github.com/bluesky-social/slagworks/issues/70)) ([2cbcf95](https://github.com/bluesky-social/slagworks/commit/2cbcf9558e897ee7a2723f883a1ebad32f699f83))
* **netbox:** follow pagination under a NETBOX_URL with a path prefix ([#77](https://github.com/bluesky-social/slagworks/issues/77)) ([cf4c31d](https://github.com/bluesky-social/slagworks/commit/cf4c31d107225b6bf1977d4a327eb78d57d1b0dd))
* **netbox:** free a NIC's new name before renaming onto it ([#93](https://github.com/bluesky-social/slagworks/issues/93)) ([60ad592](https://github.com/bluesky-social/slagworks/commit/60ad592a316a505e7489f6f2c7ddd125e0215967))
* **netbox:** keep operator device tags when commission sync adds slagworks-managed ([#81](https://github.com/bluesky-social/slagworks/issues/81)) ([e905d82](https://github.com/bluesky-social/slagworks/commit/e905d8270ee240abe52e7640ff7063221043639e))
* **netbox:** match a NIC's own name+MAC row before the MAC index ([#80](https://github.com/bluesky-social/slagworks/issues/80)) ([5c441ef](https://github.com/bluesky-social/slagworks/commit/5c441efc7b1214e75bb143cd4dcd8728a3a849c0))
* **netbox:** match every NIC's MAC before any interface name fallback ([#82](https://github.com/bluesky-social/slagworks/issues/82)) ([679a0da](https://github.com/bluesky-social/slagworks/commit/679a0da6b612a238e29ad2e2a432faa8d1f87e47))
* **netbox:** repair an interface MAC left assigned but not primary ([#83](https://github.com/bluesky-social/slagworks/issues/83)) ([04c30f9](https://github.com/bluesky-social/slagworks/commit/04c30f96f3f80cb9c6da9c5d615e7b6af5ec5c5f))
* **netbox:** retry a 429 MaxRetries times after the first attempt ([#79](https://github.com/bluesky-social/slagworks/issues/79)) ([3fcf024](https://github.com/bluesky-social/slagworks/commit/3fcf024ecd5173758824d896c78608837e31814b))
* **network:** reject L3 kworker legs that span two leaf-pair subnets ([#85](https://github.com/bluesky-social/slagworks/issues/85)) ([a20fe89](https://github.com/bluesky-social/slagworks/commit/a20fe89135a32504a59658f767328c6c547d3270))
* **power:** report Unknown, not Off, when a PDU outlet state is unrecognized ([#89](https://github.com/bluesky-social/slagworks/issues/89)) ([a3a7973](https://github.com/bluesky-social/slagworks/commit/a3a7973924d70684245bc3261337996432637ef8))
* **power:** roll back the PDU feed whose olOff errored ([#91](https://github.com/bluesky-social/slagworks/issues/91)) ([c7be010](https://github.com/bluesky-social/slagworks/commit/c7be010fed079a74823bfaa6a1fc1d9a09c9114d))
* security hardening from the property-testing campaign ([4838a80](https://github.com/bluesky-social/slagworks/commit/4838a8097d238a3ae9e97160fd218cad0820c056))
* **slagctl:** follow the log stream in plain and non-TTY operation watch ([#109](https://github.com/bluesky-social/slagworks/issues/109)) ([41324c0](https://github.com/bluesky-social/slagworks/commit/41324c0b891d63c07f683e33f4b49bc89be0ee18))
* **slagctl:** keep each log entry on one row of the watch TUI ([#110](https://github.com/bluesky-social/slagworks/issues/110)) ([55edd6e](https://github.com/bluesky-social/slagworks/commit/55edd6e03f58aea86bfa5c40c844a8a42f405844))
* **slagctl:** keep other ops' envelopes from driving the watch TUI ([#107](https://github.com/bluesky-social/slagworks/issues/107)) ([f28f078](https://github.com/bluesky-social/slagworks/commit/f28f0784112dea38bbb49e6499cf31875cc8b0b6))
* **slagctl:** refuse a hostname that names more than one machine ([#101](https://github.com/bluesky-social/slagworks/issues/101)) ([c5f803d](https://github.com/bluesky-social/slagworks/commit/c5f803dc6bb9d6b8c3b50c35055ce5ea90581970))
* **snapshot:** keep a mgmt_only bond on a BMC-less device typed lag ([#59](https://github.com/bluesky-social/slagworks/issues/59)) ([869aece](https://github.com/bluesky-social/slagworks/commit/869aece06f2cfea9ee4cd3eeb0ba6dd92eaab5d7))
* **snapshot:** keep a slug's SeqNum rising across site-config delete and re-create ([#86](https://github.com/bluesky-social/slagworks/issues/86)) ([a0df338](https://github.com/bluesky-social/slagworks/commit/a0df3385b21273e636c69ddddb940d838cc43332))
* **snapshot:** make generated /31 relay pools independent of NetBox order ([#66](https://github.com/bluesky-social/slagworks/issues/66)) ([5225fed](https://github.com/bluesky-social/slagworks/commit/5225fed1a5e9a277c475f1d55071279acaadb96d))
* **snapshot:** pick a stable primary prefix for location-scoped configs ([#62](https://github.com/bluesky-social/slagworks/issues/62)) ([9b2749a](https://github.com/bluesky-social/slagworks/commit/9b2749a888a08afc1e94ab1225413516702a18ad))
* **snapshot:** refuse a machine interface with more than one active IP ([#60](https://github.com/bluesky-social/slagworks/issues/60)) ([0fb17ca](https://github.com/bluesky-social/slagworks/commit/0fb17caf64333650b6540360b614a3d5cbf5180d))
* **snapshot:** refuse site_configs whose locations nest after a NetBox re-parent ([#169](https://github.com/bluesky-social/slagworks/issues/169)) ([2e0bca6](https://github.com/bluesky-social/slagworks/commit/2e0bca66e9d4cd2a3f2e05b3e675d16fa920c80f))
* **snapshot:** sweep missing devices despite an unrelated stale site_config ([#64](https://github.com/bluesky-social/slagworks/issues/64)) ([da4b424](https://github.com/bluesky-social/slagworks/commit/da4b42434d0822a049eba82ca33d092138a1f4eb))
* **storage:** ask the kernel which disk holds a preserve member ([#56](https://github.com/bluesky-social/slagworks/issues/56)) ([2054618](https://github.com/bluesky-social/slagworks/commit/2054618e72a3354e94b8ed07738d241ebbaddee5))
* **storage:** clear partitions and arrays the plan creates but does not format ([#31](https://github.com/bluesky-social/slagworks/issues/31)) ([4e7715b](https://github.com/bluesky-social/slagworks/commit/4e7715b2ee942b0fdae23c750ab13cce323ed13a))
* **storage:** refuse a RAID member with a second use, and mounted swap ([#58](https://github.com/bluesky-social/slagworks/issues/58)) ([c06b725](https://github.com/bluesky-social/slagworks/commit/c06b725305f1228dd769b273c40be13cdae25799))
* **storage:** refuse partition sizes sgdisk cannot realize before any disk is touched ([#65](https://github.com/bluesky-social/slagworks/issues/65)) ([2290602](https://github.com/bluesky-social/slagworks/commit/2290602cd4abce5fee3a3b0fc20fd838cb042759))
* **storage:** refuse partition sizes that are not a multiple of 4K ([#139](https://github.com/bluesky-social/slagworks/issues/139)) ([ac395a0](https://github.com/bluesky-social/slagworks/commit/ac395a0f38f1bca39b004208feb1e8dd1ae7390f))
* **storage:** refuse vfat partitions below the FAT32 minimum ([#34](https://github.com/bluesky-social/slagworks/issues/34)) ([77fa599](https://github.com/bluesky-social/slagworks/commit/77fa599352858ab5f4c6dc0b5b065f11791f1e30))
* **storage:** reject mount points that are not clean absolute paths ([#55](https://github.com/bluesky-social/slagworks/issues/55)) ([9a2b9e0](https://github.com/bluesky-social/slagworks/commit/9a2b9e031d71d571a54715054ef219c323a2b326))
* **storage:** reject partition names that are not their kernel device node ([#57](https://github.com/bluesky-social/slagworks/issues/57)) ([09e346a](https://github.com/bluesky-social/slagworks/commit/09e346ae025aba5573fa65e2b53e9506cd0580db))
* **store:** accept commission replays whose numbers jsonb re-spelled ([#19](https://github.com/bluesky-social/slagworks/issues/19)) ([27b0013](https://github.com/bluesky-social/slagworks/commit/27b00132db9f98e862b028a0a11dec8ba5e2b244))
* **store:** accept commission replays whose numbers jsonb re-spelled ([#19](https://github.com/bluesky-social/slagworks/issues/19)) ([4a7a98b](https://github.com/bluesky-social/slagworks/commit/4a7a98b148105a4d448ddce6de643f58d6cc65f0))
* **store:** enforce the lock on pxe-enable and report unknown machines ([#36](https://github.com/bluesky-social/slagworks/issues/36)) ([72c97af](https://github.com/bluesky-social/slagworks/commit/72c97af55652a21fc82ff9d1811684093a6fe04e))
* **store:** leave a terminal op untouched on a late phase report ([#20](https://github.com/bluesky-social/slagworks/issues/20)) ([1b0bf0e](https://github.com/bluesky-social/slagworks/commit/1b0bf0e89aaa1381bd2b07af50cb10f2e7229022))
* **store:** lock the op row SetOperationPhase decides from ([#21](https://github.com/bluesky-social/slagworks/issues/21)) ([2a545bb](https://github.com/bluesky-social/slagworks/commit/2a545bba195b584672d1dd39e9c46799c3aea4b9))
* **store:** re-check each timeout sweep's predicate inside the fail ([#24](https://github.com/bluesky-social/slagworks/issues/24)) ([ad1c4ee](https://github.com/bluesky-social/slagworks/commit/ad1c4ee11efe924206adfe62993c05613cd2cbd1))
* **store:** record op results and inventory holding escapes jsonb refuses ([#38](https://github.com/bluesky-social/slagworks/issues/38)) ([789860d](https://github.com/bluesky-social/slagworks/commit/789860d0dc828c6ee1cfab669bb4b54258c5e90f))
* **store:** resolve UUID-shaped image names and worker_ids on delete ([#120](https://github.com/bluesky-social/slagworks/issues/120)) ([d999126](https://github.com/bluesky-social/slagworks/commit/d9991261c3b954dc9ba88fe0d18e58fd14163867))
* **store:** return the stored row when re-registering a site worker ([#114](https://github.com/bluesky-social/slagworks/issues/114)) ([bb21221](https://github.com/bluesky-social/slagworks/commit/bb21221d6525f3143a6a1ab9c8da39222c649383))
* **store:** seed meta.instance_id on a fresh install ([#123](https://github.com/bluesky-social/slagworks/issues/123)) ([c5b01d8](https://github.com/bluesky-social/slagworks/commit/c5b01d84870f5fd2d38f2a67fdf06a6c7c297b6c))
* **tftp:** serve files for any spelling of the serve directory ([#76](https://github.com/bluesky-social/slagworks/issues/76)) ([7d40709](https://github.com/bluesky-social/slagworks/commit/7d407090c9ed336edc4f1ad067a40b6665905aec))
* **tui:** keep the held final screen frozen after the op's terminal signal ([#112](https://github.com/bluesky-social/slagworks/issues/112)) ([15ee5f6](https://github.com/bluesky-social/slagworks/commit/15ee5f63f573f248c9f54f764d6f7b8e4827a700))
* **worker:** adopt global's snapshot when the site's seq goes backwards ([#87](https://github.com/bluesky-social/slagworks/issues/87)) ([3224d8e](https://github.com/bluesky-social/slagworks/commit/3224d8ed25c4001449f231140c10702c0ed60240))
* **worker:** boot local for awaiting_phone_home in every machine state ([#84](https://github.com/bluesky-social/slagworks/issues/84)) ([9c5b44e](https://github.com/bluesky-social/slagworks/commit/9c5b44effa336a57398f248226299889efaac08e))
* **worker:** complete deploys from the durable phone_home observation ([#42](https://github.com/bluesky-social/slagworks/issues/42)) ([1cd250e](https://github.com/bluesky-social/slagworks/commit/1cd250e716ca8d0754668896afa71fa44a0a2064))
* **worker:** give every console cast frame a distinct t_us ([#105](https://github.com/bluesky-social/slagworks/issues/105)) ([55e6c0e](https://github.com/bluesky-social/slagworks/commit/55e6c0e66e82b6542cb48e6b4ebeb9038c09c50b))
* **worker:** hold awaiting_phone_home against every phase but failed ([#39](https://github.com/bluesky-social/slagworks/issues/39)) ([55e330c](https://github.com/bluesky-social/slagworks/commit/55e330c8e1e50b64f3753b5a8d1da5672491dced))
* **worker:** hold the awaiting_phone_home latch in every machine state ([16e9257](https://github.com/bluesky-social/slagworks/commit/16e925794f7147a93bb4ce2a8f11e5ee3d53fe03))
* **worker:** judge persisted DHCP lease expiry as an instant, not as text ([#53](https://github.com/bluesky-social/slagworks/issues/53)) ([89425e1](https://github.com/bluesky-social/slagworks/commit/89425e1e03df96560bd559de08baaf61ce81fe86))
* **worker:** keep a phone-home's completion against a late claim delta ([#158](https://github.com/bluesky-social/slagworks/issues/158)) ([d73bd1d](https://github.com/bluesky-social/slagworks/commit/d73bd1d964a0fd230f8d4ff26770e11dccb2a6f4))
* **worker:** keep an agent-reported op failure until op_removed ([#43](https://github.com/bluesky-social/slagworks/issues/43)) ([484c6de](https://github.com/bluesky-social/slagworks/commit/484c6de172b5d76f2bfd3ff174ff0f1758f4c487))
* **worker:** open the local SQLite DB in WAL mode ([#48](https://github.com/bluesky-social/slagworks/issues/48)) ([435bfd3](https://github.com/bluesky-social/slagworks/commit/435bfd3fba7ba3c1a4743a65facd3880396e304e))
* **worker:** persist the awaiting_phone_home latch and phone-home pin ([#40](https://github.com/bluesky-social/slagworks/issues/40)) ([250e1a4](https://github.com/bluesky-social/slagworks/commit/250e1a4b1322ca0910ce627a192f9d9617567f53))
* **worker:** re-claim an op whose claim reply was lost ([#164](https://github.com/bluesky-social/slagworks/issues/164)) ([83f053e](https://github.com/bluesky-social/slagworks/commit/83f053e9fbdcbbc941a4ac38b74c1da5a6812d35))
* **worker:** re-send rehydrated outbox rows on first connect after restart ([#46](https://github.com/bluesky-social/slagworks/issues/46)) ([6a008d1](https://github.com/bluesky-social/slagworks/commit/6a008d1a27bad35df92bc44d050b15df7b52ffce))
* **worker:** record a phase before the first controller call ([#165](https://github.com/bluesky-social/slagworks/issues/165)) ([c2eb3ba](https://github.com/bluesky-social/slagworks/commit/c2eb3ba19f140bc26a761b2eff37671975838cbe))
* **worker:** serialize concurrent CastManager.Reconcile passes ([#99](https://github.com/bluesky-social/slagworks/issues/99)) ([7ce95d0](https://github.com/bluesky-social/slagworks/commit/7ce95d0de44f197b98d355cde7aaa18130678cd9))
* **worker:** stop driving an op once the worker has seen it removed ([#167](https://github.com/bluesky-social/slagworks/issues/167)) ([67537dc](https://github.com/bluesky-social/slagworks/commit/67537dc99801aa10e593616534ab87d97aec0f44))
* **ws:** do not send RPCs to a worker awaiting its hello reply ([#73](https://github.com/bluesky-social/slagworks/issues/73)) ([57961bc](https://github.com/bluesky-social/slagworks/commit/57961bc8fe56624e7decaf15f317bf76a4f67b29))
* **ws:** keep per-connection publish order for snapshots and op messages ([#75](https://github.com/bluesky-social/slagworks/issues/75)) ([0780bae](https://github.com/bluesky-social/slagworks/commit/0780bae7ecf3e0f0b7590c3e2ea40cafbdf8d543))
* **ws:** match hardware serials case-insensitively in the outlet interlock ([#17](https://github.com/bluesky-social/slagworks/issues/17)) ([5a7371d](https://github.com/bluesky-social/slagworks/commit/5a7371d61f1aec7bcd6fa6f60ee3246da28ea66b))
* **ws:** re-send site ops after each snapshot push ([#18](https://github.com/bluesky-social/slagworks/issues/18)) ([9d27144](https://github.com/bluesky-social/slagworks/commit/9d27144eec61f3bc50ffe9f74cf4219d7dc79f14))
* **ws:** refuse a worker hello whose serial cannot be persisted ([#71](https://github.com/bluesky-social/slagworks/issues/71)) ([4f8ad8a](https://github.com/bluesky-social/slagworks/commit/4f8ad8a4ca90ab0a9fc1f000aba56a3052ee008a))
* **ws:** report interlock store-read failures as claim errors ([#16](https://github.com/bluesky-social/slagworks/issues/16)) ([58e1a1b](https://github.com/bluesky-social/slagworks/commit/58e1a1b8595f5af2521b945096ba49e86a967758))
