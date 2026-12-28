# Changelog

## [0.36.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.35.0...v0.36.0) (2026-12-28)


### Features

* **i18n:** say what a failed point or walk met in the page's language ([#1595](https://github.com/MustardSeedNetworks/trellis/issues/1595)) ([b951f46](https://github.com/MustardSeedNetworks/trellis/commit/b951f466c14fd1a123568d57b3d8deaef643aa53))
* **i18n:** word the sign-in and recovery refusals in the page's language ([#1578](https://github.com/MustardSeedNetworks/trellis/issues/1578)) ([a771170](https://github.com/MustardSeedNetworks/trellis/commit/a7711705de896124c273f4fac3e41fc158dcbbfd))
* **survey:** count a proven silent place as dead ([#1588](https://github.com/MustardSeedNetworks/trellis/issues/1588)) ([3f93c51](https://github.com/MustardSeedNetworks/trellis/commit/3f93c512567523ac5004289a31ecf1c19d5581bb))
* **survey:** keep on which bands a scan proves silence ([#1585](https://github.com/MustardSeedNetworks/trellis/issues/1585)) ([0846c8c](https://github.com/MustardSeedNetworks/trellis/commit/0846c8cb68db3407b92548e80a6b0165cd15f405))
* **survey:** say in page and report where nothing is received ([#1589](https://github.com/MustardSeedNetworks/trellis/issues/1589)) ([b1ebb44](https://github.com/MustardSeedNetworks/trellis/commit/b1ebb44ac8ea06125f58073f85176ecf2c1ac80c))


### Bug Fixes

* **capture:** count only what a Windows scan heard ([#1583](https://github.com/MustardSeedNetworks/trellis/issues/1583)) ([79e92da](https://github.com/MustardSeedNetworks/trellis/commit/79e92da1cd4b7c7b7397d850e429097b13d3f241))
* **data:** refuse data of a later version and leave it as it is ([#1581](https://github.com/MustardSeedNetworks/trellis/issues/1581)) ([c4ac622](https://github.com/MustardSeedNetworks/trellis/commit/c4ac62215546130070e83bc46b2eaf1caf4c7475))
* **survey:** keep the times of an imported walk ([#1594](https://github.com/MustardSeedNetworks/trellis/issues/1594)) ([fa27780](https://github.com/MustardSeedNetworks/trellis/commit/fa27780f7e54b03a356f611b39b07442ac68d923))
* **survey:** show the floor plan of an imported survey ([#1592](https://github.com/MustardSeedNetworks/trellis/issues/1592)) ([512f27c](https://github.com/MustardSeedNetworks/trellis/commit/512f27c512bb32a4020263c343b77d6f967e0d7c))
* **survey:** take no networks from the place before on a Mac ([#1587](https://github.com/MustardSeedNetworks/trellis/issues/1587)) ([0ff9fd1](https://github.com/MustardSeedNetworks/trellis/commit/0ff9fd1c9ce25c0ab4c04f6bb2ea6abaaef4f58d))


### Tests

* notice a Go test that skips itself in every job ([#1597](https://github.com/MustardSeedNetworks/trellis/issues/1597)) ([73abb6d](https://github.com/MustardSeedNetworks/trellis/commit/73abb6d9220028b1707e0809ad1767cb9b46bc00))

## [0.35.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.34.0...v0.35.0) (2026-12-27)


### ⚠ BREAKING CHANGES

* **update:** start an update only if it can be undone, and take roots 0.80.0 ([#1544](https://github.com/MustardSeedNetworks/trellis/issues/1544))

### Features

* **api:** draw, store and list maps of several walks ([#1537](https://github.com/MustardSeedNetworks/trellis/issues/1537)) ([2c36425](https://github.com/MustardSeedNetworks/trellis/commit/2c36425d0575fdd1211d1840ea216380399ee05e))
* **i18n:** word the adapter, update and system refusals in the page's language ([#1567](https://github.com/MustardSeedNetworks/trellis/issues/1567)) ([27fa5f3](https://github.com/MustardSeedNetworks/trellis/commit/27fa5f3261de76eaccef50fd57bc6cc9a76c9439))
* **i18n:** word the engine's refusals in the page's language ([#1565](https://github.com/MustardSeedNetworks/trellis/issues/1565)) ([66acaf2](https://github.com/MustardSeedNetworks/trellis/commit/66acaf2985a625c2c74c5ce373edd2cd08060755))
* **i18n:** word the import, floor plan and layer refusals in the page's language ([#1568](https://github.com/MustardSeedNetworks/trellis/issues/1568)) ([c5b6689](https://github.com/MustardSeedNetworks/trellis/commit/c5b6689dada16af30399e97383a07b74bb227c06))
* **reports:** make a report about a combined map ([#1552](https://github.com/MustardSeedNetworks/trellis/issues/1552)) ([93555e3](https://github.com/MustardSeedNetworks/trellis/commit/93555e325440c0cc58758556b6301ebf46fac32d))
* **reports:** write the survey report in the user's language ([#1551](https://github.com/MustardSeedNetworks/trellis/issues/1551)) ([10b7748](https://github.com/MustardSeedNetworks/trellis/commit/10b7748c96a90758d0b177376280cca491068725))
* **service:** say why the service stopped ([#1573](https://github.com/MustardSeedNetworks/trellis/issues/1573)) ([3657133](https://github.com/MustardSeedNetworks/trellis/commit/3657133ce6bef8e36b3f19dea79d46985aa5ee07))
* **survey:** scan a point again when a strong access point is missing ([#1564](https://github.com/MustardSeedNetworks/trellis/issues/1564)) ([4c48d39](https://github.com/MustardSeedNetworks/trellis/commit/4c48d39bccb1967ae6d6adcae97828155d7872fa))
* **survey:** work out and store one map from several walks ([#1535](https://github.com/MustardSeedNetworks/trellis/issues/1535)) ([74897b1](https://github.com/MustardSeedNetworks/trellis/commit/74897b17054a9e0a073785403de49762ed378f87))
* **ui:** combine several walks of a floor on the coverage page ([#1538](https://github.com/MustardSeedNetworks/trellis/issues/1538)) ([39082ae](https://github.com/MustardSeedNetworks/trellis/commit/39082ae77064425bcf086d8179ec2db990cc46fe))
* **update:** finish cut-off updates every five minutes, with roots 0.81.0 ([#1569](https://github.com/MustardSeedNetworks/trellis/issues/1569)) ([23813a9](https://github.com/MustardSeedNetworks/trellis/commit/23813a9bb5f1666b2e21cdef816814e5070aec5f))
* **update:** start an update only if it can be undone, and take roots 0.80.0 ([#1544](https://github.com/MustardSeedNetworks/trellis/issues/1544)) ([9be9aec](https://github.com/MustardSeedNetworks/trellis/commit/9be9aec1ec8140db15708dba58c0f6766748e139))


### Bug Fixes

* **api:** answer an unknown API address with 404 ([#1550](https://github.com/MustardSeedNetworks/trellis/issues/1550)) ([d2e02d9](https://github.com/MustardSeedNetworks/trellis/commit/d2e02d95466e9cc3df928534ddcf0cabb430e0c8))
* **help:** describe commands without sudo, which Windows lacks ([#1549](https://github.com/MustardSeedNetworks/trellis/issues/1549)) ([c4be284](https://github.com/MustardSeedNetworks/trellis/commit/c4be2848fd233c94006654502b453410f40ea106))
* make the commands follow the Windows service's settings ([#1554](https://github.com/MustardSeedNetworks/trellis/issues/1554)) ([3790e78](https://github.com/MustardSeedNetworks/trellis/commit/3790e782ed4ba06a10bcef441c2949bf7259daa0))
* **packaging:** ship the license with the macOS app ([#1556](https://github.com/MustardSeedNetworks/trellis/issues/1556)) ([f467cc1](https://github.com/MustardSeedNetworks/trellis/commit/f467cc1883e57dc136d71ba99ed6da40b92ceed0))
* **reports:** give no grade where no signal was measured ([#1551](https://github.com/MustardSeedNetworks/trellis/issues/1551)) ([10b7748](https://github.com/MustardSeedNetworks/trellis/commit/10b7748c96a90758d0b177376280cca491068725))
* **reports:** print a dash for a band or a channel that is not known ([#1551](https://github.com/MustardSeedNetworks/trellis/issues/1551)) ([10b7748](https://github.com/MustardSeedNetworks/trellis/commit/10b7748c96a90758d0b177376280cca491068725))
* **reports:** print names in the letters they are written in ([#1550](https://github.com/MustardSeedNetworks/trellis/issues/1550)) ([d2e02d9](https://github.com/MustardSeedNetworks/trellis/commit/d2e02d95466e9cc3df928534ddcf0cabb430e0c8))
* **service:** name the link that stands in the place of a data folder ([#1557](https://github.com/MustardSeedNetworks/trellis/issues/1557)) ([aedde6c](https://github.com/MustardSeedNetworks/trellis/commit/aedde6ca324e01735b2573db00525dbf056276d5))
* **survey:** count only points that measured a signal as coverage ([#1542](https://github.com/MustardSeedNetworks/trellis/issues/1542)) ([0a2aa8e](https://github.com/MustardSeedNetworks/trellis/commit/0a2aa8ecf2b6937cb5aef754ac982347113f0a8b))
* **survey:** leave out networks that a scan gave no signal for, so older surveys can show fewer networks ([#1542](https://github.com/MustardSeedNetworks/trellis/issues/1542)) ([0a2aa8e](https://github.com/MustardSeedNetworks/trellis/commit/0a2aa8ecf2b6937cb5aef754ac982347113f0a8b))
* **survey:** show where a chosen access point is not heard ([#1562](https://github.com/MustardSeedNetworks/trellis/issues/1562)) ([bca1626](https://github.com/MustardSeedNetworks/trellis/commit/bca1626da79cade984ca4f221cc2e5cf378c0bc3))
* **ui:** keep the buttons of a combined map in place while it loads ([#1552](https://github.com/MustardSeedNetworks/trellis/issues/1552)) ([93555e3](https://github.com/MustardSeedNetworks/trellis/commit/93555e325440c0cc58758556b6301ebf46fac32d))
* **ui:** keep the map in place when it is pointed at ([#1552](https://github.com/MustardSeedNetworks/trellis/issues/1552)) ([93555e3](https://github.com/MustardSeedNetworks/trellis/commit/93555e325440c0cc58758556b6301ebf46fac32d))
* **ui:** say when the maps or the surveys cannot be loaded, and offer to try again ([#1552](https://github.com/MustardSeedNetworks/trellis/issues/1552)) ([93555e3](https://github.com/MustardSeedNetworks/trellis/commit/93555e325440c0cc58758556b6301ebf46fac32d))
* **ui:** show the app switcher with the pointer resting in the rail ([#1577](https://github.com/MustardSeedNetworks/trellis/issues/1577)) ([a372cfc](https://github.com/MustardSeedNetworks/trellis/commit/a372cfc4938c17bc07800ea56d017ddb6d4b7aac))
* **updates:** show an update that waits as waiting, with roots 0.82.0 ([#1575](https://github.com/MustardSeedNetworks/trellis/issues/1575)) ([90eab29](https://github.com/MustardSeedNetworks/trellis/commit/90eab293dd71a83bc7b8c1be4c1db645cb09f6fa))


### Tests

* **e2e:** press the control the sweep found, not its place in the list ([#1570](https://github.com/MustardSeedNetworks/trellis/issues/1570)) ([16f7087](https://github.com/MustardSeedNetworks/trellis/commit/16f7087e4de23cc648b241e420ce4944fa9172c9))


### Continuous Integration

* run the full suite every night and hold releases on a red one ([#1540](https://github.com/MustardSeedNetworks/trellis/issues/1540)) ([bcceda4](https://github.com/MustardSeedNetworks/trellis/commit/bcceda479b9b820043ec21488b03d7b3a38ee8df))

## [0.34.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.33.2...v0.34.0) (2026-12-26)


### ⚠ BREAKING CHANGES

* drop what only versions before the system service needed ([#1528](https://github.com/MustardSeedNetworks/trellis/issues/1528))
* **update:** keep the service on its own data directory and take roots 0.79.0 ([#1521](https://github.com/MustardSeedNetworks/trellis/issues/1521))

### Features

* **survey:** record which adapter took a reading ([#1512](https://github.com/MustardSeedNetworks/trellis/issues/1512)) ([c6b7e07](https://github.com/MustardSeedNetworks/trellis/commit/c6b7e07bc464576234337508dc2a86aa3f7517e8))
* **ui:** show which update was undone, why, and what comes next ([#1531](https://github.com/MustardSeedNetworks/trellis/issues/1531)) ([779a0d2](https://github.com/MustardSeedNetworks/trellis/commit/779a0d27df886218c8c9caa721312504c14f99a4))
* **ui:** use the shared rail and phone menu ([#1524](https://github.com/MustardSeedNetworks/trellis/issues/1524)) ([0db5919](https://github.com/MustardSeedNetworks/trellis/commit/0db591902a11420fa1986135b98c288921ed3597))
* **update:** keep the service on its own data directory and take roots 0.79.0 ([#1521](https://github.com/MustardSeedNetworks/trellis/issues/1521)) ([d4e067c](https://github.com/MustardSeedNetworks/trellis/commit/d4e067c8ae32fa883a0ee3d67138c919f187915e))
* **update:** say which update was undone and what it logged ([#1526](https://github.com/MustardSeedNetworks/trellis/issues/1526)) ([5aa33c0](https://github.com/MustardSeedNetworks/trellis/commit/5aa33c030e9458f9e6bc3dfe192021be7cca99e3))


### Bug Fixes

* **release:** leave the Linux service as the operator had it ([#1530](https://github.com/MustardSeedNetworks/trellis/issues/1530)) ([61c2061](https://github.com/MustardSeedNetworks/trellis/commit/61c20614a43d806b44929b73b6174dc1413a9794))
* **survey:** keep the values on a floor plan readable and apart ([#1533](https://github.com/MustardSeedNetworks/trellis/issues/1533)) ([6d5c338](https://github.com/MustardSeedNetworks/trellis/commit/6d5c3385fe31d006b32d69e72642562f315aa4c6))


### Code Refactoring

* drop what only versions before the system service needed ([#1528](https://github.com/MustardSeedNetworks/trellis/issues/1528)) ([6d18e76](https://github.com/MustardSeedNetworks/trellis/commit/6d18e76963b877e079db257bb40a2a6b9de0b579))

## [0.33.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.33.1...v0.33.2) (2026-12-26)


### Bug Fixes

* **coverage:** give the advice in the page's language ([#1518](https://github.com/MustardSeedNetworks/trellis/issues/1518)) ([0212daf](https://github.com/MustardSeedNetworks/trellis/commit/0212daf61c5c35d2f1c27584f20956af76750c48))
* **install:** remove an earlier authority on windows too ([#1501](https://github.com/MustardSeedNetworks/trellis/issues/1501)) ([4636a41](https://github.com/MustardSeedNetworks/trellis/commit/4636a4171092d3cb7d42305c821a651e697ca4f6)), closes [#1500](https://github.com/MustardSeedNetworks/trellis/issues/1500)
* **service:** say why the Windows service cannot open its log ([#1514](https://github.com/MustardSeedNetworks/trellis/issues/1514)) ([7849734](https://github.com/MustardSeedNetworks/trellis/commit/7849734df5b23df6637ae5f40ba31431bc698d40))
* **setup:** clear the setup code when the account is made by command ([#1504](https://github.com/MustardSeedNetworks/trellis/issues/1504)) ([c2b664f](https://github.com/MustardSeedNetworks/trellis/commit/c2b664feef5ffb3829197f8b182d4eac047614ff))
* **support:** say which code a support bundle could not read ([#1503](https://github.com/MustardSeedNetworks/trellis/issues/1503)) ([94a1139](https://github.com/MustardSeedNetworks/trellis/commit/94a113931f2dfe47235a550c5e1f8c1b7b9d73f0))
* **survey:** count access points, not readings, in the report's channel list ([#1516](https://github.com/MustardSeedNetworks/trellis/issues/1516)) ([62a78f6](https://github.com/MustardSeedNetworks/trellis/commit/62a78f64ac4a4fab86c9b6a3a94512a4b2f1883e))
* **survey:** refuse surveys that a later trellis has changed ([#1508](https://github.com/MustardSeedNetworks/trellis/issues/1508)) ([ffeeab7](https://github.com/MustardSeedNetworks/trellis/commit/ffeeab7dccefcd96cd0a1fa416b26b2971a109f2)), closes [#1505](https://github.com/MustardSeedNetworks/trellis/issues/1505)
* **survey:** say that the check of the surveys' copy gets on ([#1510](https://github.com/MustardSeedNetworks/trellis/issues/1510)) ([bb5b1bf](https://github.com/MustardSeedNetworks/trellis/commit/bb5b1bf83d20666f3aec1e29b3bde65e27119c3e))
* **tls:** a new host name keeps the certificate ([#1490](https://github.com/MustardSeedNetworks/trellis/issues/1490)) ([cac451d](https://github.com/MustardSeedNetworks/trellis/commit/cac451dba112f1cb37c3fa4284bc8e8a6bebd01c))


### Tests

* **ui:** give waits and tests the longer limits of the other products ([#1507](https://github.com/MustardSeedNetworks/trellis/issues/1507)) ([343ce17](https://github.com/MustardSeedNetworks/trellis/commit/343ce174328ad5eccec147b84384621c498c3e26))


### Continuous Integration

* move to .github 1.41.0 and split the Windows installer check ([#1520](https://github.com/MustardSeedNetworks/trellis/issues/1520)) ([4066000](https://github.com/MustardSeedNetworks/trellis/commit/406600022ebd74581cc50d6c610ad587b8d32fc9))

## [0.33.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.33.0...v0.33.1) (2026-12-25)


### Bug Fixes

* **packaging:** refuse removal while an update is unfinished ([#1496](https://github.com/MustardSeedNetworks/trellis/issues/1496)) ([49a8dfe](https://github.com/MustardSeedNetworks/trellis/commit/49a8dfef669927cd31a4692bc0f1dd8015339738))

## [0.33.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.32.3...v0.33.0) (2026-12-25)


### Features

* **auth:** check the session next to each change ([#1494](https://github.com/MustardSeedNetworks/trellis/issues/1494)) ([6151243](https://github.com/MustardSeedNetworks/trellis/commit/615124312ffe8abafa828df2b846c250064b6765))

## [0.32.3](https://github.com/MustardSeedNetworks/trellis/compare/v0.32.2...v0.32.3) (2026-12-24)


### Continuous Integration

* **release:** declare the files a release publishes ([#1489](https://github.com/MustardSeedNetworks/trellis/issues/1489)) ([d8b4685](https://github.com/MustardSeedNetworks/trellis/commit/d8b46851ec1ec02c5c0cb0d2dee18eed9e8cdff0))

## [0.32.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.32.1...v0.32.2) (2026-12-24)


### Bug Fixes

* **macos:** a package over Trellis keeps its certificate ([#1483](https://github.com/MustardSeedNetworks/trellis/issues/1483)) ([5a85fe9](https://github.com/MustardSeedNetworks/trellis/commit/5a85fe9edeead55e9cfa683b87379f3120c4f7ff))

## [0.32.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.32.0...v0.32.1) (2026-12-24)


### Tests

* **ui:** load one jsdom per worker ([#1479](https://github.com/MustardSeedNetworks/trellis/issues/1479)) ([c36ae98](https://github.com/MustardSeedNetworks/trellis/commit/c36ae9827da364e5905571e3f119b1a2fa89228a))

## [0.32.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.31.0...v0.32.0) (2026-12-24)


### ⚠ BREAKING CHANGES

* **update:** require the version in a rollback request, and never let one wait for a run ([#1476](https://github.com/MustardSeedNetworks/trellis/issues/1476))

### Bug Fixes

* **ui:** put the last headings and the menu button on the shared scale ([#1478](https://github.com/MustardSeedNetworks/trellis/issues/1478)) ([2d95a62](https://github.com/MustardSeedNetworks/trellis/commit/2d95a62ef625040dcfe6298a46c5843a996c0de0))
* **update:** require the version in a rollback request, and never let one wait for a run ([#1476](https://github.com/MustardSeedNetworks/trellis/issues/1476)) ([64011e1](https://github.com/MustardSeedNetworks/trellis/commit/64011e10d4cc89e4f144051ca082522ed76a970d))


### Continuous Integration

* **release:** publish only what passed the acceptance run ([#1475](https://github.com/MustardSeedNetworks/trellis/issues/1475)) ([27717f2](https://github.com/MustardSeedNetworks/trellis/commit/27717f23c8f05eeab3f26f28071c64e2ffe44b4b))

## [0.31.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.30.0...v0.31.0) (2026-12-23)


### Features

* **ui:** move to ui-shared 0.12.1 and tighten the screenshot check ([#1468](https://github.com/MustardSeedNetworks/trellis/issues/1468)) ([2111d93](https://github.com/MustardSeedNetworks/trellis/commit/2111d93367c63f18001d99088f35c05e7cf553f0))


### Bug Fixes

* **auth:** keep the session when tabs renew it together or the daemon is busy ([#1465](https://github.com/MustardSeedNetworks/trellis/issues/1465)) ([4dd6d33](https://github.com/MustardSeedNetworks/trellis/commit/4dd6d3347701ffc4f6138d5b0eed47de18a33dc0))
* **auth:** renew the session before account actions, and follow another tab's renewal ([#1473](https://github.com/MustardSeedNetworks/trellis/issues/1473)) ([f136209](https://github.com/MustardSeedNetworks/trellis/commit/f136209822996e0dc839995f7b33a493ba4aa9f4))
* **install:** check who controls the certificate install-ca trusts ([#1466](https://github.com/MustardSeedNetworks/trellis/issues/1466)) ([1398a85](https://github.com/MustardSeedNetworks/trellis/commit/1398a853575359f99de12c27df62848d5560d6fd))
* **tls:** make the certificate firefox accepts, and finish cut-off updates ([#1469](https://github.com/MustardSeedNetworks/trellis/issues/1469)) ([5cd7930](https://github.com/MustardSeedNetworks/trellis/commit/5cd79304948c90184cd70a236a68b153128fdcc7))


### Tests

* **e2e:** wait for the surveys before the keyboard check ([#1471](https://github.com/MustardSeedNetworks/trellis/issues/1471)) ([38c86f2](https://github.com/MustardSeedNetworks/trellis/commit/38c86f20d1be7d01a1ce605d37738d2335e49b9e)), closes [#1470](https://github.com/MustardSeedNetworks/trellis/issues/1470)


### Continuous Integration

* run the short Linux checks in one job ([#1463](https://github.com/MustardSeedNetworks/trellis/issues/1463)) ([1a5f0cc](https://github.com/MustardSeedNetworks/trellis/commit/1a5f0cc8b4a257db89d52a54c5db6d85477d61bc))

## [0.30.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.29.1...v0.30.0) (2026-12-22)


### Features

* **ui:** move to ui-shared 0.11.0 and reload once for a missing page file ([#1459](https://github.com/MustardSeedNetworks/trellis/issues/1459)) ([4628f7f](https://github.com/MustardSeedNetworks/trellis/commit/4628f7fea4f5341d647030a12baf9e9d52aad566))


### Bug Fixes

* **install:** untrust Trellis's certificate when the Linux package is removed ([#1454](https://github.com/MustardSeedNetworks/trellis/issues/1454)) ([898b67f](https://github.com/MustardSeedNetworks/trellis/commit/898b67f2df8b0f75db271c49571d76f390b59123))
* **macos:** give Trellis.app its icon ([#1461](https://github.com/MustardSeedNetworks/trellis/issues/1461)) ([af078d1](https://github.com/MustardSeedNetworks/trellis/commit/af078d1a68429e76e9193249678290da365a8518))
* **macos:** open the page again when Trellis.app is opened while it runs ([#1432](https://github.com/MustardSeedNetworks/trellis/issues/1432)) ([73e58c4](https://github.com/MustardSeedNetworks/trellis/commit/73e58c4f0314db9a259749abf24d2347a0929089))
* **macos:** put the trellisd command on the PATH ([#1452](https://github.com/MustardSeedNetworks/trellis/issues/1452)) ([b29a61e](https://github.com/MustardSeedNetworks/trellis/commit/b29a61e5c4c28a042cbd1753a74abaf5fb987563))
* **update:** keep a manual update from starting a second updater ([#1457](https://github.com/MustardSeedNetworks/trellis/issues/1457)) ([438ef66](https://github.com/MustardSeedNetworks/trellis/commit/438ef66f70c38f459087b2f24d275400b720952f)), closes [#1446](https://github.com/MustardSeedNetworks/trellis/issues/1446)


### Documentation

* use neutral labels for sample surveys ([#1451](https://github.com/MustardSeedNetworks/trellis/issues/1451)) ([686060b](https://github.com/MustardSeedNetworks/trellis/commit/686060bc31cfa053a53a286117765e92013b924a))


### Continuous Integration

* move to .github v1.34.1 and retry the provenance attestation ([#1450](https://github.com/MustardSeedNetworks/trellis/issues/1450)) ([49174c4](https://github.com/MustardSeedNetworks/trellis/commit/49174c460e58b2a6f4191938c92a13d65f28e77a))

## [0.29.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.29.0...v0.29.1) (2026-12-22)


### Bug Fixes

* **auth:** renew a lapsed session when the page loads ([#1443](https://github.com/MustardSeedNetworks/trellis/issues/1443)) ([127a0f5](https://github.com/MustardSeedNetworks/trellis/commit/127a0f58ee8f5f3163f68ba04fb3a259351ecfb6))
* **backup:** back up and restore the Windows service's TLS key ([#1439](https://github.com/MustardSeedNetworks/trellis/issues/1439)) ([c0ec322](https://github.com/MustardSeedNetworks/trellis/commit/c0ec3228864768bd229efb0d0d1ff20d541f0058))
* **migrate:** let migrate-data replace a database that holds no surveys ([#1430](https://github.com/MustardSeedNetworks/trellis/issues/1430)) ([08f5eac](https://github.com/MustardSeedNetworks/trellis/commit/08f5eaca5fafe4de04c41c7ffb04c47190d487f1))
* **survey:** refuse a save over another window's change ([#1444](https://github.com/MustardSeedNetworks/trellis/issues/1444)) ([731ef16](https://github.com/MustardSeedNetworks/trellis/commit/731ef161a4bfe7decc28b12ab97a568cdf58888c))
* **ui:** keep a page's loading state while the browser leaves it ([#1433](https://github.com/MustardSeedNetworks/trellis/issues/1433)) ([ef56fbc](https://github.com/MustardSeedNetworks/trellis/commit/ef56fbcc753be2ccc63602514d700b436b17ad66))
* **update:** install the release's MSI on Windows and keep the service's settings ([#1431](https://github.com/MustardSeedNetworks/trellis/issues/1431)) ([c2bb90c](https://github.com/MustardSeedNetworks/trellis/commit/c2bb90cbaa9492a8c7a5f2195702fd3a798cf2f3))


### Continuous Integration

* retry release signing when Sigstore answers slowly ([#1437](https://github.com/MustardSeedNetworks/trellis/issues/1437)) ([6f0e7bd](https://github.com/MustardSeedNetworks/trellis/commit/6f0e7bd5c552b2f954119c84852162567eb71af1))
* **ui:** gate trellis's UI on the shared controls and scale (UI-C-GATE-FLEET) ([#1423](https://github.com/MustardSeedNetworks/trellis/issues/1423)) ([06a7fd5](https://github.com/MustardSeedNetworks/trellis/commit/06a7fd56579cf1f3c043940661a70705a717a1a7))
* write the release page from the changelog and upgrade notes ([#1426](https://github.com/MustardSeedNetworks/trellis/issues/1426)) ([a58be3b](https://github.com/MustardSeedNetworks/trellis/commit/a58be3b58f0e04a5c38b32059c21de1b744e6b9b))


### Miscellaneous

* **deps:** write archives with the shared private-file call ([#1436](https://github.com/MustardSeedNetworks/trellis/issues/1436)) ([79963d6](https://github.com/MustardSeedNetworks/trellis/commit/79963d649c382641334e0b8717da6a59d279ba0b)), closes [#1434](https://github.com/MustardSeedNetworks/trellis/issues/1434)

## [0.29.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.28.0...v0.29.0) (2026-12-22)


### Features

* **setup:** recover the setup code without a restart ([#1408](https://github.com/MustardSeedNetworks/trellis/issues/1408)) ([b10044a](https://github.com/MustardSeedNetworks/trellis/commit/b10044ad363395c01fd76d7ed1866984cdfa7837))
* **ui:** add Settings &gt; Backup and set the page language (FR-TRL-UI) ([#1415](https://github.com/MustardSeedNetworks/trellis/issues/1415)) ([0aa4eb2](https://github.com/MustardSeedNetworks/trellis/commit/0aa4eb29164d8aff0cfe4ecb1df6f7e2414ca494))
* **windows:** ship the installer as an MSI (FR-TRL) ([#1416](https://github.com/MustardSeedNetworks/trellis/issues/1416)) ([de03fda](https://github.com/MustardSeedNetworks/trellis/commit/de03fdaf3b344ecf377e182873194dfb7c5ab315))


### Tests

* **e2e:** gate accessibility on every page and first-run setup (FR-A11Y) ([#1420](https://github.com/MustardSeedNetworks/trellis/issues/1420)) ([795a851](https://github.com/MustardSeedNetworks/trellis/commit/795a851431c66d180001d632916e1b4ea7af57f7))


### Continuous Integration

* call the fleet's shared workflows, security gate and repo checks ([#1412](https://github.com/MustardSeedNetworks/trellis/issues/1412)) ([b840448](https://github.com/MustardSeedNetworks/trellis/commit/b840448fe510feda0c7f96bd8d29407b42580cca))


### Miscellaneous

* remove the committed trellisd binary and the unused actions: write ([#1422](https://github.com/MustardSeedNetworks/trellis/issues/1422)) ([a5b413a](https://github.com/MustardSeedNetworks/trellis/commit/a5b413ae2f896278b794402b64b1677cf8c1196e))

## [0.28.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.27.0...v0.28.0) (2026-12-22)


### Features

* **auth:** audit factor and password changes with the fleet events (F-100) ([#1414](https://github.com/MustardSeedNetworks/trellis/issues/1414)) ([e22a117](https://github.com/MustardSeedNetworks/trellis/commit/e22a11718046699562eb533f50736ac99a1161db))
* **backup:** trellisd backup and restore through roots supportbundle ([#1404](https://github.com/MustardSeedNetworks/trellis/issues/1404)) ([cdf6c4e](https://github.com/MustardSeedNetworks/trellis/commit/cdf6c4e0c169526cc1797b95f51e5d773cc377cb))
* **health:** readiness probes, Settings &gt; Health and trellisd support-bundle ([#1398](https://github.com/MustardSeedNetworks/trellis/issues/1398)) ([bb5c71d](https://github.com/MustardSeedNetworks/trellis/commit/bb5c71d25182b47adb43eedc298616f208644d39))
* **update:** trellisd update, update RPCs, triggers and Settings &gt; Updates ([#1399](https://github.com/MustardSeedNetworks/trellis/issues/1399)) ([7fb2fe3](https://github.com/MustardSeedNetworks/trellis/commit/7fb2fe35df4ce2261812fb6e4ad7b9894df24d6e))


### Bug Fixes

* **packaging:** let trellisd replace the trellis package ([#1406](https://github.com/MustardSeedNetworks/trellis/issues/1406)) ([29022e2](https://github.com/MustardSeedNetworks/trellis/commit/29022e24986838f0a3eea45d408d9cffb2a518b7))


### Tests

* **e2e:** cover session expiry, lockout and stored settings ([#1402](https://github.com/MustardSeedNetworks/trellis/issues/1402)) ([4bccfe0](https://github.com/MustardSeedNetworks/trellis/commit/4bccfe081bda8afeb3cfa498cce059d4729392e4))
* **ui:** check page help and the theme choice in Vitest ([#1410](https://github.com/MustardSeedNetworks/trellis/issues/1410)) ([ee4197a](https://github.com/MustardSeedNetworks/trellis/commit/ee4197a0e94ae6776574714816ac20575afe4734))

## [0.27.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.26.0...v0.27.0) (2026-12-22)


### Features

* adopt roots v0.67.0 — certificate reload, trellisd open, auth-ui 0.18.1 (TRL-CERT-RELOAD, LS-TRL) ([#1384](https://github.com/MustardSeedNetworks/trellis/issues/1384)) ([43af917](https://github.com/MustardSeedNetworks/trellis/commit/43af9177fe5f11ae39cdeba030141a209d016341))
* **auth:** add passkey sign-in, Settings passkeys and passkey password reset (TRL-AUTH-PARITY, TRL-RECOVERY) ([#1379](https://github.com/MustardSeedNetworks/trellis/issues/1379)) ([0b07f92](https://github.com/MustardSeedNetworks/trellis/commit/0b07f92aff8354d6fa883be779b216e54c5e58e0))
* **auth:** authenticator app sign-in and password change (TRL-AUTH-PARITY, TRL-PASSWD) ([#1377](https://github.com/MustardSeedNetworks/trellis/issues/1377)) ([0567cbc](https://github.com/MustardSeedNetworks/trellis/commit/0567cbc6c65d0fc7b6c1b2f641457c94089c4827))
* **capture:** withdraw an adapter approval from Settings (FR-TRL-UI) ([#1389](https://github.com/MustardSeedNetworks/trellis/issues/1389)) ([9f019a3](https://github.com/MustardSeedNetworks/trellis/commit/9f019a34c64d8042718dade5bc790ab1d81895f1))
* **ui:** adopt the shared type and spacing scale (UI-C-TRL-1) ([#1390](https://github.com/MustardSeedNetworks/trellis/issues/1390)) ([081cf8a](https://github.com/MustardSeedNetworks/trellis/commit/081cf8a8c4b4a65e7ac62f60304c8cfc0000c08e))
* **ui:** put trellis's off-scale controls on the shared scale (UI-C-TRL-2) ([#1393](https://github.com/MustardSeedNetworks/trellis/issues/1393)) ([a09a346](https://github.com/MustardSeedNetworks/trellis/commit/a09a346227bc04eb5a251bf7f67723529c92cff9))


### Bug Fixes

* **deps:** update roots to v0.65.3 for elevated key verification ([#1375](https://github.com/MustardSeedNetworks/trellis/issues/1375)) ([c4f0a90](https://github.com/MustardSeedNetworks/trellis/commit/c4f0a908b293b1a5ac1485c0d144ed1422014cc9))
* **throughput:** drop the sudo command from the Linux iperf3 hint ([#1383](https://github.com/MustardSeedNetworks/trellis/issues/1383)) ([f5b87ff](https://github.com/MustardSeedNetworks/trellis/commit/f5b87ff1f5fbe3129230d82398978d5a1d4e45aa))
* **ui:** say where passkeys work during setup off the passkey origin ([#1382](https://github.com/MustardSeedNetworks/trellis/issues/1382)) ([dc91071](https://github.com/MustardSeedNetworks/trellis/commit/dc91071cb25621ee8919c230b57007cfb9287d8c))
* **windows:** delete scan.sock on stop; adopt .github v1.24.0 (D-TRL-41) ([#1380](https://github.com/MustardSeedNetworks/trellis/issues/1380)) ([55fd277](https://github.com/MustardSeedNetworks/trellis/commit/55fd277abea9b49ee02deeedb7132af75190eb05))


### Tests

* **survey:** plug the adapter back in under the test's control ([#1381](https://github.com/MustardSeedNetworks/trellis/issues/1381)) ([1da9482](https://github.com/MustardSeedNetworks/trellis/commit/1da9482cf4606cc0dd367d11c15c765b0a945774))


### Continuous Integration

* lint the darwin and Windows trees and stop stale release PRs (G-68, G-69) ([#1378](https://github.com/MustardSeedNetworks/trellis/issues/1378)) ([73f4f61](https://github.com/MustardSeedNetworks/trellis/commit/73f4f617dea3350620a02a30355b7e7945fe6982))
* **main:** delete Main Retry ([#1392](https://github.com/MustardSeedNetworks/trellis/issues/1392)) ([b76dd1c](https://github.com/MustardSeedNetworks/trellis/commit/b76dd1ca60c9b7491c30ad4ad9034e591d4adb3e))

## [0.26.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.25.0...v0.26.0) (2026-12-21)


### Features

* approve a stored capture adapter from host readiness (FR-TRL) ([#1359](https://github.com/MustardSeedNetworks/trellis/issues/1359)) ([b6aba84](https://github.com/MustardSeedNetworks/trellis/commit/b6aba84e8b2778a67874bb40db4faadb1257dd55))
* **daemon:** serve the host readiness report; recommend iperf3 ([#1357](https://github.com/MustardSeedNetworks/trellis/issues/1357)) ([7b0d782](https://github.com/MustardSeedNetworks/trellis/commit/7b0d7823d30473e243f8065bb1421f2b75de16d7))
* first-run installers and the setup update choice (FR-TRL, FR-F3/F4) ([#1351](https://github.com/MustardSeedNetworks/trellis/issues/1351)) ([87e49f3](https://github.com/MustardSeedNetworks/trellis/commit/87e49f3d827b80ec1b7d4cac5ba73f591479caa2))
* fleet service model — Linux system unit, Windows scan helper (ADR-0015) ([#1341](https://github.com/MustardSeedNetworks/trellis/issues/1341)) ([bdb97ea](https://github.com/MustardSeedNetworks/trellis/commit/bdb97eae49449f14f66fb8259290e6bfefeb122c))
* **ui:** adopt the fleet setup wizard and first-run link (FR-TRL-UI) ([#1352](https://github.com/MustardSeedNetworks/trellis/issues/1352)) ([ce1ade1](https://github.com/MustardSeedNetworks/trellis/commit/ce1ade1f8a0f2df3e174c1c0c0ee62ac8469d589))
* **ui:** adopt the fleet TrustCertificate (F-61) ([#1360](https://github.com/MustardSeedNetworks/trellis/issues/1360)) ([615281f](https://github.com/MustardSeedNetworks/trellis/commit/615281fd4425ffbf3fed5354fd117ef99754d97f))
* **ui:** host readiness in Settings on the shared ReadinessPanel (F-90) ([#1372](https://github.com/MustardSeedNetworks/trellis/issues/1372)) ([a35a5ee](https://github.com/MustardSeedNetworks/trellis/commit/a35a5ee4fe9c727e1f8c8728d4e0946f9afb38e7))
* **ui:** host readiness step in the setup wizard (FR-TRL-UI) ([#1358](https://github.com/MustardSeedNetworks/trellis/issues/1358)) ([8c3d8a9](https://github.com/MustardSeedNetworks/trellis/commit/8c3d8a972ee9cbfee56a04325f000076e9a7c60f))
* **windows:** default the data dir to %ProgramData%\Trellis\data ([#1356](https://github.com/MustardSeedNetworks/trellis/issues/1356)) ([e348e37](https://github.com/MustardSeedNetworks/trellis/commit/e348e3759b5cb92dc24c9c368e5a0db1416e693e))


### Bug Fixes

* **deps:** update connectrpc to v2.4.1 ([#1370](https://github.com/MustardSeedNetworks/trellis/issues/1370)) ([6878b15](https://github.com/MustardSeedNetworks/trellis/commit/6878b15fc46cf5570942f4ba73eb3847a0e4a678))
* **deps:** update frontend dependencies ([#1365](https://github.com/MustardSeedNetworks/trellis/issues/1365)) ([2a7b394](https://github.com/MustardSeedNetworks/trellis/commit/2a7b394514d61cc79365b9f1648bcbdfbb255d67))
* **deps:** update module connectrpc.com/connect/v2 to v2.2.0 ([#1371](https://github.com/MustardSeedNetworks/trellis/issues/1371)) ([5ad87df](https://github.com/MustardSeedNetworks/trellis/commit/5ad87df419837c8482e804f841ed02b2c254201a))
* **windows:** install.ps1 under PowerShell 7 (D-TRL-39) ([#1373](https://github.com/MustardSeedNetworks/trellis/issues/1373)) ([537f41e](https://github.com/MustardSeedNetworks/trellis/commit/537f41eb1dd4ca42b0cd67a510be8c17f3d4062f))


### Code Refactoring

* **daemon:** serve and drain through roots httpserver (F-45) ([#1353](https://github.com/MustardSeedNetworks/trellis/issues/1353)) ([b300232](https://github.com/MustardSeedNetworks/trellis/commit/b300232bf8363d084a26167b5f0687d4cab649e1))


### Continuous Integration

* drop the common:table. i18n allowlist now the shared checker counts ui-shared's keys ([#1348](https://github.com/MustardSeedNetworks/trellis/issues/1348)) ([1af2f5d](https://github.com/MustardSeedNetworks/trellis/commit/1af2f5d2f714dd3559ce44bbcbdf57b792b3ff9d))
* scan for secrets with the fleet's reusable gitleaks workflow ([#1361](https://github.com/MustardSeedNetworks/trellis/issues/1361)) ([cc3d055](https://github.com/MustardSeedNetworks/trellis/commit/cc3d0555bf55b2fef68665f5f43f25af75e1266a))


### Miscellaneous

* **deps:** adopt ui-shared 0.4.1 ([#1346](https://github.com/MustardSeedNetworks/trellis/issues/1346)) ([d55b780](https://github.com/MustardSeedNetworks/trellis/commit/d55b780881e7fc66262a043b4c8f5b941ab58516))
* **deps:** update dependency zizmor to v1.33.1 ([#1366](https://github.com/MustardSeedNetworks/trellis/issues/1366)) ([1d3b27a](https://github.com/MustardSeedNetworks/trellis/commit/1d3b27aca97b31404f4ebe5d51a9d664f7e078e3))
* **deps:** update github actions ([#1364](https://github.com/MustardSeedNetworks/trellis/issues/1364)) ([a83dcff](https://github.com/MustardSeedNetworks/trellis/commit/a83dcff1ac42554048997fa7b3b19a1110c1fe71))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.16.0 ([#1367](https://github.com/MustardSeedNetworks/trellis/issues/1367)) ([874a364](https://github.com/MustardSeedNetworks/trellis/commit/874a364ad7cd1e3bd3daafce267c8d4432d4a661))
* **deps:** update pre-commit hook zizmorcore/zizmor-pre-commit to v1.33.1 ([#1369](https://github.com/MustardSeedNetworks/trellis/issues/1369)) ([620681d](https://github.com/MustardSeedNetworks/trellis/commit/620681dd969ecb8bbe9d2b86377c129e96ad460e))
* **packaging:** name the Linux package trellisd ([#1350](https://github.com/MustardSeedNetworks/trellis/issues/1350)) ([3fd7817](https://github.com/MustardSeedNetworks/trellis/commit/3fd7817992720a22cbeb0d2fb7308aabe97640d4))

## [0.25.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.24.1...v0.25.0) (2026-12-20)


### Features

* adopt the shared roots mechanisms ([#1332](https://github.com/MustardSeedNetworks/trellis/issues/1332)) ([652ec1d](https://github.com/MustardSeedNetworks/trellis/commit/652ec1d07c59b1eadc1c7dab670b0811c4abf87c))
* list sibling Mustard Seed apps in the rail (SW-TRL) ([#1344](https://github.com/MustardSeedNetworks/trellis/issues/1344)) ([1899bd0](https://github.com/MustardSeedNetworks/trellis/commit/1899bd00eca3068f285a5a72db50226444427fc2))
* **ui:** adopt the ui-shared shell kit (F-63, F-65, F-69, F-70) ([#1330](https://github.com/MustardSeedNetworks/trellis/issues/1330)) ([a9c2faf](https://github.com/MustardSeedNetworks/trellis/commit/a9c2faf7fc105faa26f9b6f53aca72e4d84e4c9e))


### Bug Fixes

* **deps:** update dependency react-i18next to v18 ([#1059](https://github.com/MustardSeedNetworks/trellis/issues/1059)) ([0583e1a](https://github.com/MustardSeedNetworks/trellis/commit/0583e1a08ed5b69d606ec3dcb44c1023f4bfbe89))
* **ui:** give Live and Reports help of their own ([#1335](https://github.com/MustardSeedNetworks/trellis/issues/1335)) ([c9c5fec](https://github.com/MustardSeedNetworks/trellis/commit/c9c5fecdcf7d21dff1a0805d4c73cbb8fad2447a))
* **ui:** keep the rail working when site data is blocked ([#1337](https://github.com/MustardSeedNetworks/trellis/issues/1337)) ([bd3042d](https://github.com/MustardSeedNetworks/trellis/commit/bd3042d2abc1840286de39830b57a86bee156b44))


### Tests

* **e2e:** wait for at least three pins while a walk runs ([#1338](https://github.com/MustardSeedNetworks/trellis/issues/1338)) ([3abb006](https://github.com/MustardSeedNetworks/trellis/commit/3abb00646f5e82896d96a9c675e38284f0309325)), closes [#1334](https://github.com/MustardSeedNetworks/trellis/issues/1334)
* **e2e:** wait for the adapter list to redraw after a switch ([#1326](https://github.com/MustardSeedNetworks/trellis/issues/1326)) ([8ba56fa](https://github.com/MustardSeedNetworks/trellis/commit/8ba56faf67ab36397d7f5a03fb9d79ff18909929))


### Continuous Integration

* adopt shared setup composites and repo-check tools (.github v1.19.7) ([#1325](https://github.com/MustardSeedNetworks/trellis/issues/1325)) ([02ea785](https://github.com/MustardSeedNetworks/trellis/commit/02ea78534a9745a23500632f0750078d2a75da90))
* cancel PR runs only on push, lint install.ps1 offline and warm main's caches ([#1340](https://github.com/MustardSeedNetworks/trellis/issues/1340)) ([f34f19b](https://github.com/MustardSeedNetworks/trellis/commit/f34f19bc722d5b815db13f279f17758d44018802))
* pin .github v1.19.8 ([#1333](https://github.com/MustardSeedNetworks/trellis/issues/1333)) ([0a50f8b](https://github.com/MustardSeedNetworks/trellis/commit/0a50f8b8ed4fc8ba748f9888e347422b1a2b9c63))


### Miscellaneous

* **deps:** update mustardseednetworks/.github action to v1.19.11 ([#1327](https://github.com/MustardSeedNetworks/trellis/issues/1327)) ([d9f5a54](https://github.com/MustardSeedNetworks/trellis/commit/d9f5a5461f85327046f6fa52f17f9a01aaa5b3d3))

## [0.24.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.24.0...v0.24.1) (2026-12-19)


### Bug Fixes

* **deps:** update dependency i18next to v27 ([#1057](https://github.com/MustardSeedNetworks/trellis/issues/1057)) ([8070669](https://github.com/MustardSeedNetworks/trellis/commit/8070669caf381be51d0dccfff201b08184c1c1ad))


### Code Refactoring

* import roots instead of foundation ([#1322](https://github.com/MustardSeedNetworks/trellis/issues/1322)) ([9bf7cc4](https://github.com/MustardSeedNetworks/trellis/commit/9bf7cc442db7fe6305fb7fdfaa4a11d3af8706f1)), closes [#1321](https://github.com/MustardSeedNetworks/trellis/issues/1321)

## [0.24.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.23.0...v0.24.0) (2026-12-18)


### ⚠ BREAKING CHANGES

* **auth:** serve the shared first-run contract on /api/v1 ([#1311](https://github.com/MustardSeedNetworks/trellis/issues/1311))

### Features

* **auth:** serve the shared first-run contract on /api/v1 ([#1311](https://github.com/MustardSeedNetworks/trellis/issues/1311)) ([52567a0](https://github.com/MustardSeedNetworks/trellis/commit/52567a04a88a1b480333c911fc24a163986a7d73))


### Bug Fixes

* **setup:** shared 503 when the setup code cannot be written ([#1320](https://github.com/MustardSeedNetworks/trellis/issues/1320)) ([ff7bc78](https://github.com/MustardSeedNetworks/trellis/commit/ff7bc78a3f061425480ab73bc23a7121448fd67a))


### Code Refactoring

* **ui:** import shared components from the foundation package ([#1316](https://github.com/MustardSeedNetworks/trellis/issues/1316)) ([459395b](https://github.com/MustardSeedNetworks/trellis/commit/459395b95df3d2dafee6c04b098fe34bb6344068)), closes [#1315](https://github.com/MustardSeedNetworks/trellis/issues/1315)


### Documentation

* **ui:** describe the ui-shared package in the theme comments ([#1318](https://github.com/MustardSeedNetworks/trellis/issues/1318)) ([bb0548e](https://github.com/MustardSeedNetworks/trellis/commit/bb0548ed24dff005fc482a77be50500903a0c30e)), closes [#1317](https://github.com/MustardSeedNetworks/trellis/issues/1317)


### Continuous Integration

* drop Semgrep and document the same-day release override ([#1307](https://github.com/MustardSeedNetworks/trellis/issues/1307)) ([720f972](https://github.com/MustardSeedNetworks/trellis/commit/720f972bf13a97eac7daef034f4045fc47cdf53e)), closes [#1306](https://github.com/MustardSeedNetworks/trellis/issues/1306)
* pin every .github ref to the v1.16.3 release ([#1309](https://github.com/MustardSeedNetworks/trellis/issues/1309)) ([a05d4f8](https://github.com/MustardSeedNetworks/trellis/commit/a05d4f8d09e0f55428c125963865bbd34241debd))
* run the output-escaping gate from the shared repo checks ([#1314](https://github.com/MustardSeedNetworks/trellis/issues/1314)) ([e2e71dd](https://github.com/MustardSeedNetworks/trellis/commit/e2e71dd05c7e686e646b91f9006f8b11d623f835))


### Miscellaneous

* **deps:** update mustardseednetworks/.github action to v1.19.4 ([#1319](https://github.com/MustardSeedNetworks/trellis/issues/1319)) ([6f8b563](https://github.com/MustardSeedNetworks/trellis/commit/6f8b563401c748712d7d4eb75e9c02f8feb8ad8f))

## [0.23.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.22.0...v0.23.0) (2026-12-17)


### Features

* **service:** host the Windows service on foundation winservice ([#1305](https://github.com/MustardSeedNetworks/trellis/issues/1305)) ([4c4a663](https://github.com/MustardSeedNetworks/trellis/commit/4c4a6637049c3b342673498f8284e0316b778bb3))


### Code Refactoring

* **capture:** adopt foundation v0.55.0 dot11 and nl80211 ([#1303](https://github.com/MustardSeedNetworks/trellis/issues/1303)) ([da11f99](https://github.com/MustardSeedNetworks/trellis/commit/da11f996aa3175119a9241f0ef2c4c650a0d8d41)), closes [#1301](https://github.com/MustardSeedNetworks/trellis/issues/1301)


### Continuous Integration

* pull goreleaser-cross from the ghcr.io mirror ([#1300](https://github.com/MustardSeedNetworks/trellis/issues/1300)) ([fcddd54](https://github.com/MustardSeedNetworks/trellis/commit/fcddd547207def20ffa4e2826c1ee4a2edd0efdd))

## [0.22.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.21.0...v0.22.0) (2026-12-17)


### Features

* **auth:** bind sessions per account on foundation v0.53.0 ([#1295](https://github.com/MustardSeedNetworks/trellis/issues/1295)) ([b3aa83a](https://github.com/MustardSeedNetworks/trellis/commit/b3aa83a32850e50762b6d2e17eb9f30c66b13c9a))
* **capture:** approve a capture adapter once from Settings ([#1292](https://github.com/MustardSeedNetworks/trellis/issues/1292)) ([ddd74da](https://github.com/MustardSeedNetworks/trellis/commit/ddd74dacaf2b1e70c9ca95f0acc0bc15ca86c2af))


### Code Refactoring

* **install-ca:** run on foundation's shared install-ca CLI ([#1298](https://github.com/MustardSeedNetworks/trellis/issues/1298)) ([e97f32a](https://github.com/MustardSeedNetworks/trellis/commit/e97f32a728f1b674e7691337c9d68c54c1a54098))


### Documentation

* **readme:** list the terminal steps that remain and why ([#1294](https://github.com/MustardSeedNetworks/trellis/issues/1294)) ([95081ec](https://github.com/MustardSeedNetworks/trellis/commit/95081ec954423ceb611e14635c8244ea40a18ef5))

## [0.21.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.20.2...v0.21.0) (2026-12-16)


### Features

* **auth:** password step-up for host actions; restart Trellis from Settings ([#1288](https://github.com/MustardSeedNetworks/trellis/issues/1288)) ([9eed159](https://github.com/MustardSeedNetworks/trellis/commit/9eed159826a2e73e4b8e60a625c8ad4b8bb431b1))
* **ui:** download trellisd's certificate to trust it from the browser ([#1259](https://github.com/MustardSeedNetworks/trellis/issues/1259)) ([6ac283e](https://github.com/MustardSeedNetworks/trellis/commit/6ac283eb5243d6bfbb3bcc039f930219025589b5))


### Bug Fixes

* **build:** keep ui/node_modules out of ./... ([#1287](https://github.com/MustardSeedNetworks/trellis/issues/1287)) ([577dc7d](https://github.com/MustardSeedNetworks/trellis/commit/577dc7d43fd11b09e158f4726c7aae2236371660)), closes [#1286](https://github.com/MustardSeedNetworks/trellis/issues/1286)


### Tests

* **e2e:** apply the CI-audit E2E triage ([#1285](https://github.com/MustardSeedNetworks/trellis/issues/1285)) ([aaa3f1a](https://github.com/MustardSeedNetworks/trellis/commit/aaa3f1a3eccf4e84b8ebe0cf4f05a62b5da1b9db))


### Continuous Integration

* **build:** build the UI bundle once per CI run ([#1274](https://github.com/MustardSeedNetworks/trellis/issues/1274)) ([aae052c](https://github.com/MustardSeedNetworks/trellis/commit/aae052c08fd8c393bf11fba421b1d631384bea60)), closes [#1273](https://github.com/MustardSeedNetworks/trellis/issues/1273)
* **checks:** run the Playwright pin check on every PR ([#1269](https://github.com/MustardSeedNetworks/trellis/issues/1269)) ([2b3580c](https://github.com/MustardSeedNetworks/trellis/commit/2b3580c0426b1f8a5b5ccfe9f861aae9ef7149a4)), closes [#1268](https://github.com/MustardSeedNetworks/trellis/issues/1268)
* pin every .github ref to the v1.15.1 release ([#1281](https://github.com/MustardSeedNetworks/trellis/issues/1281)) ([c8cf31f](https://github.com/MustardSeedNetworks/trellis/commit/c8cf31f61d5caf744fed12bb1e50b05624a1cb90))
* **quality:** gate package reachability on every PR ([#1279](https://github.com/MustardSeedNetworks/trellis/issues/1279)) ([e958233](https://github.com/MustardSeedNetworks/trellis/commit/e958233398952c5cfe4c9657f7f7b80f336a3762))
* **release:** release at most once a day and skip CodeQL/License on release PRs ([#1283](https://github.com/MustardSeedNetworks/trellis/issues/1283)) ([81c9179](https://github.com/MustardSeedNetworks/trellis/commit/81c91798fb65543d71182c70c6ee6ba331cb41a6))


### Miscellaneous

* **hooks:** split hooks into a commit and a push stage ([#1277](https://github.com/MustardSeedNetworks/trellis/issues/1277)) ([66cce38](https://github.com/MustardSeedNetworks/trellis/commit/66cce38c462fbed12fb8e879d72fe85c0357d4f8)), closes [#1275](https://github.com/MustardSeedNetworks/trellis/issues/1275)

## [0.20.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.20.1...v0.20.2) (2026-12-15)


### Bug Fixes

* **ci:** pass the App secrets to the merge-queue ejection guard ([#1264](https://github.com/MustardSeedNetworks/trellis/issues/1264)) ([8cae8c5](https://github.com/MustardSeedNetworks/trellis/commit/8cae8c550cc1aa8ccad58fe1200dc0df03b9511f)), closes [#1263](https://github.com/MustardSeedNetworks/trellis/issues/1263)
* **ci:** pin the ejection guard that labels before mutating ([#1272](https://github.com/MustardSeedNetworks/trellis/issues/1272)) ([30d7c03](https://github.com/MustardSeedNetworks/trellis/commit/30d7c034ef90541bbd1fff871168ac3eb0f34b15))


### Continuous Integration

* **gates:** run race and E2E on PRs that touch CI, E2E or shared UI ([#1271](https://github.com/MustardSeedNetworks/trellis/issues/1271)) ([4117b61](https://github.com/MustardSeedNetworks/trellis/commit/4117b61fdc2180db92b94eb6f908a50b59b8a6f5)), closes [#1270](https://github.com/MustardSeedNetworks/trellis/issues/1270)

## [0.20.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.20.0...v0.20.1) (2026-12-15)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.89.0 ([#1261](https://github.com/MustardSeedNetworks/trellis/issues/1261)) ([716dac6](https://github.com/MustardSeedNetworks/trellis/commit/716dac663767930c8c73d24f10f5bae6eee7ec8a))

## [0.20.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.23...v0.20.0) (2026-12-15)


### Features

* **auth:** setup and recovery pages show the exact host command ([#1256](https://github.com/MustardSeedNetworks/trellis/issues/1256)) ([bdee44a](https://github.com/MustardSeedNetworks/trellis/commit/bdee44af2fd5e79da6321050accb51ef66356396))

## [0.19.23](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.22...v0.19.23) (2026-12-14)


### Bug Fixes

* **survey:** stable survey order; skip layers of unwalked surveys ([#1254](https://github.com/MustardSeedNetworks/trellis/issues/1254)) ([4fa2dfe](https://github.com/MustardSeedNetworks/trellis/commit/4fa2dfe8929638dfc4103ae3a063b52d19c15b15)), closes [#1253](https://github.com/MustardSeedNetworks/trellis/issues/1253) [#1251](https://github.com/MustardSeedNetworks/trellis/issues/1251)

## [0.19.22](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.21...v0.19.22) (2026-12-14)


### Bug Fixes

* **capture:** keep a walk running through an adapter drop ([#1248](https://github.com/MustardSeedNetworks/trellis/issues/1248)) ([88b15f1](https://github.com/MustardSeedNetworks/trellis/commit/88b15f1e87db46fd944bbc26a458635660529509)), closes [#1247](https://github.com/MustardSeedNetworks/trellis/issues/1247)


### Tests

* **e2e:** click every control on every page, idle and during a walk ([#1252](https://github.com/MustardSeedNetworks/trellis/issues/1252)) ([8bd10c8](https://github.com/MustardSeedNetworks/trellis/commit/8bd10c80ad9b3b2b628922639814310539157265))


### Miscellaneous

* **deps:** update node.js to v26.15.0 ([#1246](https://github.com/MustardSeedNetworks/trellis/issues/1246)) ([7a6a0e2](https://github.com/MustardSeedNetworks/trellis/commit/7a6a0e22c96db9b72d120cf4969cd1c95412cadd))

## [0.19.21](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.20...v0.19.21) (2026-12-13)


### Bug Fixes

* **deps:** update dependency @fontsource-variable/manrope to v5.3.1 ([#1242](https://github.com/MustardSeedNetworks/trellis/issues/1242)) ([d4e0499](https://github.com/MustardSeedNetworks/trellis/commit/d4e0499cf382d70631a4affb96386e1a9c238e56))
* **deps:** update dependency @tanstack/react-query to v5.108.5 ([#1240](https://github.com/MustardSeedNetworks/trellis/issues/1240)) ([7add9d9](https://github.com/MustardSeedNetworks/trellis/commit/7add9d9ca07147fe8c69438c5312ea77f7d179c8))
* **deps:** update dependency @tanstack/react-query to v5.108.6 ([#1243](https://github.com/MustardSeedNetworks/trellis/issues/1243)) ([59f42f4](https://github.com/MustardSeedNetworks/trellis/commit/59f42f4515bf4d6888f97c6a37902b833c07e7b1))
* **deps:** update dependency lucide-react to v1.88.0 ([#1238](https://github.com/MustardSeedNetworks/trellis/issues/1238)) ([a6c7188](https://github.com/MustardSeedNetworks/trellis/commit/a6c7188b30765c2e8d64a71df49586a1387c9ca3))
* **deps:** update fontsource monorepo ([#1244](https://github.com/MustardSeedNetworks/trellis/issues/1244)) ([d525026](https://github.com/MustardSeedNetworks/trellis/commit/d525026ab331eedf69142b2a815e1f98c5c66d0e))


### Miscellaneous

* **deps:** update goreleaser/goreleaser-cross docker tag to v1.27.3-6-v2.20.5 ([#1241](https://github.com/MustardSeedNetworks/trellis/issues/1241)) ([e6231db](https://github.com/MustardSeedNetworks/trellis/commit/e6231db212a35b557c0f294591223713b3342801))

## [0.19.20](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.19...v0.19.20) (2026-12-11)


### Bug Fixes

* **release:** let productbuild use the Developer ID Installer key ([#1235](https://github.com/MustardSeedNetworks/trellis/issues/1235)) ([577575b](https://github.com/MustardSeedNetworks/trellis/commit/577575b501b0a5bc5d6f9abe4906c9e52b863873))

## [0.19.19](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.18...v0.19.19) (2026-12-11)


### Miscellaneous

* **deps:** update goreleaser/goreleaser-cross docker tag to v1.27.3-5-v2.20.4 ([#1233](https://github.com/MustardSeedNetworks/trellis/issues/1233)) ([a53c184](https://github.com/MustardSeedNetworks/trellis/commit/a53c1844a92375d6d062b9a34bbf0b5edb7bfef9))

## [0.19.18](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.17...v0.19.18) (2026-12-11)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.87.0 ([#1231](https://github.com/MustardSeedNetworks/trellis/issues/1231)) ([976062f](https://github.com/MustardSeedNetworks/trellis/commit/976062fd38f591e6a80ddbdd7176e9623217fbb5))


### Miscellaneous

* **deps:** update dependency @biomejs/biome to v2.6.10 ([#1229](https://github.com/MustardSeedNetworks/trellis/issues/1229)) ([d8ed3c9](https://github.com/MustardSeedNetworks/trellis/commit/d8ed3c9e36f3e95373bebb9290805126af558abb))
* **deps:** update module github.com/bufbuild/buf/cmd/buf to v1.76.0 ([#1230](https://github.com/MustardSeedNetworks/trellis/issues/1230)) ([c98c4e5](https://github.com/MustardSeedNetworks/trellis/commit/c98c4e5b1722e3eb89a279c0be642b46b707f7dc))

## [0.19.17](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.16...v0.19.17) (2026-12-10)


### Bug Fixes

* **deps:** update module golang.org/x/sys to v0.51.0 ([#1227](https://github.com/MustardSeedNetworks/trellis/issues/1227)) ([965391a](https://github.com/MustardSeedNetworks/trellis/commit/965391aad6925e510964390c69b3866c7ee530a6))


### Miscellaneous

* **deps:** update dependency @babel/core to v7.29.17 ([#1226](https://github.com/MustardSeedNetworks/trellis/issues/1226)) ([f8ad1ad](https://github.com/MustardSeedNetworks/trellis/commit/f8ad1ad46a55a65b0a5e9a0859eb46670fd43d7a))

## [0.19.16](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.15...v0.19.16) (2026-12-09)


### Miscellaneous

* **deps:** update frontend toolchain ([#1203](https://github.com/MustardSeedNetworks/trellis/issues/1203)) ([6a08e98](https://github.com/MustardSeedNetworks/trellis/commit/6a08e984f4cc0cc4ee40da5b671a0beec347f4b0))

## [0.19.15](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.14...v0.19.15) (2026-12-09)


### Bug Fixes

* **deps:** bump foundation to v0.42.2 (truststore untrusted-cert removal) ([#1223](https://github.com/MustardSeedNetworks/trellis/issues/1223)) ([e55fdc6](https://github.com/MustardSeedNetworks/trellis/commit/e55fdc67d1523b6e3084771c67a6919c02f6272b))

## [0.19.14](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.13...v0.19.14) (2026-12-09)


### Miscellaneous

* **deps:** update dependency @vitejs/plugin-react to v6.3.1 ([#1220](https://github.com/MustardSeedNetworks/trellis/issues/1220)) ([00cd62d](https://github.com/MustardSeedNetworks/trellis/commit/00cd62df9719da1e1776367ac1c36ed7b508ca15))

## [0.19.13](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.12...v0.19.13) (2026-12-09)


### Bug Fixes

* **ci:** fail the release unless it builds with the go.mod Go version ([#1216](https://github.com/MustardSeedNetworks/trellis/issues/1216)) ([#1217](https://github.com/MustardSeedNetworks/trellis/issues/1217)) ([bf48ee4](https://github.com/MustardSeedNetworks/trellis/commit/bf48ee4ecc66b9f776f3a7c3bb3631552c66b784))
* **deps:** update dependency lucide-react to v1.86.0 ([#1218](https://github.com/MustardSeedNetworks/trellis/issues/1218)) ([d2ee886](https://github.com/MustardSeedNetworks/trellis/commit/d2ee886d3edc12733505bd0b7af6ec5d0f054f49))

## [0.19.12](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.11...v0.19.12) (2026-12-09)


### Bug Fixes

* **deps:** move to Go 1.27.5 for stdlib CVE-2026-97047 / CVE-2026-97044 ([#1213](https://github.com/MustardSeedNetworks/trellis/issues/1213)) ([#1214](https://github.com/MustardSeedNetworks/trellis/issues/1214)) ([8823be2](https://github.com/MustardSeedNetworks/trellis/commit/8823be2fa1afc9fe9b50501ea4113d217823284b))

## [0.19.11](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.10...v0.19.11) (2026-12-09)


### Code Refactoring

* **trellisd:** log through foundation pkg/logsetup ([#1208](https://github.com/MustardSeedNetworks/trellis/issues/1208)) ([7a8bd9f](https://github.com/MustardSeedNetworks/trellis/commit/7a8bd9ff76727775f8b25e6d0253cd4eea8d3f22)), closes [#1201](https://github.com/MustardSeedNetworks/trellis/issues/1201)


### Miscellaneous

* **deps:** update actions/setup-node action to v7.2.0 ([#1210](https://github.com/MustardSeedNetworks/trellis/issues/1210)) ([bb91597](https://github.com/MustardSeedNetworks/trellis/commit/bb915972cf01cffeb44f0cfc3242f2d428e1d490))
* **deps:** update dependency @testing-library/user-event to v14.6.14 ([#1211](https://github.com/MustardSeedNetworks/trellis/issues/1211)) ([ab9f28e](https://github.com/MustardSeedNetworks/trellis/commit/ab9f28e1306ee8229585fc9c41a49239682a6c73))

## [0.19.10](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.9...v0.19.10) (2026-12-09)


### Bug Fixes

* **ui:** cancel the /__version body after each connection check ([#1199](https://github.com/MustardSeedNetworks/trellis/issues/1199)) ([ce7191e](https://github.com/MustardSeedNetworks/trellis/commit/ce7191e1bb2f6c9717fdefb92e0100c3d8e37995))


### Code Refactoring

* **auth:** login rate limit from foundation pkg/ratelimit ([#1209](https://github.com/MustardSeedNetworks/trellis/issues/1209)) ([2c04747](https://github.com/MustardSeedNetworks/trellis/commit/2c04747f1fd2748b045c31103c34b4c5568ed72d))


### Miscellaneous

* **deps:** adopt foundation v0.38.0 and apierr.WriteJSON ([#1202](https://github.com/MustardSeedNetworks/trellis/issues/1202)) ([b48c24a](https://github.com/MustardSeedNetworks/trellis/commit/b48c24a09c4bd7aee9a1a5685155973edaa7b9e6)), closes [#1200](https://github.com/MustardSeedNetworks/trellis/issues/1200)

## [0.19.9](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.8...v0.19.9) (2026-12-08)


### Bug Fixes

* **ui:** word refused sign-ins in the operator's language ([#1186](https://github.com/MustardSeedNetworks/trellis/issues/1186)) ([5dbca65](https://github.com/MustardSeedNetworks/trellis/commit/5dbca65433f8fef488d20f281069f502e66f4c9a))

## [0.19.8](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.7...v0.19.8) (2026-12-08)


### Miscellaneous

* **deps:** go mod tidy after the foundation bump ([#1195](https://github.com/MustardSeedNetworks/trellis/issues/1195)) ([0d42d77](https://github.com/MustardSeedNetworks/trellis/commit/0d42d7765ec24533b774527ef32b9d60085381d0)), closes [#1194](https://github.com/MustardSeedNetworks/trellis/issues/1194)

## [0.19.7](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.6...v0.19.7) (2026-12-08)


### Code Refactoring

* **api:** serve /__version through foundation buildinfo and fingerprint via httpserver ([#1192](https://github.com/MustardSeedNetworks/trellis/issues/1192)) ([f574a59](https://github.com/MustardSeedNetworks/trellis/commit/f574a5908333ccca470c12de883e5067f1befbde)), closes [#1191](https://github.com/MustardSeedNetworks/trellis/issues/1191)

## [0.19.6](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.5...v0.19.6) (2026-12-08)


### Continuous Integration

* **checks:** run the shared repo checks from the .github action ([#895](https://github.com/MustardSeedNetworks/trellis/issues/895)) ([14be023](https://github.com/MustardSeedNetworks/trellis/commit/14be023647bd833562d176816d70d4ed8d786ce6)), closes [#894](https://github.com/MustardSeedNetworks/trellis/issues/894)

## [0.19.5](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.4...v0.19.5) (2026-12-08)


### Continuous Integration

* move the .github pin to dc3b40c and re-copy the shared UI set ([#1188](https://github.com/MustardSeedNetworks/trellis/issues/1188)) ([620bfff](https://github.com/MustardSeedNetworks/trellis/commit/620bfffa884a5e4aaff8cf00a23b3c5a72f92a10))

## [0.19.4](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.3...v0.19.4) (2026-12-08)


### Documentation

* add make pr-check for the pr-body pre-check ([#1070](https://github.com/MustardSeedNetworks/trellis/issues/1070)) ([d96caea](https://github.com/MustardSeedNetworks/trellis/commit/d96caea81eb4ac697488f511ee9f5e334a894413))

## [0.19.3](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.2...v0.19.3) (2026-12-08)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.85.0 ([#1182](https://github.com/MustardSeedNetworks/trellis/issues/1182)) ([63e0cfa](https://github.com/MustardSeedNetworks/trellis/commit/63e0cfa02c3d6d38420634b5de5da8872c62c83e))


### Miscellaneous

* **deps:** update storybook monorepo to v10.6.10 ([#1181](https://github.com/MustardSeedNetworks/trellis/issues/1181)) ([cac876b](https://github.com/MustardSeedNetworks/trellis/commit/cac876bd535bcced9d881297c5925288fe3d6559))

## [0.19.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.1...v0.19.2) (2026-12-08)


### Bug Fixes

* **deps:** update module modernc.org/sqlite to v1.64.0 ([#1178](https://github.com/MustardSeedNetworks/trellis/issues/1178)) ([60490de](https://github.com/MustardSeedNetworks/trellis/commit/60490def9256e0b2487fe713120b602a42b6f053))


### Miscellaneous

* **deps:** lock file maintenance ([#1179](https://github.com/MustardSeedNetworks/trellis/issues/1179)) ([54cf6b0](https://github.com/MustardSeedNetworks/trellis/commit/54cf6b04fd1a32e3b6b1765b43abbb7cf0b641e8))

## [0.19.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.19.0...v0.19.1) (2026-12-07)


### Miscellaneous

* **deps:** update dependency @bufbuild/protoc-gen-es to v2.17.0 ([#1033](https://github.com/MustardSeedNetworks/trellis/issues/1033)) ([db5c803](https://github.com/MustardSeedNetworks/trellis/commit/db5c803632ea2930b5f9b0250b2ac2eeae682258))

## [0.19.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.18.7...v0.19.0) (2026-12-07)


### Features

* **cli:** add trellisd install-ca and offer it in every installer ([#1146](https://github.com/MustardSeedNetworks/trellis/issues/1146)) ([9d01881](https://github.com/MustardSeedNetworks/trellis/commit/9d01881dbf50904de5c7355513744d64fdd8e841)), closes [#1145](https://github.com/MustardSeedNetworks/trellis/issues/1145)


### Bug Fixes

* **ci:** run the merge-queue ejection guard on merge_group ([#1176](https://github.com/MustardSeedNetworks/trellis/issues/1176)) ([2fac14e](https://github.com/MustardSeedNetworks/trellis/commit/2fac14ed12541ef9b60e1917d7af929a3ca235d6)), closes [#1174](https://github.com/MustardSeedNetworks/trellis/issues/1174)


### Miscellaneous

* **deps:** lock file maintenance ([#1161](https://github.com/MustardSeedNetworks/trellis/issues/1161)) ([8392a6b](https://github.com/MustardSeedNetworks/trellis/commit/8392a6b9a23d946f94bbdf06897fb15a9e9061df))
* **deps:** update frontend toolchain ([#1029](https://github.com/MustardSeedNetworks/trellis/issues/1029)) ([724e1c0](https://github.com/MustardSeedNetworks/trellis/commit/724e1c0f9f458b6445ce9616662d11c19a783b87))
* **deps:** update node.js to v26.14.0 ([#1172](https://github.com/MustardSeedNetworks/trellis/issues/1172)) ([fd727aa](https://github.com/MustardSeedNetworks/trellis/commit/fd727aa6f4a080d19836f8dfaefe427bcdcb59d0))

## [0.18.7](https://github.com/MustardSeedNetworks/trellis/compare/v0.18.6...v0.18.7) (2026-12-06)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.84.0 ([#1170](https://github.com/MustardSeedNetworks/trellis/issues/1170)) ([48ad53d](https://github.com/MustardSeedNetworks/trellis/commit/48ad53d3f0a27059b00df0185b140e986b6a2fc5))

## [0.18.6](https://github.com/MustardSeedNetworks/trellis/compare/v0.18.5...v0.18.6) (2026-12-05)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.83.0 ([#1168](https://github.com/MustardSeedNetworks/trellis/issues/1168)) ([4373c23](https://github.com/MustardSeedNetworks/trellis/commit/4373c235afa41a31a04733ea09687fb076fa15c0))

## [0.18.5](https://github.com/MustardSeedNetworks/trellis/compare/v0.18.4...v0.18.5) (2026-12-05)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.82.0 ([#1166](https://github.com/MustardSeedNetworks/trellis/issues/1166)) ([7e4ccbe](https://github.com/MustardSeedNetworks/trellis/commit/7e4ccbeb6787cfc5ca2a1af6089284268d466fe7))


### Miscellaneous

* **deps:** update dependency @babel/core to v7.29.16 ([#1165](https://github.com/MustardSeedNetworks/trellis/issues/1165)) ([cf00b2c](https://github.com/MustardSeedNetworks/trellis/commit/cf00b2cd335d953d7218ed28d0c61dd50103afd9))

## [0.18.4](https://github.com/MustardSeedNetworks/trellis/compare/v0.18.3...v0.18.4) (2026-12-04)


### Miscellaneous

* **deps:** update dependency @rolldown/plugin-babel to v0.3.2 ([#1162](https://github.com/MustardSeedNetworks/trellis/issues/1162)) ([65b5b5d](https://github.com/MustardSeedNetworks/trellis/commit/65b5b5ddbf8de2e34200726392cf67dfef2add08))
* **deps:** update dependency postcss to v8.5.34 ([#1163](https://github.com/MustardSeedNetworks/trellis/issues/1163)) ([c01e01a](https://github.com/MustardSeedNetworks/trellis/commit/c01e01ad65bd9438cd80dba63d97b26290646d7d))

## [0.18.3](https://github.com/MustardSeedNetworks/trellis/compare/v0.18.2...v0.18.3) (2026-12-03)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.81.0 ([#1158](https://github.com/MustardSeedNetworks/trellis/issues/1158)) ([26dcc47](https://github.com/MustardSeedNetworks/trellis/commit/26dcc47df799803d9af3294a264d6823cf3b7383))


### Miscellaneous

* **deps:** lock file maintenance ([#1159](https://github.com/MustardSeedNetworks/trellis/issues/1159)) ([a8ed4c4](https://github.com/MustardSeedNetworks/trellis/commit/a8ed4c48f87cb77d48e1a8557e1f6e0488a3c8f8))

## [0.18.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.18.1...v0.18.2) (2026-12-03)


### Miscellaneous

* **deps:** lock file maintenance ([#1156](https://github.com/MustardSeedNetworks/trellis/issues/1156)) ([e1dc9a1](https://github.com/MustardSeedNetworks/trellis/commit/e1dc9a14f9a7ba08e5e8a178f097d7a12acaddc7))

## [0.18.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.18.0...v0.18.1) (2026-12-02)


### Bug Fixes

* **deps:** update module github.com/pressly/goose/v3 to v3.30.2 ([#1154](https://github.com/MustardSeedNetworks/trellis/issues/1154)) ([65aed1a](https://github.com/MustardSeedNetworks/trellis/commit/65aed1a388acf56f920cc500d70e3279b56ffa89))


### Miscellaneous

* **deps:** lock file maintenance ([#1148](https://github.com/MustardSeedNetworks/trellis/issues/1148)) ([c1fe9ef](https://github.com/MustardSeedNetworks/trellis/commit/c1fe9ef6e350693b0573f32c145db1d30d5d099f))
* **deps:** update storybook monorepo to v10.6.9 ([#1153](https://github.com/MustardSeedNetworks/trellis/issues/1153)) ([82e53b3](https://github.com/MustardSeedNetworks/trellis/commit/82e53b392b87f55c2e17a1c483c62eb5b723fc62))

## [0.18.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.17.0...v0.18.0) (2026-12-02)


### Features

* **api:** shape every RPC failure with foundation apierr ([#1142](https://github.com/MustardSeedNetworks/trellis/issues/1142)) ([25666a0](https://github.com/MustardSeedNetworks/trellis/commit/25666a0a8ddbe213efd094f7fb37166a5818000e)), closes [#1140](https://github.com/MustardSeedNetworks/trellis/issues/1140)
* **ui:** show every failed action inline with ActionError and toApiError ([#1144](https://github.com/MustardSeedNetworks/trellis/issues/1144)) ([a825e08](https://github.com/MustardSeedNetworks/trellis/commit/a825e08f7fa18c8d544e9127f2d65432a4e53646)), closes [#1141](https://github.com/MustardSeedNetworks/trellis/issues/1141)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.108.4 ([#1147](https://github.com/MustardSeedNetworks/trellis/issues/1147)) ([9e03470](https://github.com/MustardSeedNetworks/trellis/commit/9e03470fa48f489eef67cd59056a9f27e4dc2aec))
* **deps:** update dependency lucide-react to v1.79.0 ([#1149](https://github.com/MustardSeedNetworks/trellis/issues/1149)) ([a06c0d9](https://github.com/MustardSeedNetworks/trellis/commit/a06c0d947e59d846ae61596ac8ee8714c86b0090))
* **deps:** update dependency lucide-react to v1.80.0 ([#1152](https://github.com/MustardSeedNetworks/trellis/issues/1152)) ([4ea3096](https://github.com/MustardSeedNetworks/trellis/commit/4ea30962a4d954795a03eee4cb042fbb3166b6f1))
* **deps:** update dependency react-router to v8.5.3 ([#1151](https://github.com/MustardSeedNetworks/trellis/issues/1151)) ([b39da76](https://github.com/MustardSeedNetworks/trellis/commit/b39da76af15441505e675d5097c765f840cbb40c))


### Miscellaneous

* **deps:** update github actions ([#1150](https://github.com/MustardSeedNetworks/trellis/issues/1150)) ([21a0045](https://github.com/MustardSeedNetworks/trellis/commit/21a004525e4a73df14bef06999ebd42d69079cde))
* **deps:** update storybook monorepo to v10.6.8 ([#1119](https://github.com/MustardSeedNetworks/trellis/issues/1119)) ([10a1621](https://github.com/MustardSeedNetworks/trellis/commit/10a1621becfcf8d17651cd8e9afd78777807506f))

## [0.17.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.16.0...v0.17.0) (2026-11-30)


### Features

* **ui:** fold Import into Surveys, rename Live to Live scan, drop one-item rail headers ([#1137](https://github.com/MustardSeedNetworks/trellis/issues/1137)) ([02afad1](https://github.com/MustardSeedNetworks/trellis/commit/02afad1cdd827554b1165497bdc1b7654f5ae8e5))


### Bug Fixes

* **deps:** update dependency lucide-react to v1.78.0 ([#1139](https://github.com/MustardSeedNetworks/trellis/issues/1139)) ([a4c8954](https://github.com/MustardSeedNetworks/trellis/commit/a4c8954485e3b342687f773d0b82467a0ab664eb))

## [0.16.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.15.5...v0.16.0) (2026-11-30)


### Features

* **auth:** adopt the shared design B login (credstore, setup code, sessions) ([#1130](https://github.com/MustardSeedNetworks/trellis/issues/1130)) ([ef7e91e](https://github.com/MustardSeedNetworks/trellis/commit/ef7e91e430fca88bdbe04bd0c3e80a1073094787))

## [0.15.5](https://github.com/MustardSeedNetworks/trellis/compare/v0.15.4...v0.15.5) (2026-11-30)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.108.3 ([#1132](https://github.com/MustardSeedNetworks/trellis/issues/1132)) ([6ed81d8](https://github.com/MustardSeedNetworks/trellis/commit/6ed81d80b7579577dafbf432576ae3d88ba057d7))


### Miscellaneous

* **deps:** lock file maintenance ([#1134](https://github.com/MustardSeedNetworks/trellis/issues/1134)) ([58f4d6d](https://github.com/MustardSeedNetworks/trellis/commit/58f4d6d015717218a3ad100d42ce08e225dbcfbe))

## [0.15.4](https://github.com/MustardSeedNetworks/trellis/compare/v0.15.3...v0.15.4) (2026-11-29)


### Bug Fixes

* **deps:** update module modernc.org/sqlite to v1.63.0 ([#1131](https://github.com/MustardSeedNetworks/trellis/issues/1131)) ([8c3214a](https://github.com/MustardSeedNetworks/trellis/commit/8c3214a3ca0a7437cf6fc80aa0a7eb2ba6490227))


### Miscellaneous

* **deps:** lock file maintenance ([#1127](https://github.com/MustardSeedNetworks/trellis/issues/1127)) ([465206b](https://github.com/MustardSeedNetworks/trellis/commit/465206bcf27dfed6efc756e163813de622c92fa7))

## [0.15.3](https://github.com/MustardSeedNetworks/trellis/compare/v0.15.2...v0.15.3) (2026-11-28)


### Miscellaneous

* **deps:** lock file maintenance ([#1125](https://github.com/MustardSeedNetworks/trellis/issues/1125)) ([54e8810](https://github.com/MustardSeedNetworks/trellis/commit/54e8810e88342a9035be547b632eff6d3b50c7eb))
* **ui:** declare @testing-library/user-event devDependency ([#1124](https://github.com/MustardSeedNetworks/trellis/issues/1124)) ([e0c3954](https://github.com/MustardSeedNetworks/trellis/commit/e0c3954e884ddcae33cb7e528fc376e405020402))

## [0.15.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.15.1...v0.15.2) (2026-11-28)


### Miscellaneous

* **deps:** lock file maintenance ([#1121](https://github.com/MustardSeedNetworks/trellis/issues/1121)) ([8218672](https://github.com/MustardSeedNetworks/trellis/commit/82186727923195627afa59405a15b265cba41c11))

## [0.15.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.15.0...v0.15.1) (2026-11-28)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.108.2 ([#1120](https://github.com/MustardSeedNetworks/trellis/issues/1120)) ([45563cc](https://github.com/MustardSeedNetworks/trellis/commit/45563ccda551d3f421b5d12ce7194d039889bfdd))
* **ui:** re-copy the shared set for the tooltip escape fix ([#1116](https://github.com/MustardSeedNetworks/trellis/issues/1116)) ([f9b3c04](https://github.com/MustardSeedNetworks/trellis/commit/f9b3c04bbec97f89cd2d8c8f4416375e652d7df4))


### Miscellaneous

* **deps:** update github actions ([#1118](https://github.com/MustardSeedNetworks/trellis/issues/1118)) ([e7a9c40](https://github.com/MustardSeedNetworks/trellis/commit/e7a9c40b8a5c317f1c38cee52a890808dc074705))

## [0.15.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.14.3...v0.15.0) (2026-11-27)


### Features

* **ui:** show the daemon's configuration in a Settings Daemon tab ([#1110](https://github.com/MustardSeedNetworks/trellis/issues/1110)) ([8674ffc](https://github.com/MustardSeedNetworks/trellis/commit/8674ffcc4948dbddf9249d4fa4d8ce1d61b77812)), closes [#1108](https://github.com/MustardSeedNetworks/trellis/issues/1108)
* **ui:** use the shared typed rail status and bump the shared pins ([#1113](https://github.com/MustardSeedNetworks/trellis/issues/1113)) ([22cb6a2](https://github.com/MustardSeedNetworks/trellis/commit/22cb6a2df1b4439503bb6cb669ce20cf275285bc)), closes [#1112](https://github.com/MustardSeedNetworks/trellis/issues/1112)


### Miscellaneous

* **ui:** remove the unused tailwind-merge dependency and IconSize type ([#1111](https://github.com/MustardSeedNetworks/trellis/issues/1111)) ([d4bb53b](https://github.com/MustardSeedNetworks/trellis/commit/d4bb53b03092163ad060d7497588fc259463b868)), closes [#1109](https://github.com/MustardSeedNetworks/trellis/issues/1109)

## [0.14.3](https://github.com/MustardSeedNetworks/trellis/compare/v0.14.2...v0.14.3) (2026-11-27)


### Miscellaneous

* **deps:** update dependency markdownlint-cli2 to v0.24.2 ([#1106](https://github.com/MustardSeedNetworks/trellis/issues/1106)) ([9f700c6](https://github.com/MustardSeedNetworks/trellis/commit/9f700c619161d8440fd00b06ea8bb81b4cb8b5a2))

## [0.14.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.14.1...v0.14.2) (2026-11-27)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.108.1 ([#1098](https://github.com/MustardSeedNetworks/trellis/issues/1098)) ([71db5c9](https://github.com/MustardSeedNetworks/trellis/commit/71db5c97637fd274d9aecde89770c5339e6d7bd4))
* **deps:** update dependency lucide-react to v1.77.0 ([#1103](https://github.com/MustardSeedNetworks/trellis/issues/1103)) ([3c6f3ee](https://github.com/MustardSeedNetworks/trellis/commit/3c6f3ee9c7d542675d715388f963e07641b43feb))
* **deps:** update dependency tailwind-merge to v3.7.1 ([#1099](https://github.com/MustardSeedNetworks/trellis/issues/1099)) ([d112d68](https://github.com/MustardSeedNetworks/trellis/commit/d112d68e7ea26a2446151f03c9cc49647e5ce46c))


### Miscellaneous

* **deps:** lock file maintenance ([#1100](https://github.com/MustardSeedNetworks/trellis/issues/1100)) ([c9cf69b](https://github.com/MustardSeedNetworks/trellis/commit/c9cf69b06ef97aaa0b9fbbb5938a9046cb565599))
* **deps:** lock file maintenance ([#1104](https://github.com/MustardSeedNetworks/trellis/issues/1104)) ([7dff94a](https://github.com/MustardSeedNetworks/trellis/commit/7dff94aa0aa4732c2f8ceb427d135b8829e804df))
* **deps:** update goreleaser/goreleaser-cross docker tag to v1.27.3-4-v2.20.3 ([#1102](https://github.com/MustardSeedNetworks/trellis/issues/1102)) ([46c1fbb](https://github.com/MustardSeedNetworks/trellis/commit/46c1fbb2a8cca49a0ebb08c6650b0ffc4791e2b5))
* **deps:** update pre-commit hook davidanson/markdownlint-cli2 to v0.24.2 ([#1105](https://github.com/MustardSeedNetworks/trellis/issues/1105)) ([afe67b6](https://github.com/MustardSeedNetworks/trellis/commit/afe67b605bbf22637fcff14e6a783e42e0505fa7))

## [0.14.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.14.0...v0.14.1) (2026-11-26)


### Bug Fixes

* **ui:** re-copy shared set and type the resize observer stub ([#1096](https://github.com/MustardSeedNetworks/trellis/issues/1096)) ([f977c89](https://github.com/MustardSeedNetworks/trellis/commit/f977c89ede3a4c844deeab45dd5abdd923453083))

## [0.14.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.13.8...v0.14.0) (2026-11-26)


### Features

* **ui:** adopt the shared page components (UI-TRL-19) ([#1083](https://github.com/MustardSeedNetworks/trellis/issues/1083)) ([d4ebab3](https://github.com/MustardSeedNetworks/trellis/commit/d4ebab30d4b3a656d05e4be92532d7ce0ea143a1))


### Bug Fixes

* **deps:** update dependency lucide-react to v1.76.0 ([#1093](https://github.com/MustardSeedNetworks/trellis/issues/1093)) ([c2cabe3](https://github.com/MustardSeedNetworks/trellis/commit/c2cabe3579366e8019f71b85d99e5efd512bb023))

## [0.13.8](https://github.com/MustardSeedNetworks/trellis/compare/v0.13.7...v0.13.8) (2026-11-26)


### Miscellaneous

* **deps:** lock file maintenance ([#1091](https://github.com/MustardSeedNetworks/trellis/issues/1091)) ([bb9b5ce](https://github.com/MustardSeedNetworks/trellis/commit/bb9b5ce3f4667d8a92f3f9bd50629d39656f249f))
* **deps:** update ossf/scorecard-action action to v2.6.0 ([#1089](https://github.com/MustardSeedNetworks/trellis/issues/1089)) ([04d7688](https://github.com/MustardSeedNetworks/trellis/commit/04d76880ba29f28c8323c5503608230449bd5cb8))

## [0.13.7](https://github.com/MustardSeedNetworks/trellis/compare/v0.13.6...v0.13.7) (2026-11-26)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.75.0 ([#1086](https://github.com/MustardSeedNetworks/trellis/issues/1086)) ([25de1ff](https://github.com/MustardSeedNetworks/trellis/commit/25de1ff30a4c814bbeb45a71838acf0f9e295c9c))
* **deps:** update dependency react-router to v8.5.2 ([#1084](https://github.com/MustardSeedNetworks/trellis/issues/1084)) ([6d583a8](https://github.com/MustardSeedNetworks/trellis/commit/6d583a8d29d30555680fe700c9432451d6c6d3bc))


### Miscellaneous

* **deps:** lock file maintenance ([#1087](https://github.com/MustardSeedNetworks/trellis/issues/1087)) ([5de088f](https://github.com/MustardSeedNetworks/trellis/commit/5de088f3d7e5898a22df5f50d9c98564f8dca372))
* **deps:** update actions/create-github-app-token action to v3.4.0 ([#1085](https://github.com/MustardSeedNetworks/trellis/issues/1085)) ([fbce658](https://github.com/MustardSeedNetworks/trellis/commit/fbce6588cf494a9bb94c3ca0fccfa6d99b019716))

## [0.13.6](https://github.com/MustardSeedNetworks/trellis/compare/v0.13.5...v0.13.6) (2026-11-25)


### Miscellaneous

* **deps:** lock file maintenance ([#1020](https://github.com/MustardSeedNetworks/trellis/issues/1020)) ([9a1b68a](https://github.com/MustardSeedNetworks/trellis/commit/9a1b68a75510cb91f443977d32605d82792bf227))
* **deps:** update dependency @babel/core to v7.29.13 ([#1028](https://github.com/MustardSeedNetworks/trellis/issues/1028)) ([2802522](https://github.com/MustardSeedNetworks/trellis/commit/280252287904fa2794297d22565f73ff60ad81d6))
* **deps:** update dependency @vitejs/plugin-react to v6.3.0 ([#1054](https://github.com/MustardSeedNetworks/trellis/issues/1054)) ([1b5c22a](https://github.com/MustardSeedNetworks/trellis/commit/1b5c22a945c90dd813ec8226aed4c1e8c9f6d29f))

## [0.13.5](https://github.com/MustardSeedNetworks/trellis/compare/v0.13.4...v0.13.5) (2026-11-25)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.74.0 ([#1079](https://github.com/MustardSeedNetworks/trellis/issues/1079)) ([f8da561](https://github.com/MustardSeedNetworks/trellis/commit/f8da561c9509769b0e262456a85e6f9e7d84ce54))

## [0.13.4](https://github.com/MustardSeedNetworks/trellis/compare/v0.13.3...v0.13.4) (2026-11-25)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.108.0 ([#1077](https://github.com/MustardSeedNetworks/trellis/issues/1077)) ([d633449](https://github.com/MustardSeedNetworks/trellis/commit/d63344957990389aab2488abc44ae69438c051c5))

## [0.13.3](https://github.com/MustardSeedNetworks/trellis/compare/v0.13.2...v0.13.3) (2026-11-25)


### Bug Fixes

* **deps:** update dependency i18next-browser-languagedetector to v8.3.1 ([#1076](https://github.com/MustardSeedNetworks/trellis/issues/1076)) ([76af985](https://github.com/MustardSeedNetworks/trellis/commit/76af985c0618e7008d7a740bc8a20d4893a560b2))


### Miscellaneous

* **deps:** update npm to v12.2.3 ([#1074](https://github.com/MustardSeedNetworks/trellis/issues/1074)) ([dff3f8c](https://github.com/MustardSeedNetworks/trellis/commit/dff3f8cd68b4d6800cf7e845047b05366c943631))

## [0.13.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.13.1...v0.13.2) (2026-11-24)


### Miscellaneous

* **deps:** update dependency axe-core to v4.14.1 ([#1073](https://github.com/MustardSeedNetworks/trellis/issues/1073)) ([5179d94](https://github.com/MustardSeedNetworks/trellis/commit/5179d94b9dcb2a3163a0bb29e6193788b1e41553))
* **deps:** update github actions ([#1030](https://github.com/MustardSeedNetworks/trellis/issues/1030)) ([83d443c](https://github.com/MustardSeedNetworks/trellis/commit/83d443cba05981e6f5f9abd177775906f402dc6a))

## [0.13.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.13.0...v0.13.1) (2026-11-23)


### Continuous Integration

* run race and browser e2e in the merge queue only ([#1069](https://github.com/MustardSeedNetworks/trellis/issues/1069)) ([249b1f6](https://github.com/MustardSeedNetworks/trellis/commit/249b1f655ad4c1d670fef34bfddeb4948c3ad960)), closes [#1068](https://github.com/MustardSeedNetworks/trellis/issues/1068)

## [0.13.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.50...v0.13.0) (2026-11-22)


### Features

* add windows installer and service ([#1064](https://github.com/MustardSeedNetworks/trellis/issues/1064)) ([0e3ee13](https://github.com/MustardSeedNetworks/trellis/commit/0e3ee13db70e31b78edd047d91845a6b3f040c57))
* **release:** ship a macos pkg from ci ([#1062](https://github.com/MustardSeedNetworks/trellis/issues/1062)) ([cfc207e](https://github.com/MustardSeedNetworks/trellis/commit/cfc207e5cea16cb3de2dc2bd598f584fd49ee4e5))


### Bug Fixes

* **windows:** adopt foundation securedir for the service data dir ([#1067](https://github.com/MustardSeedNetworks/trellis/issues/1067)) ([7fefaa8](https://github.com/MustardSeedNetworks/trellis/commit/7fefaa8d3ed1a33d366574aa76cfe6ee0b8eb3bb))

## [0.12.50](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.49...v0.12.50) (2026-11-21)


### Bug Fixes

* add ci safety gates, log rotation and repo hygiene ([#1041](https://github.com/MustardSeedNetworks/trellis/issues/1041)) ([62ede47](https://github.com/MustardSeedNetworks/trellis/commit/62ede47f8cb7decd99807ae77e1e7446185ef000)), closes [#1040](https://github.com/MustardSeedNetworks/trellis/issues/1040)
* **ui:** bring trellis web UI to fleet parity ([#1043](https://github.com/MustardSeedNetworks/trellis/issues/1043)) ([35a24ff](https://github.com/MustardSeedNetworks/trellis/commit/35a24ff3acdec38aa353d3ada140a0b08184edfb))

## [0.12.49](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.48...v0.12.49) (2026-11-21)


### Bug Fixes

* **deps:** update dependency @bufbuild/protobuf to v2.17.0 ([#1055](https://github.com/MustardSeedNetworks/trellis/issues/1055)) ([1e01d21](https://github.com/MustardSeedNetworks/trellis/commit/1e01d21747064de9d16ea1a4729c26ac86c615d6))


### Miscellaneous

* **deps:** update module golang.org/x/crypto to v0.59.0 [security] ([#1036](https://github.com/MustardSeedNetworks/trellis/issues/1036)) ([b157eb0](https://github.com/MustardSeedNetworks/trellis/commit/b157eb01a100c699d365fa6bf2f4b7691d2fc28a))

## [0.12.48](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.47...v0.12.48) (2026-11-21)


### Bug Fixes

* **deps:** update dependency i18next to v26.7.2 ([#1050](https://github.com/MustardSeedNetworks/trellis/issues/1050)) ([d250a8d](https://github.com/MustardSeedNetworks/trellis/commit/d250a8def67366839bed6e0fd37df5dcc0fbf50b))
* **deps:** update dependency react-i18next to v17.1.13 ([#1051](https://github.com/MustardSeedNetworks/trellis/issues/1051)) ([a5eb043](https://github.com/MustardSeedNetworks/trellis/commit/a5eb04361483c002004db30a5927171ba94a7d51))


### Miscellaneous

* **deps:** update dependency @rolldown/plugin-babel to v0.3.1 ([#988](https://github.com/MustardSeedNetworks/trellis/issues/988)) ([3b7d1ff](https://github.com/MustardSeedNetworks/trellis/commit/3b7d1ff646b7631b3c5ce846010a6e059d3a26f4))

## [0.12.47](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.46...v0.12.47) (2026-11-21)


### Miscellaneous

* **deps:** update markdownlint to v0.24.1 ([#1047](https://github.com/MustardSeedNetworks/trellis/issues/1047)) ([096d48b](https://github.com/MustardSeedNetworks/trellis/commit/096d48b0bac18cb9f800aa6e767529fab4b257d8))
* **deps:** update node toolchain ([#1031](https://github.com/MustardSeedNetworks/trellis/issues/1031)) ([4b246ff](https://github.com/MustardSeedNetworks/trellis/commit/4b246ffbbff205eb293c3d9529c2533b7df0b7a1))

## [0.12.46](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.45...v0.12.46) (2026-11-21)


### Miscellaneous

* **deps:** update dependency @tailwindcss/postcss to v4.3.5 ([#1044](https://github.com/MustardSeedNetworks/trellis/issues/1044)) ([25264e7](https://github.com/MustardSeedNetworks/trellis/commit/25264e79bbdffc06bbba00b5401e81b03bfaee7f))

## [0.12.45](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.44...v0.12.45) (2026-11-21)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.73.0 ([#1027](https://github.com/MustardSeedNetworks/trellis/issues/1027)) ([c22c241](https://github.com/MustardSeedNetworks/trellis/commit/c22c2411ea480d601840c72e6c4d19d89bca658d))
* **ui:** show product name on the login screen ([#1038](https://github.com/MustardSeedNetworks/trellis/issues/1038)) ([3af8f42](https://github.com/MustardSeedNetworks/trellis/commit/3af8f42ad0bfed034de3354a732e730a34704801)), closes [#1037](https://github.com/MustardSeedNetworks/trellis/issues/1037)

## [0.12.44](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.43...v0.12.44) (2026-11-20)


### Bug Fixes

* **deps:** move to Go 1.27.4 for GO-2026-6859 ([#1035](https://github.com/MustardSeedNetworks/trellis/issues/1035)) ([4080281](https://github.com/MustardSeedNetworks/trellis/commit/40802818acbe375f63c536a4ecdc8fb0d612f56c))
* **deps:** update module github.com/mustardseednetworks/foundation to v0.14.5 ([#1025](https://github.com/MustardSeedNetworks/trellis/issues/1025)) ([9a723f4](https://github.com/MustardSeedNetworks/trellis/commit/9a723f47c27ea20759a7422f62de0482fd8d9673))

## [0.12.43](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.42...v0.12.43) (2026-11-11)


### Bug Fixes

* **deps:** update dependency react-i18next to v17.1.12 ([#1024](https://github.com/MustardSeedNetworks/trellis/issues/1024)) ([686754d](https://github.com/MustardSeedNetworks/trellis/commit/686754df85f85d89d0abfbb46b15bee642fab40c))


### Miscellaneous

* **deps:** update github/codeql-action action to v4.39.2 ([#1022](https://github.com/MustardSeedNetworks/trellis/issues/1022)) ([c2c169d](https://github.com/MustardSeedNetworks/trellis/commit/c2c169d6865ac72dde0a1c2f47455be66ae8cb41))

## [0.12.42](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.41...v0.12.42) (2026-11-10)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.67.0 ([#1019](https://github.com/MustardSeedNetworks/trellis/issues/1019)) ([69212c7](https://github.com/MustardSeedNetworks/trellis/commit/69212c734128c8887028c9c0fdf7e4e516373e11))


### Miscellaneous

* **deps:** update frontend toolchain ([#1016](https://github.com/MustardSeedNetworks/trellis/issues/1016)) ([12c6f4f](https://github.com/MustardSeedNetworks/trellis/commit/12c6f4fc33ee62b2601cde49134d207edb62e98f))

## [0.12.41](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.40...v0.12.41) (2026-11-10)


### Miscellaneous

* **deps:** update dependency @tailwindcss/postcss to v4.3.4 ([#1013](https://github.com/MustardSeedNetworks/trellis/issues/1013)) ([7945fed](https://github.com/MustardSeedNetworks/trellis/commit/7945fedd8727bd4e8069e8b403430d2d1e461de2))
* **deps:** update dependency @vitejs/plugin-react to v6.2.1 ([#1015](https://github.com/MustardSeedNetworks/trellis/issues/1015)) ([7116e85](https://github.com/MustardSeedNetworks/trellis/commit/7116e854d67cf615eff732e9ccc3c88b70f85642))

## [0.12.40](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.39...v0.12.40) (2026-11-09)


### Bug Fixes

* **deps:** update dependency i18next-browser-languagedetector to v8.3.0 ([#1011](https://github.com/MustardSeedNetworks/trellis/issues/1011)) ([710c186](https://github.com/MustardSeedNetworks/trellis/commit/710c18658e36a79f2e22adf6323a8da0f402bd36))

## [0.12.39](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.38...v0.12.39) (2026-11-09)


### Bug Fixes

* **deps:** update dependency i18next to v26.7.1 ([#1010](https://github.com/MustardSeedNetworks/trellis/issues/1010)) ([464eb5b](https://github.com/MustardSeedNetworks/trellis/commit/464eb5b2f126bc4da3085f5225b08d6a59380d35))


### Miscellaneous

* **deps:** lock file maintenance ([#1007](https://github.com/MustardSeedNetworks/trellis/issues/1007)) ([98560ff](https://github.com/MustardSeedNetworks/trellis/commit/98560ff93eb95fb9a970a4709219faeaef44c27a))

## [0.12.38](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.37...v0.12.38) (2026-11-08)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.105.1 ([#1005](https://github.com/MustardSeedNetworks/trellis/issues/1005)) ([df5a9e2](https://github.com/MustardSeedNetworks/trellis/commit/df5a9e2f8343732a5c1749ba44a857e88c4fd5a4))
* **deps:** update dependency i18next to v26.6.0 ([#1003](https://github.com/MustardSeedNetworks/trellis/issues/1003)) ([9fea833](https://github.com/MustardSeedNetworks/trellis/commit/9fea833a1244f6746e35559ba265717fb20c888e))
* **deps:** update dependency react-i18next to v17.1.10 ([#1006](https://github.com/MustardSeedNetworks/trellis/issues/1006)) ([c5e7abf](https://github.com/MustardSeedNetworks/trellis/commit/c5e7abfd483007e771965f51292e50cca1766add))

## [0.12.37](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.36...v0.12.37) (2026-11-07)


### Bug Fixes

* **deps:** update module modernc.org/sqlite to v1.61.1 ([#1000](https://github.com/MustardSeedNetworks/trellis/issues/1000)) ([7a7ab99](https://github.com/MustardSeedNetworks/trellis/commit/7a7ab9959e6efdeeee4b8d16522bef30b91e9614))


### Miscellaneous

* **deps:** lock file maintenance ([#1002](https://github.com/MustardSeedNetworks/trellis/issues/1002)) ([22d94f2](https://github.com/MustardSeedNetworks/trellis/commit/22d94f221849b85df1967d34f5dc56de579c7a95))

## [0.12.36](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.35...v0.12.36) (2026-11-07)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.66.0 ([#998](https://github.com/MustardSeedNetworks/trellis/issues/998)) ([9b4674d](https://github.com/MustardSeedNetworks/trellis/commit/9b4674dbdf5a266be8473d782b33333b089702e0))


### Miscellaneous

* **deps:** lock file maintenance ([#996](https://github.com/MustardSeedNetworks/trellis/issues/996)) ([7175759](https://github.com/MustardSeedNetworks/trellis/commit/7175759991661bc97c623e47f6348c4c891ea859))

## [0.12.35](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.34...v0.12.35) (2026-11-07)


### Bug Fixes

* **deps:** update dependency i18next-browser-languagedetector to v8.2.4 ([#992](https://github.com/MustardSeedNetworks/trellis/issues/992)) ([6eae7d3](https://github.com/MustardSeedNetworks/trellis/commit/6eae7d3bcefc44149d70776629033464273073ed))
* **deps:** update module github.com/mustardseednetworks/foundation to v0.14.4 ([#993](https://github.com/MustardSeedNetworks/trellis/issues/993)) ([2f84a87](https://github.com/MustardSeedNetworks/trellis/commit/2f84a87ef40a3fd89022220e64b7113ff5db14d0))

## [0.12.34](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.33...v0.12.34) (2026-11-06)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.65.0 ([#989](https://github.com/MustardSeedNetworks/trellis/issues/989)) ([d47c23b](https://github.com/MustardSeedNetworks/trellis/commit/d47c23b60defb157efe484180afda7ffe1f9d8c5))


### Miscellaneous

* **deps:** lock file maintenance ([#950](https://github.com/MustardSeedNetworks/trellis/issues/950)) ([9acfb1e](https://github.com/MustardSeedNetworks/trellis/commit/9acfb1ee8b6860b1868654e2789bf75af89edfe0))
* **deps:** lock file maintenance ([#990](https://github.com/MustardSeedNetworks/trellis/issues/990)) ([4488860](https://github.com/MustardSeedNetworks/trellis/commit/4488860ad027c16ac2bfe2c4c853e33a896d8715))

## [0.12.33](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.32...v0.12.33) (2026-11-05)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.64.0 ([#985](https://github.com/MustardSeedNetworks/trellis/issues/985)) ([fc01bc7](https://github.com/MustardSeedNetworks/trellis/commit/fc01bc743492e9b52e835e6d81e9ff7cd09b37c7))

## [0.12.32](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.31...v0.12.32) (2026-11-05)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.63.0 ([#982](https://github.com/MustardSeedNetworks/trellis/issues/982)) ([01a042c](https://github.com/MustardSeedNetworks/trellis/commit/01a042c36cd2a3a95b019cd1558b649cf488e617))
* **deps:** update module github.com/mustardseednetworks/foundation to v0.14.3 ([#981](https://github.com/MustardSeedNetworks/trellis/issues/981)) ([fab626c](https://github.com/MustardSeedNetworks/trellis/commit/fab626c6b9d15efbef3fdb3e0d2277564413d31f))


### Miscellaneous

* **deps:** update dependency @biomejs/biome to v2.6.4 ([#984](https://github.com/MustardSeedNetworks/trellis/issues/984)) ([d8b2b5d](https://github.com/MustardSeedNetworks/trellis/commit/d8b2b5ddef3d03f91646a274281c59613d56a377))
* **deps:** update dependency @types/node to v26.6.6 ([#980](https://github.com/MustardSeedNetworks/trellis/issues/980)) ([1746779](https://github.com/MustardSeedNetworks/trellis/commit/1746779731e985de5507d5497b75662b7ea18063))

## [0.12.31](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.30...v0.12.31) (2026-11-04)


### Bug Fixes

* **deps:** update module github.com/mustardseednetworks/foundation to v0.14.1 ([#978](https://github.com/MustardSeedNetworks/trellis/issues/978)) ([c9902e5](https://github.com/MustardSeedNetworks/trellis/commit/c9902e5945ceb71b6d0cb614ac5dac0a7cc16a14))

## [0.12.30](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.29...v0.12.30) (2026-11-04)


### Miscellaneous

* **deps:** update node.js to v26.13.0 ([#974](https://github.com/MustardSeedNetworks/trellis/issues/974)) ([da63eb6](https://github.com/MustardSeedNetworks/trellis/commit/da63eb6779cc0eb7af1208d064585228e093d305))
* **deps:** update storybook monorepo to v10.6.5 ([#972](https://github.com/MustardSeedNetworks/trellis/issues/972)) ([0580007](https://github.com/MustardSeedNetworks/trellis/commit/058000707f9b1bf83f69c17070e941c2fd9cb570))

## [0.12.29](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.28...v0.12.29) (2026-11-03)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.62.0 ([#971](https://github.com/MustardSeedNetworks/trellis/issues/971)) ([7666c5e](https://github.com/MustardSeedNetworks/trellis/commit/7666c5e26b9983b7c61b4fdd892f6d74f7ff99fb))


### Miscellaneous

* **deps:** update dependency postcss to v8.5.32 ([#969](https://github.com/MustardSeedNetworks/trellis/issues/969)) ([14efe1e](https://github.com/MustardSeedNetworks/trellis/commit/14efe1e0e69dcf7682a1a56d2df386f07905c7b1))

## [0.12.28](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.27...v0.12.28) (2026-11-02)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.105.0 ([#967](https://github.com/MustardSeedNetworks/trellis/issues/967)) ([ed6df70](https://github.com/MustardSeedNetworks/trellis/commit/ed6df707d9cee7bb79bdeb675180eb172bf8513e))


### Miscellaneous

* **deps:** update storybook monorepo to v10.6.4 ([#966](https://github.com/MustardSeedNetworks/trellis/issues/966)) ([aca883a](https://github.com/MustardSeedNetworks/trellis/commit/aca883ac6075ba0898d38c33d8ea75aae3f2663a))

## [0.12.27](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.26...v0.12.27) (2026-11-01)


### Bug Fixes

* **deps:** update dependency i18next-browser-languagedetector to v8.2.3 ([#962](https://github.com/MustardSeedNetworks/trellis/issues/962)) ([19864c6](https://github.com/MustardSeedNetworks/trellis/commit/19864c666b0e01d8ecae404d80581a17b40a8512))
* **deps:** update dependency react-i18next to v17.1.9 ([#963](https://github.com/MustardSeedNetworks/trellis/issues/963)) ([34d973d](https://github.com/MustardSeedNetworks/trellis/commit/34d973d4822b66b8e2042fa3c6254fcab2e34ae4))

## [0.12.26](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.25...v0.12.26) (2026-11-01)


### Miscellaneous

* **deps:** update dependency @biomejs/biome to v2.6.3 ([#959](https://github.com/MustardSeedNetworks/trellis/issues/959)) ([85590d7](https://github.com/MustardSeedNetworks/trellis/commit/85590d711157c82e5e402726e32fc7853eea5074))

## [0.12.25](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.24...v0.12.25) (2026-10-31)


### Bug Fixes

* **deps:** update dependency i18next to v26.5.10 ([#955](https://github.com/MustardSeedNetworks/trellis/issues/955)) ([78107c1](https://github.com/MustardSeedNetworks/trellis/commit/78107c14b0f11b860d9a5175572a41220dbedd83))
* **deps:** update dependency react-i18next to v17.1.7 ([#956](https://github.com/MustardSeedNetworks/trellis/issues/956)) ([e57adc5](https://github.com/MustardSeedNetworks/trellis/commit/e57adc52860eadd312cfcfbf9b42d87a7cf25868))

## [0.12.24](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.23...v0.12.24) (2026-10-31)


### Bug Fixes

* **deps:** update dependency i18next to v26.5.8 ([#953](https://github.com/MustardSeedNetworks/trellis/issues/953)) ([b048389](https://github.com/MustardSeedNetworks/trellis/commit/b048389624d6b7e87cd49b8326f8687761d3fcb6))
* **deps:** update module github.com/mustardseednetworks/foundation to v0.13.16 ([#951](https://github.com/MustardSeedNetworks/trellis/issues/951)) ([e1c9517](https://github.com/MustardSeedNetworks/trellis/commit/e1c95170189bd42f85a39ae3651e7d2712327a36))

## [0.12.23](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.22...v0.12.23) (2026-10-30)


### Bug Fixes

* **deps:** update dependency i18next-browser-languagedetector to v8.2.2 ([#946](https://github.com/MustardSeedNetworks/trellis/issues/946)) ([0d4f39e](https://github.com/MustardSeedNetworks/trellis/commit/0d4f39ea117fb99129526077d35cc8e39e19cd21))
* **deps:** update dependency react-i18next to v17.1.5 ([#947](https://github.com/MustardSeedNetworks/trellis/issues/947)) ([8f61512](https://github.com/MustardSeedNetworks/trellis/commit/8f615127c1ac0abaead26de8d87b88f20e2ba099))

## [0.12.22](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.21...v0.12.22) (2026-10-30)


### Bug Fixes

* **deps:** update module github.com/mustardseednetworks/foundation to v0.13.15 ([#943](https://github.com/MustardSeedNetworks/trellis/issues/943)) ([444d154](https://github.com/MustardSeedNetworks/trellis/commit/444d1541590469f29a589b87167728f923737b45))

## [0.12.21](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.20...v0.12.21) (2026-10-30)


### Bug Fixes

* **deps:** update dependency i18next to v26.5.6 ([#939](https://github.com/MustardSeedNetworks/trellis/issues/939)) ([a67a672](https://github.com/MustardSeedNetworks/trellis/commit/a67a6721b767591ac41314a1350f5da7837f4c2b))
* **deps:** update dependency react-i18next to v17.1.3 ([#940](https://github.com/MustardSeedNetworks/trellis/issues/940)) ([4c921f1](https://github.com/MustardSeedNetworks/trellis/commit/4c921f197c821788a2613f7b2f1ad44b2552b409))

## [0.12.20](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.19...v0.12.20) (2026-10-29)


### Bug Fixes

* **deps:** update dependency i18next to v26.5.5 ([#936](https://github.com/MustardSeedNetworks/trellis/issues/936)) ([6fc3bde](https://github.com/MustardSeedNetworks/trellis/commit/6fc3bde31a14336b30c9a258e87ef3f2986c4c93))
* **deps:** update dependency react-i18next to v17.1.1 ([#937](https://github.com/MustardSeedNetworks/trellis/issues/937)) ([c1c5177](https://github.com/MustardSeedNetworks/trellis/commit/c1c51778fba04b43591430b4ad4e2064fc882c44))


### Miscellaneous

* **deps:** update module github.com/bufbuild/buf/cmd/buf to v1.75.0 ([#934](https://github.com/MustardSeedNetworks/trellis/issues/934)) ([688580f](https://github.com/MustardSeedNetworks/trellis/commit/688580f391168d9ab17182eb9af2ab5b844d77bf))

## [0.12.19](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.18...v0.12.19) (2026-10-29)


### Bug Fixes

* **deps:** update module github.com/mustardseednetworks/foundation to v0.13.11 ([#931](https://github.com/MustardSeedNetworks/trellis/issues/931)) ([72f928a](https://github.com/MustardSeedNetworks/trellis/commit/72f928add69843eaf16a5654be7952c48c6d931c))


### Miscellaneous

* **deps:** lock file maintenance ([#932](https://github.com/MustardSeedNetworks/trellis/issues/932)) ([6e17124](https://github.com/MustardSeedNetworks/trellis/commit/6e17124199d346ddb7f224e0119a786749932e3b))
* **deps:** update github/codeql-action action to v4.39.1 ([#930](https://github.com/MustardSeedNetworks/trellis/issues/930)) ([88b224e](https://github.com/MustardSeedNetworks/trellis/commit/88b224e1213f1de1d344d3982d900dd21c645ea2))

## [0.12.18](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.17...v0.12.18) (2026-10-28)


### Bug Fixes

* **deps:** update dependency i18next to v26.5.4 ([#920](https://github.com/MustardSeedNetworks/trellis/issues/920)) ([65f09a5](https://github.com/MustardSeedNetworks/trellis/commit/65f09a58db4264a70b3aa176959a2c6ff8865ce1))


### Miscellaneous

* **deps:** update node.js to v26.12.1 ([#918](https://github.com/MustardSeedNetworks/trellis/issues/918)) ([8943ee5](https://github.com/MustardSeedNetworks/trellis/commit/8943ee5a1c11492b13ae71f985d3a308af599674))

## [0.12.17](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.16...v0.12.17) (2026-10-28)


### Bug Fixes

* **deps:** update go dependencies ([#919](https://github.com/MustardSeedNetworks/trellis/issues/919)) ([6400f25](https://github.com/MustardSeedNetworks/trellis/commit/6400f25977cde94686b1f1743be443bf9133253d))

## [0.12.16](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.15...v0.12.16) (2026-10-28)


### Bug Fixes

* **deps:** migrate to connectrpc.com/connect v2 ([#926](https://github.com/MustardSeedNetworks/trellis/issues/926)) ([6e56399](https://github.com/MustardSeedNetworks/trellis/commit/6e56399c831fd672f3902fc72409e5dc728f71a1))

## [0.12.15](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.14...v0.12.15) (2026-10-27)


### Bug Fixes

* **deps:** update dependency react-router to v8.5.0 ([#914](https://github.com/MustardSeedNetworks/trellis/issues/914)) ([1db44ca](https://github.com/MustardSeedNetworks/trellis/commit/1db44ca05d28041cf5b9f4d8d0d5f23d58bd5359))
* **deps:** update frontend toolchain ([#897](https://github.com/MustardSeedNetworks/trellis/issues/897)) ([df2c18e](https://github.com/MustardSeedNetworks/trellis/commit/df2c18e55a6435070d55d81484ec89013796f4f5))

## [0.12.14](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.13...v0.12.14) (2026-10-27)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.104.5 ([#901](https://github.com/MustardSeedNetworks/trellis/issues/901)) ([e0df186](https://github.com/MustardSeedNetworks/trellis/commit/e0df1861b72ca392cef0124cca32d14c15bb3103))


### Miscellaneous

* **deps:** update dependency postcss to v8.5.31 ([#909](https://github.com/MustardSeedNetworks/trellis/issues/909)) ([06f4887](https://github.com/MustardSeedNetworks/trellis/commit/06f4887ab61f42ad499f95a85be7feb2dd774928))
* **deps:** update github/codeql-action action to v4.39.0 ([#911](https://github.com/MustardSeedNetworks/trellis/issues/911)) ([6f21aec](https://github.com/MustardSeedNetworks/trellis/commit/6f21aec0600a9cf0d6b944c54761bb0ac14eaed1))
* **deps:** update mustardseednetworks/.github action to v1.14.0 ([#912](https://github.com/MustardSeedNetworks/trellis/issues/912)) ([6fc2853](https://github.com/MustardSeedNetworks/trellis/commit/6fc285383819fa8af0a82f49aee7d292e6c5c420))

## [0.12.13](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.12...v0.12.13) (2026-10-27)


### Bug Fixes

* **deps:** build with go1.27.3 for GO-2026-6809 ([#904](https://github.com/MustardSeedNetworks/trellis/issues/904)) ([6746dff](https://github.com/MustardSeedNetworks/trellis/commit/6746dff3ce5d6dad4a02df048982139238fb57c7)), closes [#903](https://github.com/MustardSeedNetworks/trellis/issues/903)
* **deps:** update go dependencies ([#898](https://github.com/MustardSeedNetworks/trellis/issues/898)) ([258f059](https://github.com/MustardSeedNetworks/trellis/commit/258f0592d9513586cc32303a9a4047f20e2f57a9))

## [0.12.12](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.11...v0.12.12) (2026-10-20)


### Miscellaneous

* **deps:** lock file maintenance ([#875](https://github.com/MustardSeedNetworks/trellis/issues/875)) ([9a70bf6](https://github.com/MustardSeedNetworks/trellis/commit/9a70bf6affb8d55270ad251166c6063bcf79a0c8))

## [0.12.11](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.10...v0.12.11) (2026-10-20)


### Miscellaneous

* **deps:** update storybook monorepo to v10.6.2 ([#886](https://github.com/MustardSeedNetworks/trellis/issues/886)) ([c021515](https://github.com/MustardSeedNetworks/trellis/commit/c021515135999b8d7aae0d04b653cd7b57bdb8ea))

## [0.12.10](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.9...v0.12.10) (2026-10-20)


### Miscellaneous

* **deps:** update actions/create-github-app-token action to v3.3.0 ([#887](https://github.com/MustardSeedNetworks/trellis/issues/887)) ([707fab3](https://github.com/MustardSeedNetworks/trellis/commit/707fab38891f69bd981cfd9439d812c20560892f))
* **deps:** update module honnef.co/go/tools to v0.8.2 ([#885](https://github.com/MustardSeedNetworks/trellis/issues/885)) ([760cd06](https://github.com/MustardSeedNetworks/trellis/commit/760cd06cd181c3f5918c8472361593a656e74626))

## [0.12.9](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.8...v0.12.9) (2026-10-20)


### Miscellaneous

* **deps:** update frontend toolchain to v5.0.4 ([#882](https://github.com/MustardSeedNetworks/trellis/issues/882)) ([7a79d3b](https://github.com/MustardSeedNetworks/trellis/commit/7a79d3b50ef78b0886aac3177430cd39b224ed2b))

## [0.12.8](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.7...v0.12.8) (2026-10-19)


### Bug Fixes

* **deps:** update dependency i18next to v26.4.4 ([#881](https://github.com/MustardSeedNetworks/trellis/issues/881)) ([70bed18](https://github.com/MustardSeedNetworks/trellis/commit/70bed18cea1d4f220de4c9f1196e0c1cc1834661))


### Miscellaneous

* **deps:** update ossf/scorecard-action action to v2.5.0 ([#879](https://github.com/MustardSeedNetworks/trellis/issues/879)) ([c547ac3](https://github.com/MustardSeedNetworks/trellis/commit/c547ac37c19cffa19784c128b9af71de94ff5df2))

## [0.12.7](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.6...v0.12.7) (2026-10-18)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.104.2 ([#876](https://github.com/MustardSeedNetworks/trellis/issues/876)) ([43c13a1](https://github.com/MustardSeedNetworks/trellis/commit/43c13a16ca3fdaad59726b330a97d02cb68d940b))
* **deps:** update module github.com/pressly/goose/v3 to v3.29.0 ([#877](https://github.com/MustardSeedNetworks/trellis/issues/877)) ([33abad1](https://github.com/MustardSeedNetworks/trellis/commit/33abad1074424573905a5d7963ea4c15fe8dd348))

## [0.12.6](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.5...v0.12.6) (2026-10-18)


### Miscellaneous

* **deps:** lock file maintenance ([#873](https://github.com/MustardSeedNetworks/trellis/issues/873)) ([ec6c36c](https://github.com/MustardSeedNetworks/trellis/commit/ec6c36cf6863cbe0535ede1023fda24412c70111))

## [0.12.5](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.4...v0.12.5) (2026-10-17)


### Continuous Integration

* **workflows:** call shared product workflows for the common jobs ([#861](https://github.com/MustardSeedNetworks/trellis/issues/861)) ([9010c45](https://github.com/MustardSeedNetworks/trellis/commit/9010c4537dbb24c258829b04beca12fe97e4cb92))

## [0.12.4](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.3...v0.12.4) (2026-10-17)


### Bug Fixes

* **auth:** adopt foundation pkg/password for the operator credential ([#869](https://github.com/MustardSeedNetworks/trellis/issues/869)) ([f2de0ff](https://github.com/MustardSeedNetworks/trellis/commit/f2de0ff0905d08f6efa8cf44901fdae3268d15ef)), closes [#868](https://github.com/MustardSeedNetworks/trellis/issues/868)
* **ci:** pin protobuf generators and slim main pushes ([#860](https://github.com/MustardSeedNetworks/trellis/issues/860)) ([11a6563](https://github.com/MustardSeedNetworks/trellis/commit/11a65631af8eda84043200788a974dd628d39de8))

## [0.12.3](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.2...v0.12.3) (2026-10-17)


### Bug Fixes

* **deps:** update dependency i18next to v26.4.3 ([#865](https://github.com/MustardSeedNetworks/trellis/issues/865)) ([1bfb605](https://github.com/MustardSeedNetworks/trellis/commit/1bfb605f0247f08522916c012e9a3960c752afe7))
* **deps:** update dependency lucide-react to v1.55.0 ([#866](https://github.com/MustardSeedNetworks/trellis/issues/866)) ([0eb1267](https://github.com/MustardSeedNetworks/trellis/commit/0eb12675e81a6a7605e0368a894ddab835a5dd17))

## [0.12.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.1...v0.12.2) (2026-10-17)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.58.0 ([#863](https://github.com/MustardSeedNetworks/trellis/issues/863)) ([2485e9a](https://github.com/MustardSeedNetworks/trellis/commit/2485e9a0a704cc561a297ac2dbe8b07be9562d4b))


### Miscellaneous

* **deps:** update dependency @types/node to v26.6.5 ([#862](https://github.com/MustardSeedNetworks/trellis/issues/862)) ([306ecdb](https://github.com/MustardSeedNetworks/trellis/commit/306ecdbf49aac02b9077634c61db0301552ec826))

## [0.12.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.12.0...v0.12.1) (2026-10-16)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.54.0 ([#859](https://github.com/MustardSeedNetworks/trellis/issues/859)) ([b114ec4](https://github.com/MustardSeedNetworks/trellis/commit/b114ec45f686642574341ece4862ec45bd6c9613))


### Continuous Integration

* **workflows:** fold title, body and label rules into one pr-hygiene workflow ([#857](https://github.com/MustardSeedNetworks/trellis/issues/857)) ([5760fb1](https://github.com/MustardSeedNetworks/trellis/commit/5760fb140c0e14c678ec70a7c05d31a55de9ab68)), closes [#855](https://github.com/MustardSeedNetworks/trellis/issues/855)

## [0.12.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.11.0...v0.12.0) (2026-10-16)


### Features

* **survey:** show where the prediction disagrees with the walk (T-P6) ([#851](https://github.com/MustardSeedNetworks/trellis/issues/851)) ([1c30bea](https://github.com/MustardSeedNetworks/trellis/commit/1c30beaf1e3ac1e94542b9142650c8d340cd0b81))


### Miscellaneous

* **deps:** lock file maintenance ([#853](https://github.com/MustardSeedNetworks/trellis/issues/853)) ([af58103](https://github.com/MustardSeedNetworks/trellis/commit/af58103c1e6253cba6394e8cc167b0c709327135))

## [0.11.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.10.0...v0.11.0) (2026-10-16)


### Features

* **api:** serve a survey's floors and scope the heatmap to one of them ([#282](https://github.com/MustardSeedNetworks/trellis/issues/282)) ([d77e013](https://github.com/MustardSeedNetworks/trellis/commit/d77e0134f792ecf25ec9f012087b2328f3346d95)), closes [#65](https://github.com/MustardSeedNetworks/trellis/issues/65)
* **auth:** operator authentication, TLS and CSRF, then a routable bind ([#440](https://github.com/MustardSeedNetworks/trellis/issues/440)) ([8aaf4ab](https://github.com/MustardSeedNetworks/trellis/commit/8aaf4ab06e515967fe51f8bcfb863a29a107bf69)), closes [#439](https://github.com/MustardSeedNetworks/trellis/issues/439)
* **capture:** monitor-mode acquisition on Linux 2.4 GHz ([#419](https://github.com/MustardSeedNetworks/trellis/issues/419)) ([53b0f53](https://github.com/MustardSeedNetworks/trellis/commit/53b0f535d6751a2518f8b68973405279f90c4118))
* **coverage:** read the measured value under the pointer and zoom the surface ([#286](https://github.com/MustardSeedNetworks/trellis/issues/286)) ([5a1cf7b](https://github.com/MustardSeedNetworks/trellis/commit/5a1cf7b15a6f4bb34c4a5729b8b2b8e7bacd916a))
* **i18n:** type trellis translation keys via CustomTypeOptions ([#533](https://github.com/MustardSeedNetworks/trellis/issues/533)) ([dd5358d](https://github.com/MustardSeedNetworks/trellis/commit/dd5358d9d072d72c730d76e9096d2b87bc56dcbb))
* **import:** read AirMagnet Survey .svd exports ([#324](https://github.com/MustardSeedNetworks/trellis/issues/324)) ([29d9365](https://github.com/MustardSeedNetworks/trellis/commit/29d9365ea061eade77ef9a5c80e1416827243ee3))
* **live:** read the airspace this host hears, without recording a survey ([#296](https://github.com/MustardSeedNetworks/trellis/issues/296)) ([80efab8](https://github.com/MustardSeedNetworks/trellis/commit/80efab8bdf696f223ed90f76c58bca16c96ef608))
* **live:** say how old a paused reading is ([#348](https://github.com/MustardSeedNetworks/trellis/issues/348)) ([a09f8f7](https://github.com/MustardSeedNetworks/trellis/commit/a09f8f73c4a4516798f3b1bd62bd80e5913a39f5))
* **make:** add validate-touched, the targeted inner loop ([#659](https://github.com/MustardSeedNetworks/trellis/issues/659)) ([24a8291](https://github.com/MustardSeedNetworks/trellis/commit/24a8291d4db8a04a62785efb8edaa172bf775ad2))
* **packaging:** ship deb and rpm that install a user daemon, not a service ([#318](https://github.com/MustardSeedNetworks/trellis/issues/318)) ([2529f1d](https://github.com/MustardSeedNetworks/trellis/commit/2529f1dd85853bbf8b4a4a26534c407eac9ea453))
* **report:** list every access point heard on each floor ([#677](https://github.com/MustardSeedNetworks/trellis/issues/677)) ([dda68f1](https://github.com/MustardSeedNetworks/trellis/commit/dda68f1f05bbb8f4ea37cfe25a2fc21884ecce12)), closes [#676](https://github.com/MustardSeedNetworks/trellis/issues/676)
* **report:** map every layer a floor measured, plan or not ([#325](https://github.com/MustardSeedNetworks/trellis/issues/325)) ([4b1a29e](https://github.com/MustardSeedNetworks/trellis/commit/4b1a29e883d80c348afa1a1574cbd9e88197e3c9))
* **rf:** calibrate the prediction from the floor's own walk ([#836](https://github.com/MustardSeedNetworks/trellis/issues/836)) ([311d278](https://github.com/MustardSeedNetworks/trellis/commit/311d278c8ac8d609cad5a3c9d63e7d4223d1ca3f))
* **rf:** predict a floor's signal from its placed APs ([#831](https://github.com/MustardSeedNetworks/trellis/issues/831)) ([952f53c](https://github.com/MustardSeedNetworks/trellis/commit/952f53c0a0a6951b0e806a57dfe0bee1d7b9ac4c)), closes [#830](https://github.com/MustardSeedNetworks/trellis/issues/830)
* **rf:** run Gate G1 and record the result ([#359](https://github.com/MustardSeedNetworks/trellis/issues/359)) ([ca826c1](https://github.com/MustardSeedNetworks/trellis/commit/ca826c1dd132723ac62e7ce28a315f1f8d2e6520))
* **survey:** calibrate a floor plan from two points on it ([#352](https://github.com/MustardSeedNetworks/trellis/issues/352)) ([b8d62d3](https://github.com/MustardSeedNetworks/trellis/commit/b8d62d3d9eba4aeca29dab140c265be62db8822b))
* **survey:** create floors and choose the one being walked ([#377](https://github.com/MustardSeedNetworks/trellis/issues/377)) ([3edaa86](https://github.com/MustardSeedNetworks/trellis/commit/3edaa8652574fbe4eb78a008a559677e12876abc)), closes [#342](https://github.com/MustardSeedNetworks/trellis/issues/342)
* **survey:** draw the heatmap and dead zones for one access point ([#679](https://github.com/MustardSeedNetworks/trellis/issues/679)) ([2b8b4e0](https://github.com/MustardSeedNetworks/trellis/commit/2b8b4e01522d9a5258b4a602a21545fd0d2948ed)), closes [#678](https://github.com/MustardSeedNetworks/trellis/issues/678)
* **survey:** measure throughput at a point and map it as its own layer ([#304](https://github.com/MustardSeedNetworks/trellis/issues/304)) ([9146222](https://github.com/MustardSeedNetworks/trellis/commit/914622214fd479d5281409089e78cb4f2fffdca0))
* **survey:** one coverage ramp, diverging around the operator's threshold ([#552](https://github.com/MustardSeedNetworks/trellis/issues/552)) ([e651312](https://github.com/MustardSeedNetworks/trellis/commit/e651312c982a33e1a111462aa363af18086615ec)), closes [#484](https://github.com/MustardSeedNetworks/trellis/issues/484)
* **survey:** place a walk's readings along the way between two marks ([#301](https://github.com/MustardSeedNetworks/trellis/issues/301)) ([9b9d5c9](https://github.com/MustardSeedNetworks/trellis/commit/9b9d5c9183ae4d70e5896cdace4c07a089f8d5d6)), closes [#300](https://github.com/MustardSeedNetworks/trellis/issues/300)
* **survey:** place, move and delete an AP through the API ([#834](https://github.com/MustardSeedNetworks/trellis/issues/834)) ([6b40cb9](https://github.com/MustardSeedNetworks/trellis/commit/6b40cb9191c44d2ab6a9274646091cce80f581ff)), closes [#833](https://github.com/MustardSeedNetworks/trellis/issues/833)
* **survey:** rename and delete a floor, and put a refused plan on its own ([#392](https://github.com/MustardSeedNetworks/trellis/issues/392)) ([05961a8](https://github.com/MustardSeedNetworks/trellis/commit/05961a845239ea20fa4ee9f90a30661b3bbcc553))
* **survey:** SNR dead-zone analysis with its own dB threshold ([#383](https://github.com/MustardSeedNetworks/trellis/issues/383)) ([c6cff5e](https://github.com/MustardSeedNetworks/trellis/commit/c6cff5edead3c46f56f752ad318786f50af0bac5)), closes [#344](https://github.com/MustardSeedNetworks/trellis/issues/344)
* **survey:** store a failed measurement as an attempted point ([#388](https://github.com/MustardSeedNetworks/trellis/issues/388)) ([dfe9fa4](https://github.com/MustardSeedNetworks/trellis/commit/dfe9fa4d97768318fc3c9d1b21cfaf18848e4036)), closes [#62](https://github.com/MustardSeedNetworks/trellis/issues/62) [#63](https://github.com/MustardSeedNetworks/trellis/issues/63)
* **survey:** upload a floor plan and calibrate what a pixel of it is worth ([#306](https://github.com/MustardSeedNetworks/trellis/issues/306)) ([a833c10](https://github.com/MustardSeedNetworks/trellis/commit/a833c10b79030dacc6b928cf72bdbd63011e6735))
* **survey:** validate the AirMapper importer against Link-Live's own decode ([#363](https://github.com/MustardSeedNetworks/trellis/issues/363)) ([15c554b](https://github.com/MustardSeedNetworks/trellis/commit/15c554bb596a545da529d53e7cee3cd0a376e27a))
* **survey:** walk a floor continuously instead of stopping at every point ([#299](https://github.com/MustardSeedNetworks/trellis/issues/299)) ([71d0b29](https://github.com/MustardSeedNetworks/trellis/commit/71d0b29b875a5b46f87832885c50133fa348ac8f)), closes [#298](https://github.com/MustardSeedNetworks/trellis/issues/298)
* **trellisd:** adopt foundation pkg/httpserver for the listener ([#540](https://github.com/MustardSeedNetworks/trellis/issues/540)) ([2edcfc7](https://github.com/MustardSeedNetworks/trellis/commit/2edcfc753fb7d8192b5ecabeb130cba893e77f5c))
* **trellisd:** open the browser at the bound address on a bundle launch ([#704](https://github.com/MustardSeedNetworks/trellis/issues/704)) ([085d7df](https://github.com/MustardSeedNetworks/trellis/commit/085d7df449c20614b97710fce6f959eafd673e35)), closes [#157](https://github.com/MustardSeedNetworks/trellis/issues/157)
* **ui:** choose one access point on the Coverage map ([#703](https://github.com/MustardSeedNetworks/trellis/issues/703)) ([5e2d94c](https://github.com/MustardSeedNetworks/trellis/commit/5e2d94c36bf9eb4d4484f9c5bd8b4c8799cc8512)), closes [#702](https://github.com/MustardSeedNetworks/trellis/issues/702)
* **ui:** judge the PDF report by the operator's metric and threshold ([#701](https://github.com/MustardSeedNetworks/trellis/issues/701)) ([9e44bd8](https://github.com/MustardSeedNetworks/trellis/commit/9e44bd818e665e5418af622f5265851cf8cb0ef7)), closes [#509](https://github.com/MustardSeedNetworks/trellis/issues/509)
* **ui:** place APs on Coverage and see the predicted map ([#843](https://github.com/MustardSeedNetworks/trellis/issues/843)) ([9406b03](https://github.com/MustardSeedNetworks/trellis/commit/9406b03fac54aa916c7fce2c5793b1122e19766f))
* **ui:** wire the survey page to the walk lifecycle the service already serves ([#268](https://github.com/MustardSeedNetworks/trellis/issues/268)) ([d2db80b](https://github.com/MustardSeedNetworks/trellis/commit/d2db80b9d40bab250e70507bf435e43a69f99ca8)), closes [#267](https://github.com/MustardSeedNetworks/trellis/issues/267)


### Bug Fixes

* **api:** carry the report's analysis metric and threshold over the wire ([#666](https://github.com/MustardSeedNetworks/trellis/issues/666)) ([53c0d1f](https://github.com/MustardSeedNetworks/trellis/commit/53c0d1f87a1b296857371c4ae0228310e77b74f4))
* **auth:** authenticate streaming RPCs, not only unary ones ([#536](https://github.com/MustardSeedNetworks/trellis/issues/536)) ([f20529d](https://github.com/MustardSeedNetworks/trellis/commit/f20529d378a8f7f30f315f15f8325c009e5232fa))
* **auth:** require the CSRF token on logout from a live session ([#581](https://github.com/MustardSeedNetworks/trellis/issues/581)) ([b10d897](https://github.com/MustardSeedNetworks/trellis/commit/b10d8979957082cc2018167af4fca19efe06a10b)), closes [#576](https://github.com/MustardSeedNetworks/trellis/issues/576)
* **auth:** revoke session credentials on logout and rotate on refresh ([#503](https://github.com/MustardSeedNetworks/trellis/issues/503)) ([552f49d](https://github.com/MustardSeedNetworks/trellis/commit/552f49df818ccced3cabff710ef9160837535f9d)), closes [#501](https://github.com/MustardSeedNetworks/trellis/issues/501)
* **build:** build the UI as part of make build so uiBuildHash is real ([#413](https://github.com/MustardSeedNetworks/trellis/issues/413)) ([39ee1e7](https://github.com/MustardSeedNetworks/trellis/commit/39ee1e722e5587e39a5d6fac4db75099c2d12411))
* **build:** pin @babel/core 7 so the react compiler covers defaulted props ([#751](https://github.com/MustardSeedNetworks/trellis/issues/751)) ([7da055b](https://github.com/MustardSeedNetworks/trellis/commit/7da055bb780e559ce64373af517022bc064db70e)), closes [#721](https://github.com/MustardSeedNetworks/trellis/issues/721)
* **build:** pin the buf that make lint runs ([#402](https://github.com/MustardSeedNetworks/trellis/issues/402)) ([fb59f50](https://github.com/MustardSeedNetworks/trellis/commit/fb59f50ecb5d94a0ec64785815b536770df64a37)), closes [#396](https://github.com/MustardSeedNetworks/trellis/issues/396)
* **capture:** mark the BSS Windows is joined to ([#610](https://github.com/MustardSeedNetworks/trellis/issues/610)) ([ea8937a](https://github.com/MustardSeedNetworks/trellis/commit/ea8937a7b8f8864399468f6081a45296b5b55500)), closes [#294](https://github.com/MustardSeedNetworks/trellis/issues/294)
* **capture:** report an unmeasured noise floor as absent, not an assumed -95 dBm ([#606](https://github.com/MustardSeedNetworks/trellis/issues/606)) ([49dbf68](https://github.com/MustardSeedNetworks/trellis/commit/49dbf684792322ab9b65cf09fcd6b7fca4c660b2))
* **capture:** say why a walk refused to start or to stop ([#347](https://github.com/MustardSeedNetworks/trellis/issues/347)) ([551cdea](https://github.com/MustardSeedNetworks/trellis/commit/551cdead56adce366b37b130f0efbafd2479cfb0))
* **ci:** drop ts-prune, which pulls an unpatched braces advisory ([#673](https://github.com/MustardSeedNetworks/trellis/issues/673)) ([d35f615](https://github.com/MustardSeedNetworks/trellis/commit/d35f615095f9b2c41016e4657f9d3606315f5fea))
* **ci:** make the issue-title gate clear itself and accept the house style ([#262](https://github.com/MustardSeedNetworks/trellis/issues/262)) ([aa1f70e](https://github.com/MustardSeedNetworks/trellis/commit/aa1f70edbd46f520431be0ae4519fee28cbb1e3f))
* **ci:** only arm the release PR when it still describes main ([#525](https://github.com/MustardSeedNetworks/trellis/issues/525)) ([8ab4027](https://github.com/MustardSeedNetworks/trellis/commit/8ab40273297b5f87f8db5e490ecdcd11cf582118)), closes [#524](https://github.com/MustardSeedNetworks/trellis/issues/524)
* **ci:** reachability gate covers core/, not just internal/ ([#400](https://github.com/MustardSeedNetworks/trellis/issues/400)) ([df44b46](https://github.com/MustardSeedNetworks/trellis/commit/df44b46e38c56f9b6b43ed5403e597d1235b09c6)), closes [#395](https://github.com/MustardSeedNetworks/trellis/issues/395)
* **ci:** report only untracked TODOs in the weekly tracker ([#669](https://github.com/MustardSeedNetworks/trellis/issues/669)) ([1c81afc](https://github.com/MustardSeedNetworks/trellis/commit/1c81afc6ddbc96074b4b627c9c846330d118cd1e)), closes [#638](https://github.com/MustardSeedNetworks/trellis/issues/638)
* **ci:** verify bootstrap dependencies ([#566](https://github.com/MustardSeedNetworks/trellis/issues/566)) ([57b3161](https://github.com/MustardSeedNetworks/trellis/commit/57b3161baa931a581b9efdc2e34f594876bfa09b))
* **coverage:** read an unmeasured SNR layer as a fact about the survey ([#612](https://github.com/MustardSeedNetworks/trellis/issues/612)) ([2910a90](https://github.com/MustardSeedNetworks/trellis/commit/2910a907fae061d49f1fe83020452099bd9374e9)), closes [#607](https://github.com/MustardSeedNetworks/trellis/issues/607)
* **coverage:** the dead-zone findings are about RSSI, and now say so ([#345](https://github.com/MustardSeedNetworks/trellis/issues/345)) ([b484d82](https://github.com/MustardSeedNetworks/trellis/commit/b484d82e4347ad6ad67ee2664805b553a411cdcb))
* **deps:** bump source-map-js to 1.2.2 for GHSA-68fv-2mgg-jv7q ([#738](https://github.com/MustardSeedNetworks/trellis/issues/738)) ([d838968](https://github.com/MustardSeedNetworks/trellis/commit/d83896897cf44f1fbfc100af58f306920bf7892c)), closes [#737](https://github.com/MustardSeedNetworks/trellis/issues/737)
* **deps:** move to Go 1.27.2 for the net/http HTTP/2 CVEs (GO-2026-6617) ([#764](https://github.com/MustardSeedNetworks/trellis/issues/764)) ([f4c87cf](https://github.com/MustardSeedNetworks/trellis/commit/f4c87cf58879604048cb629b4a5269b9363cb048))
* **deps:** update connectrpc to v2.2.0 ([#455](https://github.com/MustardSeedNetworks/trellis/issues/455)) ([de1b8ec](https://github.com/MustardSeedNetworks/trellis/commit/de1b8ecc50c2e1d9348170b33000401db117b934))
* **deps:** update dependency @bufbuild/protobuf to v2.14.1 ([#375](https://github.com/MustardSeedNetworks/trellis/issues/375)) ([7023216](https://github.com/MustardSeedNetworks/trellis/commit/70232169f3d1e0086294766c9515855d7f16afd1))
* **deps:** update dependency @bufbuild/protobuf to v2.15.0 ([#546](https://github.com/MustardSeedNetworks/trellis/issues/546)) ([5bf64a2](https://github.com/MustardSeedNetworks/trellis/commit/5bf64a2c91da1e50e32f867ee3f6eaf1611067d4))
* **deps:** update dependency @bufbuild/protobuf to v2.16.0 ([#732](https://github.com/MustardSeedNetworks/trellis/issues/732)) ([991c04d](https://github.com/MustardSeedNetworks/trellis/commit/991c04d43c80d899173a75d502952bb04e84fe72))
* **deps:** update dependency @tanstack/react-query to v5.102.4 ([#218](https://github.com/MustardSeedNetworks/trellis/issues/218)) ([f8d4869](https://github.com/MustardSeedNetworks/trellis/commit/f8d4869f1ec801b0d42d63e12ead2b70fa73c8bd))
* **deps:** update dependency @tanstack/react-query to v5.102.5 ([#225](https://github.com/MustardSeedNetworks/trellis/issues/225)) ([090ab13](https://github.com/MustardSeedNetworks/trellis/commit/090ab1375c9f8d6099f4324e3f461a5ade204849))
* **deps:** update dependency @tanstack/react-query to v5.102.6 ([#233](https://github.com/MustardSeedNetworks/trellis/issues/233)) ([a652cbe](https://github.com/MustardSeedNetworks/trellis/commit/a652cbee8f6cbfe3efd4d6b88c750667bb4a7f54))
* **deps:** update dependency @tanstack/react-query to v5.102.7 ([#237](https://github.com/MustardSeedNetworks/trellis/issues/237)) ([06b268c](https://github.com/MustardSeedNetworks/trellis/commit/06b268cabf59a1b505b53f42af83c927bd04c7ee))
* **deps:** update dependency @tanstack/react-query to v5.102.8 ([#242](https://github.com/MustardSeedNetworks/trellis/issues/242)) ([5ffa551](https://github.com/MustardSeedNetworks/trellis/commit/5ffa5510b85932c1e857217ebb0c9c60c6e7cd8d))
* **deps:** update dependency @tanstack/react-query to v5.103.0 ([#584](https://github.com/MustardSeedNetworks/trellis/issues/584)) ([b1d8d0e](https://github.com/MustardSeedNetworks/trellis/commit/b1d8d0e93a9036aedb04213883b20c8b7d637f80))
* **deps:** update dependency @tanstack/react-query to v5.103.1 ([#588](https://github.com/MustardSeedNetworks/trellis/issues/588)) ([44753d6](https://github.com/MustardSeedNetworks/trellis/commit/44753d65f6e9d829c2773b81512e6c6e5a5d3abf))
* **deps:** update dependency @tanstack/react-query to v5.103.2 ([#639](https://github.com/MustardSeedNetworks/trellis/issues/639)) ([73443c3](https://github.com/MustardSeedNetworks/trellis/commit/73443c3251c4e9eebde5bfc6bff37f09d0f0b68a))
* **deps:** update dependency @tanstack/react-query to v5.104.0 ([#670](https://github.com/MustardSeedNetworks/trellis/issues/670)) ([dbd8d57](https://github.com/MustardSeedNetworks/trellis/commit/dbd8d57ca46a75ed04bccc7c55b24139d9758135))
* **deps:** update dependency @tanstack/react-query to v5.104.1 ([#758](https://github.com/MustardSeedNetworks/trellis/issues/758)) ([8c3c536](https://github.com/MustardSeedNetworks/trellis/commit/8c3c5367118568042c93818ab0cb76c4139005c2))
* **deps:** update dependency i18next to v26.4.2 ([#432](https://github.com/MustardSeedNetworks/trellis/issues/432)) ([e21716f](https://github.com/MustardSeedNetworks/trellis/commit/e21716f3d5497ef7cd6a78d5bd66bd980da13f96))
* **deps:** update dependency lucide-react to v1.46.0 ([#585](https://github.com/MustardSeedNetworks/trellis/issues/585)) ([71ba680](https://github.com/MustardSeedNetworks/trellis/commit/71ba680251705f46838d304804c625516b4d2997))
* **deps:** update dependency lucide-react to v1.47.0 ([#597](https://github.com/MustardSeedNetworks/trellis/issues/597)) ([97ff501](https://github.com/MustardSeedNetworks/trellis/commit/97ff501fc039eb8589d9f81d527048f59b897526))
* **deps:** update dependency lucide-react to v1.48.0 ([#653](https://github.com/MustardSeedNetworks/trellis/issues/653)) ([165f081](https://github.com/MustardSeedNetworks/trellis/commit/165f081e1c39f862d5f4632ad22c4dac93b1cc2d))
* **deps:** update dependency lucide-react to v1.49.0 ([#734](https://github.com/MustardSeedNetworks/trellis/issues/734)) ([3a1e9a6](https://github.com/MustardSeedNetworks/trellis/commit/3a1e9a6c2a6b748722fedc028e65a8a11c68a1ce))
* **deps:** update dependency lucide-react to v1.50.0 ([#760](https://github.com/MustardSeedNetworks/trellis/issues/760)) ([1d2a284](https://github.com/MustardSeedNetworks/trellis/commit/1d2a2845c2cb5731a919c74b800afafdf2e91bef))
* **deps:** update dependency lucide-react to v1.51.0 ([#769](https://github.com/MustardSeedNetworks/trellis/issues/769)) ([a85da2b](https://github.com/MustardSeedNetworks/trellis/commit/a85da2bc43266d4bf0eacb7224171f3041681fc7))
* **deps:** update dependency lucide-react to v1.52.0 ([#773](https://github.com/MustardSeedNetworks/trellis/issues/773)) ([11d4e8b](https://github.com/MustardSeedNetworks/trellis/commit/11d4e8bfb47ad762f27bbee40e6ec79a656789ea))
* **deps:** update dependency lucide-react to v1.53.0 ([#817](https://github.com/MustardSeedNetworks/trellis/issues/817)) ([22cc36f](https://github.com/MustardSeedNetworks/trellis/commit/22cc36f46c188ece2abbf15426be8f6302086052))
* **deps:** update dependency react-i18next to v17.0.13 ([#393](https://github.com/MustardSeedNetworks/trellis/issues/393)) ([ad01989](https://github.com/MustardSeedNetworks/trellis/commit/ad0198908754f38a4b92730d51c5d9f74e5785fd))
* **deps:** update dependency react-i18next to v17.0.14 ([#555](https://github.com/MustardSeedNetworks/trellis/issues/555)) ([414ff50](https://github.com/MustardSeedNetworks/trellis/commit/414ff5012fbfa8443955815595872408dd86b227))
* **deps:** update dependency react-i18next to v17.0.15 ([#640](https://github.com/MustardSeedNetworks/trellis/issues/640)) ([5ae0be7](https://github.com/MustardSeedNetworks/trellis/commit/5ae0be7486a6e78192bc73d4d2247a3713cc24c2))
* **deps:** update dependency react-i18next to v17.0.16 ([#787](https://github.com/MustardSeedNetworks/trellis/issues/787)) ([6c65a0e](https://github.com/MustardSeedNetworks/trellis/commit/6c65a0e2141c511b1d8ce1b89b38998941696c6b))
* **deps:** update dependency react-router to v8.3.1 ([#312](https://github.com/MustardSeedNetworks/trellis/issues/312)) ([6ae0d49](https://github.com/MustardSeedNetworks/trellis/commit/6ae0d493a8948f73fb225456e3b50a4d32f98b77))
* **deps:** update dependency react-router to v8.4.0 ([#567](https://github.com/MustardSeedNetworks/trellis/issues/567)) ([f2c65eb](https://github.com/MustardSeedNetworks/trellis/commit/f2c65ebc9b77e616a6bf8cacb4fe12a4bacf7ad3))
* **deps:** update dependency tailwind-merge to v3.7.0 ([#551](https://github.com/MustardSeedNetworks/trellis/issues/551)) ([dc2d28a](https://github.com/MustardSeedNetworks/trellis/commit/dc2d28ac636c4b7e083a73035082a7ea726ffb1b))
* **deps:** update frontend toolchain ([#517](https://github.com/MustardSeedNetworks/trellis/issues/517)) ([7625698](https://github.com/MustardSeedNetworks/trellis/commit/7625698c5748ae1c7f775d532779dd997aa919ec))
* **deps:** update module connectrpc.com/connect to v1.21.0 ([#481](https://github.com/MustardSeedNetworks/trellis/issues/481)) ([2dce52d](https://github.com/MustardSeedNetworks/trellis/commit/2dce52d4833916ad84f2357af8399e58ec23ccff))
* **deps:** update module github.com/mustardseednetworks/foundation to v0.6.3 ([#671](https://github.com/MustardSeedNetworks/trellis/issues/671)) ([7b006fe](https://github.com/MustardSeedNetworks/trellis/commit/7b006fe5020174e6eea74b1de3d2ed01d7eeb79b))
* **deps:** update module github.com/mustardseednetworks/foundation to v0.7.0 ([#696](https://github.com/MustardSeedNetworks/trellis/issues/696)) ([c685ccc](https://github.com/MustardSeedNetworks/trellis/commit/c685ccc26fa85c86e6f0764cde4a078ba3e1ebe5))
* **deps:** update module github.com/mustardseednetworks/foundation to v0.7.1 ([#745](https://github.com/MustardSeedNetworks/trellis/issues/745)) ([2113fb0](https://github.com/MustardSeedNetworks/trellis/commit/2113fb01874e39b4c0212e8ec0191d76fe49ebce))
* **deps:** update module github.com/mustardseednetworks/foundation to v0.7.2 ([#759](https://github.com/MustardSeedNetworks/trellis/issues/759)) ([efa4b69](https://github.com/MustardSeedNetworks/trellis/commit/efa4b6921ed5a705698caf6d4df27822df80cfa4))
* **deps:** update module github.com/mustardseednetworks/foundation to v0.7.3 ([#770](https://github.com/MustardSeedNetworks/trellis/issues/770)) ([ce643e0](https://github.com/MustardSeedNetworks/trellis/commit/ce643e0f790b3ab857b4ed0be8f995ecd47a22d7))
* **deps:** update module github.com/mustardseednetworks/foundation to v0.7.4 ([#772](https://github.com/MustardSeedNetworks/trellis/issues/772)) ([d3204c5](https://github.com/MustardSeedNetworks/trellis/commit/d3204c5952351807f8712ff208bb5496d3100851))
* **deps:** update module golang.org/x/crypto to v0.57.0 ([#489](https://github.com/MustardSeedNetworks/trellis/issues/489)) ([64fa3a0](https://github.com/MustardSeedNetworks/trellis/commit/64fa3a0ee95508a21d2dc63f0696ca7cd6736efc))
* **deps:** update module golang.org/x/sys to v0.48.0 ([#399](https://github.com/MustardSeedNetworks/trellis/issues/399)) ([f1d8e28](https://github.com/MustardSeedNetworks/trellis/commit/f1d8e28b3d75fbff543f5e4076b7ca7d8973d156))
* **deps:** update module golang.org/x/sys to v0.49.0 ([#788](https://github.com/MustardSeedNetworks/trellis/issues/788)) ([31d9f40](https://github.com/MustardSeedNetworks/trellis/commit/31d9f4053bc947747307158458ed143eb7db1cf5))
* **deps:** update module modernc.org/sqlite to v1.59.0 ([#564](https://github.com/MustardSeedNetworks/trellis/issues/564)) ([6f53c73](https://github.com/MustardSeedNetworks/trellis/commit/6f53c73179869d3bd7a3c9f8fb5912dd4f2c0d18))
* **deps:** update module modernc.org/sqlite to v1.60.0 ([#727](https://github.com/MustardSeedNetworks/trellis/issues/727)) ([79a6c66](https://github.com/MustardSeedNetworks/trellis/commit/79a6c66e5f4666608dfb37f555709f1873643fe8))
* **deps:** update module modernc.org/sqlite to v1.60.1 ([#730](https://github.com/MustardSeedNetworks/trellis/issues/730)) ([782cd75](https://github.com/MustardSeedNetworks/trellis/commit/782cd75d88ab9e01ee4643bc764f713c8d3ffd86))
* **import:** an AirMagnet AP placement is not addressed by its media type ([ca826c1](https://github.com/MustardSeedNetworks/trellis/commit/ca826c1dd132723ac62e7ce28a315f1f8d2e6520))
* **import:** import an AirMapper archive that has no .serial member ([#335](https://github.com/MustardSeedNetworks/trellis/issues/335)) ([086d316](https://github.com/MustardSeedNetworks/trellis/commit/086d316bcde55cb978a86e6889ad59af7c3e3c9a))
* **import:** read an AirMagnet file's row prefixes ([#329](https://github.com/MustardSeedNetworks/trellis/issues/329)) ([41393e6](https://github.com/MustardSeedNetworks/trellis/commit/41393e610aff2fe8f576278fc001511cee8fa8b2))
* **release:** publish releases as drafts until every asset is attached ([#749](https://github.com/MustardSeedNetworks/trellis/issues/749)) ([e43e4e5](https://github.com/MustardSeedNetworks/trellis/commit/e43e4e5d7303e908e7611c80259b22d72322d2b1)), closes [#748](https://github.com/MustardSeedNetworks/trellis/issues/748)
* **report:** label the swatches either side of the threshold step ([#596](https://github.com/MustardSeedNetworks/trellis/issues/596)) ([880b919](https://github.com/MustardSeedNetworks/trellis/commit/880b919ae77b6b6d9c83a27a94f659b1263a6a17)), closes [#571](https://github.com/MustardSeedNetworks/trellis/issues/571)
* **security:** replace gosec G703 suppressions with real path confinement ([#633](https://github.com/MustardSeedNetworks/trellis/issues/633)) ([90a0b21](https://github.com/MustardSeedNetworks/trellis/commit/90a0b2169218d1aad757ecad3b99b5806e6ca4a5)), closes [#632](https://github.com/MustardSeedNetworks/trellis/issues/632)
* **survey:** bound floor-plan pixels, not just bytes ([#416](https://github.com/MustardSeedNetworks/trellis/issues/416)) ([b9f0c78](https://github.com/MustardSeedNetworks/trellis/commit/b9f0c789b7c8a3243f3f1e03c3752c2524f8b10b))
* **survey:** bound the throughput test duration where it is accepted ([#482](https://github.com/MustardSeedNetworks/trellis/issues/482)) ([29d5755](https://github.com/MustardSeedNetworks/trellis/commit/29d5755d0fc52f2eee7727719cf7d0c16d810e5b)), closes [#470](https://github.com/MustardSeedNetworks/trellis/issues/470)
* **survey:** cap what one AirMapper archive entry may inflate to ([#272](https://github.com/MustardSeedNetworks/trellis/issues/272)) ([852bb0e](https://github.com/MustardSeedNetworks/trellis/commit/852bb0e2eacb1135578b080c04c2bc039e569da0)), closes [#271](https://github.com/MustardSeedNetworks/trellis/issues/271)
* **survey:** count measurements, not points, everywhere a person reads one ([#390](https://github.com/MustardSeedNetworks/trellis/issues/390)) ([b2da08d](https://github.com/MustardSeedNetworks/trellis/commit/b2da08d5dd541d59b43203a68d5ca939504e048f))
* **survey:** decode AirMapper 6 GHz channels per band ([#814](https://github.com/MustardSeedNetworks/trellis/issues/814)) ([e1ee42d](https://github.com/MustardSeedNetworks/trellis/commit/e1ee42d3b33bf641e311abe3afcc24cecb9bc304)), closes [#812](https://github.com/MustardSeedNetworks/trellis/issues/812)
* **survey:** derive coverage bands from the operator's threshold ([#510](https://github.com/MustardSeedNetworks/trellis/issues/510)) ([c587f17](https://github.com/MustardSeedNetworks/trellis/commit/c587f1770b5fba6e86b07261cd1bce4ff786ce4a)), closes [#475](https://github.com/MustardSeedNetworks/trellis/issues/475)
* **survey:** persist AP and client placements on their floor ([#822](https://github.com/MustardSeedNetworks/trellis/issues/822)) ([1093ff7](https://github.com/MustardSeedNetworks/trellis/commit/1093ff7baf0796365a6fadcd90f3a2358171cfeb)), closes [#821](https://github.com/MustardSeedNetworks/trellis/issues/821)
* **survey:** re-measure Gate G1 on AirMapper ground truth ([#374](https://github.com/MustardSeedNetworks/trellis/issues/374)) ([7c7375c](https://github.com/MustardSeedNetworks/trellis/commit/7c7375c0ed5e47568720c99e42636c910844097d))
* **survey:** refuse a floor plan that would strand the measurements on it ([#343](https://github.com/MustardSeedNetworks/trellis/issues/343)) ([2e5d742](https://github.com/MustardSeedNetworks/trellis/commit/2e5d7423e19c39b53d568fc48084d90a10cd2c14))
* **survey:** size sample markers by how close the readings lie ([#381](https://github.com/MustardSeedNetworks/trellis/issues/381)) ([c6d87b7](https://github.com/MustardSeedNetworks/trellis/commit/c6d87b7ffcd28a7199c1e45599353e4d15c68ba5))
* **theme:** paint native controls in the active theme's color scheme ([#762](https://github.com/MustardSeedNetworks/trellis/issues/762)) ([7ccab9a](https://github.com/MustardSeedNetworks/trellis/commit/7ccab9a47c1657f7b83e9371cac1516f4551847d)), closes [#761](https://github.com/MustardSeedNetworks/trellis/issues/761)
* **trellisd:** answer --version and --help instead of starting a daemon ([#699](https://github.com/MustardSeedNetworks/trellis/issues/699)) ([94ee197](https://github.com/MustardSeedNetworks/trellis/commit/94ee1973ca9674d3ccd160343718e5c0f5dc30bb)), closes [#698](https://github.com/MustardSeedNetworks/trellis/issues/698)
* **trellisd:** refuse a non-loopback TRELLIS_ADDR at startup ([#270](https://github.com/MustardSeedNetworks/trellis/issues/270)) ([0d2fbdb](https://github.com/MustardSeedNetworks/trellis/commit/0d2fbdb7f924c55fba82c650a2923f544a64a857))
* **trellisd:** supervise the capture goroutines and take the instance lock ([#538](https://github.com/MustardSeedNetworks/trellis/issues/538)) ([42c0a1d](https://github.com/MustardSeedNetworks/trellis/commit/42c0a1d70ccf3b1c9b6b0d19acc5dc438e3fd250))
* **ui:** add -strong pill text tokens measured on their own wash ([#594](https://github.com/MustardSeedNetworks/trellis/issues/594)) ([0f298ed](https://github.com/MustardSeedNetworks/trellis/commit/0f298ed1682b2e6f43535c944a9569e21564bf48))
* **ui:** adopt the canonical fleet theme and hue set C ([#504](https://github.com/MustardSeedNetworks/trellis/issues/504)) ([ca8d602](https://github.com/MustardSeedNetworks/trellis/commit/ca8d602b0ff380d49ec23eceb5e212048180f027)), closes [#479](https://github.com/MustardSeedNetworks/trellis/issues/479)
* **ui:** announce a refused floor plan and zoom the surface on ctrl+wheel ([#418](https://github.com/MustardSeedNetworks/trellis/issues/418)) ([fb3ecbd](https://github.com/MustardSeedNetworks/trellis/commit/fb3ecbd8cb86bf56679bd68c289616442e0be399)), closes [#17](https://github.com/MustardSeedNetworks/trellis/issues/17)
* **ui:** apply the dark palette that was defined and never used ([#483](https://github.com/MustardSeedNetworks/trellis/issues/483)) ([43c0f2a](https://github.com/MustardSeedNetworks/trellis/commit/43c0f2a57c2a71d8e9806987e081d1a15010ef9f)), closes [#472](https://github.com/MustardSeedNetworks/trellis/issues/472)
* **ui:** complete page help and accessible tooltips ([#497](https://github.com/MustardSeedNetworks/trellis/issues/497)) ([a9c1761](https://github.com/MustardSeedNetworks/trellis/commit/a9c17617fb08fdb876f9e63bccae7070d21bee4d))
* **ui:** desktop clarity and density pass ([#515](https://github.com/MustardSeedNetworks/trellis/issues/515)) ([#516](https://github.com/MustardSeedNetworks/trellis/issues/516)) ([270a632](https://github.com/MustardSeedNetworks/trellis/commit/270a63296ad8f9cb643c719063a55d07a684e09e))
* **ui:** label the Coverage key either side of the threshold step ([#648](https://github.com/MustardSeedNetworks/trellis/issues/648)) ([166608d](https://github.com/MustardSeedNetworks/trellis/commit/166608dc25d7920c929675e6eab02c2b66be418a)), closes [#602](https://github.com/MustardSeedNetworks/trellis/issues/602)
* **ui:** link form errors to their controls with aria-describedby ([#619](https://github.com/MustardSeedNetworks/trellis/issues/619)) ([20ddeae](https://github.com/MustardSeedNetworks/trellis/commit/20ddeae0d23fb5e0b721201b08b5ca69a6b07ea3)), closes [#478](https://github.com/MustardSeedNetworks/trellis/issues/478)
* **ui:** make the shell usable at phone width ([#487](https://github.com/MustardSeedNetworks/trellis/issues/487)) ([3e154e5](https://github.com/MustardSeedNetworks/trellis/commit/3e154e5fac1b6b1f9f9a2d5947b2cf33237b11f2)), closes [#473](https://github.com/MustardSeedNetworks/trellis/issues/473)
* **ui:** one RSSI ramp definition — delete the dead token set ([#512](https://github.com/MustardSeedNetworks/trellis/issues/512)) ([d2525dd](https://github.com/MustardSeedNetworks/trellis/commit/d2525dd9126f53cc4133eef5c088029b456febc4))
* **ui:** put the legend on screen with the map, and say what it plots ([#511](https://github.com/MustardSeedNetworks/trellis/issues/511)) ([a261447](https://github.com/MustardSeedNetworks/trellis/commit/a26144742b29fa4957776031605d3a768afd7563)), closes [#476](https://github.com/MustardSeedNetworks/trellis/issues/476)
* **ui:** re-copy canonical msn-shared.css with the status pill text tokens ([#605](https://github.com/MustardSeedNetworks/trellis/issues/605)) ([e7320cb](https://github.com/MustardSeedNetworks/trellis/commit/e7320cb77850d21c6dbdde72ea3fd27ad9906b4a)), closes [#604](https://github.com/MustardSeedNetworks/trellis/issues/604)
* **ui:** renew the session when an RPC is refused as unauthenticated ([#587](https://github.com/MustardSeedNetworks/trellis/issues/587)) ([74e6abc](https://github.com/MustardSeedNetworks/trellis/commit/74e6abcb8a658d162ccf40fd5e0ec1b4e1b5ec11)), closes [#586](https://github.com/MustardSeedNetworks/trellis/issues/586)
* **ui:** select a survey created while the first list is loading ([#742](https://github.com/MustardSeedNetworks/trellis/issues/742)) ([1d63531](https://github.com/MustardSeedNetworks/trellis/commit/1d63531d4a8a7a38ca871c516c1c5c2ab102957c)), closes [#739](https://github.com/MustardSeedNetworks/trellis/issues/739)
* **ui:** stop retrying an answer the daemon has already given ([#404](https://github.com/MustardSeedNetworks/trellis/issues/404)) ([509980a](https://github.com/MustardSeedNetworks/trellis/commit/509980ac4614c8aae13bfdc3938d105c0a153cc5)), closes [#389](https://github.com/MustardSeedNetworks/trellis/issues/389)
* **ui:** the rail lists only pages that exist, and a wrong address says so ([#350](https://github.com/MustardSeedNetworks/trellis/issues/350)) ([ac53e88](https://github.com/MustardSeedNetworks/trellis/commit/ac53e88993eb9058abdd86d2f047b1fe4fbac260))


### Performance Improvements

* **ci:** cache the buf binary instead of rebuilding it every run ([#397](https://github.com/MustardSeedNetworks/trellis/issues/397)) ([ad82f2f](https://github.com/MustardSeedNetworks/trellis/commit/ad82f2fd626c7d55bca31bbf8f96f9094155ed39)), closes [#194](https://github.com/MustardSeedNetworks/trellis/issues/194)
* **survey:** batch import writes and prepare point inserts once ([#687](https://github.com/MustardSeedNetworks/trellis/issues/687)) ([e901e62](https://github.com/MustardSeedNetworks/trellis/commit/e901e625916fd650b7da7740b9361423f27deaf1)), closes [#683](https://github.com/MustardSeedNetworks/trellis/issues/683)
* **survey:** weigh each heatmap cell's 12 nearest samples ([#714](https://github.com/MustardSeedNetworks/trellis/issues/714)) ([d5fc76e](https://github.com/MustardSeedNetworks/trellis/commit/d5fc76e9b6a244daf1d11ed6a30f9127be406079)), closes [#691](https://github.com/MustardSeedNetworks/trellis/issues/691)
* **survey:** weigh heatmap samples by squared distance across all CPUs ([#692](https://github.com/MustardSeedNetworks/trellis/issues/692)) ([bf6169a](https://github.com/MustardSeedNetworks/trellis/commit/bf6169a06df21066bf187d007de118d52ba1e8cf)), closes [#684](https://github.com/MustardSeedNetworks/trellis/issues/684)
* **ui:** load each page lazily so the entry chunk stops carrying all four ([#281](https://github.com/MustardSeedNetworks/trellis/issues/281)) ([6027252](https://github.com/MustardSeedNetworks/trellis/commit/6027252cb4832bac8daac748375af1d0434e260c))


### Code Refactoring

* **trellisd:** extract newMux and assert the auth composition ([#530](https://github.com/MustardSeedNetworks/trellis/issues/530)) ([2e72a54](https://github.com/MustardSeedNetworks/trellis/commit/2e72a54ea5b496173d4ba9527473052ad2339a9d))
* **ui:** type component props directly instead of FC&lt;&gt; ([#718](https://github.com/MustardSeedNetworks/trellis/issues/718)) ([3669119](https://github.com/MustardSeedNetworks/trellis/commit/36691197a3bf345abf01ce1b6e1ac5072b10cafb)), closes [#717](https://github.com/MustardSeedNetworks/trellis/issues/717)


### Documentation

* add a security policy that leads with the unauthenticated daemon ([#253](https://github.com/MustardSeedNetworks/trellis/issues/253)) ([ae6d9af](https://github.com/MustardSeedNetworks/trellis/commit/ae6d9afff0a23cc268316baeb36182a332d85863))
* add generated coverage ramp report sample ([#572](https://github.com/MustardSeedNetworks/trellis/issues/572)) ([b82a11d](https://github.com/MustardSeedNetworks/trellis/commit/b82a11d2d4a6e478e025ea3bf3cc39dd8843b420))
* **adr:** accept ADR-0010 on [#440](https://github.com/MustardSeedNetworks/trellis/issues/440)'s merge ([#469](https://github.com/MustardSeedNetworks/trellis/issues/469)) ([e69c594](https://github.com/MustardSeedNetworks/trellis/commit/e69c594f70e35e807f6c7a8a5ee3cbf9a94f25c1))
* **adr:** ADR-0010 — auth, TLS and CSRF gate a routable bind; ADR-0007's packaging stands ([#464](https://github.com/MustardSeedNetworks/trellis/issues/464)) ([3a2253a](https://github.com/MustardSeedNetworks/trellis/commit/3a2253a5e24840884d235a83e9639323bf9ab83e))
* **adr:** link the fleet API styles decision from the ADR index ([#709](https://github.com/MustardSeedNetworks/trellis/issues/709)) ([a1abf62](https://github.com/MustardSeedNetworks/trellis/commit/a1abf62af2ef65208f531adca70410154c9a0c53))
* **adr:** record the predictive model as core/rf on the CPU (ADR-0011) ([#824](https://github.com/MustardSeedNetworks/trellis/issues/824)) ([748dabb](https://github.com/MustardSeedNetworks/trellis/commit/748dabb10a710bdb33176460fd888bb8661ac9da)), closes [#823](https://github.com/MustardSeedNetworks/trellis/issues/823)
* correct the README status on Gate G1 and on monitor mode ([#459](https://github.com/MustardSeedNetworks/trellis/issues/459)) ([23db3d2](https://github.com/MustardSeedNetworks/trellis/commit/23db3d2e8619200a2c6ba760ab0d801fe3e2ed92))
* **g1:** record the owner's 2026-09-08 re-scope of Gate G1 ([#451](https://github.com/MustardSeedNetworks/trellis/issues/451)) ([465a53f](https://github.com/MustardSeedNetworks/trellis/commit/465a53f27c4f3148b225aa7a8d2e8a6cb0175b3a))
* **oracle:** EtherScope nXG live-view comparison for the Live page ([#601](https://github.com/MustardSeedNetworks/trellis/issues/601)) ([c20a3cf](https://github.com/MustardSeedNetworks/trellis/commit/c20a3cf8a39afbf8cf84827f3c0aa21939af9c9b))
* **oracle:** scope the width comparison to the one width the EtherScope printed ([#603](https://github.com/MustardSeedNetworks/trellis/issues/603)) ([2d4b014](https://github.com/MustardSeedNetworks/trellis/commit/2d4b014c15ffabaaaf7a42442ce00ed5e78d0cb4))
* reconcile CI.md with the pipeline it describes ([#255](https://github.com/MustardSeedNetworks/trellis/issues/255)) ([a165252](https://github.com/MustardSeedNetworks/trellis/commit/a16525279eb51c42abd2547173c55c7b041f01c0))
* **rf:** record Gate G1 against the Link-Live oracle — pass on surveyor-placed APs ([#813](https://github.com/MustardSeedNetworks/trellis/issues/813)) ([87b2326](https://github.com/MustardSeedNetworks/trellis/commit/87b2326ee85408cc5a5871daa9d56ecf454804ca))
* **roadmap:** bring the status table up to date ([#695](https://github.com/MustardSeedNetworks/trellis/issues/695)) ([0aec1a0](https://github.com/MustardSeedNetworks/trellis/commit/0aec1a030af59639315c0d7c90e3cd2db5c92d6c)), closes [#694](https://github.com/MustardSeedNetworks/trellis/issues/694)
* state what exists as of 2026-09-03 and the Seed/Trellis Wi-Fi decision ([#280](https://github.com/MustardSeedNetworks/trellis/issues/280)) ([dc4937c](https://github.com/MustardSeedNetworks/trellis/commit/dc4937c3460be6568466b523aae2979d87424724))
* **survey:** add the T-KILL walk script and walk-compare command ([#724](https://github.com/MustardSeedNetworks/trellis/issues/724)) ([2c5d20f](https://github.com/MustardSeedNetworks/trellis/commit/2c5d20ff3659705267cdb885aaf32be08431f02b)), closes [#723](https://github.com/MustardSeedNetworks/trellis/issues/723)
* **systemd:** record what the hardening block was measured to do ([#322](https://github.com/MustardSeedNetworks/trellis/issues/322)) ([cdd2117](https://github.com/MustardSeedNetworks/trellis/commit/cdd2117b272642b79cc0a62c2cd65d33f8e5d44d))


### Tests

* add browser coverage against the daemon-served UI ([#214](https://github.com/MustardSeedNetworks/trellis/issues/214)) ([d1334f2](https://github.com/MustardSeedNetworks/trellis/commit/d1334f2e146afe50a69176cbd83480f51f3e9ae5))
* **capture:** fail a cadence run that completed one scan ([#251](https://github.com/MustardSeedNetworks/trellis/issues/251)) ([1aff054](https://github.com/MustardSeedNetworks/trellis/commit/1aff0548f35fd89d0db9a1f033981b6b52b56e23))
* **e2e:** import, threshold and report journeys through the daemon ([#274](https://github.com/MustardSeedNetworks/trellis/issues/274)) ([90e8051](https://github.com/MustardSeedNetworks/trellis/commit/90e8051fa7b017ff1208ba28afab8a3bfc4550cb))
* **perf:** benchmark import, heatmap and coverage against the PRD budgets ([#685](https://github.com/MustardSeedNetworks/trellis/issues/685)) ([67527b3](https://github.com/MustardSeedNetworks/trellis/commit/67527b327f7cafd5ea09089453068fbe220a8696)), closes [#682](https://github.com/MustardSeedNetworks/trellis/issues/682)
* split survey tests and assert what ListSurveys returns ([#211](https://github.com/MustardSeedNetworks/trellis/issues/211)) ([d342e75](https://github.com/MustardSeedNetworks/trellis/commit/d342e75ce4a6ee2721e5907c2cf629dc5f3ebb65)), closes [#210](https://github.com/MustardSeedNetworks/trellis/issues/210)
* stop i18next debug logging in the test run ([#207](https://github.com/MustardSeedNetworks/trellis/issues/207)) ([d1abed0](https://github.com/MustardSeedNetworks/trellis/commit/d1abed0c2a061e9d5eba83c280a4376a592b38f9)), closes [#206](https://github.com/MustardSeedNetworks/trellis/issues/206)
* **survey:** assert heatmap and dead-zone values, not just non-nil ([#223](https://github.com/MustardSeedNetworks/trellis/issues/223)) ([8add777](https://github.com/MustardSeedNetworks/trellis/commit/8add777861730db3a5a669b60b550c06589759d8)), closes [#222](https://github.com/MustardSeedNetworks/trellis/issues/222)
* **survey:** cover the .SurveyResult decoder and stop its oracle self-disabling ([#230](https://github.com/MustardSeedNetworks/trellis/issues/230)) ([dec4d92](https://github.com/MustardSeedNetworks/trellis/commit/dec4d92c51db143579aeac896a647f10324a29aa)), closes [#229](https://github.com/MustardSeedNetworks/trellis/issues/229)
* **survey:** stop asserting a 0.2 ms scheduler timing in the walk test ([#462](https://github.com/MustardSeedNetworks/trellis/issues/462)) ([9bfba47](https://github.com/MustardSeedNetworks/trellis/commit/9bfba47103500dfa8e8b2cf5125f22fdfe789dfa)), closes [#460](https://github.com/MustardSeedNetworks/trellis/issues/460)
* **survey:** stop streaming 1.6 GB through zlib to build a pixel bomb ([#467](https://github.com/MustardSeedNetworks/trellis/issues/467)) ([5433dae](https://github.com/MustardSeedNetworks/trellis/commit/5433daeb7a90f2d3c164c0b83e408fdfad19a272)), closes [#463](https://github.com/MustardSeedNetworks/trellis/issues/463)
* turn off Node's unused webstorage global instead of warning per file ([#228](https://github.com/MustardSeedNetworks/trellis/issues/228)) ([a198a93](https://github.com/MustardSeedNetworks/trellis/commit/a198a931df4105236b115f9c5ca327d6db59b01b)), closes [#227](https://github.com/MustardSeedNetworks/trellis/issues/227)
* **ui:** cover the survey pages and gate frontend coverage ([#232](https://github.com/MustardSeedNetworks/trellis/issues/232)) ([9b7648e](https://github.com/MustardSeedNetworks/trellis/commit/9b7648e773589b0d5b94c11dc43c7489f882c3da))
* **ui:** measure Live with its table on screen, and allow declared scrollers ([#488](https://github.com/MustardSeedNetworks/trellis/issues/488)) ([f28a293](https://github.com/MustardSeedNetworks/trellis/commit/f28a29382535d6dffe619cdaab2bb7bc21c02914))


### Continuous Integration

* add the fleet markdown gate, changed-path filter and build verification ([#370](https://github.com/MustardSeedNetworks/trellis/issues/370)) ([92d086b](https://github.com/MustardSeedNetworks/trellis/commit/92d086ba32e0a0341417c0331f036577df264d2c))
* arm auto-merge on the release PR ([#309](https://github.com/MustardSeedNetworks/trellis/issues/309)) ([040cbd4](https://github.com/MustardSeedNetworks/trellis/commit/040cbd4c6937fd8759d1b03c5e3cfa0df926077a)), closes [#308](https://github.com/MustardSeedNetworks/trellis/issues/308)
* block on token discipline and add the Storybook interaction/a11y gate ([#275](https://github.com/MustardSeedNetworks/trellis/issues/275)) ([ee5a0bd](https://github.com/MustardSeedNetworks/trellis/commit/ee5a0bd179e381c28a8aec14946a35cda703d7d3)), closes [#145](https://github.com/MustardSeedNetworks/trellis/issues/145)
* bring security scanning to parity with the sibling repos ([#217](https://github.com/MustardSeedNetworks/trellis/issues/217)) ([701973b](https://github.com/MustardSeedNetworks/trellis/commit/701973bf3631b9182db2acda53b03f73c07f7c98)), closes [#216](https://github.com/MustardSeedNetworks/trellis/issues/216)
* collapse the file-size gate to one enforced limit ([#311](https://github.com/MustardSeedNetworks/trellis/issues/311)) ([94f04ac](https://github.com/MustardSeedNetworks/trellis/commit/94f04ac7e4c61c25ea2b2e6a5d566acf62b7de25)), closes [#310](https://github.com/MustardSeedNetworks/trellis/issues/310)
* collect Go coverage and enforce an anti-regression floor ([#236](https://github.com/MustardSeedNetworks/trellis/issues/236)) ([5cae57f](https://github.com/MustardSeedNetworks/trellis/commit/5cae57fbe4dd292c49f1198c9626a21cc144aa74)), closes [#235](https://github.com/MustardSeedNetworks/trellis/issues/235)
* **conformance:** pin ci-conformance to .github v1.14.0 ([#840](https://github.com/MustardSeedNetworks/trellis/issues/840)) ([8f423c9](https://github.com/MustardSeedNetworks/trellis/commit/8f423c900c48b1cd0676c9ce74728c5222bcc0b2)), closes [#839](https://github.com/MustardSeedNetworks/trellis/issues/839)
* **conformance:** pin the policy repo past the OIDC fix ([#628](https://github.com/MustardSeedNetworks/trellis/issues/628)) ([456eeb1](https://github.com/MustardSeedNetworks/trellis/commit/456eeb198553ae93dc01564f1357af78cd7fa9e5)), closes [#627](https://github.com/MustardSeedNetworks/trellis/issues/627)
* fail the build on open High CodeQL alerts ([#239](https://github.com/MustardSeedNetworks/trellis/issues/239)) ([cbfc530](https://github.com/MustardSeedNetworks/trellis/commit/cbfc53004904f6074b3c9169230f42c7c906fe0a)), closes [#238](https://github.com/MustardSeedNetworks/trellis/issues/238)
* gate workflow changes on actionlint and zizmor ([#292](https://github.com/MustardSeedNetworks/trellis/issues/292)) ([80303ea](https://github.com/MustardSeedNetworks/trellis/commit/80303ea20f0d774763bb2803694df5d05b706e28)), closes [#291](https://github.com/MustardSeedNetworks/trellis/issues/291)
* give each main commit its own concurrency group ([#279](https://github.com/MustardSeedNetworks/trellis/issues/279)) ([fd2b20b](https://github.com/MustardSeedNetworks/trellis/commit/fd2b20bb1a97c572ca52c613b6fc76f8a92c2bef)), closes [#278](https://github.com/MustardSeedNetworks/trellis/issues/278)
* give release-please's gh calls a repository ([#317](https://github.com/MustardSeedNetworks/trellis/issues/317)) ([cc044a7](https://github.com/MustardSeedNetworks/trellis/commit/cc044a7b3f55e95d8c47a19726f8144ae16ab2a8)), closes [#316](https://github.com/MustardSeedNetworks/trellis/issues/316)
* **i18n:** adopt the shared hardcoded-copy gate held at zero ([#645](https://github.com/MustardSeedNetworks/trellis/issues/645)) ([c5b4105](https://github.com/MustardSeedNetworks/trellis/commit/c5b4105bcb6eccb9c593566581f3e4086cf1f8ed)), closes [#644](https://github.com/MustardSeedNetworks/trellis/issues/644)
* **i18n:** move the shared copy gate to the tightened pin ([#712](https://github.com/MustardSeedNetworks/trellis/issues/712)) ([97efb78](https://github.com/MustardSeedNetworks/trellis/commit/97efb786fdda6a5584069ba7b8f6f8e20f3d1ce6))
* **layering:** gate Go packages to their ADR-0001 layer ([#662](https://github.com/MustardSeedNetworks/trellis/issues/662)) ([042951f](https://github.com/MustardSeedNetworks/trellis/commit/042951fa8dec91c0e92ba52ade27fa3438e4957c)), closes [#661](https://github.com/MustardSeedNetworks/trellis/issues/661)
* **license:** scan PRs only when a dependency manifest changes ([#846](https://github.com/MustardSeedNetworks/trellis/issues/846)) ([6ce937b](https://github.com/MustardSeedNetworks/trellis/commit/6ce937b1335d20bf16af9704c84820b3dd2fea0d)), closes [#845](https://github.com/MustardSeedNetworks/trellis/issues/845)
* make release builds reproducible ([#257](https://github.com/MustardSeedNetworks/trellis/issues/257)) ([34a3696](https://github.com/MustardSeedNetworks/trellis/commit/34a3696ed1f0693cc582c021bd1b394158db89aa))
* never cancel a CI run on main ([#260](https://github.com/MustardSeedNetworks/trellis/issues/260)) ([33c1595](https://github.com/MustardSeedNetworks/trellis/commit/33c1595e0cd78de1152ac760fb29bc2774ae9f4a))
* pin the dead-code analysis tools ([#244](https://github.com/MustardSeedNetworks/trellis/issues/244)) ([a8aaabb](https://github.com/MustardSeedNetworks/trellis/commit/a8aaabb99fa950e767626ec5f4bd98f2220cb407)), closes [#243](https://github.com/MustardSeedNetworks/trellis/issues/243)
* **release:** arm the release PR only after two merged PRs ([#453](https://github.com/MustardSeedNetworks/trellis/issues/453)) ([34839b3](https://github.com/MustardSeedNetworks/trellis/commit/34839b32d9911fcc3d04357c12c04fd37aa65839)), closes [#452](https://github.com/MustardSeedNetworks/trellis/issues/452)
* **release:** declare the artifacts each release publishes ([#707](https://github.com/MustardSeedNetworks/trellis/issues/707)) ([77d0af9](https://github.com/MustardSeedNetworks/trellis/commit/77d0af9626d0b7bc807664d6a2d9629a0cffa32c)), closes [#706](https://github.com/MustardSeedNetworks/trellis/issues/706)
* **release:** skip release-please while the release PR is queued ([#720](https://github.com/MustardSeedNetworks/trellis/issues/720)) ([b8acc41](https://github.com/MustardSeedNetworks/trellis/commit/b8acc4134d66df0aaf156ffdc4fe34cb0ef2e1c5))
* retry a failed main run once so a flake cannot hold a release ([#319](https://github.com/MustardSeedNetworks/trellis/issues/319)) ([4a4d3fa](https://github.com/MustardSeedNetworks/trellis/commit/4a4d3fabd18e7ebbb1bc9eccc3fbb001690aba4e))
* run the fleet phone-width gate against the built UI ([#577](https://github.com/MustardSeedNetworks/trellis/issues/577)) ([84f7381](https://github.com/MustardSeedNetworks/trellis/commit/84f7381f86cf0290665bafd94a15851ab250e214))
* run the pinned golangci-lint instead of whatever is on PATH ([#332](https://github.com/MustardSeedNetworks/trellis/issues/332)) ([53100c6](https://github.com/MustardSeedNetworks/trellis/commit/53100c645c430751953a4cb49913f73e56769efb))
* run the Windows and macOS backend jobs once per change, in the merge group ([#543](https://github.com/MustardSeedNetworks/trellis/issues/543)) ([d3d64f5](https://github.com/MustardSeedNetworks/trellis/commit/d3d64f5abb00aec9081c179fca7ba4bf3e891e73)), closes [#542](https://github.com/MustardSeedNetworks/trellis/issues/542)
* skip the golangci-lint action cache so lint reflects the tree ([#412](https://github.com/MustardSeedNetworks/trellis/issues/412)) ([959120f](https://github.com/MustardSeedNetworks/trellis/commit/959120ff1e30de081db7db7adf05a25a092662e4))
* stop checkout persisting credentials into the workspace ([#241](https://github.com/MustardSeedNetworks/trellis/issues/241)) ([58c12ea](https://github.com/MustardSeedNetworks/trellis/commit/58c12eaa79a6ddb2f722504dfd132043140b4411)), closes [#240](https://github.com/MustardSeedNetworks/trellis/issues/240)
* tell a registry outage apart from a vulnerability in npm audit ([#315](https://github.com/MustardSeedNetworks/trellis/issues/315)) ([84b7b91](https://github.com/MustardSeedNetworks/trellis/commit/84b7b91a6ab74d51221bb9fd852e3b3035ee3a24)), closes [#314](https://github.com/MustardSeedNetworks/trellis/issues/314)
* **ui:** gate variants on [@layer](https://github.com/layer) components classes ([#635](https://github.com/MustardSeedNetworks/trellis/issues/635)) ([ef9b869](https://github.com/MustardSeedNetworks/trellis/commit/ef9b869bf401cae6320f3623074069bb0bc1c0ba)), closes [#634](https://github.com/MustardSeedNetworks/trellis/issues/634)
* use the App Client ID instead of the deprecated app-id input ([#200](https://github.com/MustardSeedNetworks/trellis/issues/200)) ([42e30fb](https://github.com/MustardSeedNetworks/trellis/commit/42e30fbe1c1739ae34f524d6650dbf14f8bdfefe))
* wire the shared dependency-review gate into CI ([#288](https://github.com/MustardSeedNetworks/trellis/issues/288)) ([b2bd0d1](https://github.com/MustardSeedNetworks/trellis/commit/b2bd0d1924e10815b64df96f31d9ff2826211079)), closes [#287](https://github.com/MustardSeedNetworks/trellis/issues/287)
* **workflows:** stop PRs the merge queue keeps ejecting ([#848](https://github.com/MustardSeedNetworks/trellis/issues/848)) ([839a9ac](https://github.com/MustardSeedNetworks/trellis/commit/839a9acc731b3ef30d4b2b37016c20d628f4fefb)), closes [#847](https://github.com/MustardSeedNetworks/trellis/issues/847)


### Miscellaneous

* **auth,ci:** rate-limit refresh, gate generated-code drift, fix two stale comments ([#492](https://github.com/MustardSeedNetworks/trellis/issues/492)) ([88ae30e](https://github.com/MustardSeedNetworks/trellis/commit/88ae30ec0a3b9e9162d3e2db7327afe522e3b542))
* **deps:** lock file maintenance ([#197](https://github.com/MustardSeedNetworks/trellis/issues/197)) ([9714003](https://github.com/MustardSeedNetworks/trellis/commit/97140030ce28e981c57744e16e38921dd3367926))
* **deps:** lock file maintenance ([#198](https://github.com/MustardSeedNetworks/trellis/issues/198)) ([f736ceb](https://github.com/MustardSeedNetworks/trellis/commit/f736cebfef2c8f19f2123400d953c7523a448552))
* **deps:** lock file maintenance ([#202](https://github.com/MustardSeedNetworks/trellis/issues/202)) ([020d83e](https://github.com/MustardSeedNetworks/trellis/commit/020d83e60f3cffd0c8c60d5625963d9b6cfe720c))
* **deps:** lock file maintenance ([#204](https://github.com/MustardSeedNetworks/trellis/issues/204)) ([0b7b60d](https://github.com/MustardSeedNetworks/trellis/commit/0b7b60d13ff491dd0e2e2414e228ccd48098a36e))
* **deps:** lock file maintenance ([#208](https://github.com/MustardSeedNetworks/trellis/issues/208)) ([c7713bc](https://github.com/MustardSeedNetworks/trellis/commit/c7713bc3fabc3db81104fd3e471a3b0f2f6483fe))
* **deps:** lock file maintenance ([#220](https://github.com/MustardSeedNetworks/trellis/issues/220)) ([86ab845](https://github.com/MustardSeedNetworks/trellis/commit/86ab8457119708d531fc63fa75516d9a16873da7))
* **deps:** lock file maintenance ([#245](https://github.com/MustardSeedNetworks/trellis/issues/245)) ([2f31550](https://github.com/MustardSeedNetworks/trellis/commit/2f315500c9b5abb49fc0281f35746f1969207b1f))
* **deps:** lock file maintenance ([#269](https://github.com/MustardSeedNetworks/trellis/issues/269)) ([9d2a90c](https://github.com/MustardSeedNetworks/trellis/commit/9d2a90cb0f3cb0a83b981af5bd7c7dcafbd2df7c))
* **deps:** lock file maintenance ([#277](https://github.com/MustardSeedNetworks/trellis/issues/277)) ([4a9201d](https://github.com/MustardSeedNetworks/trellis/commit/4a9201dea54e10f6e352a046e8c2145dcc81ddd0))
* **deps:** lock file maintenance ([#285](https://github.com/MustardSeedNetworks/trellis/issues/285)) ([7ddf706](https://github.com/MustardSeedNetworks/trellis/commit/7ddf706a47398a078b79b80f6f3d8c2cda0e43a8))
* **deps:** lock file maintenance ([#289](https://github.com/MustardSeedNetworks/trellis/issues/289)) ([ea39da0](https://github.com/MustardSeedNetworks/trellis/commit/ea39da0764b3fb10ea5ad41d2a44b6b710a3b355))
* **deps:** lock file maintenance ([#293](https://github.com/MustardSeedNetworks/trellis/issues/293)) ([63d842c](https://github.com/MustardSeedNetworks/trellis/commit/63d842c1da579a00563900d9e05e477f078e85a5))
* **deps:** lock file maintenance ([#302](https://github.com/MustardSeedNetworks/trellis/issues/302)) ([1061e00](https://github.com/MustardSeedNetworks/trellis/commit/1061e007e18795d37964eba7badcf2c791ea4a72))
* **deps:** lock file maintenance ([#336](https://github.com/MustardSeedNetworks/trellis/issues/336)) ([109f2f7](https://github.com/MustardSeedNetworks/trellis/commit/109f2f7496ce1c526c9a1f072f7b7d4699b689ed))
* **deps:** lock file maintenance ([#364](https://github.com/MustardSeedNetworks/trellis/issues/364)) ([aee24da](https://github.com/MustardSeedNetworks/trellis/commit/aee24dae20154d6d039ebc1cfca465e63ad43256))
* **deps:** lock file maintenance ([#371](https://github.com/MustardSeedNetworks/trellis/issues/371)) ([d960f51](https://github.com/MustardSeedNetworks/trellis/commit/d960f5184d263d3afdeb4ec37901b234c0757d4c))
* **deps:** lock file maintenance ([#376](https://github.com/MustardSeedNetworks/trellis/issues/376)) ([04cc968](https://github.com/MustardSeedNetworks/trellis/commit/04cc968e4da171fc0df475dca849c41a8ebab592))
* **deps:** lock file maintenance ([#379](https://github.com/MustardSeedNetworks/trellis/issues/379)) ([4caa5c2](https://github.com/MustardSeedNetworks/trellis/commit/4caa5c28d987c4656a912dddf3504757c0ceac95))
* **deps:** lock file maintenance ([#385](https://github.com/MustardSeedNetworks/trellis/issues/385)) ([7e2f45b](https://github.com/MustardSeedNetworks/trellis/commit/7e2f45b85cf7fffd5e7dc996fe24be34b57ba25e))
* **deps:** lock file maintenance ([#407](https://github.com/MustardSeedNetworks/trellis/issues/407)) ([d46c0f2](https://github.com/MustardSeedNetworks/trellis/commit/d46c0f24c9e2b44c722f0694adab95bba46aa909))
* **deps:** lock file maintenance ([#411](https://github.com/MustardSeedNetworks/trellis/issues/411)) ([d35f166](https://github.com/MustardSeedNetworks/trellis/commit/d35f1669a7b953f2fe64aaa076e2691a1502b600))
* **deps:** lock file maintenance ([#423](https://github.com/MustardSeedNetworks/trellis/issues/423)) ([cf5af1c](https://github.com/MustardSeedNetworks/trellis/commit/cf5af1c9d9bf73ac34a026f1b0c88f288b15658a))
* **deps:** lock file maintenance ([#425](https://github.com/MustardSeedNetworks/trellis/issues/425)) ([5bbd247](https://github.com/MustardSeedNetworks/trellis/commit/5bbd2476a3005ded3c269c9c28661f0516684525))
* **deps:** lock file maintenance ([#430](https://github.com/MustardSeedNetworks/trellis/issues/430)) ([1c17252](https://github.com/MustardSeedNetworks/trellis/commit/1c17252eea0e0a0b220a9dd0a2e9ba0b3a78164e))
* **deps:** lock file maintenance ([#433](https://github.com/MustardSeedNetworks/trellis/issues/433)) ([dbdcb97](https://github.com/MustardSeedNetworks/trellis/commit/dbdcb977d1257b7e53ba0544ce8604b9fc7a4727))
* **deps:** lock file maintenance ([#435](https://github.com/MustardSeedNetworks/trellis/issues/435)) ([c6678a5](https://github.com/MustardSeedNetworks/trellis/commit/c6678a5bfcc2b524ddbab297bd33abae32cc450c))
* **deps:** lock file maintenance ([#437](https://github.com/MustardSeedNetworks/trellis/issues/437)) ([f828d03](https://github.com/MustardSeedNetworks/trellis/commit/f828d03fc99bf042f04eaca6b9f52557c75c24da))
* **deps:** lock file maintenance ([#443](https://github.com/MustardSeedNetworks/trellis/issues/443)) ([6a0187c](https://github.com/MustardSeedNetworks/trellis/commit/6a0187ced6819c78ccb0bf4767b4d1ed22d59e2e))
* **deps:** lock file maintenance ([#449](https://github.com/MustardSeedNetworks/trellis/issues/449)) ([287075e](https://github.com/MustardSeedNetworks/trellis/commit/287075e2fd749eeb8ef4b79522dfa3ccc834eb21))
* **deps:** lock file maintenance ([#457](https://github.com/MustardSeedNetworks/trellis/issues/457)) ([ff98bda](https://github.com/MustardSeedNetworks/trellis/commit/ff98bdab32c10de6e6acf0df56963877c1b189c5))
* **deps:** lock file maintenance ([#466](https://github.com/MustardSeedNetworks/trellis/issues/466)) ([b1cfb30](https://github.com/MustardSeedNetworks/trellis/commit/b1cfb30b6ea21a0504c5436aa813e9bf814c5907))
* **deps:** lock file maintenance ([#490](https://github.com/MustardSeedNetworks/trellis/issues/490)) ([9a25801](https://github.com/MustardSeedNetworks/trellis/commit/9a25801b5d987c3d1b5fc0502b53f9ed909e1042))
* **deps:** lock file maintenance ([#495](https://github.com/MustardSeedNetworks/trellis/issues/495)) ([d5ec16c](https://github.com/MustardSeedNetworks/trellis/commit/d5ec16c0567cf80d00e19f196c3db7bfebe81064))
* **deps:** lock file maintenance ([#499](https://github.com/MustardSeedNetworks/trellis/issues/499)) ([b185e5f](https://github.com/MustardSeedNetworks/trellis/commit/b185e5fc26886932cbf1d94750ecd6563a3b8a24))
* **deps:** lock file maintenance ([#507](https://github.com/MustardSeedNetworks/trellis/issues/507)) ([7e8f315](https://github.com/MustardSeedNetworks/trellis/commit/7e8f315314c1e25607845cb2b564e5cd410d51da))
* **deps:** lock file maintenance ([#513](https://github.com/MustardSeedNetworks/trellis/issues/513)) ([1712dd0](https://github.com/MustardSeedNetworks/trellis/commit/1712dd06ae086fb51475519f458a1157e44e6875))
* **deps:** lock file maintenance ([#518](https://github.com/MustardSeedNetworks/trellis/issues/518)) ([ac4fcf1](https://github.com/MustardSeedNetworks/trellis/commit/ac4fcf184a5208d49b7d0eab7df4849ecaec16e5))
* **deps:** lock file maintenance ([#526](https://github.com/MustardSeedNetworks/trellis/issues/526)) ([2182478](https://github.com/MustardSeedNetworks/trellis/commit/218247814930cd2a4f71859feaf693621c98067a))
* **deps:** lock file maintenance ([#529](https://github.com/MustardSeedNetworks/trellis/issues/529)) ([e4691a6](https://github.com/MustardSeedNetworks/trellis/commit/e4691a6446e7235da38151a1eaa2dcbac01c725c))
* **deps:** lock file maintenance ([#534](https://github.com/MustardSeedNetworks/trellis/issues/534)) ([1355e8d](https://github.com/MustardSeedNetworks/trellis/commit/1355e8d2f94af42c41cb486723894e91ba81fa02))
* **deps:** lock file maintenance ([#539](https://github.com/MustardSeedNetworks/trellis/issues/539)) ([530d759](https://github.com/MustardSeedNetworks/trellis/commit/530d759bfc737db75b8777163b2840a5909fbdba))
* **deps:** lock file maintenance ([#549](https://github.com/MustardSeedNetworks/trellis/issues/549)) ([5532858](https://github.com/MustardSeedNetworks/trellis/commit/5532858f04b93c0e3794e56a10ab7b8a3d8b0c3b))
* **deps:** lock file maintenance ([#554](https://github.com/MustardSeedNetworks/trellis/issues/554)) ([f26cb23](https://github.com/MustardSeedNetworks/trellis/commit/f26cb2344b18da95ef4018f276c1c5a0f86d07f2))
* **deps:** lock file maintenance ([#556](https://github.com/MustardSeedNetworks/trellis/issues/556)) ([9fa4434](https://github.com/MustardSeedNetworks/trellis/commit/9fa4434a3c3d646d487798af26733025ae8059fd))
* **deps:** lock file maintenance ([#559](https://github.com/MustardSeedNetworks/trellis/issues/559)) ([04824db](https://github.com/MustardSeedNetworks/trellis/commit/04824db3fc8a63d2bbba99c5e48bb36a3954ab48))
* **deps:** lock file maintenance ([#562](https://github.com/MustardSeedNetworks/trellis/issues/562)) ([7353022](https://github.com/MustardSeedNetworks/trellis/commit/73530226e31abbea96b629bc3e11225a73ea3381))
* **deps:** lock file maintenance ([#565](https://github.com/MustardSeedNetworks/trellis/issues/565)) ([516286c](https://github.com/MustardSeedNetworks/trellis/commit/516286c76c4528043b29a032c95ae94b3b981878))
* **deps:** lock file maintenance ([#568](https://github.com/MustardSeedNetworks/trellis/issues/568)) ([4fbdcc7](https://github.com/MustardSeedNetworks/trellis/commit/4fbdcc797c134e286305955d8763a46ad646617a))
* **deps:** lock file maintenance ([#574](https://github.com/MustardSeedNetworks/trellis/issues/574)) ([3031701](https://github.com/MustardSeedNetworks/trellis/commit/3031701290c99ae15c9afea8a0444c2fb28611ce))
* **deps:** lock file maintenance ([#580](https://github.com/MustardSeedNetworks/trellis/issues/580)) ([eee1f7d](https://github.com/MustardSeedNetworks/trellis/commit/eee1f7d1a8da967d40fd9fb5bbc0902a60ab6080))
* **deps:** lock file maintenance ([#591](https://github.com/MustardSeedNetworks/trellis/issues/591)) ([1bc2a84](https://github.com/MustardSeedNetworks/trellis/commit/1bc2a84b2bdf103adc6f7166ca32e7bc84b8fd65))
* **deps:** lock file maintenance ([#599](https://github.com/MustardSeedNetworks/trellis/issues/599)) ([65fc41d](https://github.com/MustardSeedNetworks/trellis/commit/65fc41d1a5d70f6349a1a30bff8dde00b39854b2))
* **deps:** lock file maintenance ([#608](https://github.com/MustardSeedNetworks/trellis/issues/608)) ([0bb6fe5](https://github.com/MustardSeedNetworks/trellis/commit/0bb6fe5099034ce59396fe9324f3191e407172f0))
* **deps:** lock file maintenance ([#613](https://github.com/MustardSeedNetworks/trellis/issues/613)) ([5261f29](https://github.com/MustardSeedNetworks/trellis/commit/5261f294055800938da7a4088aa8646a133b14ec))
* **deps:** lock file maintenance ([#617](https://github.com/MustardSeedNetworks/trellis/issues/617)) ([84894db](https://github.com/MustardSeedNetworks/trellis/commit/84894db17f798edf209047a362600af8cbb57c0f))
* **deps:** lock file maintenance ([#620](https://github.com/MustardSeedNetworks/trellis/issues/620)) ([465b5a1](https://github.com/MustardSeedNetworks/trellis/commit/465b5a1945e6044df77435d6c09b60ed362cbe69))
* **deps:** lock file maintenance ([#625](https://github.com/MustardSeedNetworks/trellis/issues/625)) ([af64ee0](https://github.com/MustardSeedNetworks/trellis/commit/af64ee0b29b3d52509ebff00249ae8c888904571))
* **deps:** lock file maintenance ([#646](https://github.com/MustardSeedNetworks/trellis/issues/646)) ([b4d56e1](https://github.com/MustardSeedNetworks/trellis/commit/b4d56e10ef38914d1b5c818a24134337322c53df))
* **deps:** lock file maintenance ([#650](https://github.com/MustardSeedNetworks/trellis/issues/650)) ([2689352](https://github.com/MustardSeedNetworks/trellis/commit/2689352d4ee39e1ef5c21b14b90f4f04807595cb))
* **deps:** lock file maintenance ([#654](https://github.com/MustardSeedNetworks/trellis/issues/654)) ([48ccb1a](https://github.com/MustardSeedNetworks/trellis/commit/48ccb1aaf67d6a74c51dc1828e209845be862e20))
* **deps:** lock file maintenance ([#656](https://github.com/MustardSeedNetworks/trellis/issues/656)) ([319bbda](https://github.com/MustardSeedNetworks/trellis/commit/319bbda8506ccf2a645c149e17602c20ca601f4e))
* **deps:** lock file maintenance ([#657](https://github.com/MustardSeedNetworks/trellis/issues/657)) ([af720ba](https://github.com/MustardSeedNetworks/trellis/commit/af720ba5ad139c3729231ab20f261be5ff04d1d7))
* **deps:** lock file maintenance ([#663](https://github.com/MustardSeedNetworks/trellis/issues/663)) ([9be8c08](https://github.com/MustardSeedNetworks/trellis/commit/9be8c08f2f5f47cf877daea7661c41e77f2b8d19))
* **deps:** lock file maintenance ([#665](https://github.com/MustardSeedNetworks/trellis/issues/665)) ([df2e2b7](https://github.com/MustardSeedNetworks/trellis/commit/df2e2b7a112641c6c892ec90589ac13ca15171b6))
* **deps:** lock file maintenance ([#675](https://github.com/MustardSeedNetworks/trellis/issues/675)) ([f9a59a9](https://github.com/MustardSeedNetworks/trellis/commit/f9a59a9ac0ba66ed1742e7ae98ffc84c482599bd))
* **deps:** lock file maintenance ([#681](https://github.com/MustardSeedNetworks/trellis/issues/681)) ([6db6aff](https://github.com/MustardSeedNetworks/trellis/commit/6db6aff003ce332a9226c9657b6c9f1146283307))
* **deps:** lock file maintenance ([#688](https://github.com/MustardSeedNetworks/trellis/issues/688)) ([7dd3020](https://github.com/MustardSeedNetworks/trellis/commit/7dd30201806f7cd7acca5a30c58becfa9eb6fdd7))
* **deps:** lock file maintenance ([#689](https://github.com/MustardSeedNetworks/trellis/issues/689)) ([c88f6b5](https://github.com/MustardSeedNetworks/trellis/commit/c88f6b5cc754d7634e8932223c4f9cab912a9151))
* **deps:** lock file maintenance ([#693](https://github.com/MustardSeedNetworks/trellis/issues/693)) ([5fa3088](https://github.com/MustardSeedNetworks/trellis/commit/5fa3088f4cbb07f05d85322046aa688e82ef6e66))
* **deps:** lock file maintenance ([#715](https://github.com/MustardSeedNetworks/trellis/issues/715)) ([803a8d6](https://github.com/MustardSeedNetworks/trellis/commit/803a8d6c44a2b00cc297c029347de8d73e505d58))
* **deps:** lock file maintenance ([#725](https://github.com/MustardSeedNetworks/trellis/issues/725)) ([a233282](https://github.com/MustardSeedNetworks/trellis/commit/a2332821317cd83a22b04906d85791e930cf1951))
* **deps:** lock file maintenance ([#729](https://github.com/MustardSeedNetworks/trellis/issues/729)) ([b7c2db6](https://github.com/MustardSeedNetworks/trellis/commit/b7c2db6f9ec8485e47cbbe4dd903829f40521209))
* **deps:** lock file maintenance ([#741](https://github.com/MustardSeedNetworks/trellis/issues/741)) ([113ac86](https://github.com/MustardSeedNetworks/trellis/commit/113ac860db6eaec0afeaf76d4a3a1adfb81c6fab))
* **deps:** lock file maintenance ([#747](https://github.com/MustardSeedNetworks/trellis/issues/747)) ([ebdf9a2](https://github.com/MustardSeedNetworks/trellis/commit/ebdf9a2d3ea78c6823aa45b2004b8bd8f6c2f1c9))
* **deps:** lock file maintenance ([#752](https://github.com/MustardSeedNetworks/trellis/issues/752)) ([bc68c9c](https://github.com/MustardSeedNetworks/trellis/commit/bc68c9cc1b98c457df9081a023c7d47ae7abc482))
* **deps:** lock file maintenance ([#755](https://github.com/MustardSeedNetworks/trellis/issues/755)) ([6311be6](https://github.com/MustardSeedNetworks/trellis/commit/6311be6dfbf522ec62b24350997d91c8249f6b06))
* **deps:** lock file maintenance ([#757](https://github.com/MustardSeedNetworks/trellis/issues/757)) ([6488d05](https://github.com/MustardSeedNetworks/trellis/commit/6488d05ccf2597a58a044a8fdbb74b3015d0fe24))
* **deps:** lock file maintenance ([#766](https://github.com/MustardSeedNetworks/trellis/issues/766)) ([2a1caae](https://github.com/MustardSeedNetworks/trellis/commit/2a1caae71b9c790cdc51a45697f8af84153844ae))
* **deps:** lock file maintenance ([#774](https://github.com/MustardSeedNetworks/trellis/issues/774)) ([ebfe068](https://github.com/MustardSeedNetworks/trellis/commit/ebfe0684877f9a298d337d46c061b9e4d1eb0129))
* **deps:** lock file maintenance ([#776](https://github.com/MustardSeedNetworks/trellis/issues/776)) ([be510de](https://github.com/MustardSeedNetworks/trellis/commit/be510de77a34811560f522668ea6df8281094286))
* **deps:** lock file maintenance ([#780](https://github.com/MustardSeedNetworks/trellis/issues/780)) ([a4812c8](https://github.com/MustardSeedNetworks/trellis/commit/a4812c85e53f235031a2afc21a562d012300321d))
* **deps:** lock file maintenance ([#782](https://github.com/MustardSeedNetworks/trellis/issues/782)) ([aefe711](https://github.com/MustardSeedNetworks/trellis/commit/aefe711f8913eb41b6fab3b307e671c9f5f4b846))
* **deps:** lock file maintenance ([#783](https://github.com/MustardSeedNetworks/trellis/issues/783)) ([cb1e219](https://github.com/MustardSeedNetworks/trellis/commit/cb1e2195e464b24f3ba54d1c507b161e8b3fcdf1))
* **deps:** lock file maintenance ([#789](https://github.com/MustardSeedNetworks/trellis/issues/789)) ([0421ed2](https://github.com/MustardSeedNetworks/trellis/commit/0421ed2ed18d1413b5721a6c0470ac5766c6d0f6))
* **deps:** lock file maintenance ([#791](https://github.com/MustardSeedNetworks/trellis/issues/791)) ([67a0f7d](https://github.com/MustardSeedNetworks/trellis/commit/67a0f7dc94978000962f660ab241277b34ddd718))
* **deps:** lock file maintenance ([#794](https://github.com/MustardSeedNetworks/trellis/issues/794)) ([8ed136f](https://github.com/MustardSeedNetworks/trellis/commit/8ed136ff2978c17938aae5efba07ecec04b9628a))
* **deps:** lock file maintenance ([#798](https://github.com/MustardSeedNetworks/trellis/issues/798)) ([5e50c1e](https://github.com/MustardSeedNetworks/trellis/commit/5e50c1ed9126fe2fbef4fac09abd54c33832bdc9))
* **deps:** lock file maintenance ([#800](https://github.com/MustardSeedNetworks/trellis/issues/800)) ([14b5033](https://github.com/MustardSeedNetworks/trellis/commit/14b503398df3bb21a55c5426366db867c40f4ff0))
* **deps:** lock file maintenance ([#801](https://github.com/MustardSeedNetworks/trellis/issues/801)) ([623873a](https://github.com/MustardSeedNetworks/trellis/commit/623873ac87e502d0588c1a1d06db063432194e9f))
* **deps:** lock file maintenance ([#804](https://github.com/MustardSeedNetworks/trellis/issues/804)) ([dd2a301](https://github.com/MustardSeedNetworks/trellis/commit/dd2a3018693cefecfc19a6459d95a6916a4df145))
* **deps:** lock file maintenance ([#805](https://github.com/MustardSeedNetworks/trellis/issues/805)) ([d3fb4aa](https://github.com/MustardSeedNetworks/trellis/commit/d3fb4aa3eb7523e878c3ffe3fe63902954087bae))
* **deps:** lock file maintenance ([#808](https://github.com/MustardSeedNetworks/trellis/issues/808)) ([b7d3920](https://github.com/MustardSeedNetworks/trellis/commit/b7d39209aab8f7e5710088a6395a39388d8e467e))
* **deps:** lock file maintenance ([#809](https://github.com/MustardSeedNetworks/trellis/issues/809)) ([b8bdb59](https://github.com/MustardSeedNetworks/trellis/commit/b8bdb59f8098d9a236879933d577611d7f68839a))
* **deps:** lock file maintenance ([#819](https://github.com/MustardSeedNetworks/trellis/issues/819)) ([81edc99](https://github.com/MustardSeedNetworks/trellis/commit/81edc99ef5ee56d93965eda9cff05a08e88da4cf))
* **deps:** lock file maintenance ([#827](https://github.com/MustardSeedNetworks/trellis/issues/827)) ([7a9896b](https://github.com/MustardSeedNetworks/trellis/commit/7a9896bbc9be8127297c2cd50fed018cf79df17f))
* **deps:** lock file maintenance ([#829](https://github.com/MustardSeedNetworks/trellis/issues/829)) ([47afa63](https://github.com/MustardSeedNetworks/trellis/commit/47afa631ee725abf70c47d592d3b66368e69498a))
* **deps:** lock file maintenance ([#838](https://github.com/MustardSeedNetworks/trellis/issues/838)) ([79808b6](https://github.com/MustardSeedNetworks/trellis/commit/79808b66c65ee9f3afdc84136858eb560db4c4a3))
* **deps:** migrate the UI test stack to vitest 5 ([#736](https://github.com/MustardSeedNetworks/trellis/issues/736)) ([979961f](https://github.com/MustardSeedNetworks/trellis/commit/979961fe8cb9e0f5f071e26108e07e8e04f801aa)), closes [#735](https://github.com/MustardSeedNetworks/trellis/issues/735)
* **deps:** update actions/setup-node action to v7.1.0 ([#816](https://github.com/MustardSeedNetworks/trellis/issues/816)) ([044fc8c](https://github.com/MustardSeedNetworks/trellis/commit/044fc8c92e9192582e42230828970bdc888f7660))
* **deps:** update dependency @babel/core to v8.0.5 ([#527](https://github.com/MustardSeedNetworks/trellis/issues/527)) ([1c1ce40](https://github.com/MustardSeedNetworks/trellis/commit/1c1ce405f36fe552174e7df122c39cc54bde7b27))
* **deps:** update dependency @babel/core to v8.0.6 ([#615](https://github.com/MustardSeedNetworks/trellis/issues/615)) ([f4ab314](https://github.com/MustardSeedNetworks/trellis/commit/f4ab314da2d1b5e73014b40d475de83ffd8251f6))
* **deps:** update dependency @babel/core to v8.0.7 ([#796](https://github.com/MustardSeedNetworks/trellis/issues/796)) ([f3af4d5](https://github.com/MustardSeedNetworks/trellis/commit/f3af4d590af53feb14589a74e04fede06f7c2d64))
* **deps:** update dependency @biomejs/biome to v2.5.11 ([#249](https://github.com/MustardSeedNetworks/trellis/issues/249)) ([644d81f](https://github.com/MustardSeedNetworks/trellis/commit/644d81f8f9b946649958dfc5e1633dc2b78b58fe))
* **deps:** update dependency @biomejs/biome to v2.5.11 ([#265](https://github.com/MustardSeedNetworks/trellis/issues/265)) ([09189a2](https://github.com/MustardSeedNetworks/trellis/commit/09189a2fb00ec3e8eea80fee2ab190c0f5cb133c))
* **deps:** update dependency @biomejs/biome to v2.5.11 ([#276](https://github.com/MustardSeedNetworks/trellis/issues/276)) ([ffdc941](https://github.com/MustardSeedNetworks/trellis/commit/ffdc9412825e9b76dbd8a0e59a1f384f3c6c6f44))
* **deps:** update dependency @biomejs/biome to v2.5.12 ([#334](https://github.com/MustardSeedNetworks/trellis/issues/334)) ([56f1aac](https://github.com/MustardSeedNetworks/trellis/commit/56f1aac120e8e6eba79b8273a7b722dd0bebd024))
* **deps:** update dependency @biomejs/biome to v2.5.12 ([#367](https://github.com/MustardSeedNetworks/trellis/issues/367)) ([7e02ee0](https://github.com/MustardSeedNetworks/trellis/commit/7e02ee04f73266ccbbec2e53fe973b56a4356009))
* **deps:** update dependency @biomejs/biome to v2.5.13 ([#441](https://github.com/MustardSeedNetworks/trellis/issues/441)) ([3de27b3](https://github.com/MustardSeedNetworks/trellis/commit/3de27b326290528f55b0b65a677f6a7b616f9863))
* **deps:** update dependency @biomejs/biome to v2.5.14 ([#548](https://github.com/MustardSeedNetworks/trellis/issues/548)) ([99c3dba](https://github.com/MustardSeedNetworks/trellis/commit/99c3dbaba5f430e79afc4240a81afe3ca15118ff))
* **deps:** update dependency @biomejs/biome to v2.5.15 ([#744](https://github.com/MustardSeedNetworks/trellis/issues/744)) ([44c3c54](https://github.com/MustardSeedNetworks/trellis/commit/44c3c5475493270464613d9916c24b001901de6f))
* **deps:** update dependency @bufbuild/protoc-gen-es to v2.16.0 ([#731](https://github.com/MustardSeedNetworks/trellis/issues/731)) ([9f0ad4e](https://github.com/MustardSeedNetworks/trellis/commit/9f0ad4e4f73f206d27536fc95ef86c7bfa4e1118))
* **deps:** update dependency @rolldown/plugin-babel to v0.2.4 ([#445](https://github.com/MustardSeedNetworks/trellis/issues/445)) ([42473c3](https://github.com/MustardSeedNetworks/trellis/commit/42473c3cad651d2f0c59e92fdded748b7fdda0ff))
* **deps:** update dependency @testing-library/dom to v10.4.2 ([#558](https://github.com/MustardSeedNetworks/trellis/issues/558)) ([b78d8a7](https://github.com/MustardSeedNetworks/trellis/commit/b78d8a727d6e3aefcbfccd7727902fabcf702375))
* **deps:** update dependency @testing-library/react to v16.3.3 ([#246](https://github.com/MustardSeedNetworks/trellis/issues/246)) ([98a0e33](https://github.com/MustardSeedNetworks/trellis/commit/98a0e339bed83a825efabfaf4e3d75f479bd7d94))
* **deps:** update dependency @types/node to v26.4.0 ([#234](https://github.com/MustardSeedNetworks/trellis/issues/234)) ([ca3d06d](https://github.com/MustardSeedNetworks/trellis/commit/ca3d06d6c1afe63777de409ec1fdb42f44356b8f))
* **deps:** update dependency @types/node to v26.6.2 ([#624](https://github.com/MustardSeedNetworks/trellis/issues/624)) ([2b48322](https://github.com/MustardSeedNetworks/trellis/commit/2b48322078500185dcfe1de7934d32bec752dd00))
* **deps:** update dependency @types/node to v26.6.3 ([#667](https://github.com/MustardSeedNetworks/trellis/issues/667)) ([cec0eda](https://github.com/MustardSeedNetworks/trellis/commit/cec0edabbe9d396da07ff841c59be96da721ae12))
* **deps:** update dependency @types/node to v26.6.4 ([#756](https://github.com/MustardSeedNetworks/trellis/issues/756)) ([6c8c0a1](https://github.com/MustardSeedNetworks/trellis/commit/6c8c0a103a31ad38bde5f13e9919b06c914f920d))
* **deps:** update dependency @vitejs/plugin-react to v6.1.1 ([#297](https://github.com/MustardSeedNetworks/trellis/issues/297)) ([33a2c3b](https://github.com/MustardSeedNetworks/trellis/commit/33a2c3bc1d16fd568638b0aaf0c1edcd498da05b))
* **deps:** update dependency @vitejs/plugin-react to v6.1.2 ([#778](https://github.com/MustardSeedNetworks/trellis/issues/778)) ([ccfe979](https://github.com/MustardSeedNetworks/trellis/commit/ccfe9799280ed89a93119ba7b0e65811f9606fa3))
* **deps:** update dependency axe-core to v4.14.0 ([#781](https://github.com/MustardSeedNetworks/trellis/issues/781)) ([31fe25d](https://github.com/MustardSeedNetworks/trellis/commit/31fe25de27b46af163acd731283e686c5a850d21))
* **deps:** update dependency jsdom to v30.1.0 ([#590](https://github.com/MustardSeedNetworks/trellis/issues/590)) ([4708f36](https://github.com/MustardSeedNetworks/trellis/commit/4708f36588c64523be239ecf658707ddc1021421))
* **deps:** update dependency jsdom to v30.1.1 ([#642](https://github.com/MustardSeedNetworks/trellis/issues/642)) ([c4ffab0](https://github.com/MustardSeedNetworks/trellis/commit/c4ffab030811e3eb28038ba1ef287a5d12b87dc1))
* **deps:** update dependency jsdom to v30.1.2 ([#775](https://github.com/MustardSeedNetworks/trellis/issues/775)) ([c3c6dc6](https://github.com/MustardSeedNetworks/trellis/commit/c3c6dc6afb232deef14e07ff1baf3808195aa624))
* **deps:** update dependency markdownlint-cli2 to v0.23.3 ([#579](https://github.com/MustardSeedNetworks/trellis/issues/579)) ([1e7160a](https://github.com/MustardSeedNetworks/trellis/commit/1e7160aa0960c56e5546b45f41c5b38a91dedd76))
* **deps:** update dependency postcss to v8.5.28 ([#427](https://github.com/MustardSeedNetworks/trellis/issues/427)) ([e2c5de8](https://github.com/MustardSeedNetworks/trellis/commit/e2c5de8f72ec37440282390df3bb728abc55a0f4))
* **deps:** update dependency postcss to v8.5.29 ([#779](https://github.com/MustardSeedNetworks/trellis/issues/779)) ([b37eaae](https://github.com/MustardSeedNetworks/trellis/commit/b37eaae9fdbd26657e4b7ea58deebf21015e7292))
* **deps:** update dependency vite to v8.3.1 ([#651](https://github.com/MustardSeedNetworks/trellis/issues/651)) ([f2869ef](https://github.com/MustardSeedNetworks/trellis/commit/f2869efbb1b9530add42b679782b4f6fd1cef818))
* **deps:** update dependency vite to v8.3.2 ([#753](https://github.com/MustardSeedNetworks/trellis/issues/753)) ([082c9bc](https://github.com/MustardSeedNetworks/trellis/commit/082c9bcbad6316a621c32787234144cd5414a7b9))
* **deps:** update dependency vite to v8.3.3 ([#785](https://github.com/MustardSeedNetworks/trellis/issues/785)) ([af72782](https://github.com/MustardSeedNetworks/trellis/commit/af7278267d7d588e6e71de6c6ca865c1c3529d6b))
* **deps:** update dependency vite to v8.3.4 ([#825](https://github.com/MustardSeedNetworks/trellis/issues/825)) ([15fcdfb](https://github.com/MustardSeedNetworks/trellis/commit/15fcdfbbb608e37ff3e585053d7c22837773924e))
* **deps:** update frontend toolchain ([#583](https://github.com/MustardSeedNetworks/trellis/issues/583)) ([b66afe2](https://github.com/MustardSeedNetworks/trellis/commit/b66afe2067c4b1c9d78924fc3055b6cf12e37583))
* **deps:** update frontend toolchain ([#767](https://github.com/MustardSeedNetworks/trellis/issues/767)) ([aa4a915](https://github.com/MustardSeedNetworks/trellis/commit/aa4a9151744edc779fb51d34552a72fd7d6705bb))
* **deps:** update frontend toolchain to v1.64.0 ([#807](https://github.com/MustardSeedNetworks/trellis/issues/807)) ([ee29d4b](https://github.com/MustardSeedNetworks/trellis/commit/ee29d4bdaea9c43abb39c6d19799d47cbff26619))
* **deps:** update github actions ([#201](https://github.com/MustardSeedNetworks/trellis/issues/201)) ([5182b55](https://github.com/MustardSeedNetworks/trellis/commit/5182b55e16d1315a380863af2ca9dadc53f1e7d5))
* **deps:** update github actions ([#797](https://github.com/MustardSeedNetworks/trellis/issues/797)) ([9b40323](https://github.com/MustardSeedNetworks/trellis/commit/9b40323b39ec48c3379b1d4caa1c41cf181645d0))
* **deps:** update github/codeql-action action to v4.38.0 ([#505](https://github.com/MustardSeedNetworks/trellis/issues/505)) ([e885c02](https://github.com/MustardSeedNetworks/trellis/commit/e885c02917d3b080ddddb19577a5763e652a0c97))
* **deps:** update github/codeql-action action to v4.38.1 ([#616](https://github.com/MustardSeedNetworks/trellis/issues/616)) ([5199741](https://github.com/MustardSeedNetworks/trellis/commit/5199741d14328f9596e79f90799d50d90c7cbd66))
* **deps:** update github/codeql-action action to v4.38.2 ([#652](https://github.com/MustardSeedNetworks/trellis/issues/652)) ([d5b1569](https://github.com/MustardSeedNetworks/trellis/commit/d5b15697791704a80f7bc5d44a4f186df47c0aed))
* **deps:** update github/codeql-action action to v4.38.3 ([#826](https://github.com/MustardSeedNetworks/trellis/issues/826)) ([c543649](https://github.com/MustardSeedNetworks/trellis/commit/c543649c64851e6f9db7cb99f64403b778bd2290))
* **deps:** update goreleaser/goreleaser-cross docker tag to v1.27.1 ([#421](https://github.com/MustardSeedNetworks/trellis/issues/421)) ([a934622](https://github.com/MustardSeedNetworks/trellis/commit/a934622b19d61bb093ef182db69f98f2faf738dd))
* **deps:** update module github.com/bufbuild/buf/cmd/buf to v1.73.0 ([#545](https://github.com/MustardSeedNetworks/trellis/issues/545)) ([ff078a0](https://github.com/MustardSeedNetworks/trellis/commit/ff078a098469676a6c363319c868db9dca51238a))
* **deps:** update mustardseednetworks/.github action to v1.11.0 ([#346](https://github.com/MustardSeedNetworks/trellis/issues/346)) ([bcba45f](https://github.com/MustardSeedNetworks/trellis/commit/bcba45f675b1dfbe50d6ab20c93f62a55acb5a63))
* **deps:** update mustardseednetworks/.github action to v1.12.0 ([#384](https://github.com/MustardSeedNetworks/trellis/issues/384)) ([553f104](https://github.com/MustardSeedNetworks/trellis/commit/553f104148af9ed469b27454efdee71c9b310225))
* **deps:** update mustardseednetworks/.github action to v1.13.0 ([#410](https://github.com/MustardSeedNetworks/trellis/issues/410)) ([9ae6aaf](https://github.com/MustardSeedNetworks/trellis/commit/9ae6aafdda36de1534a87f0ebca966aaaa4ed411))
* **deps:** update node.js to v26.11.1 ([#793](https://github.com/MustardSeedNetworks/trellis/issues/793)) ([472a3d1](https://github.com/MustardSeedNetworks/trellis/commit/472a3d1e07d7833da4f0da01e03908faf1955c7a))
* **deps:** update node.js to v26.8.2 ([#494](https://github.com/MustardSeedNetworks/trellis/issues/494)) ([1fcd5af](https://github.com/MustardSeedNetworks/trellis/commit/1fcd5af289cbe4ee7dbcc9319b8145401c178d0a))
* **deps:** update node.js to v26.9.0 ([#573](https://github.com/MustardSeedNetworks/trellis/issues/573)) ([dbc9116](https://github.com/MustardSeedNetworks/trellis/commit/dbc9116ea0f76489bd2d91188bae552ce769d15c))
* **deps:** update npm to v12.2.0 ([#746](https://github.com/MustardSeedNetworks/trellis/issues/746)) ([83dfce7](https://github.com/MustardSeedNetworks/trellis/commit/83dfce720eb952e2dca18d58de3b06b6d129af74))
* **deps:** update pre-commit hook davidanson/markdownlint-cli2 to v0.23.3 ([#637](https://github.com/MustardSeedNetworks/trellis/issues/637)) ([0e4360c](https://github.com/MustardSeedNetworks/trellis/commit/0e4360cfed5ea84ac6ea4bfd258c9d6a8e286828))
* **deps:** update protoc-gen-es to v2.15.0 ([#569](https://github.com/MustardSeedNetworks/trellis/issues/569)) ([06db01d](https://github.com/MustardSeedNetworks/trellis/commit/06db01d69a30499c156cbf8f3aebe747ca7439e8))
* **deps:** update storybook monorepo to v10.6.0 ([#422](https://github.com/MustardSeedNetworks/trellis/issues/422)) ([c4c3d1c](https://github.com/MustardSeedNetworks/trellis/commit/c4c3d1c8a03d6825ff04fa99beb143d077f95418))
* **deps:** update storybook monorepo to v10.6.1 ([#733](https://github.com/MustardSeedNetworks/trellis/issues/733)) ([7e75488](https://github.com/MustardSeedNetworks/trellis/commit/7e75488a1cab096a1a79b3ac5b646038700c199f))
* **main:** release 0.10.0 ([#844](https://github.com/MustardSeedNetworks/trellis/issues/844)) ([891499c](https://github.com/MustardSeedNetworks/trellis/commit/891499c77ba964447e80f027720abd7e4cc77c28))
* **main:** release 0.2.10 ([#203](https://github.com/MustardSeedNetworks/trellis/issues/203)) ([4b083e9](https://github.com/MustardSeedNetworks/trellis/commit/4b083e92e84c9aa3918418b84004289b422583a6))
* **main:** release 0.2.100 ([#636](https://github.com/MustardSeedNetworks/trellis/issues/636)) ([2bd6514](https://github.com/MustardSeedNetworks/trellis/commit/2bd65141e790a4a1c240e6e5c2d61b8117a8cebf))
* **main:** release 0.2.101 ([#641](https://github.com/MustardSeedNetworks/trellis/issues/641)) ([f1bfa6f](https://github.com/MustardSeedNetworks/trellis/commit/f1bfa6f5e1e9c53dacc7f3f5d6a45438e51b53a2))
* **main:** release 0.2.102 ([#643](https://github.com/MustardSeedNetworks/trellis/issues/643)) ([684691e](https://github.com/MustardSeedNetworks/trellis/commit/684691ec1ba977e8665766a226771d5718080c28))
* **main:** release 0.2.103 ([#647](https://github.com/MustardSeedNetworks/trellis/issues/647)) ([c5eb573](https://github.com/MustardSeedNetworks/trellis/commit/c5eb57317af99f8073f6e59c8dcc93db6ffc7298))
* **main:** release 0.2.104 ([#649](https://github.com/MustardSeedNetworks/trellis/issues/649)) ([ae9941f](https://github.com/MustardSeedNetworks/trellis/commit/ae9941fd2d18b2082b3c33f26d9741ce8307d0e6))
* **main:** release 0.2.105 ([#655](https://github.com/MustardSeedNetworks/trellis/issues/655)) ([7160a5e](https://github.com/MustardSeedNetworks/trellis/commit/7160a5e0a0a77d9e4d056f272061b3275743c257))
* **main:** release 0.2.11 ([#205](https://github.com/MustardSeedNetworks/trellis/issues/205)) ([ab60bcd](https://github.com/MustardSeedNetworks/trellis/commit/ab60bcd2f81a141f146a26d865aec6f4d603c48b))
* **main:** release 0.2.12 ([#209](https://github.com/MustardSeedNetworks/trellis/issues/209)) ([d4d587d](https://github.com/MustardSeedNetworks/trellis/commit/d4d587dabbac48fff037df194541a3c6f5bc7ca3))
* **main:** release 0.2.13 ([#215](https://github.com/MustardSeedNetworks/trellis/issues/215)) ([ecfa1e0](https://github.com/MustardSeedNetworks/trellis/commit/ecfa1e04aabbe487e7332e3c4113d14ad6afebb8))
* **main:** release 0.2.14 ([#219](https://github.com/MustardSeedNetworks/trellis/issues/219)) ([8f35193](https://github.com/MustardSeedNetworks/trellis/commit/8f35193b1dbbd6a462e424907d3872d9eb606ee8))
* **main:** release 0.2.15 ([#221](https://github.com/MustardSeedNetworks/trellis/issues/221)) ([887199a](https://github.com/MustardSeedNetworks/trellis/commit/887199ae9334535298c787508e90887e48e95042))
* **main:** release 0.2.16 ([#224](https://github.com/MustardSeedNetworks/trellis/issues/224)) ([1c5536d](https://github.com/MustardSeedNetworks/trellis/commit/1c5536d42034694b38ce4f70dd91fc9c3da96878))
* **main:** release 0.2.17 ([#226](https://github.com/MustardSeedNetworks/trellis/issues/226)) ([35dd91d](https://github.com/MustardSeedNetworks/trellis/commit/35dd91d33ecacbc4af3a229e90fac66572e74048))
* **main:** release 0.2.18 ([#261](https://github.com/MustardSeedNetworks/trellis/issues/261)) ([4714795](https://github.com/MustardSeedNetworks/trellis/commit/4714795a6fc45187c34e98bb916887d56af7a2f4))
* **main:** release 0.2.19 ([#266](https://github.com/MustardSeedNetworks/trellis/issues/266)) ([d4f4abc](https://github.com/MustardSeedNetworks/trellis/commit/d4f4abceba18654e513407820916771a4cec64a5))
* **main:** release 0.2.20 ([#307](https://github.com/MustardSeedNetworks/trellis/issues/307)) ([1db84ad](https://github.com/MustardSeedNetworks/trellis/commit/1db84adb5b3426f1e48aeb348bca782415dac5d6))
* **main:** release 0.2.21 ([#313](https://github.com/MustardSeedNetworks/trellis/issues/313)) ([1b1f5e3](https://github.com/MustardSeedNetworks/trellis/commit/1b1f5e3cdc35014e1c93de91c3a737218109e955))
* **main:** release 0.2.22 ([#321](https://github.com/MustardSeedNetworks/trellis/issues/321)) ([c9152ce](https://github.com/MustardSeedNetworks/trellis/commit/c9152ce6326177890351cc50173d54dc5d833754))
* **main:** release 0.2.23 ([#323](https://github.com/MustardSeedNetworks/trellis/issues/323)) ([d8a7738](https://github.com/MustardSeedNetworks/trellis/commit/d8a773859652132ffe6fa6ed11e83b875d69f8e0))
* **main:** release 0.2.24 ([#327](https://github.com/MustardSeedNetworks/trellis/issues/327)) ([32552c5](https://github.com/MustardSeedNetworks/trellis/commit/32552c5b6da5a52a17fbb85d8db762c6981f09d5))
* **main:** release 0.2.25 ([#330](https://github.com/MustardSeedNetworks/trellis/issues/330)) ([d989b61](https://github.com/MustardSeedNetworks/trellis/commit/d989b61c496b9b3068961fc496c5b69c36d9f8cb))
* **main:** release 0.2.26 ([#333](https://github.com/MustardSeedNetworks/trellis/issues/333)) ([9f77e5b](https://github.com/MustardSeedNetworks/trellis/commit/9f77e5bdfcd804f4a9f8f5897ea4b72459b5ea90))
* **main:** release 0.2.27 ([#349](https://github.com/MustardSeedNetworks/trellis/issues/349)) ([654107e](https://github.com/MustardSeedNetworks/trellis/commit/654107ebc5a9af1128345bef559f132b3075738b))
* **main:** release 0.2.28 ([#351](https://github.com/MustardSeedNetworks/trellis/issues/351)) ([812233a](https://github.com/MustardSeedNetworks/trellis/commit/812233a5d0b5d9458fd3f66355d13b28970227e6))
* **main:** release 0.2.29 ([#353](https://github.com/MustardSeedNetworks/trellis/issues/353)) ([28172a4](https://github.com/MustardSeedNetworks/trellis/commit/28172a4b7d83d6c7749757db2501accf88fe67e1))
* **main:** release 0.2.30 ([#355](https://github.com/MustardSeedNetworks/trellis/issues/355)) ([9f41a10](https://github.com/MustardSeedNetworks/trellis/commit/9f41a102eefb3b8804fc4481dd371674715c7336))
* **main:** release 0.2.31 ([#360](https://github.com/MustardSeedNetworks/trellis/issues/360)) ([76b2d4d](https://github.com/MustardSeedNetworks/trellis/commit/76b2d4d650bf64da833fe195a20b540de464894c))
* **main:** release 0.2.32 ([#365](https://github.com/MustardSeedNetworks/trellis/issues/365)) ([304b207](https://github.com/MustardSeedNetworks/trellis/commit/304b20754ece1ae75cafa1bda387e447495fe00a))
* **main:** release 0.2.33 ([#368](https://github.com/MustardSeedNetworks/trellis/issues/368)) ([2215364](https://github.com/MustardSeedNetworks/trellis/commit/221536419e6ff647711d2b1885e2e193c67cd873))
* **main:** release 0.2.34 ([#373](https://github.com/MustardSeedNetworks/trellis/issues/373)) ([ce70c09](https://github.com/MustardSeedNetworks/trellis/commit/ce70c09bb328dfce36c5924e240acb04862d73f2))
* **main:** release 0.2.35 ([#378](https://github.com/MustardSeedNetworks/trellis/issues/378)) ([eb32676](https://github.com/MustardSeedNetworks/trellis/commit/eb3267654a86ea834f2965f34bf35d4ec54495fa))
* **main:** release 0.2.36 ([#380](https://github.com/MustardSeedNetworks/trellis/issues/380)) ([5fac8d3](https://github.com/MustardSeedNetworks/trellis/commit/5fac8d3f787e408c762e61227b1dab9c44266eb9))
* **main:** release 0.2.37 ([#382](https://github.com/MustardSeedNetworks/trellis/issues/382)) ([ad5fa35](https://github.com/MustardSeedNetworks/trellis/commit/ad5fa3531a3acb9066711594c2ff075071f844ad))
* **main:** release 0.2.38 ([#386](https://github.com/MustardSeedNetworks/trellis/issues/386)) ([1c75830](https://github.com/MustardSeedNetworks/trellis/commit/1c75830db92db23f970e20c1755f005f3da60217))
* **main:** release 0.2.39 ([#391](https://github.com/MustardSeedNetworks/trellis/issues/391)) ([582583a](https://github.com/MustardSeedNetworks/trellis/commit/582583af3d8747d0fc368ad74779c4f55b3c7284))
* **main:** release 0.2.40 ([#394](https://github.com/MustardSeedNetworks/trellis/issues/394)) ([5bae487](https://github.com/MustardSeedNetworks/trellis/commit/5bae4879313e4483724e41e6654d856d89dcccdf))
* **main:** release 0.2.41 ([#398](https://github.com/MustardSeedNetworks/trellis/issues/398)) ([fb6ae98](https://github.com/MustardSeedNetworks/trellis/commit/fb6ae9851d70bb2147b5d5d38f8e518525f5fec9))
* **main:** release 0.2.42 ([#401](https://github.com/MustardSeedNetworks/trellis/issues/401)) ([a48eb90](https://github.com/MustardSeedNetworks/trellis/commit/a48eb9025c2db3f1bb1b5a61a5e4e31f35ac1529))
* **main:** release 0.2.43 ([#403](https://github.com/MustardSeedNetworks/trellis/issues/403)) ([bfc43bb](https://github.com/MustardSeedNetworks/trellis/commit/bfc43bb601b08e8186a090b6c00eb8a2cfc8ee85))
* **main:** release 0.2.44 ([#406](https://github.com/MustardSeedNetworks/trellis/issues/406)) ([1d06bba](https://github.com/MustardSeedNetworks/trellis/commit/1d06bba55d1f2922783367e0d4257afbde048df1))
* **main:** release 0.2.45 ([#408](https://github.com/MustardSeedNetworks/trellis/issues/408)) ([5e891a8](https://github.com/MustardSeedNetworks/trellis/commit/5e891a8d5ee2e01eb82b0c5b7ad39c04bd1af7ba))
* **main:** release 0.2.46 ([#415](https://github.com/MustardSeedNetworks/trellis/issues/415)) ([90a2871](https://github.com/MustardSeedNetworks/trellis/commit/90a2871e9c1102599a3b10d288a31ea32e8e5a18))
* **main:** release 0.2.47 ([#417](https://github.com/MustardSeedNetworks/trellis/issues/417)) ([ee6f417](https://github.com/MustardSeedNetworks/trellis/commit/ee6f41709e935f29140304ba163c46a6a09b4136))
* **main:** release 0.2.48 ([#420](https://github.com/MustardSeedNetworks/trellis/issues/420)) ([8e83310](https://github.com/MustardSeedNetworks/trellis/commit/8e833106e8d0b0933dd5c49eca9ba7dd08a304d2))
* **main:** release 0.2.49 ([#424](https://github.com/MustardSeedNetworks/trellis/issues/424)) ([f102452](https://github.com/MustardSeedNetworks/trellis/commit/f1024523d7d6c3c829e99b683bc09076e841ba46))
* **main:** release 0.2.50 ([#426](https://github.com/MustardSeedNetworks/trellis/issues/426)) ([01a456b](https://github.com/MustardSeedNetworks/trellis/commit/01a456bfdf09a18ca6b77dad6968f928625b59d4))
* **main:** release 0.2.51 ([#431](https://github.com/MustardSeedNetworks/trellis/issues/431)) ([b05d148](https://github.com/MustardSeedNetworks/trellis/commit/b05d1489704133ebce0c4147fe9c7f067c81a7d2))
* **main:** release 0.2.52 ([#434](https://github.com/MustardSeedNetworks/trellis/issues/434)) ([dc9476f](https://github.com/MustardSeedNetworks/trellis/commit/dc9476f5de868da6e723d8b8991b9e0f90d6f21f))
* **main:** release 0.2.53 ([#436](https://github.com/MustardSeedNetworks/trellis/issues/436)) ([731b66f](https://github.com/MustardSeedNetworks/trellis/commit/731b66f1a704b34ae2bce6f75dd7e468bd28d9df))
* **main:** release 0.2.54 ([#438](https://github.com/MustardSeedNetworks/trellis/issues/438)) ([cec7b1a](https://github.com/MustardSeedNetworks/trellis/commit/cec7b1ab5af85711c56608d23098b4b8b95f9669))
* **main:** release 0.2.55 ([#442](https://github.com/MustardSeedNetworks/trellis/issues/442)) ([fe41844](https://github.com/MustardSeedNetworks/trellis/commit/fe418443a9891d72a7fdd0ed7a23bacdf171c805))
* **main:** release 0.2.56 ([#444](https://github.com/MustardSeedNetworks/trellis/issues/444)) ([27cbca0](https://github.com/MustardSeedNetworks/trellis/commit/27cbca0ec29216f3eed5099452b0a88ab70e867b))
* **main:** release 0.2.57 ([#446](https://github.com/MustardSeedNetworks/trellis/issues/446)) ([0105386](https://github.com/MustardSeedNetworks/trellis/commit/01053861c7fec51e1940a66d9181c30e9e725523))
* **main:** release 0.2.58 ([#450](https://github.com/MustardSeedNetworks/trellis/issues/450)) ([7677143](https://github.com/MustardSeedNetworks/trellis/commit/76771439c56a928a3851e2c6f54a77a7d311da59))
* **main:** release 0.2.59 ([#454](https://github.com/MustardSeedNetworks/trellis/issues/454)) ([d933cdb](https://github.com/MustardSeedNetworks/trellis/commit/d933cdbbe3491d1243abab39eddecd683a96d059))
* **main:** release 0.2.60 ([#456](https://github.com/MustardSeedNetworks/trellis/issues/456)) ([3e40593](https://github.com/MustardSeedNetworks/trellis/commit/3e4059378addd3b60e7f0ff9cb03674d8228ca62))
* **main:** release 0.2.61 ([#461](https://github.com/MustardSeedNetworks/trellis/issues/461)) ([cb7353f](https://github.com/MustardSeedNetworks/trellis/commit/cb7353f56edaf52b0bd2ccd938f38e2c98e1fe16))
* **main:** release 0.2.62 ([#465](https://github.com/MustardSeedNetworks/trellis/issues/465)) ([4c854c7](https://github.com/MustardSeedNetworks/trellis/commit/4c854c762e9c3cb3b2c61c53e4d07c032c56ba51))
* **main:** release 0.2.63 ([#468](https://github.com/MustardSeedNetworks/trellis/issues/468)) ([0bc2e79](https://github.com/MustardSeedNetworks/trellis/commit/0bc2e79130694ece2e0a40e86c091e45aeaf52e2))
* **main:** release 0.2.64 ([#480](https://github.com/MustardSeedNetworks/trellis/issues/480)) ([6101215](https://github.com/MustardSeedNetworks/trellis/commit/6101215d1dd8e6858d98c8fd785b31cf66589adc))
* **main:** release 0.2.65 ([#486](https://github.com/MustardSeedNetworks/trellis/issues/486)) ([3a86ba2](https://github.com/MustardSeedNetworks/trellis/commit/3a86ba237da4e8edb6f59f6f368f3958b7250813))
* **main:** release 0.2.66 ([#491](https://github.com/MustardSeedNetworks/trellis/issues/491)) ([c86815a](https://github.com/MustardSeedNetworks/trellis/commit/c86815a89365e1e0ae9acf169ff6405547362ef8))
* **main:** release 0.2.67 ([#493](https://github.com/MustardSeedNetworks/trellis/issues/493)) ([64902d4](https://github.com/MustardSeedNetworks/trellis/commit/64902d458c6b8001de47a072784d52c59533c279))
* **main:** release 0.2.68 ([#496](https://github.com/MustardSeedNetworks/trellis/issues/496)) ([0541932](https://github.com/MustardSeedNetworks/trellis/commit/054193243999cef9fed5c915de552be366c752a0))
* **main:** release 0.2.69 ([#498](https://github.com/MustardSeedNetworks/trellis/issues/498)) ([03d6fb7](https://github.com/MustardSeedNetworks/trellis/commit/03d6fb70a5485ad2d523d36713fce7351561d5e5))
* **main:** release 0.2.70 ([#500](https://github.com/MustardSeedNetworks/trellis/issues/500)) ([4dabc61](https://github.com/MustardSeedNetworks/trellis/commit/4dabc612acea01fe8ea16518c0a62eb5d3e980df))
* **main:** release 0.2.71 ([#506](https://github.com/MustardSeedNetworks/trellis/issues/506)) ([aced6ae](https://github.com/MustardSeedNetworks/trellis/commit/aced6ae1348ccf5f348bd2cebcbc7e8373a535ba))
* **main:** release 0.2.72 ([#508](https://github.com/MustardSeedNetworks/trellis/issues/508)) ([813b281](https://github.com/MustardSeedNetworks/trellis/commit/813b281c3eb54a0c9272a3555faa1957d577b47f))
* **main:** release 0.2.73 ([#514](https://github.com/MustardSeedNetworks/trellis/issues/514)) ([2171545](https://github.com/MustardSeedNetworks/trellis/commit/2171545226d4637477a5ac518123ed429dd23842))
* **main:** release 0.2.74 ([#519](https://github.com/MustardSeedNetworks/trellis/issues/519)) ([9e31ebc](https://github.com/MustardSeedNetworks/trellis/commit/9e31ebcd9e16e6b06e5268a6230cfca6a876d212))
* **main:** release 0.2.75 ([#528](https://github.com/MustardSeedNetworks/trellis/issues/528)) ([69ed779](https://github.com/MustardSeedNetworks/trellis/commit/69ed77979f616107ab8adad6354a8895da1d029f))
* **main:** release 0.2.76 ([#531](https://github.com/MustardSeedNetworks/trellis/issues/531)) ([a3deb50](https://github.com/MustardSeedNetworks/trellis/commit/a3deb50cdc1e7c9bd8d6c8d009bda4a63ce1319d))
* **main:** release 0.2.77 ([#535](https://github.com/MustardSeedNetworks/trellis/issues/535)) ([4481584](https://github.com/MustardSeedNetworks/trellis/commit/4481584b324b53215402ae96cac249097e56b900))
* **main:** release 0.2.78 ([#537](https://github.com/MustardSeedNetworks/trellis/issues/537)) ([6ba06e7](https://github.com/MustardSeedNetworks/trellis/commit/6ba06e7b53905692eb271847eb3f5216b972fb97))
* **main:** release 0.2.79 ([#541](https://github.com/MustardSeedNetworks/trellis/issues/541)) ([e79af24](https://github.com/MustardSeedNetworks/trellis/commit/e79af24b85c3f89bfcb56a76e8d40105b9563c0a))
* **main:** release 0.2.80 ([#547](https://github.com/MustardSeedNetworks/trellis/issues/547)) ([ac3aa9c](https://github.com/MustardSeedNetworks/trellis/commit/ac3aa9cae9eb658a8d75dc88cac474fef4c38a41))
* **main:** release 0.2.81 ([#550](https://github.com/MustardSeedNetworks/trellis/issues/550)) ([a577482](https://github.com/MustardSeedNetworks/trellis/commit/a57748215cc6f93dfced07f46f34fdaae60b7d27))
* **main:** release 0.2.82 ([#553](https://github.com/MustardSeedNetworks/trellis/issues/553)) ([2ec190a](https://github.com/MustardSeedNetworks/trellis/commit/2ec190a83811b775bf3ae372bdb969157136372d))
* **main:** release 0.2.83 ([#557](https://github.com/MustardSeedNetworks/trellis/issues/557)) ([46ee5a0](https://github.com/MustardSeedNetworks/trellis/commit/46ee5a07aa5d010e9b62fa8f532847d863770e38))
* **main:** release 0.2.84 ([#560](https://github.com/MustardSeedNetworks/trellis/issues/560)) ([12e2a88](https://github.com/MustardSeedNetworks/trellis/commit/12e2a889e5d02414bba482b823ca91e094361bd9))
* **main:** release 0.2.85 ([#563](https://github.com/MustardSeedNetworks/trellis/issues/563)) ([cedf77d](https://github.com/MustardSeedNetworks/trellis/commit/cedf77d2da106c9cb40c6847b94c064f74b3b475))
* **main:** release 0.2.86 ([#570](https://github.com/MustardSeedNetworks/trellis/issues/570)) ([50b0fbb](https://github.com/MustardSeedNetworks/trellis/commit/50b0fbbc3c7e60f23d17bf6f704f788fd11d4a71))
* **main:** release 0.2.87 ([#575](https://github.com/MustardSeedNetworks/trellis/issues/575)) ([a0f9ecb](https://github.com/MustardSeedNetworks/trellis/commit/a0f9ecbb30872b2bdd59eaacf1f5e7b4e1be5bc9))
* **main:** release 0.2.88 ([#582](https://github.com/MustardSeedNetworks/trellis/issues/582)) ([24d533a](https://github.com/MustardSeedNetworks/trellis/commit/24d533a91f6e65bcb95dfb405e48279bd97e49c9))
* **main:** release 0.2.89 ([#589](https://github.com/MustardSeedNetworks/trellis/issues/589)) ([aabc01d](https://github.com/MustardSeedNetworks/trellis/commit/aabc01d17469d53530658216f943ec51489483d9))
* **main:** release 0.2.9 ([#199](https://github.com/MustardSeedNetworks/trellis/issues/199)) ([eee6395](https://github.com/MustardSeedNetworks/trellis/commit/eee639566f6786dd49c0a134dbea1979bd437818))
* **main:** release 0.2.90 ([#592](https://github.com/MustardSeedNetworks/trellis/issues/592)) ([9025d78](https://github.com/MustardSeedNetworks/trellis/commit/9025d786c51c154387dda47420cc2236dc4b4ee7))
* **main:** release 0.2.91 ([#595](https://github.com/MustardSeedNetworks/trellis/issues/595)) ([8ae2baa](https://github.com/MustardSeedNetworks/trellis/commit/8ae2baae2056f97cbeef690f2d4eb164523a25bd))
* **main:** release 0.2.92 ([#598](https://github.com/MustardSeedNetworks/trellis/issues/598)) ([d8cfc9c](https://github.com/MustardSeedNetworks/trellis/commit/d8cfc9c4dbe7b4f08db14aa468cabb7b65d21a3f))
* **main:** release 0.2.93 ([#609](https://github.com/MustardSeedNetworks/trellis/issues/609)) ([63a74ee](https://github.com/MustardSeedNetworks/trellis/commit/63a74ee9a4d06f4854444c092f70fff78f89c62b))
* **main:** release 0.2.94 ([#611](https://github.com/MustardSeedNetworks/trellis/issues/611)) ([7d293f8](https://github.com/MustardSeedNetworks/trellis/commit/7d293f8a98dcba4257b24fe9bec543516efe5d33))
* **main:** release 0.2.95 ([#614](https://github.com/MustardSeedNetworks/trellis/issues/614)) ([74dc3dd](https://github.com/MustardSeedNetworks/trellis/commit/74dc3ddb0b308e5e671db5ab0d43961b12ad7781))
* **main:** release 0.2.96 ([#618](https://github.com/MustardSeedNetworks/trellis/issues/618)) ([2a3da3c](https://github.com/MustardSeedNetworks/trellis/commit/2a3da3cf489674edf84d28c429512ee6fae2f986))
* **main:** release 0.2.97 ([#621](https://github.com/MustardSeedNetworks/trellis/issues/621)) ([d23b527](https://github.com/MustardSeedNetworks/trellis/commit/d23b527ce8d57b0a3d64fdb13d24cd1d28cf5b3c))
* **main:** release 0.2.98 ([#626](https://github.com/MustardSeedNetworks/trellis/issues/626)) ([357d1d5](https://github.com/MustardSeedNetworks/trellis/commit/357d1d53a5415046678da0ff52ad40614140bdcf))
* **main:** release 0.2.99 ([#629](https://github.com/MustardSeedNetworks/trellis/issues/629)) ([a0d3a3d](https://github.com/MustardSeedNetworks/trellis/commit/a0d3a3d702045d6f2f1b055fdcbe6aac3d78a873))
* **main:** release 0.3.0 ([#660](https://github.com/MustardSeedNetworks/trellis/issues/660)) ([b329851](https://github.com/MustardSeedNetworks/trellis/commit/b3298519ff2f02d7d2bad15450ff1a5e4de0736c))
* **main:** release 0.3.1 ([#664](https://github.com/MustardSeedNetworks/trellis/issues/664)) ([0ab2cdf](https://github.com/MustardSeedNetworks/trellis/commit/0ab2cdf3737dfa6dc616d3011d079db2a156382c))
* **main:** release 0.3.2 ([#668](https://github.com/MustardSeedNetworks/trellis/issues/668)) ([267d5b4](https://github.com/MustardSeedNetworks/trellis/commit/267d5b4b3939f3f34c06c4a3d5a7e190dad2eecf))
* **main:** release 0.3.3 ([#674](https://github.com/MustardSeedNetworks/trellis/issues/674)) ([9abc215](https://github.com/MustardSeedNetworks/trellis/commit/9abc2150f3fd0ca486d18c578bcf1197c9b2e0b2))
* **main:** release 0.4.0 ([#680](https://github.com/MustardSeedNetworks/trellis/issues/680)) ([9af3d86](https://github.com/MustardSeedNetworks/trellis/commit/9af3d86eba8c2b1d3d23b5ca5371e9bcd24e9ccc))
* **main:** release 0.4.1 ([#686](https://github.com/MustardSeedNetworks/trellis/issues/686)) ([b9f143c](https://github.com/MustardSeedNetworks/trellis/commit/b9f143cc949891b2caedb819a916bcebe2a1f570))
* **main:** release 0.4.2 ([#690](https://github.com/MustardSeedNetworks/trellis/issues/690)) ([9677f42](https://github.com/MustardSeedNetworks/trellis/commit/9677f42560117b3c33c8aa93ebd730b233d6f67e))
* **main:** release 0.4.3 ([#697](https://github.com/MustardSeedNetworks/trellis/issues/697)) ([af0d4fe](https://github.com/MustardSeedNetworks/trellis/commit/af0d4fedd06739f8946de59af9f33a62cd0c3753))
* **main:** release 0.5.0 ([#700](https://github.com/MustardSeedNetworks/trellis/issues/700)) ([4953f38](https://github.com/MustardSeedNetworks/trellis/commit/4953f386b7dccaff849f06b1eeed3ea81f6b173b))
* **main:** release 0.6.0 ([#705](https://github.com/MustardSeedNetworks/trellis/issues/705)) ([4fd68c7](https://github.com/MustardSeedNetworks/trellis/commit/4fd68c7c18c1ea329cdb56b65b381118f425ca14))
* **main:** release 0.7.0 ([#708](https://github.com/MustardSeedNetworks/trellis/issues/708)) ([11d8ec1](https://github.com/MustardSeedNetworks/trellis/commit/11d8ec1890326c0e9763d3881539b5a948767138))
* **main:** release 0.7.1 ([#713](https://github.com/MustardSeedNetworks/trellis/issues/713)) ([9a8b0e4](https://github.com/MustardSeedNetworks/trellis/commit/9a8b0e45e797821cffdacd69c328348e954a1f25))
* **main:** release 0.7.10 ([#765](https://github.com/MustardSeedNetworks/trellis/issues/765)) ([3e87b32](https://github.com/MustardSeedNetworks/trellis/commit/3e87b32aa0c78be1a5c32d6a9f91aec0b8829d77))
* **main:** release 0.7.11 ([#768](https://github.com/MustardSeedNetworks/trellis/issues/768)) ([dd2383e](https://github.com/MustardSeedNetworks/trellis/commit/dd2383eb2aeff94136ab28516c09e462205ccb06))
* **main:** release 0.7.12 ([#771](https://github.com/MustardSeedNetworks/trellis/issues/771)) ([2114a6a](https://github.com/MustardSeedNetworks/trellis/commit/2114a6a7f3b1ba450441dfae3be38c458d933a79))
* **main:** release 0.7.13 ([#777](https://github.com/MustardSeedNetworks/trellis/issues/777)) ([cae3441](https://github.com/MustardSeedNetworks/trellis/commit/cae3441fd60bd921e48b71146bae01634b96e290))
* **main:** release 0.7.14 ([#784](https://github.com/MustardSeedNetworks/trellis/issues/784)) ([de7c4fb](https://github.com/MustardSeedNetworks/trellis/commit/de7c4fbd42fbbb536e3d0b124678bdc62ff27b29))
* **main:** release 0.7.15 ([#786](https://github.com/MustardSeedNetworks/trellis/issues/786)) ([148a543](https://github.com/MustardSeedNetworks/trellis/commit/148a543487262021a51631b24705ddcc67e641e6))
* **main:** release 0.7.16 ([#790](https://github.com/MustardSeedNetworks/trellis/issues/790)) ([0de5acb](https://github.com/MustardSeedNetworks/trellis/commit/0de5acb5066c0641f37ccfab0bde6a7271f27122))
* **main:** release 0.7.17 ([#792](https://github.com/MustardSeedNetworks/trellis/issues/792)) ([7250fe0](https://github.com/MustardSeedNetworks/trellis/commit/7250fe046287afc4ec5598fe7e9754cd14d8b639))
* **main:** release 0.7.18 ([#795](https://github.com/MustardSeedNetworks/trellis/issues/795)) ([0841a45](https://github.com/MustardSeedNetworks/trellis/commit/0841a456c5cd8ac10d1560b2d744c91538c69c30))
* **main:** release 0.7.19 ([#799](https://github.com/MustardSeedNetworks/trellis/issues/799)) ([c804b85](https://github.com/MustardSeedNetworks/trellis/commit/c804b8588ccb03ad4695a6963935aa605ea521f1))
* **main:** release 0.7.2 ([#716](https://github.com/MustardSeedNetworks/trellis/issues/716)) ([db1fdcf](https://github.com/MustardSeedNetworks/trellis/commit/db1fdcfae99e1accb1fd36f0e004ec24b694752d))
* **main:** release 0.7.20 ([#802](https://github.com/MustardSeedNetworks/trellis/issues/802)) ([8d4c542](https://github.com/MustardSeedNetworks/trellis/commit/8d4c5426b2e737c946cb26b65b90550ef8f320de))
* **main:** release 0.7.21 ([#806](https://github.com/MustardSeedNetworks/trellis/issues/806)) ([4007048](https://github.com/MustardSeedNetworks/trellis/commit/4007048e12df720c8ac96cd5c2ed53aaea3d1a18))
* **main:** release 0.7.22 ([#810](https://github.com/MustardSeedNetworks/trellis/issues/810)) ([86b9809](https://github.com/MustardSeedNetworks/trellis/commit/86b98098d5dd2bd63c2d7d508450c40c7ba0ce61))
* **main:** release 0.7.23 ([#815](https://github.com/MustardSeedNetworks/trellis/issues/815)) ([96cc29d](https://github.com/MustardSeedNetworks/trellis/commit/96cc29d1c7c8da3f31bd469795b53bc3d55b568c))
* **main:** release 0.7.24 ([#818](https://github.com/MustardSeedNetworks/trellis/issues/818)) ([f24aabf](https://github.com/MustardSeedNetworks/trellis/commit/f24aabff56891b8b7d34c26345e7b3a75a9b32a8))
* **main:** release 0.7.25 ([#820](https://github.com/MustardSeedNetworks/trellis/issues/820)) ([9dcf25c](https://github.com/MustardSeedNetworks/trellis/commit/9dcf25c6d0a0ddc9a8e2eeae78cf1b13dc03161d))
* **main:** release 0.7.26 ([#828](https://github.com/MustardSeedNetworks/trellis/issues/828)) ([ec9b451](https://github.com/MustardSeedNetworks/trellis/commit/ec9b451d4474dc20f069ffd5446cfe13578b44ea))
* **main:** release 0.7.3 ([#722](https://github.com/MustardSeedNetworks/trellis/issues/722)) ([4fd566e](https://github.com/MustardSeedNetworks/trellis/commit/4fd566e5d989f0361877ea509bece98e888645c0))
* **main:** release 0.7.4 ([#726](https://github.com/MustardSeedNetworks/trellis/issues/726)) ([c3f6be1](https://github.com/MustardSeedNetworks/trellis/commit/c3f6be18c4b1e282c1fd196cf00f3ddfaead2c18))
* **main:** release 0.7.5 ([#728](https://github.com/MustardSeedNetworks/trellis/issues/728)) ([16f71b9](https://github.com/MustardSeedNetworks/trellis/commit/16f71b9d649e12988c0eb372dfec42a635e93372))
* **main:** release 0.7.6 ([#740](https://github.com/MustardSeedNetworks/trellis/issues/740)) ([f110915](https://github.com/MustardSeedNetworks/trellis/commit/f110915e98e8c5828d9c20d664d1ff02bcfda56b))
* **main:** release 0.7.7 ([#743](https://github.com/MustardSeedNetworks/trellis/issues/743)) ([2954848](https://github.com/MustardSeedNetworks/trellis/commit/295484816be1b1937b15f209db81e404bee1c1ca))
* **main:** release 0.7.8 ([#750](https://github.com/MustardSeedNetworks/trellis/issues/750)) ([c5b1161](https://github.com/MustardSeedNetworks/trellis/commit/c5b1161300213a372deba7c815e194dabcb3fed0))
* **main:** release 0.7.9 ([#754](https://github.com/MustardSeedNetworks/trellis/issues/754)) ([4cedf92](https://github.com/MustardSeedNetworks/trellis/commit/4cedf921e3c56fec8b5d03233f6f61d746ac76cb))
* **main:** release 0.8.0 ([#832](https://github.com/MustardSeedNetworks/trellis/issues/832)) ([126156e](https://github.com/MustardSeedNetworks/trellis/commit/126156e67b747d6b96f987b6e24890e488d562bd))
* **main:** release 0.9.0 ([#837](https://github.com/MustardSeedNetworks/trellis/issues/837)) ([6c6cf46](https://github.com/MustardSeedNetworks/trellis/commit/6c6cf46dba0e03a1b9208b197bd3fc5f4203929e))
* **main:** release 0.9.1 ([#841](https://github.com/MustardSeedNetworks/trellis/issues/841)) ([275b204](https://github.com/MustardSeedNetworks/trellis/commit/275b204d20bf713e1f325492889c9cf6f8238cb9))
* **npm:** soak package releases for seven days before resolving them ([#248](https://github.com/MustardSeedNetworks/trellis/issues/248)) ([9d6cbcf](https://github.com/MustardSeedNetworks/trellis/commit/9d6cbcfbfa0c7c592310e253a0d3faa6b8c17e8e))
* refresh Go dependencies and fix Biome schema drift ([#264](https://github.com/MustardSeedNetworks/trellis/issues/264)) ([f98e2b9](https://github.com/MustardSeedNetworks/trellis/commit/f98e2b94e5bc89247478d7ab20d24959115c6931)), closes [#263](https://github.com/MustardSeedNetworks/trellis/issues/263)
* **release:** bump minor for feat: while below 1.0 ([#631](https://github.com/MustardSeedNetworks/trellis/issues/631)) ([e70a28b](https://github.com/MustardSeedNetworks/trellis/commit/e70a28b6c488d40be0b201c7421fc5557315eb74)), closes [#630](https://github.com/MustardSeedNetworks/trellis/issues/630)
* settle the bookkeeping GitHub never saw (T-C0) ([#366](https://github.com/MustardSeedNetworks/trellis/issues/366)) ([c91f09b](https://github.com/MustardSeedNetworks/trellis/commit/c91f09b805abae904f610b7f50483fd9dc3d3f33)), closes [#354](https://github.com/MustardSeedNetworks/trellis/issues/354)
* **toolchain:** bump Go, Node, golangci-lint, zizmor, goreleaser-cross ([#623](https://github.com/MustardSeedNetworks/trellis/issues/623)) ([aae1241](https://github.com/MustardSeedNetworks/trellis/commit/aae124162416902db48768c3ce19f0846d60ff75))

## [0.10.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.9.1...v0.10.0) (2026-10-16)


### Features

* **ui:** place APs on Coverage and see the predicted map ([#843](https://github.com/MustardSeedNetworks/trellis/issues/843)) ([9406b03](https://github.com/MustardSeedNetworks/trellis/commit/9406b03fac54aa916c7fce2c5793b1122e19766f))


### Continuous Integration

* **license:** scan PRs only when a dependency manifest changes ([#846](https://github.com/MustardSeedNetworks/trellis/issues/846)) ([6ce937b](https://github.com/MustardSeedNetworks/trellis/commit/6ce937b1335d20bf16af9704c84820b3dd2fea0d)), closes [#845](https://github.com/MustardSeedNetworks/trellis/issues/845)

## [0.9.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.9.0...v0.9.1) (2026-10-15)


### Continuous Integration

* **conformance:** pin ci-conformance to .github v1.14.0 ([#840](https://github.com/MustardSeedNetworks/trellis/issues/840)) ([8f423c9](https://github.com/MustardSeedNetworks/trellis/commit/8f423c900c48b1cd0676c9ce74728c5222bcc0b2)), closes [#839](https://github.com/MustardSeedNetworks/trellis/issues/839)


### Miscellaneous

* **deps:** update dependency @bufbuild/protoc-gen-es to v2.16.0 ([#731](https://github.com/MustardSeedNetworks/trellis/issues/731)) ([9f0ad4e](https://github.com/MustardSeedNetworks/trellis/commit/9f0ad4e4f73f206d27536fc95ef86c7bfa4e1118))

## [0.9.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.8.0...v0.9.0) (2026-10-15)


### Features

* **rf:** calibrate the prediction from the floor's own walk ([#836](https://github.com/MustardSeedNetworks/trellis/issues/836)) ([311d278](https://github.com/MustardSeedNetworks/trellis/commit/311d278c8ac8d609cad5a3c9d63e7d4223d1ca3f))


### Documentation

* **adr:** record the predictive model as core/rf on the CPU (ADR-0011) ([#824](https://github.com/MustardSeedNetworks/trellis/issues/824)) ([748dabb](https://github.com/MustardSeedNetworks/trellis/commit/748dabb10a710bdb33176460fd888bb8661ac9da)), closes [#823](https://github.com/MustardSeedNetworks/trellis/issues/823)

## [0.8.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.26...v0.8.0) (2026-10-15)


### Features

* **rf:** predict a floor's signal from its placed APs ([#831](https://github.com/MustardSeedNetworks/trellis/issues/831)) ([952f53c](https://github.com/MustardSeedNetworks/trellis/commit/952f53c0a0a6951b0e806a57dfe0bee1d7b9ac4c)), closes [#830](https://github.com/MustardSeedNetworks/trellis/issues/830)
* **survey:** place, move and delete an AP through the API ([#834](https://github.com/MustardSeedNetworks/trellis/issues/834)) ([6b40cb9](https://github.com/MustardSeedNetworks/trellis/commit/6b40cb9191c44d2ab6a9274646091cce80f581ff)), closes [#833](https://github.com/MustardSeedNetworks/trellis/issues/833)

## [0.7.26](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.25...v0.7.26) (2026-10-15)


### Miscellaneous

* **deps:** lock file maintenance ([#827](https://github.com/MustardSeedNetworks/trellis/issues/827)) ([7a9896b](https://github.com/MustardSeedNetworks/trellis/commit/7a9896bbc9be8127297c2cd50fed018cf79df17f))
* **deps:** lock file maintenance ([#829](https://github.com/MustardSeedNetworks/trellis/issues/829)) ([47afa63](https://github.com/MustardSeedNetworks/trellis/commit/47afa631ee725abf70c47d592d3b66368e69498a))

## [0.7.25](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.24...v0.7.25) (2026-10-15)


### Bug Fixes

* **survey:** persist AP and client placements on their floor ([#822](https://github.com/MustardSeedNetworks/trellis/issues/822)) ([1093ff7](https://github.com/MustardSeedNetworks/trellis/commit/1093ff7baf0796365a6fadcd90f3a2358171cfeb)), closes [#821](https://github.com/MustardSeedNetworks/trellis/issues/821)


### Miscellaneous

* **deps:** lock file maintenance ([#819](https://github.com/MustardSeedNetworks/trellis/issues/819)) ([81edc99](https://github.com/MustardSeedNetworks/trellis/commit/81edc99ef5ee56d93965eda9cff05a08e88da4cf))

## [0.7.24](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.23...v0.7.24) (2026-10-15)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.53.0 ([#817](https://github.com/MustardSeedNetworks/trellis/issues/817)) ([22cc36f](https://github.com/MustardSeedNetworks/trellis/commit/22cc36f46c188ece2abbf15426be8f6302086052))


### Documentation

* **rf:** record Gate G1 against the Link-Live oracle — pass on surveyor-placed APs ([#813](https://github.com/MustardSeedNetworks/trellis/issues/813)) ([87b2326](https://github.com/MustardSeedNetworks/trellis/commit/87b2326ee85408cc5a5871daa9d56ecf454804ca))

## [0.7.23](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.22...v0.7.23) (2026-10-15)


### Bug Fixes

* **survey:** decode AirMapper 6 GHz channels per band ([#814](https://github.com/MustardSeedNetworks/trellis/issues/814)) ([e1ee42d](https://github.com/MustardSeedNetworks/trellis/commit/e1ee42d3b33bf641e311abe3afcc24cecb9bc304)), closes [#812](https://github.com/MustardSeedNetworks/trellis/issues/812)


### Miscellaneous

* **deps:** update actions/setup-node action to v7.1.0 ([#816](https://github.com/MustardSeedNetworks/trellis/issues/816)) ([044fc8c](https://github.com/MustardSeedNetworks/trellis/commit/044fc8c92e9192582e42230828970bdc888f7660))

## [0.7.22](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.21...v0.7.22) (2026-10-14)


### Miscellaneous

* **deps:** lock file maintenance ([#809](https://github.com/MustardSeedNetworks/trellis/issues/809)) ([b8bdb59](https://github.com/MustardSeedNetworks/trellis/commit/b8bdb59f8098d9a236879933d577611d7f68839a))

## [0.7.21](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.20...v0.7.21) (2026-10-14)


### Bug Fixes

* **build:** pin @babel/core 7 so the react compiler covers defaulted props ([#751](https://github.com/MustardSeedNetworks/trellis/issues/751)) ([7da055b](https://github.com/MustardSeedNetworks/trellis/commit/7da055bb780e559ce64373af517022bc064db70e)), closes [#721](https://github.com/MustardSeedNetworks/trellis/issues/721)


### Miscellaneous

* **deps:** lock file maintenance ([#805](https://github.com/MustardSeedNetworks/trellis/issues/805)) ([d3fb4aa](https://github.com/MustardSeedNetworks/trellis/commit/d3fb4aa3eb7523e878c3ffe3fe63902954087bae))
* **deps:** lock file maintenance ([#808](https://github.com/MustardSeedNetworks/trellis/issues/808)) ([b7d3920](https://github.com/MustardSeedNetworks/trellis/commit/b7d39209aab8f7e5710088a6395a39388d8e467e))
* **deps:** update frontend toolchain to v1.64.0 ([#807](https://github.com/MustardSeedNetworks/trellis/issues/807)) ([ee29d4b](https://github.com/MustardSeedNetworks/trellis/commit/ee29d4bdaea9c43abb39c6d19799d47cbff26619))

## [0.7.20](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.19...v0.7.20) (2026-10-14)


### Miscellaneous

* **deps:** lock file maintenance ([#801](https://github.com/MustardSeedNetworks/trellis/issues/801)) ([623873a](https://github.com/MustardSeedNetworks/trellis/commit/623873ac87e502d0588c1a1d06db063432194e9f))
* **deps:** lock file maintenance ([#804](https://github.com/MustardSeedNetworks/trellis/issues/804)) ([dd2a301](https://github.com/MustardSeedNetworks/trellis/commit/dd2a3018693cefecfc19a6459d95a6916a4df145))

## [0.7.19](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.18...v0.7.19) (2026-10-14)


### Miscellaneous

* **deps:** lock file maintenance ([#798](https://github.com/MustardSeedNetworks/trellis/issues/798)) ([5e50c1e](https://github.com/MustardSeedNetworks/trellis/commit/5e50c1ed9126fe2fbef4fac09abd54c33832bdc9))
* **deps:** update dependency @babel/core to v8.0.7 ([#796](https://github.com/MustardSeedNetworks/trellis/issues/796)) ([f3af4d5](https://github.com/MustardSeedNetworks/trellis/commit/f3af4d590af53feb14589a74e04fede06f7c2d64))
* **deps:** update github actions ([#797](https://github.com/MustardSeedNetworks/trellis/issues/797)) ([9b40323](https://github.com/MustardSeedNetworks/trellis/commit/9b40323b39ec48c3379b1d4caa1c41cf181645d0))

## [0.7.18](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.17...v0.7.18) (2026-10-14)


### Miscellaneous

* **deps:** lock file maintenance ([#794](https://github.com/MustardSeedNetworks/trellis/issues/794)) ([8ed136f](https://github.com/MustardSeedNetworks/trellis/commit/8ed136ff2978c17938aae5efba07ecec04b9628a))

## [0.7.17](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.16...v0.7.17) (2026-10-14)


### Miscellaneous

* **deps:** lock file maintenance ([#791](https://github.com/MustardSeedNetworks/trellis/issues/791)) ([67a0f7d](https://github.com/MustardSeedNetworks/trellis/commit/67a0f7dc94978000962f660ab241277b34ddd718))
* **deps:** update node.js to v26.11.1 ([#793](https://github.com/MustardSeedNetworks/trellis/issues/793)) ([472a3d1](https://github.com/MustardSeedNetworks/trellis/commit/472a3d1e07d7833da4f0da01e03908faf1955c7a))

## [0.7.16](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.15...v0.7.16) (2026-10-13)


### Bug Fixes

* **deps:** update dependency react-i18next to v17.0.16 ([#787](https://github.com/MustardSeedNetworks/trellis/issues/787)) ([6c65a0e](https://github.com/MustardSeedNetworks/trellis/commit/6c65a0e2141c511b1d8ce1b89b38998941696c6b))
* **deps:** update module golang.org/x/sys to v0.49.0 ([#788](https://github.com/MustardSeedNetworks/trellis/issues/788)) ([31d9f40](https://github.com/MustardSeedNetworks/trellis/commit/31d9f4053bc947747307158458ed143eb7db1cf5))


### Miscellaneous

* **deps:** lock file maintenance ([#789](https://github.com/MustardSeedNetworks/trellis/issues/789)) ([0421ed2](https://github.com/MustardSeedNetworks/trellis/commit/0421ed2ed18d1413b5721a6c0470ac5766c6d0f6))

## [0.7.15](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.14...v0.7.15) (2026-10-13)


### Miscellaneous

* **deps:** update dependency vite to v8.3.3 ([#785](https://github.com/MustardSeedNetworks/trellis/issues/785)) ([af72782](https://github.com/MustardSeedNetworks/trellis/commit/af7278267d7d588e6e71de6c6ca865c1c3529d6b))
* **deps:** update frontend toolchain ([#767](https://github.com/MustardSeedNetworks/trellis/issues/767)) ([aa4a915](https://github.com/MustardSeedNetworks/trellis/commit/aa4a9151744edc779fb51d34552a72fd7d6705bb))

## [0.7.14](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.13...v0.7.14) (2026-10-13)


### Miscellaneous

* **deps:** lock file maintenance ([#782](https://github.com/MustardSeedNetworks/trellis/issues/782)) ([aefe711](https://github.com/MustardSeedNetworks/trellis/commit/aefe711f8913eb41b6fab3b307e671c9f5f4b846))
* **deps:** update dependency axe-core to v4.14.0 ([#781](https://github.com/MustardSeedNetworks/trellis/issues/781)) ([31fe25d](https://github.com/MustardSeedNetworks/trellis/commit/31fe25de27b46af163acd731283e686c5a850d21))

## [0.7.13](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.12...v0.7.13) (2026-10-12)


### Miscellaneous

* **deps:** lock file maintenance ([#776](https://github.com/MustardSeedNetworks/trellis/issues/776)) ([be510de](https://github.com/MustardSeedNetworks/trellis/commit/be510de77a34811560f522668ea6df8281094286))
* **deps:** update dependency @vitejs/plugin-react to v6.1.2 ([#778](https://github.com/MustardSeedNetworks/trellis/issues/778)) ([ccfe979](https://github.com/MustardSeedNetworks/trellis/commit/ccfe9799280ed89a93119ba7b0e65811f9606fa3))
* **deps:** update dependency postcss to v8.5.29 ([#779](https://github.com/MustardSeedNetworks/trellis/issues/779)) ([b37eaae](https://github.com/MustardSeedNetworks/trellis/commit/b37eaae9fdbd26657e4b7ea58deebf21015e7292))

## [0.7.12](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.11...v0.7.12) (2026-10-11)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.52.0 ([#773](https://github.com/MustardSeedNetworks/trellis/issues/773)) ([11d4e8b](https://github.com/MustardSeedNetworks/trellis/commit/11d4e8bfb47ad762f27bbee40e6ec79a656789ea))
* **deps:** update module github.com/mustardseednetworks/foundation to v0.7.3 ([#770](https://github.com/MustardSeedNetworks/trellis/issues/770)) ([ce643e0](https://github.com/MustardSeedNetworks/trellis/commit/ce643e0f790b3ab857b4ed0be8f995ecd47a22d7))
* **deps:** update module github.com/mustardseednetworks/foundation to v0.7.4 ([#772](https://github.com/MustardSeedNetworks/trellis/issues/772)) ([d3204c5](https://github.com/MustardSeedNetworks/trellis/commit/d3204c5952351807f8712ff208bb5496d3100851))


### Miscellaneous

* **deps:** lock file maintenance ([#774](https://github.com/MustardSeedNetworks/trellis/issues/774)) ([ebfe068](https://github.com/MustardSeedNetworks/trellis/commit/ebfe0684877f9a298d337d46c061b9e4d1eb0129))

## [0.7.11](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.10...v0.7.11) (2026-10-10)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.51.0 ([#769](https://github.com/MustardSeedNetworks/trellis/issues/769)) ([a85da2b](https://github.com/MustardSeedNetworks/trellis/commit/a85da2bc43266d4bf0eacb7224171f3041681fc7))


### Miscellaneous

* **deps:** lock file maintenance ([#766](https://github.com/MustardSeedNetworks/trellis/issues/766)) ([2a1caae](https://github.com/MustardSeedNetworks/trellis/commit/2a1caae71b9c790cdc51a45697f8af84153844ae))

## [0.7.10](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.9...v0.7.10) (2026-10-10)


### Bug Fixes

* **deps:** move to Go 1.27.2 for the net/http HTTP/2 CVEs (GO-2026-6617) ([#764](https://github.com/MustardSeedNetworks/trellis/issues/764)) ([f4c87cf](https://github.com/MustardSeedNetworks/trellis/commit/f4c87cf58879604048cb629b4a5269b9363cb048))

## [0.7.9](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.8...v0.7.9) (2026-10-08)


### Miscellaneous

* **deps:** lock file maintenance ([#755](https://github.com/MustardSeedNetworks/trellis/issues/755)) ([6311be6](https://github.com/MustardSeedNetworks/trellis/commit/6311be6dfbf522ec62b24350997d91c8249f6b06))
* **deps:** update dependency vite to v8.3.2 ([#753](https://github.com/MustardSeedNetworks/trellis/issues/753)) ([082c9bc](https://github.com/MustardSeedNetworks/trellis/commit/082c9bcbad6316a621c32787234144cd5414a7b9))

## [0.7.8](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.7...v0.7.8) (2026-10-08)


### Bug Fixes

* **release:** publish releases as drafts until every asset is attached ([#749](https://github.com/MustardSeedNetworks/trellis/issues/749)) ([e43e4e5](https://github.com/MustardSeedNetworks/trellis/commit/e43e4e5d7303e908e7611c80259b22d72322d2b1)), closes [#748](https://github.com/MustardSeedNetworks/trellis/issues/748)


### Miscellaneous

* **deps:** lock file maintenance ([#752](https://github.com/MustardSeedNetworks/trellis/issues/752)) ([bc68c9c](https://github.com/MustardSeedNetworks/trellis/commit/bc68c9cc1b98c457df9081a023c7d47ae7abc482))

## [0.7.7](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.6...v0.7.7) (2026-10-07)


### Bug Fixes

* **deps:** update module github.com/mustardseednetworks/foundation to v0.7.1 ([#745](https://github.com/MustardSeedNetworks/trellis/issues/745)) ([2113fb0](https://github.com/MustardSeedNetworks/trellis/commit/2113fb01874e39b4c0212e8ec0191d76fe49ebce))
* **ui:** select a survey created while the first list is loading ([#742](https://github.com/MustardSeedNetworks/trellis/issues/742)) ([1d63531](https://github.com/MustardSeedNetworks/trellis/commit/1d63531d4a8a7a38ca871c516c1c5c2ab102957c)), closes [#739](https://github.com/MustardSeedNetworks/trellis/issues/739)


### Miscellaneous

* **deps:** lock file maintenance ([#741](https://github.com/MustardSeedNetworks/trellis/issues/741)) ([113ac86](https://github.com/MustardSeedNetworks/trellis/commit/113ac860db6eaec0afeaf76d4a3a1adfb81c6fab))
* **deps:** lock file maintenance ([#747](https://github.com/MustardSeedNetworks/trellis/issues/747)) ([ebdf9a2](https://github.com/MustardSeedNetworks/trellis/commit/ebdf9a2d3ea78c6823aa45b2004b8bd8f6c2f1c9))
* **deps:** migrate the UI test stack to vitest 5 ([#736](https://github.com/MustardSeedNetworks/trellis/issues/736)) ([979961f](https://github.com/MustardSeedNetworks/trellis/commit/979961fe8cb9e0f5f071e26108e07e8e04f801aa)), closes [#735](https://github.com/MustardSeedNetworks/trellis/issues/735)
* **deps:** update dependency @biomejs/biome to v2.5.15 ([#744](https://github.com/MustardSeedNetworks/trellis/issues/744)) ([44c3c54](https://github.com/MustardSeedNetworks/trellis/commit/44c3c5475493270464613d9916c24b001901de6f))
* **deps:** update npm to v12.2.0 ([#746](https://github.com/MustardSeedNetworks/trellis/issues/746)) ([83dfce7](https://github.com/MustardSeedNetworks/trellis/commit/83dfce720eb952e2dca18d58de3b06b6d129af74))

## [0.7.6](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.5...v0.7.6) (2026-10-07)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.49.0 ([#734](https://github.com/MustardSeedNetworks/trellis/issues/734)) ([3a1e9a6](https://github.com/MustardSeedNetworks/trellis/commit/3a1e9a6c2a6b748722fedc028e65a8a11c68a1ce))


### Miscellaneous

* **deps:** lock file maintenance ([#729](https://github.com/MustardSeedNetworks/trellis/issues/729)) ([b7c2db6](https://github.com/MustardSeedNetworks/trellis/commit/b7c2db6f9ec8485e47cbbe4dd903829f40521209))
* **deps:** update storybook monorepo to v10.6.1 ([#733](https://github.com/MustardSeedNetworks/trellis/issues/733)) ([7e75488](https://github.com/MustardSeedNetworks/trellis/commit/7e75488a1cab096a1a79b3ac5b646038700c199f))

## [0.7.5](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.4...v0.7.5) (2026-10-07)


### Bug Fixes

* **deps:** bump source-map-js to 1.2.2 for GHSA-68fv-2mgg-jv7q ([#738](https://github.com/MustardSeedNetworks/trellis/issues/738)) ([d838968](https://github.com/MustardSeedNetworks/trellis/commit/d83896897cf44f1fbfc100af58f306920bf7892c)), closes [#737](https://github.com/MustardSeedNetworks/trellis/issues/737)
* **deps:** update module modernc.org/sqlite to v1.60.0 ([#727](https://github.com/MustardSeedNetworks/trellis/issues/727)) ([79a6c66](https://github.com/MustardSeedNetworks/trellis/commit/79a6c66e5f4666608dfb37f555709f1873643fe8))

## [0.7.4](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.3...v0.7.4) (2026-10-05)


### Miscellaneous

* **deps:** lock file maintenance ([#725](https://github.com/MustardSeedNetworks/trellis/issues/725)) ([a233282](https://github.com/MustardSeedNetworks/trellis/commit/a2332821317cd83a22b04906d85791e930cf1951))

## [0.7.3](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.2...v0.7.3) (2026-10-05)


### Continuous Integration

* **release:** skip release-please while the release PR is queued ([#720](https://github.com/MustardSeedNetworks/trellis/issues/720)) ([b8acc41](https://github.com/MustardSeedNetworks/trellis/commit/b8acc4134d66df0aaf156ffdc4fe34cb0ef2e1c5))

## [0.7.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.1...v0.7.2) (2026-10-05)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.104.0 ([#670](https://github.com/MustardSeedNetworks/trellis/issues/670)) ([dbd8d57](https://github.com/MustardSeedNetworks/trellis/commit/dbd8d57ca46a75ed04bccc7c55b24139d9758135))


### Code Refactoring

* **ui:** type component props directly instead of FC&lt;&gt; ([#718](https://github.com/MustardSeedNetworks/trellis/issues/718)) ([3669119](https://github.com/MustardSeedNetworks/trellis/commit/36691197a3bf345abf01ce1b6e1ac5072b10cafb)), closes [#717](https://github.com/MustardSeedNetworks/trellis/issues/717)

## [0.7.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.7.0...v0.7.1) (2026-10-04)


### Performance Improvements

* **survey:** weigh each heatmap cell's 12 nearest samples ([#714](https://github.com/MustardSeedNetworks/trellis/issues/714)) ([d5fc76e](https://github.com/MustardSeedNetworks/trellis/commit/d5fc76e9b6a244daf1d11ed6a30f9127be406079)), closes [#691](https://github.com/MustardSeedNetworks/trellis/issues/691)


### Continuous Integration

* **i18n:** move the shared copy gate to the tightened pin ([#712](https://github.com/MustardSeedNetworks/trellis/issues/712)) ([97efb78](https://github.com/MustardSeedNetworks/trellis/commit/97efb786fdda6a5584069ba7b8f6f8e20f3d1ce6))

## [0.7.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.6.0...v0.7.0) (2026-10-04)


### Features

* **ui:** choose one access point on the Coverage map ([#703](https://github.com/MustardSeedNetworks/trellis/issues/703)) ([5e2d94c](https://github.com/MustardSeedNetworks/trellis/commit/5e2d94c36bf9eb4d4484f9c5bd8b4c8799cc8512)), closes [#702](https://github.com/MustardSeedNetworks/trellis/issues/702)


### Documentation

* **adr:** link the fleet API styles decision from the ADR index ([#709](https://github.com/MustardSeedNetworks/trellis/issues/709)) ([a1abf62](https://github.com/MustardSeedNetworks/trellis/commit/a1abf62af2ef65208f531adca70410154c9a0c53))

## [0.6.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.5.0...v0.6.0) (2026-10-04)


### Features

* **trellisd:** open the browser at the bound address on a bundle launch ([#704](https://github.com/MustardSeedNetworks/trellis/issues/704)) ([085d7df](https://github.com/MustardSeedNetworks/trellis/commit/085d7df449c20614b97710fce6f959eafd673e35)), closes [#157](https://github.com/MustardSeedNetworks/trellis/issues/157)


### Continuous Integration

* **release:** declare the artifacts each release publishes ([#707](https://github.com/MustardSeedNetworks/trellis/issues/707)) ([77d0af9](https://github.com/MustardSeedNetworks/trellis/commit/77d0af9626d0b7bc807664d6a2d9629a0cffa32c)), closes [#706](https://github.com/MustardSeedNetworks/trellis/issues/706)

## [0.5.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.4.3...v0.5.0) (2026-10-04)


### Features

* **ui:** judge the PDF report by the operator's metric and threshold ([#701](https://github.com/MustardSeedNetworks/trellis/issues/701)) ([9e44bd8](https://github.com/MustardSeedNetworks/trellis/commit/9e44bd818e665e5418af622f5265851cf8cb0ef7)), closes [#509](https://github.com/MustardSeedNetworks/trellis/issues/509)


### Bug Fixes

* **trellisd:** answer --version and --help instead of starting a daemon ([#699](https://github.com/MustardSeedNetworks/trellis/issues/699)) ([94ee197](https://github.com/MustardSeedNetworks/trellis/commit/94ee1973ca9674d3ccd160343718e5c0f5dc30bb)), closes [#698](https://github.com/MustardSeedNetworks/trellis/issues/698)

## [0.4.3](https://github.com/MustardSeedNetworks/trellis/compare/v0.4.2...v0.4.3) (2026-10-04)


### Bug Fixes

* **deps:** update module github.com/mustardseednetworks/foundation to v0.7.0 ([#696](https://github.com/MustardSeedNetworks/trellis/issues/696)) ([c685ccc](https://github.com/MustardSeedNetworks/trellis/commit/c685ccc26fa85c86e6f0764cde4a078ba3e1ebe5))


### Documentation

* **roadmap:** bring the status table up to date ([#695](https://github.com/MustardSeedNetworks/trellis/issues/695)) ([0aec1a0](https://github.com/MustardSeedNetworks/trellis/commit/0aec1a030af59639315c0d7c90e3cd2db5c92d6c)), closes [#694](https://github.com/MustardSeedNetworks/trellis/issues/694)

## [0.4.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.4.1...v0.4.2) (2026-10-04)


### Performance Improvements

* **survey:** weigh heatmap samples by squared distance across all CPUs ([#692](https://github.com/MustardSeedNetworks/trellis/issues/692)) ([bf6169a](https://github.com/MustardSeedNetworks/trellis/commit/bf6169a06df21066bf187d007de118d52ba1e8cf)), closes [#684](https://github.com/MustardSeedNetworks/trellis/issues/684)


### Miscellaneous

* **deps:** lock file maintenance ([#689](https://github.com/MustardSeedNetworks/trellis/issues/689)) ([c88f6b5](https://github.com/MustardSeedNetworks/trellis/commit/c88f6b5cc754d7634e8932223c4f9cab912a9151))
* **deps:** lock file maintenance ([#693](https://github.com/MustardSeedNetworks/trellis/issues/693)) ([5fa3088](https://github.com/MustardSeedNetworks/trellis/commit/5fa3088f4cbb07f05d85322046aa688e82ef6e66))

## [0.4.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.4.0...v0.4.1) (2026-10-03)


### Performance Improvements

* **survey:** batch import writes and prepare point inserts once ([#687](https://github.com/MustardSeedNetworks/trellis/issues/687)) ([e901e62](https://github.com/MustardSeedNetworks/trellis/commit/e901e625916fd650b7da7740b9361423f27deaf1)), closes [#683](https://github.com/MustardSeedNetworks/trellis/issues/683)


### Tests

* **perf:** benchmark import, heatmap and coverage against the PRD budgets ([#685](https://github.com/MustardSeedNetworks/trellis/issues/685)) ([67527b3](https://github.com/MustardSeedNetworks/trellis/commit/67527b327f7cafd5ea09089453068fbe220a8696)), closes [#682](https://github.com/MustardSeedNetworks/trellis/issues/682)

## [0.4.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.3.3...v0.4.0) (2026-10-03)


### Features

* **survey:** draw the heatmap and dead zones for one access point ([#679](https://github.com/MustardSeedNetworks/trellis/issues/679)) ([2b8b4e0](https://github.com/MustardSeedNetworks/trellis/commit/2b8b4e01522d9a5258b4a602a21545fd0d2948ed)), closes [#678](https://github.com/MustardSeedNetworks/trellis/issues/678)


### Bug Fixes

* **deps:** update module github.com/mustardseednetworks/foundation to v0.6.3 ([#671](https://github.com/MustardSeedNetworks/trellis/issues/671)) ([7b006fe](https://github.com/MustardSeedNetworks/trellis/commit/7b006fe5020174e6eea74b1de3d2ed01d7eeb79b))


### Miscellaneous

* **deps:** lock file maintenance ([#681](https://github.com/MustardSeedNetworks/trellis/issues/681)) ([6db6aff](https://github.com/MustardSeedNetworks/trellis/commit/6db6aff003ce332a9226c9657b6c9f1146283307))

## [0.3.3](https://github.com/MustardSeedNetworks/trellis/compare/v0.3.2...v0.3.3) (2026-10-03)


### Bug Fixes

* **ci:** drop ts-prune, which pulls an unpatched braces advisory ([#673](https://github.com/MustardSeedNetworks/trellis/issues/673)) ([d35f615](https://github.com/MustardSeedNetworks/trellis/commit/d35f615095f9b2c41016e4657f9d3606315f5fea))


### Miscellaneous

* **deps:** lock file maintenance ([#675](https://github.com/MustardSeedNetworks/trellis/issues/675)) ([f9a59a9](https://github.com/MustardSeedNetworks/trellis/commit/f9a59a9ac0ba66ed1742e7ae98ffc84c482599bd))

## [0.3.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.3.1...v0.3.2) (2026-10-03)


### Bug Fixes

* **api:** carry the report's analysis metric and threshold over the wire ([#666](https://github.com/MustardSeedNetworks/trellis/issues/666)) ([53c0d1f](https://github.com/MustardSeedNetworks/trellis/commit/53c0d1f87a1b296857371c4ae0228310e77b74f4))


### Miscellaneous

* **deps:** update dependency @types/node to v26.6.3 ([#667](https://github.com/MustardSeedNetworks/trellis/issues/667)) ([cec0eda](https://github.com/MustardSeedNetworks/trellis/commit/cec0edabbe9d396da07ff841c59be96da721ae12))

## [0.3.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.3.0...v0.3.1) (2026-10-02)


### Miscellaneous

* **deps:** lock file maintenance ([#663](https://github.com/MustardSeedNetworks/trellis/issues/663)) ([9be8c08](https://github.com/MustardSeedNetworks/trellis/commit/9be8c08f2f5f47cf877daea7661c41e77f2b8d19))
* **deps:** lock file maintenance ([#665](https://github.com/MustardSeedNetworks/trellis/issues/665)) ([df2e2b7](https://github.com/MustardSeedNetworks/trellis/commit/df2e2b7a112641c6c892ec90589ac13ca15171b6))

## [0.3.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.105...v0.3.0) (2026-10-02)


### Features

* **make:** add validate-touched, the targeted inner loop ([#659](https://github.com/MustardSeedNetworks/trellis/issues/659)) ([24a8291](https://github.com/MustardSeedNetworks/trellis/commit/24a8291d4db8a04a62785efb8edaa172bf775ad2))


### Continuous Integration

* **layering:** gate Go packages to their ADR-0001 layer ([#662](https://github.com/MustardSeedNetworks/trellis/issues/662)) ([042951f](https://github.com/MustardSeedNetworks/trellis/commit/042951fa8dec91c0e92ba52ade27fa3438e4957c)), closes [#661](https://github.com/MustardSeedNetworks/trellis/issues/661)

## [0.2.105](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.104...v0.2.105) (2026-10-02)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.48.0 ([#653](https://github.com/MustardSeedNetworks/trellis/issues/653)) ([165f081](https://github.com/MustardSeedNetworks/trellis/commit/165f081e1c39f862d5f4632ad22c4dac93b1cc2d))


### Miscellaneous

* **deps:** lock file maintenance ([#654](https://github.com/MustardSeedNetworks/trellis/issues/654)) ([48ccb1a](https://github.com/MustardSeedNetworks/trellis/commit/48ccb1aaf67d6a74c51dc1828e209845be862e20))
* **deps:** lock file maintenance ([#656](https://github.com/MustardSeedNetworks/trellis/issues/656)) ([319bbda](https://github.com/MustardSeedNetworks/trellis/commit/319bbda8506ccf2a645c149e17602c20ca601f4e))
* **deps:** lock file maintenance ([#657](https://github.com/MustardSeedNetworks/trellis/issues/657)) ([af720ba](https://github.com/MustardSeedNetworks/trellis/commit/af720ba5ad139c3729231ab20f261be5ff04d1d7))
* **deps:** update dependency vite to v8.3.1 ([#651](https://github.com/MustardSeedNetworks/trellis/issues/651)) ([f2869ef](https://github.com/MustardSeedNetworks/trellis/commit/f2869efbb1b9530add42b679782b4f6fd1cef818))
* **deps:** update github/codeql-action action to v4.38.2 ([#652](https://github.com/MustardSeedNetworks/trellis/issues/652)) ([d5b1569](https://github.com/MustardSeedNetworks/trellis/commit/d5b15697791704a80f7bc5d44a4f186df47c0aed))

## [0.2.104](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.103...v0.2.104) (2026-10-01)


### Bug Fixes

* **ui:** label the Coverage key either side of the threshold step ([#648](https://github.com/MustardSeedNetworks/trellis/issues/648)) ([166608d](https://github.com/MustardSeedNetworks/trellis/commit/166608dc25d7920c929675e6eab02c2b66be418a)), closes [#602](https://github.com/MustardSeedNetworks/trellis/issues/602)


### Miscellaneous

* **deps:** lock file maintenance ([#650](https://github.com/MustardSeedNetworks/trellis/issues/650)) ([2689352](https://github.com/MustardSeedNetworks/trellis/commit/2689352d4ee39e1ef5c21b14b90f4f04807595cb))

## [0.2.103](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.102...v0.2.103) (2026-09-30)


### Continuous Integration

* **i18n:** adopt the shared hardcoded-copy gate held at zero ([#645](https://github.com/MustardSeedNetworks/trellis/issues/645)) ([c5b4105](https://github.com/MustardSeedNetworks/trellis/commit/c5b4105bcb6eccb9c593566581f3e4086cf1f8ed)), closes [#644](https://github.com/MustardSeedNetworks/trellis/issues/644)


### Miscellaneous

* **deps:** lock file maintenance ([#625](https://github.com/MustardSeedNetworks/trellis/issues/625)) ([af64ee0](https://github.com/MustardSeedNetworks/trellis/commit/af64ee0b29b3d52509ebff00249ae8c888904571))

## [0.2.102](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.101...v0.2.102) (2026-09-29)


### Miscellaneous

* **deps:** update dependency jsdom to v30.1.1 ([#642](https://github.com/MustardSeedNetworks/trellis/issues/642)) ([c4ffab0](https://github.com/MustardSeedNetworks/trellis/commit/c4ffab030811e3eb28038ba1ef287a5d12b87dc1))

## [0.2.101](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.100...v0.2.101) (2026-09-28)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.103.2 ([#639](https://github.com/MustardSeedNetworks/trellis/issues/639)) ([73443c3](https://github.com/MustardSeedNetworks/trellis/commit/73443c3251c4e9eebde5bfc6bff37f09d0f0b68a))
* **deps:** update dependency react-i18next to v17.0.15 ([#640](https://github.com/MustardSeedNetworks/trellis/issues/640)) ([5ae0be7](https://github.com/MustardSeedNetworks/trellis/commit/5ae0be7486a6e78192bc73d4d2247a3713cc24c2))

## [0.2.100](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.99...v0.2.100) (2026-09-27)


### Continuous Integration

* **ui:** gate variants on [@layer](https://github.com/layer) components classes ([#635](https://github.com/MustardSeedNetworks/trellis/issues/635)) ([ef9b869](https://github.com/MustardSeedNetworks/trellis/commit/ef9b869bf401cae6320f3623074069bb0bc1c0ba)), closes [#634](https://github.com/MustardSeedNetworks/trellis/issues/634)


### Miscellaneous

* **deps:** update pre-commit hook davidanson/markdownlint-cli2 to v0.23.3 ([#637](https://github.com/MustardSeedNetworks/trellis/issues/637)) ([0e4360c](https://github.com/MustardSeedNetworks/trellis/commit/0e4360cfed5ea84ac6ea4bfd258c9d6a8e286828))

## [0.2.99](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.98...v0.2.99) (2026-09-26)


### Continuous Integration

* **conformance:** pin the policy repo past the OIDC fix ([#628](https://github.com/MustardSeedNetworks/trellis/issues/628)) ([456eeb1](https://github.com/MustardSeedNetworks/trellis/commit/456eeb198553ae93dc01564f1357af78cd7fa9e5)), closes [#627](https://github.com/MustardSeedNetworks/trellis/issues/627)


### Miscellaneous

* **release:** bump minor for feat: while below 1.0 ([#631](https://github.com/MustardSeedNetworks/trellis/issues/631)) ([e70a28b](https://github.com/MustardSeedNetworks/trellis/commit/e70a28b6c488d40be0b201c7421fc5557315eb74)), closes [#630](https://github.com/MustardSeedNetworks/trellis/issues/630)

## [0.2.98](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.97...v0.2.98) (2026-09-26)


### Miscellaneous

* **deps:** update dependency @types/node to v26.6.2 ([#624](https://github.com/MustardSeedNetworks/trellis/issues/624)) ([2b48322](https://github.com/MustardSeedNetworks/trellis/commit/2b48322078500185dcfe1de7934d32bec752dd00))
* **toolchain:** bump Go, Node, golangci-lint, zizmor, goreleaser-cross ([#623](https://github.com/MustardSeedNetworks/trellis/issues/623)) ([aae1241](https://github.com/MustardSeedNetworks/trellis/commit/aae124162416902db48768c3ce19f0846d60ff75))

## [0.2.97](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.96...v0.2.97) (2026-09-25)


### Bug Fixes

* **ui:** link form errors to their controls with aria-describedby ([#619](https://github.com/MustardSeedNetworks/trellis/issues/619)) ([20ddeae](https://github.com/MustardSeedNetworks/trellis/commit/20ddeae0d23fb5e0b721201b08b5ca69a6b07ea3)), closes [#478](https://github.com/MustardSeedNetworks/trellis/issues/478)


### Miscellaneous

* **deps:** lock file maintenance ([#620](https://github.com/MustardSeedNetworks/trellis/issues/620)) ([465b5a1](https://github.com/MustardSeedNetworks/trellis/commit/465b5a1945e6044df77435d6c09b60ed362cbe69))

## [0.2.96](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.95...v0.2.96) (2026-09-25)


### Miscellaneous

* **deps:** lock file maintenance ([#617](https://github.com/MustardSeedNetworks/trellis/issues/617)) ([84894db](https://github.com/MustardSeedNetworks/trellis/commit/84894db17f798edf209047a362600af8cbb57c0f))
* **deps:** update dependency @babel/core to v8.0.6 ([#615](https://github.com/MustardSeedNetworks/trellis/issues/615)) ([f4ab314](https://github.com/MustardSeedNetworks/trellis/commit/f4ab314da2d1b5e73014b40d475de83ffd8251f6))
* **deps:** update github/codeql-action action to v4.38.1 ([#616](https://github.com/MustardSeedNetworks/trellis/issues/616)) ([5199741](https://github.com/MustardSeedNetworks/trellis/commit/5199741d14328f9596e79f90799d50d90c7cbd66))

## [0.2.95](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.94...v0.2.95) (2026-09-25)


### Miscellaneous

* **deps:** lock file maintenance ([#613](https://github.com/MustardSeedNetworks/trellis/issues/613)) ([5261f29](https://github.com/MustardSeedNetworks/trellis/commit/5261f294055800938da7a4088aa8646a133b14ec))

## [0.2.94](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.93...v0.2.94) (2026-09-24)


### Bug Fixes

* **capture:** mark the BSS Windows is joined to ([#610](https://github.com/MustardSeedNetworks/trellis/issues/610)) ([ea8937a](https://github.com/MustardSeedNetworks/trellis/commit/ea8937a7b8f8864399468f6081a45296b5b55500)), closes [#294](https://github.com/MustardSeedNetworks/trellis/issues/294)
* **coverage:** read an unmeasured SNR layer as a fact about the survey ([#612](https://github.com/MustardSeedNetworks/trellis/issues/612)) ([2910a90](https://github.com/MustardSeedNetworks/trellis/commit/2910a907fae061d49f1fe83020452099bd9374e9)), closes [#607](https://github.com/MustardSeedNetworks/trellis/issues/607)

## [0.2.93](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.92...v0.2.93) (2026-09-24)


### Bug Fixes

* **capture:** report an unmeasured noise floor as absent, not an assumed -95 dBm ([#606](https://github.com/MustardSeedNetworks/trellis/issues/606)) ([49dbf68](https://github.com/MustardSeedNetworks/trellis/commit/49dbf684792322ab9b65cf09fcd6b7fca4c660b2))


### Miscellaneous

* **deps:** lock file maintenance ([#608](https://github.com/MustardSeedNetworks/trellis/issues/608)) ([0bb6fe5](https://github.com/MustardSeedNetworks/trellis/commit/0bb6fe5099034ce59396fe9324f3191e407172f0))

## [0.2.92](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.91...v0.2.92) (2026-09-24)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.47.0 ([#597](https://github.com/MustardSeedNetworks/trellis/issues/597)) ([97ff501](https://github.com/MustardSeedNetworks/trellis/commit/97ff501fc039eb8589d9f81d527048f59b897526))
* **ui:** re-copy canonical msn-shared.css with the status pill text tokens ([#605](https://github.com/MustardSeedNetworks/trellis/issues/605)) ([e7320cb](https://github.com/MustardSeedNetworks/trellis/commit/e7320cb77850d21c6dbdde72ea3fd27ad9906b4a)), closes [#604](https://github.com/MustardSeedNetworks/trellis/issues/604)


### Documentation

* **oracle:** EtherScope nXG live-view comparison for the Live page ([#601](https://github.com/MustardSeedNetworks/trellis/issues/601)) ([c20a3cf](https://github.com/MustardSeedNetworks/trellis/commit/c20a3cf8a39afbf8cf84827f3c0aa21939af9c9b))
* **oracle:** scope the width comparison to the one width the EtherScope printed ([#603](https://github.com/MustardSeedNetworks/trellis/issues/603)) ([2d4b014](https://github.com/MustardSeedNetworks/trellis/commit/2d4b014c15ffabaaaf7a42442ce00ed5e78d0cb4))


### Miscellaneous

* **deps:** lock file maintenance ([#599](https://github.com/MustardSeedNetworks/trellis/issues/599)) ([65fc41d](https://github.com/MustardSeedNetworks/trellis/commit/65fc41d1a5d70f6349a1a30bff8dde00b39854b2))

## [0.2.91](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.90...v0.2.91) (2026-09-24)


### Bug Fixes

* **report:** label the swatches either side of the threshold step ([#596](https://github.com/MustardSeedNetworks/trellis/issues/596)) ([880b919](https://github.com/MustardSeedNetworks/trellis/commit/880b919ae77b6b6d9c83a27a94f659b1263a6a17)), closes [#571](https://github.com/MustardSeedNetworks/trellis/issues/571)
* **ui:** add -strong pill text tokens measured on their own wash ([#594](https://github.com/MustardSeedNetworks/trellis/issues/594)) ([0f298ed](https://github.com/MustardSeedNetworks/trellis/commit/0f298ed1682b2e6f43535c944a9569e21564bf48))

## [0.2.90](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.89...v0.2.90) (2026-09-24)


### Miscellaneous

* **deps:** lock file maintenance ([#591](https://github.com/MustardSeedNetworks/trellis/issues/591)) ([1bc2a84](https://github.com/MustardSeedNetworks/trellis/commit/1bc2a84b2bdf103adc6f7166ca32e7bc84b8fd65))
* **deps:** update dependency jsdom to v30.1.0 ([#590](https://github.com/MustardSeedNetworks/trellis/issues/590)) ([4708f36](https://github.com/MustardSeedNetworks/trellis/commit/4708f36588c64523be239ecf658707ddc1021421))

## [0.2.89](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.88...v0.2.89) (2026-09-23)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.103.1 ([#588](https://github.com/MustardSeedNetworks/trellis/issues/588)) ([44753d6](https://github.com/MustardSeedNetworks/trellis/commit/44753d65f6e9d829c2773b81512e6c6e5a5d3abf))
* **ui:** renew the session when an RPC is refused as unauthenticated ([#587](https://github.com/MustardSeedNetworks/trellis/issues/587)) ([74e6abc](https://github.com/MustardSeedNetworks/trellis/commit/74e6abcb8a658d162ccf40fd5e0ec1b4e1b5ec11)), closes [#586](https://github.com/MustardSeedNetworks/trellis/issues/586)

## [0.2.88](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.87...v0.2.88) (2026-09-23)


### Bug Fixes

* **auth:** require the CSRF token on logout from a live session ([#581](https://github.com/MustardSeedNetworks/trellis/issues/581)) ([b10d897](https://github.com/MustardSeedNetworks/trellis/commit/b10d8979957082cc2018167af4fca19efe06a10b)), closes [#576](https://github.com/MustardSeedNetworks/trellis/issues/576)
* **deps:** update dependency @tanstack/react-query to v5.103.0 ([#584](https://github.com/MustardSeedNetworks/trellis/issues/584)) ([b1d8d0e](https://github.com/MustardSeedNetworks/trellis/commit/b1d8d0e93a9036aedb04213883b20c8b7d637f80))
* **deps:** update dependency lucide-react to v1.46.0 ([#585](https://github.com/MustardSeedNetworks/trellis/issues/585)) ([71ba680](https://github.com/MustardSeedNetworks/trellis/commit/71ba680251705f46838d304804c625516b4d2997))


### Miscellaneous

* **deps:** update frontend toolchain ([#583](https://github.com/MustardSeedNetworks/trellis/issues/583)) ([b66afe2](https://github.com/MustardSeedNetworks/trellis/commit/b66afe2067c4b1c9d78924fc3055b6cf12e37583))

## [0.2.87](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.86...v0.2.87) (2026-09-23)


### Documentation

* add generated coverage ramp report sample ([#572](https://github.com/MustardSeedNetworks/trellis/issues/572)) ([b82a11d](https://github.com/MustardSeedNetworks/trellis/commit/b82a11d2d4a6e478e025ea3bf3cc39dd8843b420))


### Continuous Integration

* run the fleet phone-width gate against the built UI ([#577](https://github.com/MustardSeedNetworks/trellis/issues/577)) ([84f7381](https://github.com/MustardSeedNetworks/trellis/commit/84f7381f86cf0290665bafd94a15851ab250e214))


### Miscellaneous

* **deps:** lock file maintenance ([#574](https://github.com/MustardSeedNetworks/trellis/issues/574)) ([3031701](https://github.com/MustardSeedNetworks/trellis/commit/3031701290c99ae15c9afea8a0444c2fb28611ce))
* **deps:** lock file maintenance ([#580](https://github.com/MustardSeedNetworks/trellis/issues/580)) ([eee1f7d](https://github.com/MustardSeedNetworks/trellis/commit/eee1f7d1a8da967d40fd9fb5bbc0902a60ab6080))
* **deps:** update dependency markdownlint-cli2 to v0.23.3 ([#579](https://github.com/MustardSeedNetworks/trellis/issues/579)) ([1e7160a](https://github.com/MustardSeedNetworks/trellis/commit/1e7160aa0960c56e5546b45f41c5b38a91dedd76))
* **deps:** update node.js to v26.9.0 ([#573](https://github.com/MustardSeedNetworks/trellis/issues/573)) ([dbc9116](https://github.com/MustardSeedNetworks/trellis/commit/dbc9116ea0f76489bd2d91188bae552ce769d15c))

## [0.2.86](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.85...v0.2.86) (2026-09-22)


### Bug Fixes

* **ci:** verify bootstrap dependencies ([#566](https://github.com/MustardSeedNetworks/trellis/issues/566)) ([57b3161](https://github.com/MustardSeedNetworks/trellis/commit/57b3161baa931a581b9efdc2e34f594876bfa09b))
* **deps:** update dependency react-router to v8.4.0 ([#567](https://github.com/MustardSeedNetworks/trellis/issues/567)) ([f2c65eb](https://github.com/MustardSeedNetworks/trellis/commit/f2c65ebc9b77e616a6bf8cacb4fe12a4bacf7ad3))


### Miscellaneous

* **deps:** lock file maintenance ([#568](https://github.com/MustardSeedNetworks/trellis/issues/568)) ([4fbdcc7](https://github.com/MustardSeedNetworks/trellis/commit/4fbdcc797c134e286305955d8763a46ad646617a))

## [0.2.85](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.84...v0.2.85) (2026-09-22)


### Bug Fixes

* **deps:** update module modernc.org/sqlite to v1.59.0 ([#564](https://github.com/MustardSeedNetworks/trellis/issues/564)) ([6f53c73](https://github.com/MustardSeedNetworks/trellis/commit/6f53c73179869d3bd7a3c9f8fb5912dd4f2c0d18))


### Miscellaneous

* **deps:** lock file maintenance ([#562](https://github.com/MustardSeedNetworks/trellis/issues/562)) ([7353022](https://github.com/MustardSeedNetworks/trellis/commit/73530226e31abbea96b629bc3e11225a73ea3381))
* **deps:** lock file maintenance ([#565](https://github.com/MustardSeedNetworks/trellis/issues/565)) ([516286c](https://github.com/MustardSeedNetworks/trellis/commit/516286c76c4528043b29a032c95ae94b3b981878))

## [0.2.84](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.83...v0.2.84) (2026-09-20)


### Bug Fixes

* **deps:** update dependency @bufbuild/protobuf to v2.15.0 ([#546](https://github.com/MustardSeedNetworks/trellis/issues/546)) ([5bf64a2](https://github.com/MustardSeedNetworks/trellis/commit/5bf64a2c91da1e50e32f867ee3f6eaf1611067d4))


### Miscellaneous

* **deps:** lock file maintenance ([#559](https://github.com/MustardSeedNetworks/trellis/issues/559)) ([04824db](https://github.com/MustardSeedNetworks/trellis/commit/04824db3fc8a63d2bbba99c5e48bb36a3954ab48))
* **deps:** update dependency @testing-library/dom to v10.4.2 ([#558](https://github.com/MustardSeedNetworks/trellis/issues/558)) ([b78d8a7](https://github.com/MustardSeedNetworks/trellis/commit/b78d8a727d6e3aefcbfccd7727902fabcf702375))

## [0.2.83](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.82...v0.2.83) (2026-09-20)


### Bug Fixes

* **deps:** update dependency react-i18next to v17.0.14 ([#555](https://github.com/MustardSeedNetworks/trellis/issues/555)) ([414ff50](https://github.com/MustardSeedNetworks/trellis/commit/414ff5012fbfa8443955815595872408dd86b227))


### Miscellaneous

* **deps:** lock file maintenance ([#556](https://github.com/MustardSeedNetworks/trellis/issues/556)) ([9fa4434](https://github.com/MustardSeedNetworks/trellis/commit/9fa4434a3c3d646d487798af26733025ae8059fd))

## [0.2.82](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.81...v0.2.82) (2026-09-20)


### Features

* **survey:** one coverage ramp, diverging around the operator's threshold ([#552](https://github.com/MustardSeedNetworks/trellis/issues/552)) ([e651312](https://github.com/MustardSeedNetworks/trellis/commit/e651312c982a33e1a111462aa363af18086615ec)), closes [#484](https://github.com/MustardSeedNetworks/trellis/issues/484)


### Miscellaneous

* **deps:** lock file maintenance ([#554](https://github.com/MustardSeedNetworks/trellis/issues/554)) ([f26cb23](https://github.com/MustardSeedNetworks/trellis/commit/f26cb2344b18da95ef4018f276c1c5a0f86d07f2))

## [0.2.81](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.80...v0.2.81) (2026-09-19)


### Bug Fixes

* **deps:** update dependency tailwind-merge to v3.7.0 ([#551](https://github.com/MustardSeedNetworks/trellis/issues/551)) ([dc2d28a](https://github.com/MustardSeedNetworks/trellis/commit/dc2d28ac636c4b7e083a73035082a7ea726ffb1b))


### Miscellaneous

* **deps:** lock file maintenance ([#549](https://github.com/MustardSeedNetworks/trellis/issues/549)) ([5532858](https://github.com/MustardSeedNetworks/trellis/commit/5532858f04b93c0e3794e56a10ab7b8a3d8b0c3b))

## [0.2.80](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.79...v0.2.80) (2026-09-19)


### Miscellaneous

* **deps:** update dependency @biomejs/biome to v2.5.14 ([#548](https://github.com/MustardSeedNetworks/trellis/issues/548)) ([99c3dba](https://github.com/MustardSeedNetworks/trellis/commit/99c3dbaba5f430e79afc4240a81afe3ca15118ff))
* **deps:** update module github.com/bufbuild/buf/cmd/buf to v1.73.0 ([#545](https://github.com/MustardSeedNetworks/trellis/issues/545)) ([ff078a0](https://github.com/MustardSeedNetworks/trellis/commit/ff078a098469676a6c363319c868db9dca51238a))

## [0.2.79](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.78...v0.2.79) (2026-09-18)


### Features

* **trellisd:** adopt foundation pkg/httpserver for the listener ([#540](https://github.com/MustardSeedNetworks/trellis/issues/540)) ([2edcfc7](https://github.com/MustardSeedNetworks/trellis/commit/2edcfc753fb7d8192b5ecabeb130cba893e77f5c))


### Continuous Integration

* run the Windows and macOS backend jobs once per change, in the merge group ([#543](https://github.com/MustardSeedNetworks/trellis/issues/543)) ([d3d64f5](https://github.com/MustardSeedNetworks/trellis/commit/d3d64f5abb00aec9081c179fca7ba4bf3e891e73)), closes [#542](https://github.com/MustardSeedNetworks/trellis/issues/542)

## [0.2.78](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.77...v0.2.78) (2026-09-18)


### Bug Fixes

* **auth:** authenticate streaming RPCs, not only unary ones ([#536](https://github.com/MustardSeedNetworks/trellis/issues/536)) ([f20529d](https://github.com/MustardSeedNetworks/trellis/commit/f20529d378a8f7f30f315f15f8325c009e5232fa))
* **trellisd:** supervise the capture goroutines and take the instance lock ([#538](https://github.com/MustardSeedNetworks/trellis/issues/538)) ([42c0a1d](https://github.com/MustardSeedNetworks/trellis/commit/42c0a1d70ccf3b1c9b6b0d19acc5dc438e3fd250))


### Miscellaneous

* **deps:** lock file maintenance ([#539](https://github.com/MustardSeedNetworks/trellis/issues/539)) ([530d759](https://github.com/MustardSeedNetworks/trellis/commit/530d759bfc737db75b8777163b2840a5909fbdba))

## [0.2.77](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.76...v0.2.77) (2026-09-17)


### Features

* **i18n:** type trellis translation keys via CustomTypeOptions ([#533](https://github.com/MustardSeedNetworks/trellis/issues/533)) ([dd5358d](https://github.com/MustardSeedNetworks/trellis/commit/dd5358d9d072d72c730d76e9096d2b87bc56dcbb))


### Miscellaneous

* **deps:** lock file maintenance ([#534](https://github.com/MustardSeedNetworks/trellis/issues/534)) ([1355e8d](https://github.com/MustardSeedNetworks/trellis/commit/1355e8d2f94af42c41cb486723894e91ba81fa02))

## [0.2.76](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.75...v0.2.76) (2026-09-17)


### Code Refactoring

* **trellisd:** extract newMux and assert the auth composition ([#530](https://github.com/MustardSeedNetworks/trellis/issues/530)) ([2e72a54](https://github.com/MustardSeedNetworks/trellis/commit/2e72a54ea5b496173d4ba9527473052ad2339a9d))


### Miscellaneous

* **deps:** lock file maintenance ([#529](https://github.com/MustardSeedNetworks/trellis/issues/529)) ([e4691a6](https://github.com/MustardSeedNetworks/trellis/commit/e4691a6446e7235da38151a1eaa2dcbac01c725c))

## [0.2.75](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.74...v0.2.75) (2026-09-17)


### Bug Fixes

* **ci:** only arm the release PR when it still describes main ([#525](https://github.com/MustardSeedNetworks/trellis/issues/525)) ([8ab4027](https://github.com/MustardSeedNetworks/trellis/commit/8ab40273297b5f87f8db5e490ecdcd11cf582118)), closes [#524](https://github.com/MustardSeedNetworks/trellis/issues/524)


### Miscellaneous

* **deps:** lock file maintenance ([#526](https://github.com/MustardSeedNetworks/trellis/issues/526)) ([2182478](https://github.com/MustardSeedNetworks/trellis/commit/218247814930cd2a4f71859feaf693621c98067a))
* **deps:** update dependency @babel/core to v8.0.5 ([#527](https://github.com/MustardSeedNetworks/trellis/issues/527)) ([1c1ce40](https://github.com/MustardSeedNetworks/trellis/commit/1c1ce405f36fe552174e7df122c39cc54bde7b27))

## [0.2.74](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.73...v0.2.74) (2026-09-17)


### Bug Fixes

* **deps:** update frontend toolchain ([#517](https://github.com/MustardSeedNetworks/trellis/issues/517)) ([7625698](https://github.com/MustardSeedNetworks/trellis/commit/7625698c5748ae1c7f775d532779dd997aa919ec))
* **ui:** desktop clarity and density pass ([#515](https://github.com/MustardSeedNetworks/trellis/issues/515)) ([#516](https://github.com/MustardSeedNetworks/trellis/issues/516)) ([270a632](https://github.com/MustardSeedNetworks/trellis/commit/270a63296ad8f9cb643c719063a55d07a684e09e))


### Miscellaneous

* **deps:** lock file maintenance ([#518](https://github.com/MustardSeedNetworks/trellis/issues/518)) ([ac4fcf1](https://github.com/MustardSeedNetworks/trellis/commit/ac4fcf184a5208d49b7d0eab7df4849ecaec16e5))

## [0.2.73](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.72...v0.2.73) (2026-09-17)


### Bug Fixes

* **ui:** one RSSI ramp definition — delete the dead token set ([#512](https://github.com/MustardSeedNetworks/trellis/issues/512)) ([d2525dd](https://github.com/MustardSeedNetworks/trellis/commit/d2525dd9126f53cc4133eef5c088029b456febc4))
* **ui:** put the legend on screen with the map, and say what it plots ([#511](https://github.com/MustardSeedNetworks/trellis/issues/511)) ([a261447](https://github.com/MustardSeedNetworks/trellis/commit/a26144742b29fa4957776031605d3a768afd7563)), closes [#476](https://github.com/MustardSeedNetworks/trellis/issues/476)


### Miscellaneous

* **deps:** lock file maintenance ([#513](https://github.com/MustardSeedNetworks/trellis/issues/513)) ([1712dd0](https://github.com/MustardSeedNetworks/trellis/commit/1712dd06ae086fb51475519f458a1157e44e6875))

## [0.2.72](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.71...v0.2.72) (2026-09-16)


### Miscellaneous

* **deps:** lock file maintenance ([#507](https://github.com/MustardSeedNetworks/trellis/issues/507)) ([7e8f315](https://github.com/MustardSeedNetworks/trellis/commit/7e8f315314c1e25607845cb2b564e5cd410d51da))

## [0.2.71](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.70...v0.2.71) (2026-09-16)


### Miscellaneous

* **deps:** update github/codeql-action action to v4.38.0 ([#505](https://github.com/MustardSeedNetworks/trellis/issues/505)) ([e885c02](https://github.com/MustardSeedNetworks/trellis/commit/e885c02917d3b080ddddb19577a5763e652a0c97))

## [0.2.70](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.69...v0.2.70) (2026-09-16)


### Bug Fixes

* **ui:** adopt the canonical fleet theme and hue set C ([#504](https://github.com/MustardSeedNetworks/trellis/issues/504)) ([ca8d602](https://github.com/MustardSeedNetworks/trellis/commit/ca8d602b0ff380d49ec23eceb5e212048180f027)), closes [#479](https://github.com/MustardSeedNetworks/trellis/issues/479)


### Miscellaneous

* **deps:** lock file maintenance ([#499](https://github.com/MustardSeedNetworks/trellis/issues/499)) ([b185e5f](https://github.com/MustardSeedNetworks/trellis/commit/b185e5fc26886932cbf1d94750ecd6563a3b8a24))

## [0.2.69](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.68...v0.2.69) (2026-09-16)


### Bug Fixes

* **ui:** complete page help and accessible tooltips ([#497](https://github.com/MustardSeedNetworks/trellis/issues/497)) ([a9c1761](https://github.com/MustardSeedNetworks/trellis/commit/a9c17617fb08fdb876f9e63bccae7070d21bee4d))

## [0.2.68](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.67...v0.2.68) (2026-09-16)


### Miscellaneous

* **deps:** lock file maintenance ([#495](https://github.com/MustardSeedNetworks/trellis/issues/495)) ([d5ec16c](https://github.com/MustardSeedNetworks/trellis/commit/d5ec16c0567cf80d00e19f196c3db7bfebe81064))
* **deps:** update node.js to v26.8.2 ([#494](https://github.com/MustardSeedNetworks/trellis/issues/494)) ([1fcd5af](https://github.com/MustardSeedNetworks/trellis/commit/1fcd5af289cbe4ee7dbcc9319b8145401c178d0a))

## [0.2.67](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.66...v0.2.67) (2026-09-15)


### Miscellaneous

* **auth,ci:** rate-limit refresh, gate generated-code drift, fix two stale comments ([#492](https://github.com/MustardSeedNetworks/trellis/issues/492)) ([88ae30e](https://github.com/MustardSeedNetworks/trellis/commit/88ae30ec0a3b9e9162d3e2db7327afe522e3b542))

## [0.2.66](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.65...v0.2.66) (2026-09-15)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.57.0 ([#489](https://github.com/MustardSeedNetworks/trellis/issues/489)) ([64fa3a0](https://github.com/MustardSeedNetworks/trellis/commit/64fa3a0ee95508a21d2dc63f0696ca7cd6736efc))


### Tests

* **ui:** measure Live with its table on screen, and allow declared scrollers ([#488](https://github.com/MustardSeedNetworks/trellis/issues/488)) ([f28a293](https://github.com/MustardSeedNetworks/trellis/commit/f28a29382535d6dffe619cdaab2bb7bc21c02914))


### Miscellaneous

* **deps:** lock file maintenance ([#490](https://github.com/MustardSeedNetworks/trellis/issues/490)) ([9a25801](https://github.com/MustardSeedNetworks/trellis/commit/9a25801b5d987c3d1b5fc0502b53f9ed909e1042))

## [0.2.65](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.64...v0.2.65) (2026-09-15)


### Bug Fixes

* **ui:** apply the dark palette that was defined and never used ([#483](https://github.com/MustardSeedNetworks/trellis/issues/483)) ([43c0f2a](https://github.com/MustardSeedNetworks/trellis/commit/43c0f2a57c2a71d8e9806987e081d1a15010ef9f)), closes [#472](https://github.com/MustardSeedNetworks/trellis/issues/472)

## [0.2.64](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.63...v0.2.64) (2026-09-15)


### Bug Fixes

* **deps:** update module connectrpc.com/connect to v1.21.0 ([#481](https://github.com/MustardSeedNetworks/trellis/issues/481)) ([2dce52d](https://github.com/MustardSeedNetworks/trellis/commit/2dce52d4833916ad84f2357af8399e58ec23ccff))


### Miscellaneous

* **deps:** lock file maintenance ([#466](https://github.com/MustardSeedNetworks/trellis/issues/466)) ([b1cfb30](https://github.com/MustardSeedNetworks/trellis/commit/b1cfb30b6ea21a0504c5436aa813e9bf814c5907))

## [0.2.63](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.62...v0.2.63) (2026-09-15)


### Documentation

* **adr:** accept ADR-0010 on [#440](https://github.com/MustardSeedNetworks/trellis/issues/440)'s merge ([#469](https://github.com/MustardSeedNetworks/trellis/issues/469)) ([e69c594](https://github.com/MustardSeedNetworks/trellis/commit/e69c594f70e35e807f6c7a8a5ee3cbf9a94f25c1))


### Tests

* **survey:** stop streaming 1.6 GB through zlib to build a pixel bomb ([#467](https://github.com/MustardSeedNetworks/trellis/issues/467)) ([5433dae](https://github.com/MustardSeedNetworks/trellis/commit/5433daeb7a90f2d3c164c0b83e408fdfad19a272)), closes [#463](https://github.com/MustardSeedNetworks/trellis/issues/463)

## [0.2.62](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.61...v0.2.62) (2026-09-15)


### Features

* **auth:** operator authentication, TLS and CSRF, then a routable bind ([#440](https://github.com/MustardSeedNetworks/trellis/issues/440)) ([8aaf4ab](https://github.com/MustardSeedNetworks/trellis/commit/8aaf4ab06e515967fe51f8bcfb863a29a107bf69)), closes [#439](https://github.com/MustardSeedNetworks/trellis/issues/439)


### Documentation

* **adr:** ADR-0010 — auth, TLS and CSRF gate a routable bind; ADR-0007's packaging stands ([#464](https://github.com/MustardSeedNetworks/trellis/issues/464)) ([3a2253a](https://github.com/MustardSeedNetworks/trellis/commit/3a2253a5e24840884d235a83e9639323bf9ab83e))

## [0.2.61](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.60...v0.2.61) (2026-09-15)


### Documentation

* correct the README status on Gate G1 and on monitor mode ([#459](https://github.com/MustardSeedNetworks/trellis/issues/459)) ([23db3d2](https://github.com/MustardSeedNetworks/trellis/commit/23db3d2e8619200a2c6ba760ab0d801fe3e2ed92))


### Tests

* **survey:** stop asserting a 0.2 ms scheduler timing in the walk test ([#462](https://github.com/MustardSeedNetworks/trellis/issues/462)) ([9bfba47](https://github.com/MustardSeedNetworks/trellis/commit/9bfba47103500dfa8e8b2cf5125f22fdfe789dfa)), closes [#460](https://github.com/MustardSeedNetworks/trellis/issues/460)

## [0.2.60](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.59...v0.2.60) (2026-09-14)


### Bug Fixes

* **deps:** update connectrpc to v2.2.0 ([#455](https://github.com/MustardSeedNetworks/trellis/issues/455)) ([de1b8ec](https://github.com/MustardSeedNetworks/trellis/commit/de1b8ecc50c2e1d9348170b33000401db117b934))

## [0.2.59](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.58...v0.2.59) (2026-09-14)


### Documentation

* **g1:** record the owner's 2026-09-08 re-scope of Gate G1 ([#451](https://github.com/MustardSeedNetworks/trellis/issues/451)) ([465a53f](https://github.com/MustardSeedNetworks/trellis/commit/465a53f27c4f3148b225aa7a8d2e8a6cb0175b3a))

## [0.2.58](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.57...v0.2.58) (2026-09-14)


### Miscellaneous

* **deps:** lock file maintenance ([#449](https://github.com/MustardSeedNetworks/trellis/issues/449)) ([287075e](https://github.com/MustardSeedNetworks/trellis/commit/287075e2fd749eeb8ef4b79522dfa3ccc834eb21))

## [0.2.57](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.56...v0.2.57) (2026-09-14)


### Miscellaneous

* **deps:** update dependency @rolldown/plugin-babel to v0.2.4 ([#445](https://github.com/MustardSeedNetworks/trellis/issues/445)) ([42473c3](https://github.com/MustardSeedNetworks/trellis/commit/42473c3cad651d2f0c59e92fdded748b7fdda0ff))

## [0.2.56](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.55...v0.2.56) (2026-09-13)


### Miscellaneous

* **deps:** lock file maintenance ([#443](https://github.com/MustardSeedNetworks/trellis/issues/443)) ([6a0187c](https://github.com/MustardSeedNetworks/trellis/commit/6a0187ced6819c78ccb0bf4767b4d1ed22d59e2e))

## [0.2.55](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.54...v0.2.55) (2026-09-13)


### Miscellaneous

* **deps:** update dependency @biomejs/biome to v2.5.13 ([#441](https://github.com/MustardSeedNetworks/trellis/issues/441)) ([3de27b3](https://github.com/MustardSeedNetworks/trellis/commit/3de27b326290528f55b0b65a677f6a7b616f9863))

## [0.2.54](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.53...v0.2.54) (2026-09-11)


### Miscellaneous

* **deps:** lock file maintenance ([#437](https://github.com/MustardSeedNetworks/trellis/issues/437)) ([f828d03](https://github.com/MustardSeedNetworks/trellis/commit/f828d03fc99bf042f04eaca6b9f52557c75c24da))

## [0.2.53](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.52...v0.2.53) (2026-09-11)


### Miscellaneous

* **deps:** lock file maintenance ([#435](https://github.com/MustardSeedNetworks/trellis/issues/435)) ([c6678a5](https://github.com/MustardSeedNetworks/trellis/commit/c6678a5bfcc2b524ddbab297bd33abae32cc450c))

## [0.2.52](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.51...v0.2.52) (2026-09-11)


### Bug Fixes

* **deps:** update dependency i18next to v26.4.2 ([#432](https://github.com/MustardSeedNetworks/trellis/issues/432)) ([e21716f](https://github.com/MustardSeedNetworks/trellis/commit/e21716f3d5497ef7cd6a78d5bd66bd980da13f96))


### Miscellaneous

* **deps:** lock file maintenance ([#433](https://github.com/MustardSeedNetworks/trellis/issues/433)) ([dbdcb97](https://github.com/MustardSeedNetworks/trellis/commit/dbdcb977d1257b7e53ba0544ce8604b9fc7a4727))

## [0.2.51](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.50...v0.2.51) (2026-09-10)


### Miscellaneous

* **deps:** lock file maintenance ([#430](https://github.com/MustardSeedNetworks/trellis/issues/430)) ([1c17252](https://github.com/MustardSeedNetworks/trellis/commit/1c17252eea0e0a0b220a9dd0a2e9ba0b3a78164e))
* **deps:** update dependency postcss to v8.5.28 ([#427](https://github.com/MustardSeedNetworks/trellis/issues/427)) ([e2c5de8](https://github.com/MustardSeedNetworks/trellis/commit/e2c5de8f72ec37440282390df3bb728abc55a0f4))

## [0.2.50](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.49...v0.2.50) (2026-09-10)


### Miscellaneous

* **deps:** lock file maintenance ([#425](https://github.com/MustardSeedNetworks/trellis/issues/425)) ([5bbd247](https://github.com/MustardSeedNetworks/trellis/commit/5bbd2476a3005ded3c269c9c28661f0516684525))

## [0.2.49](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.48...v0.2.49) (2026-09-09)


### Miscellaneous

* **deps:** lock file maintenance ([#423](https://github.com/MustardSeedNetworks/trellis/issues/423)) ([cf5af1c](https://github.com/MustardSeedNetworks/trellis/commit/cf5af1c9d9bf73ac34a026f1b0c88f288b15658a))
* **deps:** update goreleaser/goreleaser-cross docker tag to v1.27.1 ([#421](https://github.com/MustardSeedNetworks/trellis/issues/421)) ([a934622](https://github.com/MustardSeedNetworks/trellis/commit/a934622b19d61bb093ef182db69f98f2faf738dd))
* **deps:** update storybook monorepo to v10.6.0 ([#422](https://github.com/MustardSeedNetworks/trellis/issues/422)) ([c4c3d1c](https://github.com/MustardSeedNetworks/trellis/commit/c4c3d1c8a03d6825ff04fa99beb143d077f95418))

## [0.2.48](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.47...v0.2.48) (2026-09-09)


### Features

* **capture:** monitor-mode acquisition on Linux 2.4 GHz ([#419](https://github.com/MustardSeedNetworks/trellis/issues/419)) ([53b0f53](https://github.com/MustardSeedNetworks/trellis/commit/53b0f535d6751a2518f8b68973405279f90c4118))

## [0.2.47](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.46...v0.2.47) (2026-09-09)


### Bug Fixes

* **survey:** bound floor-plan pixels, not just bytes ([#416](https://github.com/MustardSeedNetworks/trellis/issues/416)) ([b9f0c78](https://github.com/MustardSeedNetworks/trellis/commit/b9f0c789b7c8a3243f3f1e03c3752c2524f8b10b))
* **ui:** announce a refused floor plan and zoom the surface on ctrl+wheel ([#418](https://github.com/MustardSeedNetworks/trellis/issues/418)) ([fb3ecbd](https://github.com/MustardSeedNetworks/trellis/commit/fb3ecbd8cb86bf56679bd68c289616442e0be399)), closes [#17](https://github.com/MustardSeedNetworks/trellis/issues/17)

## [0.2.46](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.45...v0.2.46) (2026-09-09)


### Continuous Integration

* skip the golangci-lint action cache so lint reflects the tree ([#412](https://github.com/MustardSeedNetworks/trellis/issues/412)) ([959120f](https://github.com/MustardSeedNetworks/trellis/commit/959120ff1e30de081db7db7adf05a25a092662e4))

## [0.2.45](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.44...v0.2.45) (2026-09-09)


### Miscellaneous

* **deps:** lock file maintenance ([#407](https://github.com/MustardSeedNetworks/trellis/issues/407)) ([d46c0f2](https://github.com/MustardSeedNetworks/trellis/commit/d46c0f24c9e2b44c722f0694adab95bba46aa909))
* **deps:** lock file maintenance ([#411](https://github.com/MustardSeedNetworks/trellis/issues/411)) ([d35f166](https://github.com/MustardSeedNetworks/trellis/commit/d35f1669a7b953f2fe64aaa076e2691a1502b600))
* **deps:** update mustardseednetworks/.github action to v1.13.0 ([#410](https://github.com/MustardSeedNetworks/trellis/issues/410)) ([9ae6aaf](https://github.com/MustardSeedNetworks/trellis/commit/9ae6aafdda36de1534a87f0ebca966aaaa4ed411))

## [0.2.44](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.43...v0.2.44) (2026-09-08)


### Miscellaneous

* **deps:** update dependency @biomejs/biome to v2.5.12 ([#367](https://github.com/MustardSeedNetworks/trellis/issues/367)) ([7e02ee0](https://github.com/MustardSeedNetworks/trellis/commit/7e02ee04f73266ccbbec2e53fe973b56a4356009))

## [0.2.43](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.42...v0.2.43) (2026-09-08)


### Bug Fixes

* **build:** pin the buf that make lint runs ([#402](https://github.com/MustardSeedNetworks/trellis/issues/402)) ([fb59f50](https://github.com/MustardSeedNetworks/trellis/commit/fb59f50ecb5d94a0ec64785815b536770df64a37)), closes [#396](https://github.com/MustardSeedNetworks/trellis/issues/396)

## [0.2.42](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.41...v0.2.42) (2026-09-08)


### Bug Fixes

* **deps:** update module golang.org/x/sys to v0.48.0 ([#399](https://github.com/MustardSeedNetworks/trellis/issues/399)) ([f1d8e28](https://github.com/MustardSeedNetworks/trellis/commit/f1d8e28b3d75fbff543f5e4076b7ca7d8973d156))

## [0.2.41](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.40...v0.2.41) (2026-09-08)


### Performance Improvements

* **ci:** cache the buf binary instead of rebuilding it every run ([#397](https://github.com/MustardSeedNetworks/trellis/issues/397)) ([ad82f2f](https://github.com/MustardSeedNetworks/trellis/commit/ad82f2fd626c7d55bca31bbf8f96f9094155ed39)), closes [#194](https://github.com/MustardSeedNetworks/trellis/issues/194)

## [0.2.40](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.39...v0.2.40) (2026-09-08)


### Features

* **survey:** rename and delete a floor, and put a refused plan on its own ([#392](https://github.com/MustardSeedNetworks/trellis/issues/392)) ([05961a8](https://github.com/MustardSeedNetworks/trellis/commit/05961a845239ea20fa4ee9f90a30661b3bbcc553))

## [0.2.39](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.38...v0.2.39) (2026-09-08)


### Features

* **survey:** store a failed measurement as an attempted point ([#388](https://github.com/MustardSeedNetworks/trellis/issues/388)) ([dfe9fa4](https://github.com/MustardSeedNetworks/trellis/commit/dfe9fa4d97768318fc3c9d1b21cfaf18848e4036)), closes [#62](https://github.com/MustardSeedNetworks/trellis/issues/62) [#63](https://github.com/MustardSeedNetworks/trellis/issues/63)

## [0.2.38](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.37...v0.2.38) (2026-09-08)


### Features

* **survey:** SNR dead-zone analysis with its own dB threshold ([#383](https://github.com/MustardSeedNetworks/trellis/issues/383)) ([c6cff5e](https://github.com/MustardSeedNetworks/trellis/commit/c6cff5edead3c46f56f752ad318786f50af0bac5)), closes [#344](https://github.com/MustardSeedNetworks/trellis/issues/344)

## [0.2.37](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.36...v0.2.37) (2026-09-07)


### Bug Fixes

* **survey:** size sample markers by how close the readings lie ([#381](https://github.com/MustardSeedNetworks/trellis/issues/381)) ([c6d87b7](https://github.com/MustardSeedNetworks/trellis/commit/c6d87b7ffcd28a7199c1e45599353e4d15c68ba5))

## [0.2.36](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.35...v0.2.36) (2026-09-07)


### Bug Fixes

* **survey:** re-measure Gate G1 on AirMapper ground truth ([#374](https://github.com/MustardSeedNetworks/trellis/issues/374)) ([7c7375c](https://github.com/MustardSeedNetworks/trellis/commit/7c7375c0ed5e47568720c99e42636c910844097d))


### Miscellaneous

* **deps:** lock file maintenance ([#379](https://github.com/MustardSeedNetworks/trellis/issues/379)) ([4caa5c2](https://github.com/MustardSeedNetworks/trellis/commit/4caa5c28d987c4656a912dddf3504757c0ceac95))

## [0.2.35](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.34...v0.2.35) (2026-09-07)


### Bug Fixes

* **deps:** update dependency @bufbuild/protobuf to v2.14.1 ([#375](https://github.com/MustardSeedNetworks/trellis/issues/375)) ([7023216](https://github.com/MustardSeedNetworks/trellis/commit/70232169f3d1e0086294766c9515855d7f16afd1))

## [0.2.34](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.33...v0.2.34) (2026-09-07)


### Continuous Integration

* add the fleet markdown gate, changed-path filter and build verification ([#370](https://github.com/MustardSeedNetworks/trellis/issues/370)) ([92d086b](https://github.com/MustardSeedNetworks/trellis/commit/92d086ba32e0a0341417c0331f036577df264d2c))

## [0.2.33](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.32...v0.2.33) (2026-09-07)


### Miscellaneous

* settle the bookkeeping GitHub never saw (T-C0) ([#366](https://github.com/MustardSeedNetworks/trellis/issues/366)) ([c91f09b](https://github.com/MustardSeedNetworks/trellis/commit/c91f09b805abae904f610b7f50483fd9dc3d3f33)), closes [#354](https://github.com/MustardSeedNetworks/trellis/issues/354)

## [0.2.32](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.31...v0.2.32) (2026-09-07)


### Features

* **survey:** validate the AirMapper importer against Link-Live's own decode ([#363](https://github.com/MustardSeedNetworks/trellis/issues/363)) ([15c554b](https://github.com/MustardSeedNetworks/trellis/commit/15c554bb596a545da529d53e7cee3cd0a376e27a))

## [0.2.31](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.30...v0.2.31) (2026-09-07)


### Features

* **rf:** run Gate G1 and record the result ([#359](https://github.com/MustardSeedNetworks/trellis/issues/359)) ([ca826c1](https://github.com/MustardSeedNetworks/trellis/commit/ca826c1dd132723ac62e7ce28a315f1f8d2e6520))


### Bug Fixes

* **import:** an AirMagnet AP placement is not addressed by its media type ([ca826c1](https://github.com/MustardSeedNetworks/trellis/commit/ca826c1dd132723ac62e7ce28a315f1f8d2e6520))

## [0.2.30](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.29...v0.2.30) (2026-09-07)


### Bug Fixes

* **ui:** the rail lists only pages that exist, and a wrong address says so ([#350](https://github.com/MustardSeedNetworks/trellis/issues/350)) ([ac53e88](https://github.com/MustardSeedNetworks/trellis/commit/ac53e88993eb9058abdd86d2f047b1fe4fbac260))

## [0.2.29](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.28...v0.2.29) (2026-09-07)


### Miscellaneous

* **deps:** update mustardseednetworks/.github action to v1.11.0 ([#346](https://github.com/MustardSeedNetworks/trellis/issues/346)) ([bcba45f](https://github.com/MustardSeedNetworks/trellis/commit/bcba45f675b1dfbe50d6ab20c93f62a55acb5a63))

## [0.2.28](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.27...v0.2.28) (2026-09-07)


### Features

* **live:** say how old a paused reading is ([#348](https://github.com/MustardSeedNetworks/trellis/issues/348)) ([a09f8f7](https://github.com/MustardSeedNetworks/trellis/commit/a09f8f73c4a4516798f3b1bd62bd80e5913a39f5))


### Miscellaneous

* **deps:** lock file maintenance ([#336](https://github.com/MustardSeedNetworks/trellis/issues/336)) ([109f2f7](https://github.com/MustardSeedNetworks/trellis/commit/109f2f7496ce1c526c9a1f072f7b7d4699b689ed))

## [0.2.27](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.26...v0.2.27) (2026-09-07)


### Bug Fixes

* **coverage:** the dead-zone findings are about RSSI, and now say so ([#345](https://github.com/MustardSeedNetworks/trellis/issues/345)) ([b484d82](https://github.com/MustardSeedNetworks/trellis/commit/b484d82e4347ad6ad67ee2664805b553a411cdcb))
* **survey:** refuse a floor plan that would strand the measurements on it ([#343](https://github.com/MustardSeedNetworks/trellis/issues/343)) ([2e5d742](https://github.com/MustardSeedNetworks/trellis/commit/2e5d7423e19c39b53d568fc48084d90a10cd2c14))

## [0.2.26](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.25...v0.2.26) (2026-09-06)


### Bug Fixes

* **import:** import an AirMapper archive that has no .serial member ([#335](https://github.com/MustardSeedNetworks/trellis/issues/335)) ([086d316](https://github.com/MustardSeedNetworks/trellis/commit/086d316bcde55cb978a86e6889ad59af7c3e3c9a))


### Continuous Integration

* run the pinned golangci-lint instead of whatever is on PATH ([#332](https://github.com/MustardSeedNetworks/trellis/issues/332)) ([53100c6](https://github.com/MustardSeedNetworks/trellis/commit/53100c645c430751953a4cb49913f73e56769efb))


### Miscellaneous

* **deps:** update dependency @biomejs/biome to v2.5.12 ([#334](https://github.com/MustardSeedNetworks/trellis/issues/334)) ([56f1aac](https://github.com/MustardSeedNetworks/trellis/commit/56f1aac120e8e6eba79b8273a7b722dd0bebd024))

## [0.2.25](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.24...v0.2.25) (2026-09-06)


### Features

* **report:** map every layer a floor measured, plan or not ([#325](https://github.com/MustardSeedNetworks/trellis/issues/325)) ([4b1a29e](https://github.com/MustardSeedNetworks/trellis/commit/4b1a29e883d80c348afa1a1574cbd9e88197e3c9))


### Bug Fixes

* **import:** read an AirMagnet file's row prefixes ([#329](https://github.com/MustardSeedNetworks/trellis/issues/329)) ([41393e6](https://github.com/MustardSeedNetworks/trellis/commit/41393e610aff2fe8f576278fc001511cee8fa8b2))

## [0.2.24](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.23...v0.2.24) (2026-09-06)


### Features

* **import:** read AirMagnet Survey .svd exports ([#324](https://github.com/MustardSeedNetworks/trellis/issues/324)) ([29d9365](https://github.com/MustardSeedNetworks/trellis/commit/29d9365ea061eade77ef9a5c80e1416827243ee3))

## [0.2.23](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.22...v0.2.23) (2026-09-05)


### Continuous Integration

* retry a failed main run once so a flake cannot hold a release ([#319](https://github.com/MustardSeedNetworks/trellis/issues/319)) ([4a4d3fa](https://github.com/MustardSeedNetworks/trellis/commit/4a4d3fabd18e7ebbb1bc9eccc3fbb001690aba4e))

## [0.2.22](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.21...v0.2.22) (2026-09-05)


### Continuous Integration

* give release-please's gh calls a repository ([#317](https://github.com/MustardSeedNetworks/trellis/issues/317)) ([cc044a7](https://github.com/MustardSeedNetworks/trellis/commit/cc044a7b3f55e95d8c47a19726f8144ae16ab2a8)), closes [#316](https://github.com/MustardSeedNetworks/trellis/issues/316)

## [0.2.21](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.20...v0.2.21) (2026-09-05)


### Bug Fixes

* **deps:** update dependency react-router to v8.3.1 ([#312](https://github.com/MustardSeedNetworks/trellis/issues/312)) ([6ae0d49](https://github.com/MustardSeedNetworks/trellis/commit/6ae0d493a8948f73fb225456e3b50a4d32f98b77))


### Continuous Integration

* tell a registry outage apart from a vulnerability in npm audit ([#315](https://github.com/MustardSeedNetworks/trellis/issues/315)) ([84b7b91](https://github.com/MustardSeedNetworks/trellis/commit/84b7b91a6ab74d51221bb9fd852e3b3035ee3a24)), closes [#314](https://github.com/MustardSeedNetworks/trellis/issues/314)

## [0.2.20](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.19...v0.2.20) (2026-09-04)


### Features

* **survey:** measure throughput at a point and map it as its own layer ([#304](https://github.com/MustardSeedNetworks/trellis/issues/304)) ([9146222](https://github.com/MustardSeedNetworks/trellis/commit/914622214fd479d5281409089e78cb4f2fffdca0))
* **survey:** upload a floor plan and calibrate what a pixel of it is worth ([#306](https://github.com/MustardSeedNetworks/trellis/issues/306)) ([a833c10](https://github.com/MustardSeedNetworks/trellis/commit/a833c10b79030dacc6b928cf72bdbd63011e6735))


### Continuous Integration

* arm auto-merge on the release PR ([#309](https://github.com/MustardSeedNetworks/trellis/issues/309)) ([040cbd4](https://github.com/MustardSeedNetworks/trellis/commit/040cbd4c6937fd8759d1b03c5e3cfa0df926077a)), closes [#308](https://github.com/MustardSeedNetworks/trellis/issues/308)
* collapse the file-size gate to one enforced limit ([#311](https://github.com/MustardSeedNetworks/trellis/issues/311)) ([94f04ac](https://github.com/MustardSeedNetworks/trellis/commit/94f04ac7e4c61c25ea2b2e6a5d566acf62b7de25)), closes [#310](https://github.com/MustardSeedNetworks/trellis/issues/310)
* wire the shared dependency-review gate into CI ([#288](https://github.com/MustardSeedNetworks/trellis/issues/288)) ([b2bd0d1](https://github.com/MustardSeedNetworks/trellis/commit/b2bd0d1924e10815b64df96f31d9ff2826211079)), closes [#287](https://github.com/MustardSeedNetworks/trellis/issues/287)

## [0.2.19](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.18...v0.2.19) (2026-09-04)


### Features

* **api:** serve a survey's floors and scope the heatmap to one of them ([#282](https://github.com/MustardSeedNetworks/trellis/issues/282)) ([d77e013](https://github.com/MustardSeedNetworks/trellis/commit/d77e0134f792ecf25ec9f012087b2328f3346d95)), closes [#65](https://github.com/MustardSeedNetworks/trellis/issues/65)
* **coverage:** read the measured value under the pointer and zoom the surface ([#286](https://github.com/MustardSeedNetworks/trellis/issues/286)) ([5a1cf7b](https://github.com/MustardSeedNetworks/trellis/commit/5a1cf7b15a6f4bb34c4a5729b8b2b8e7bacd916a))
* **live:** read the airspace this host hears, without recording a survey ([#296](https://github.com/MustardSeedNetworks/trellis/issues/296)) ([80efab8](https://github.com/MustardSeedNetworks/trellis/commit/80efab8bdf696f223ed90f76c58bca16c96ef608))
* **survey:** place a walk's readings along the way between two marks ([#301](https://github.com/MustardSeedNetworks/trellis/issues/301)) ([9b9d5c9](https://github.com/MustardSeedNetworks/trellis/commit/9b9d5c9183ae4d70e5896cdace4c07a089f8d5d6)), closes [#300](https://github.com/MustardSeedNetworks/trellis/issues/300)
* **survey:** walk a floor continuously instead of stopping at every point ([#299](https://github.com/MustardSeedNetworks/trellis/issues/299)) ([71d0b29](https://github.com/MustardSeedNetworks/trellis/commit/71d0b29b875a5b46f87832885c50133fa348ac8f)), closes [#298](https://github.com/MustardSeedNetworks/trellis/issues/298)
* **ui:** wire the survey page to the walk lifecycle the service already serves ([#268](https://github.com/MustardSeedNetworks/trellis/issues/268)) ([d2db80b](https://github.com/MustardSeedNetworks/trellis/commit/d2db80b9d40bab250e70507bf435e43a69f99ca8)), closes [#267](https://github.com/MustardSeedNetworks/trellis/issues/267)


### Bug Fixes

* **survey:** cap what one AirMapper archive entry may inflate to ([#272](https://github.com/MustardSeedNetworks/trellis/issues/272)) ([852bb0e](https://github.com/MustardSeedNetworks/trellis/commit/852bb0e2eacb1135578b080c04c2bc039e569da0)), closes [#271](https://github.com/MustardSeedNetworks/trellis/issues/271)
* **trellisd:** refuse a non-loopback TRELLIS_ADDR at startup ([#270](https://github.com/MustardSeedNetworks/trellis/issues/270)) ([0d2fbdb](https://github.com/MustardSeedNetworks/trellis/commit/0d2fbdb7f924c55fba82c650a2923f544a64a857))


### Performance Improvements

* **ui:** load each page lazily so the entry chunk stops carrying all four ([#281](https://github.com/MustardSeedNetworks/trellis/issues/281)) ([6027252](https://github.com/MustardSeedNetworks/trellis/commit/6027252cb4832bac8daac748375af1d0434e260c))


### Documentation

* state what exists as of 2026-09-03 and the Seed/Trellis Wi-Fi decision ([#280](https://github.com/MustardSeedNetworks/trellis/issues/280)) ([dc4937c](https://github.com/MustardSeedNetworks/trellis/commit/dc4937c3460be6568466b523aae2979d87424724))


### Tests

* **e2e:** import, threshold and report journeys through the daemon ([#274](https://github.com/MustardSeedNetworks/trellis/issues/274)) ([90e8051](https://github.com/MustardSeedNetworks/trellis/commit/90e8051fa7b017ff1208ba28afab8a3bfc4550cb))


### Continuous Integration

* block on token discipline and add the Storybook interaction/a11y gate ([#275](https://github.com/MustardSeedNetworks/trellis/issues/275)) ([ee5a0bd](https://github.com/MustardSeedNetworks/trellis/commit/ee5a0bd179e381c28a8aec14946a35cda703d7d3)), closes [#145](https://github.com/MustardSeedNetworks/trellis/issues/145)
* gate workflow changes on actionlint and zizmor ([#292](https://github.com/MustardSeedNetworks/trellis/issues/292)) ([80303ea](https://github.com/MustardSeedNetworks/trellis/commit/80303ea20f0d774763bb2803694df5d05b706e28)), closes [#291](https://github.com/MustardSeedNetworks/trellis/issues/291)
* give each main commit its own concurrency group ([#279](https://github.com/MustardSeedNetworks/trellis/issues/279)) ([fd2b20b](https://github.com/MustardSeedNetworks/trellis/commit/fd2b20bb1a97c572ca52c613b6fc76f8a92c2bef)), closes [#278](https://github.com/MustardSeedNetworks/trellis/issues/278)


### Miscellaneous

* **deps:** lock file maintenance ([#269](https://github.com/MustardSeedNetworks/trellis/issues/269)) ([9d2a90c](https://github.com/MustardSeedNetworks/trellis/commit/9d2a90cb0f3cb0a83b981af5bd7c7dcafbd2df7c))
* **deps:** lock file maintenance ([#277](https://github.com/MustardSeedNetworks/trellis/issues/277)) ([4a9201d](https://github.com/MustardSeedNetworks/trellis/commit/4a9201dea54e10f6e352a046e8c2145dcc81ddd0))
* **deps:** lock file maintenance ([#285](https://github.com/MustardSeedNetworks/trellis/issues/285)) ([7ddf706](https://github.com/MustardSeedNetworks/trellis/commit/7ddf706a47398a078b79b80f6f3d8c2cda0e43a8))
* **deps:** lock file maintenance ([#289](https://github.com/MustardSeedNetworks/trellis/issues/289)) ([ea39da0](https://github.com/MustardSeedNetworks/trellis/commit/ea39da0764b3fb10ea5ad41d2a44b6b710a3b355))
* **deps:** lock file maintenance ([#293](https://github.com/MustardSeedNetworks/trellis/issues/293)) ([63d842c](https://github.com/MustardSeedNetworks/trellis/commit/63d842c1da579a00563900d9e05e477f078e85a5))
* **deps:** lock file maintenance ([#302](https://github.com/MustardSeedNetworks/trellis/issues/302)) ([1061e00](https://github.com/MustardSeedNetworks/trellis/commit/1061e007e18795d37964eba7badcf2c791ea4a72))
* **deps:** update dependency @biomejs/biome to v2.5.11 ([#265](https://github.com/MustardSeedNetworks/trellis/issues/265)) ([09189a2](https://github.com/MustardSeedNetworks/trellis/commit/09189a2fb00ec3e8eea80fee2ab190c0f5cb133c))
* **deps:** update dependency @biomejs/biome to v2.5.11 ([#276](https://github.com/MustardSeedNetworks/trellis/issues/276)) ([ffdc941](https://github.com/MustardSeedNetworks/trellis/commit/ffdc9412825e9b76dbd8a0e59a1f384f3c6c6f44))
* **deps:** update dependency @vitejs/plugin-react to v6.1.1 ([#297](https://github.com/MustardSeedNetworks/trellis/issues/297)) ([33a2c3b](https://github.com/MustardSeedNetworks/trellis/commit/33a2c3bc1d16fd568638b0aaf0c1edcd498da05b))
* refresh Go dependencies and fix Biome schema drift ([#264](https://github.com/MustardSeedNetworks/trellis/issues/264)) ([f98e2b9](https://github.com/MustardSeedNetworks/trellis/commit/f98e2b94e5bc89247478d7ab20d24959115c6931)), closes [#263](https://github.com/MustardSeedNetworks/trellis/issues/263)

## [0.2.18](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.17...v0.2.18) (2026-09-01)


### Bug Fixes

* **ci:** make the issue-title gate clear itself and accept the house style ([#262](https://github.com/MustardSeedNetworks/trellis/issues/262)) ([aa1f70e](https://github.com/MustardSeedNetworks/trellis/commit/aa1f70edbd46f520431be0ae4519fee28cbb1e3f))


### Continuous Integration

* never cancel a CI run on main ([#260](https://github.com/MustardSeedNetworks/trellis/issues/260)) ([33c1595](https://github.com/MustardSeedNetworks/trellis/commit/33c1595e0cd78de1152ac760fb29bc2774ae9f4a))

## [0.2.17](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.16...v0.2.17) (2026-08-31)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.102.5 ([#225](https://github.com/MustardSeedNetworks/trellis/issues/225)) ([090ab13](https://github.com/MustardSeedNetworks/trellis/commit/090ab1375c9f8d6099f4324e3f461a5ade204849))
* **deps:** update dependency @tanstack/react-query to v5.102.6 ([#233](https://github.com/MustardSeedNetworks/trellis/issues/233)) ([a652cbe](https://github.com/MustardSeedNetworks/trellis/commit/a652cbee8f6cbfe3efd4d6b88c750667bb4a7f54))
* **deps:** update dependency @tanstack/react-query to v5.102.7 ([#237](https://github.com/MustardSeedNetworks/trellis/issues/237)) ([06b268c](https://github.com/MustardSeedNetworks/trellis/commit/06b268cabf59a1b505b53f42af83c927bd04c7ee))
* **deps:** update dependency @tanstack/react-query to v5.102.8 ([#242](https://github.com/MustardSeedNetworks/trellis/issues/242)) ([5ffa551](https://github.com/MustardSeedNetworks/trellis/commit/5ffa5510b85932c1e857217ebb0c9c60c6e7cd8d))


### Documentation

* add a security policy that leads with the unauthenticated daemon ([#253](https://github.com/MustardSeedNetworks/trellis/issues/253)) ([ae6d9af](https://github.com/MustardSeedNetworks/trellis/commit/ae6d9afff0a23cc268316baeb36182a332d85863))
* reconcile CI.md with the pipeline it describes ([#255](https://github.com/MustardSeedNetworks/trellis/issues/255)) ([a165252](https://github.com/MustardSeedNetworks/trellis/commit/a16525279eb51c42abd2547173c55c7b041f01c0))


### Tests

* **capture:** fail a cadence run that completed one scan ([#251](https://github.com/MustardSeedNetworks/trellis/issues/251)) ([1aff054](https://github.com/MustardSeedNetworks/trellis/commit/1aff0548f35fd89d0db9a1f033981b6b52b56e23))
* **survey:** cover the .SurveyResult decoder and stop its oracle self-disabling ([#230](https://github.com/MustardSeedNetworks/trellis/issues/230)) ([dec4d92](https://github.com/MustardSeedNetworks/trellis/commit/dec4d92c51db143579aeac896a647f10324a29aa)), closes [#229](https://github.com/MustardSeedNetworks/trellis/issues/229)
* turn off Node's unused webstorage global instead of warning per file ([#228](https://github.com/MustardSeedNetworks/trellis/issues/228)) ([a198a93](https://github.com/MustardSeedNetworks/trellis/commit/a198a931df4105236b115f9c5ca327d6db59b01b)), closes [#227](https://github.com/MustardSeedNetworks/trellis/issues/227)
* **ui:** cover the survey pages and gate frontend coverage ([#232](https://github.com/MustardSeedNetworks/trellis/issues/232)) ([9b7648e](https://github.com/MustardSeedNetworks/trellis/commit/9b7648e773589b0d5b94c11dc43c7489f882c3da))


### Continuous Integration

* collect Go coverage and enforce an anti-regression floor ([#236](https://github.com/MustardSeedNetworks/trellis/issues/236)) ([5cae57f](https://github.com/MustardSeedNetworks/trellis/commit/5cae57fbe4dd292c49f1198c9626a21cc144aa74)), closes [#235](https://github.com/MustardSeedNetworks/trellis/issues/235)
* fail the build on open High CodeQL alerts ([#239](https://github.com/MustardSeedNetworks/trellis/issues/239)) ([cbfc530](https://github.com/MustardSeedNetworks/trellis/commit/cbfc53004904f6074b3c9169230f42c7c906fe0a)), closes [#238](https://github.com/MustardSeedNetworks/trellis/issues/238)
* make release builds reproducible ([#257](https://github.com/MustardSeedNetworks/trellis/issues/257)) ([34a3696](https://github.com/MustardSeedNetworks/trellis/commit/34a3696ed1f0693cc582c021bd1b394158db89aa))
* pin the dead-code analysis tools ([#244](https://github.com/MustardSeedNetworks/trellis/issues/244)) ([a8aaabb](https://github.com/MustardSeedNetworks/trellis/commit/a8aaabb99fa950e767626ec5f4bd98f2220cb407)), closes [#243](https://github.com/MustardSeedNetworks/trellis/issues/243)
* stop checkout persisting credentials into the workspace ([#241](https://github.com/MustardSeedNetworks/trellis/issues/241)) ([58c12ea](https://github.com/MustardSeedNetworks/trellis/commit/58c12eaa79a6ddb2f722504dfd132043140b4411)), closes [#240](https://github.com/MustardSeedNetworks/trellis/issues/240)


### Miscellaneous

* **deps:** lock file maintenance ([#245](https://github.com/MustardSeedNetworks/trellis/issues/245)) ([2f31550](https://github.com/MustardSeedNetworks/trellis/commit/2f315500c9b5abb49fc0281f35746f1969207b1f))
* **deps:** update dependency @biomejs/biome to v2.5.11 ([#249](https://github.com/MustardSeedNetworks/trellis/issues/249)) ([644d81f](https://github.com/MustardSeedNetworks/trellis/commit/644d81f8f9b946649958dfc5e1633dc2b78b58fe))
* **deps:** update dependency @testing-library/react to v16.3.3 ([#246](https://github.com/MustardSeedNetworks/trellis/issues/246)) ([98a0e33](https://github.com/MustardSeedNetworks/trellis/commit/98a0e339bed83a825efabfaf4e3d75f479bd7d94))
* **deps:** update dependency @types/node to v26.4.0 ([#234](https://github.com/MustardSeedNetworks/trellis/issues/234)) ([ca3d06d](https://github.com/MustardSeedNetworks/trellis/commit/ca3d06d6c1afe63777de409ec1fdb42f44356b8f))
* **npm:** soak package releases for seven days before resolving them ([#248](https://github.com/MustardSeedNetworks/trellis/issues/248)) ([9d6cbcf](https://github.com/MustardSeedNetworks/trellis/commit/9d6cbcfbfa0c7c592310e253a0d3faa6b8c17e8e))

## [0.2.16](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.15...v0.2.16) (2026-08-29)


### Tests

* **survey:** assert heatmap and dead-zone values, not just non-nil ([#223](https://github.com/MustardSeedNetworks/trellis/issues/223)) ([8add777](https://github.com/MustardSeedNetworks/trellis/commit/8add777861730db3a5a669b60b550c06589759d8)), closes [#222](https://github.com/MustardSeedNetworks/trellis/issues/222)

## [0.2.15](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.14...v0.2.15) (2026-08-28)


### Tests

* add browser coverage against the daemon-served UI ([#214](https://github.com/MustardSeedNetworks/trellis/issues/214)) ([d1334f2](https://github.com/MustardSeedNetworks/trellis/commit/d1334f2e146afe50a69176cbd83480f51f3e9ae5))

## [0.2.14](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.13...v0.2.14) (2026-08-28)


### Continuous Integration

* bring security scanning to parity with the sibling repos ([#217](https://github.com/MustardSeedNetworks/trellis/issues/217)) ([701973b](https://github.com/MustardSeedNetworks/trellis/commit/701973bf3631b9182db2acda53b03f73c07f7c98)), closes [#216](https://github.com/MustardSeedNetworks/trellis/issues/216)

## [0.2.13](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.12...v0.2.13) (2026-08-28)


### Tests

* split survey tests and assert what ListSurveys returns ([#211](https://github.com/MustardSeedNetworks/trellis/issues/211)) ([d342e75](https://github.com/MustardSeedNetworks/trellis/commit/d342e75ce4a6ee2721e5907c2cf629dc5f3ebb65)), closes [#210](https://github.com/MustardSeedNetworks/trellis/issues/210)

## [0.2.12](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.11...v0.2.12) (2026-08-28)


### Tests

* stop i18next debug logging in the test run ([#207](https://github.com/MustardSeedNetworks/trellis/issues/207)) ([d1abed0](https://github.com/MustardSeedNetworks/trellis/commit/d1abed0c2a061e9d5eba83c280a4376a592b38f9)), closes [#206](https://github.com/MustardSeedNetworks/trellis/issues/206)


### Miscellaneous

* **deps:** lock file maintenance ([#208](https://github.com/MustardSeedNetworks/trellis/issues/208)) ([c7713bc](https://github.com/MustardSeedNetworks/trellis/commit/c7713bc3fabc3db81104fd3e471a3b0f2f6483fe))

## [0.2.11](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.10...v0.2.11) (2026-08-28)


### Continuous Integration

* use the App Client ID instead of the deprecated app-id input ([#200](https://github.com/MustardSeedNetworks/trellis/issues/200)) ([42e30fb](https://github.com/MustardSeedNetworks/trellis/commit/42e30fbe1c1739ae34f524d6650dbf14f8bdfefe))


### Miscellaneous

* **deps:** lock file maintenance ([#204](https://github.com/MustardSeedNetworks/trellis/issues/204)) ([0b7b60d](https://github.com/MustardSeedNetworks/trellis/commit/0b7b60d13ff491dd0e2e2414e228ccd48098a36e))

## [0.2.10](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.9...v0.2.10) (2026-08-28)


### Miscellaneous

* **deps:** lock file maintenance ([#202](https://github.com/MustardSeedNetworks/trellis/issues/202)) ([020d83e](https://github.com/MustardSeedNetworks/trellis/commit/020d83e60f3cffd0c8c60d5625963d9b6cfe720c))
* **deps:** update github actions ([#201](https://github.com/MustardSeedNetworks/trellis/issues/201)) ([5182b55](https://github.com/MustardSeedNetworks/trellis/commit/5182b55e16d1315a380863af2ca9dadc53f1e7d5))

## [0.2.9](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.8...v0.2.9) (2026-08-27)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.102.3 ([#195](https://github.com/MustardSeedNetworks/trellis/issues/195)) ([e00789d](https://github.com/MustardSeedNetworks/trellis/commit/e00789da71d1e5fa0c59d946e9a5ec43a8c5ba38))


### Miscellaneous

* **deps:** lock file maintenance ([#197](https://github.com/MustardSeedNetworks/trellis/issues/197)) ([9714003](https://github.com/MustardSeedNetworks/trellis/commit/97140030ce28e981c57744e16e38921dd3367926))
* **deps:** lock file maintenance ([#198](https://github.com/MustardSeedNetworks/trellis/issues/198)) ([f736ceb](https://github.com/MustardSeedNetworks/trellis/commit/f736cebfef2c8f19f2123400d953c7523a448552))
* **deps:** update dependency @types/node to v26.3.0 ([#196](https://github.com/MustardSeedNetworks/trellis/issues/196)) ([e3cd6e4](https://github.com/MustardSeedNetworks/trellis/commit/e3cd6e49ae03d408972576ca2a86c210dd95d6a1))

## [0.2.8](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.7...v0.2.8) (2026-08-27)


### Continuous Integration

* adopt shared-workflow v1.8.0 ([#186](https://github.com/MustardSeedNetworks/trellis/issues/186)) ([efd3046](https://github.com/MustardSeedNetworks/trellis/commit/efd30467eaba6df62ac3c2a795244624fe382866))
* make .nvmrc the only source for the Node version ([#188](https://github.com/MustardSeedNetworks/trellis/issues/188)) ([9322e7f](https://github.com/MustardSeedNetworks/trellis/commit/9322e7f5bfa424fe40f72b5ac117854136c7013b))
* refuse to release a tag whose commit never passed CI ([#190](https://github.com/MustardSeedNetworks/trellis/issues/190)) ([da8b21e](https://github.com/MustardSeedNetworks/trellis/commit/da8b21e09ba36928913d5bc9b929b214c6fffb9f))


### Miscellaneous

* **deps:** lock file maintenance ([#182](https://github.com/MustardSeedNetworks/trellis/issues/182)) ([8ce3621](https://github.com/MustardSeedNetworks/trellis/commit/8ce36217a5c8b326e4553954bb2859923e361f68))
* **deps:** move golang.org/x/mod off the advisory versions, stop passing on no tests ([#193](https://github.com/MustardSeedNetworks/trellis/issues/193)) ([cac7cc2](https://github.com/MustardSeedNetworks/trellis/commit/cac7cc2f35664b6f126fb4c59ae3137fc66461c8))

## [0.2.7](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.6...v0.2.7) (2026-08-27)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.34.0 ([#180](https://github.com/MustardSeedNetworks/trellis/issues/180)) ([1b6a445](https://github.com/MustardSeedNetworks/trellis/commit/1b6a445edab1af8b007c673b1ad34f3baebf45b6))

## [0.2.6](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.5...v0.2.6) (2026-08-27)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.102.1 ([#171](https://github.com/MustardSeedNetworks/trellis/issues/171)) ([02a2b5b](https://github.com/MustardSeedNetworks/trellis/commit/02a2b5b92cb54544a468e014c12be6d672c5833b))
* **deps:** update dependency @tanstack/react-query to v5.102.2 ([#176](https://github.com/MustardSeedNetworks/trellis/issues/176)) ([ef0daae](https://github.com/MustardSeedNetworks/trellis/commit/ef0daaea3917d1f5319c8e45cbd029aff0d72616))


### Continuous Integration

* **dead-code:** make one step actually gate, on reachability ([#175](https://github.com/MustardSeedNetworks/trellis/issues/175)) ([f8d4080](https://github.com/MustardSeedNetworks/trellis/commit/f8d40807e9db2d6a0554e206e97e13595d2e279d))


### Miscellaneous

* **deps:** lock file maintenance ([#173](https://github.com/MustardSeedNetworks/trellis/issues/173)) ([6ddb096](https://github.com/MustardSeedNetworks/trellis/commit/6ddb096e6659794e3a46c63e5fd3c0366e9e7fd7))
* **deps:** update dependency @types/react-dom to v19.2.5 ([#178](https://github.com/MustardSeedNetworks/trellis/issues/178)) ([59e0c04](https://github.com/MustardSeedNetworks/trellis/commit/59e0c0488100dcb79a40ebc488895d923065c2c0))
* **deps:** update node.js to v26.8.0 ([#172](https://github.com/MustardSeedNetworks/trellis/issues/172)) ([1a86337](https://github.com/MustardSeedNetworks/trellis/commit/1a863372635bf75d1612bfca7856a640bb519b71))
* **deps:** update node.js to v26.8.1 ([#179](https://github.com/MustardSeedNetworks/trellis/issues/179)) ([b208e70](https://github.com/MustardSeedNetworks/trellis/commit/b208e70817889dc21d2a8fd43a7f351ae76036e0))

## [0.2.5](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.4...v0.2.5) (2026-08-26)


### Bug Fixes

* **ci:** request the workflows scope for the release-please token ([#168](https://github.com/MustardSeedNetworks/trellis/issues/168)) ([af0ead4](https://github.com/MustardSeedNetworks/trellis/commit/af0ead4d49d2b6a0dbb75aab94a857379ac94746))


### Miscellaneous

* **deps:** lock file maintenance ([#169](https://github.com/MustardSeedNetworks/trellis/issues/169)) ([4e51037](https://github.com/MustardSeedNetworks/trellis/commit/4e51037849797de83bddb9ad8dd3c8e544446e27))

## [0.2.4](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.3...v0.2.4) (2026-08-25)


### Bug Fixes

* **deps:** update dependency @tanstack/react-query to v5.102.0 ([#165](https://github.com/MustardSeedNetworks/trellis/issues/165)) ([2d58260](https://github.com/MustardSeedNetworks/trellis/commit/2d582608923ae609ab05dbb2cc5a683f8c89c65a))

## [0.2.3](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.2...v0.2.3) (2026-08-25)


### Miscellaneous

* **trellisd:** take 8446 as the canonical port instead of generic 8080 ([#161](https://github.com/MustardSeedNetworks/trellis/issues/161)) ([bc79559](https://github.com/MustardSeedNetworks/trellis/commit/bc79559723f7628b0f23a0c404a4887c5f4073f2)), closes [#159](https://github.com/MustardSeedNetworks/trellis/issues/159)

## [0.2.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.1...v0.2.2) (2026-08-25)


### Bug Fixes

* **trellisd:** walk +1..+9 when the listening port is taken ([#156](https://github.com/MustardSeedNetworks/trellis/issues/156)) ([dd2e527](https://github.com/MustardSeedNetworks/trellis/commit/dd2e5278435050aaaf4aed03cc39ae53b1bce7ca)), closes [#151](https://github.com/MustardSeedNetworks/trellis/issues/151)

## [0.2.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.2.0...v0.2.1) (2026-08-25)


### Features

* **capture:** read the radio on Linux and Windows ([#147](https://github.com/MustardSeedNetworks/trellis/issues/147)) ([7d2fc73](https://github.com/MustardSeedNetworks/trellis/commit/7d2fc73ab9d752df2f83ccdd0e252619ed53e35d))

## [0.2.0](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.29...v0.2.0) (2026-08-25)


### ⚠ BREAKING CHANGES

* **capture:** link Wi-Fi capture into trellisd and bundle the daemon ([#138](https://github.com/MustardSeedNetworks/trellis/issues/138))

### Code Refactoring

* **capture:** link Wi-Fi capture into trellisd and bundle the daemon ([#138](https://github.com/MustardSeedNetworks/trellis/issues/138)) ([2ceec49](https://github.com/MustardSeedNetworks/trellis/commit/2ceec4978ac35eec9a473ffd85d202a1d0ac6406))


### Documentation

* **capture:** state Tier 1 privilege per platform, not as a blanket ([#141](https://github.com/MustardSeedNetworks/trellis/issues/141)) ([d6939fe](https://github.com/MustardSeedNetworks/trellis/commit/d6939fef9455aa5046a60a4557d263c4a8a446fd))


### Miscellaneous

* **deps:** lock file maintenance ([#139](https://github.com/MustardSeedNetworks/trellis/issues/139)) ([47396a7](https://github.com/MustardSeedNetworks/trellis/commit/47396a72887fe8aff661c9c655abaaa9fde9fa94))

## [0.1.29](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.28...v0.1.29) (2026-08-24)


### Features

* **capture:** add the macOS host-NIC Wi-Fi capture backend ([#132](https://github.com/MustardSeedNetworks/trellis/issues/132)) ([3e02bd5](https://github.com/MustardSeedNetworks/trellis/commit/3e02bd5df260ccb7b63258489e41a8030698ca20))

## [0.1.28](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.27...v0.1.28) (2026-08-24)


### Miscellaneous

* **deps:** lock file maintenance ([#134](https://github.com/MustardSeedNetworks/trellis/issues/134)) ([9c73d36](https://github.com/MustardSeedNetworks/trellis/commit/9c73d36851b63de7411364e180ca4c19dafff620))

## [0.1.27](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.26...v0.1.27) (2026-08-23)


### Bug Fixes

* **ui:** name the chosen file on the import page, and give the app a favicon ([#128](https://github.com/MustardSeedNetworks/trellis/issues/128)) ([634999d](https://github.com/MustardSeedNetworks/trellis/commit/634999deeeb1cdac15644f1b445cac3034ba616e)), closes [#126](https://github.com/MustardSeedNetworks/trellis/issues/126)

## [0.1.26](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.25...v0.1.26) (2026-08-23)


### Bug Fixes

* **ui:** call the origin the page was served from, not a hardcoded 127.0.0.1:8080 ([#125](https://github.com/MustardSeedNetworks/trellis/issues/125)) ([acc3593](https://github.com/MustardSeedNetworks/trellis/commit/acc35933c798da2eac33a6864508d0e8b695165b)), closes [#124](https://github.com/MustardSeedNetworks/trellis/issues/124)


### Miscellaneous

* **deps:** move to Go 1.27.0 ([#119](https://github.com/MustardSeedNetworks/trellis/issues/119)) ([f140023](https://github.com/MustardSeedNetworks/trellis/commit/f1400231ef9c099442153a3a2d3368c4f3b175d8))

## [0.1.25](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.24...v0.1.25) (2026-08-23)


### Bug Fixes

* **report:** put the coverage map in the report ([#122](https://github.com/MustardSeedNetworks/trellis/issues/122)) ([25cc1e5](https://github.com/MustardSeedNetworks/trellis/commit/25cc1e575b10522ac0af1ac065e0dc32ad3dadda)), closes [#120](https://github.com/MustardSeedNetworks/trellis/issues/120)

## [0.1.24](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.23...v0.1.24) (2026-08-23)


### Bug Fixes

* **heatmap:** draw the coverage map on the floor plan ([#118](https://github.com/MustardSeedNetworks/trellis/issues/118)) ([237b040](https://github.com/MustardSeedNetworks/trellis/commit/237b04002bbe05455fd80aa21c5076346a46fab3)), closes [#117](https://github.com/MustardSeedNetworks/trellis/issues/117)

## [0.1.23](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.22...v0.1.23) (2026-08-23)


### Bug Fixes

* **survey:** order scanned networks strongest-first, so the heatmap reads the serving AP ([#114](https://github.com/MustardSeedNetworks/trellis/issues/114)) ([8a6960d](https://github.com/MustardSeedNetworks/trellis/commit/8a6960dbfb09c9906c60a66c97ff786e3a807b29))

## [0.1.22](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.21...v0.1.22) (2026-08-23)


### Features

* **import:** read active surveys too, and persist what they record ([#112](https://github.com/MustardSeedNetworks/trellis/issues/112)) ([3ac76c2](https://github.com/MustardSeedNetworks/trellis/commit/3ac76c22bfcc937afde9da2b33504919bc1e122e))

## [0.1.21](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.20...v0.1.21) (2026-08-23)


### Features

* **survey:** store surveys in SQLite instead of one JSON file each ([#109](https://github.com/MustardSeedNetworks/trellis/issues/109)) ([9b992f9](https://github.com/MustardSeedNetworks/trellis/commit/9b992f9176b9936830a8e36dcc1f1dd64c8c1c48))

## [0.1.20](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.19...v0.1.20) (2026-08-22)


### Miscellaneous

* **deps:** lock file maintenance ([#107](https://github.com/MustardSeedNetworks/trellis/issues/107)) ([92477c6](https://github.com/MustardSeedNetworks/trellis/commit/92477c625f9d52a8fcea9060f66083c84826165e))

## [0.1.19](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.18...v0.1.19) (2026-08-22)


### Continuous Integration

* serialise Release Please so concurrent runs stop racing the ref ([#105](https://github.com/MustardSeedNetworks/trellis/issues/105)) ([3a7d0cf](https://github.com/MustardSeedNetworks/trellis/commit/3a7d0cf614f70a902fcc4fb333474c1fbc410991))

## [0.1.18](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.17...v0.1.18) (2026-08-22)


### Bug Fixes

* **deps:** update dependency lucide-react to v1.33.0 ([#103](https://github.com/MustardSeedNetworks/trellis/issues/103)) ([7de9d25](https://github.com/MustardSeedNetworks/trellis/commit/7de9d25181b2b40d162a72717fa321c69a21a868))


### Miscellaneous

* **deps:** update dependency @biomejs/biome to v2.5.10 ([#101](https://github.com/MustardSeedNetworks/trellis/issues/101)) ([7e05895](https://github.com/MustardSeedNetworks/trellis/commit/7e058953295463e325d52f31a7d4ed8cdd05a703))
* **deps:** update dependency @vitejs/plugin-react to v6.1.0 ([#20](https://github.com/MustardSeedNetworks/trellis/issues/20)) ([6b053fc](https://github.com/MustardSeedNetworks/trellis/commit/6b053fc01ff025d0176ba292462e536439ca213d))
* **deps:** update frontend toolchain ([#102](https://github.com/MustardSeedNetworks/trellis/issues/102)) ([6b7abce](https://github.com/MustardSeedNetworks/trellis/commit/6b7abceb03a8b6bad1647907b1290234ab43d2a6))

## [0.1.17](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.16...v0.1.17) (2026-08-22)


### Bug Fixes

* **deps:** let npm regenerate the lockfile, which unblocks Renovate ([#98](https://github.com/MustardSeedNetworks/trellis/issues/98)) ([e523073](https://github.com/MustardSeedNetworks/trellis/commit/e52307321fa39a0871c3872c5fa029d9fdaec650))

## [0.1.16](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.15...v0.1.16) (2026-08-22)


### Continuous Integration

* exempt bots from the issue-title lint ([#96](https://github.com/MustardSeedNetworks/trellis/issues/96)) ([86e5a13](https://github.com/MustardSeedNetworks/trellis/commit/86e5a13a57ba3337e03557d963fd26c3ef1069c2))

## [0.1.15](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.14...v0.1.15) (2026-08-21)


### Miscellaneous

* **deps:** update module honnef.co/go/tools to v0.8.1 ([#94](https://github.com/MustardSeedNetworks/trellis/issues/94)) ([55b8797](https://github.com/MustardSeedNetworks/trellis/commit/55b8797ebf7a296ca9c958bfacbc77008b72a223))

## [0.1.14](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.13...v0.1.14) (2026-08-21)


### Continuous Integration

* refuse to start tests while orphaned test binaries are running ([#90](https://github.com/MustardSeedNetworks/trellis/issues/90)) ([4a1fb2f](https://github.com/MustardSeedNetworks/trellis/commit/4a1fb2f4ba17e2a3155af93d40540a329f43d0ee))
* stop the PR body lint cutting Testing Evidence at a fenced heading ([#93](https://github.com/MustardSeedNetworks/trellis/issues/93)) ([a26a072](https://github.com/MustardSeedNetworks/trellis/commit/a26a072bff54c0e773d2194d5bab6dbf1f7b2f1f))


### Miscellaneous

* **deps:** update dependency @babel/core to v8 ([#86](https://github.com/MustardSeedNetworks/trellis/issues/86)) ([3b62940](https://github.com/MustardSeedNetworks/trellis/commit/3b629404b11fee727aaff9c98f7ebabec4e040c1))

## [0.1.13](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.12...v0.1.13) (2026-08-21)


### Features

* **build:** enable the React Compiler, keeping every existing memo ([#85](https://github.com/MustardSeedNetworks/trellis/issues/85)) ([d88f823](https://github.com/MustardSeedNetworks/trellis/commit/d88f823ec729aad03d1723db3deee630d9c370e0))


### Bug Fixes

* **test:** run the React Compiler in vitest, so tests exercise what ships ([#88](https://github.com/MustardSeedNetworks/trellis/issues/88)) ([0ce6aff](https://github.com/MustardSeedNetworks/trellis/commit/0ce6affea912ef945a3d2c5e8ee8a53aad73e254))

## [0.1.12](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.11...v0.1.12) (2026-08-20)


### Features

* **reports:** let the operator choose what the report contains ([#84](https://github.com/MustardSeedNetworks/trellis/issues/84)) ([a4fc3f5](https://github.com/MustardSeedNetworks/trellis/commit/a4fc3f550fd8e1af782e2a2be76a97b40fbaf9d3)), closes [#83](https://github.com/MustardSeedNetworks/trellis/issues/83)


### Miscellaneous

* **deps:** update github actions ([#81](https://github.com/MustardSeedNetworks/trellis/issues/81)) ([13a027b](https://github.com/MustardSeedNetworks/trellis/commit/13a027bc6b5eae35fa902866f962267370439d43))
* **deps:** update module honnef.co/go/tools to v0.8.0 ([#25](https://github.com/MustardSeedNetworks/trellis/issues/25)) ([ad728c7](https://github.com/MustardSeedNetworks/trellis/commit/ad728c79879d87650d3e5f27888ada2f0b05aba2))
* **ts:** adopt isolatedModules and gate the fleet's strictness contract ([#80](https://github.com/MustardSeedNetworks/trellis/issues/80)) ([6fb15d9](https://github.com/MustardSeedNetworks/trellis/commit/6fb15d9595b8b631fe88e1f2937c8005ac16a5fb))

## [0.1.11](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.10...v0.1.11) (2026-08-20)


### Miscellaneous

* **ts:** turn on noUncheckedIndexedAccess and erasableSyntaxOnly ([#78](https://github.com/MustardSeedNetworks/trellis/issues/78)) ([192feeb](https://github.com/MustardSeedNetworks/trellis/commit/192feeb55c3fe991fbcc91bef442089b88c7d535)), closes [#54](https://github.com/MustardSeedNetworks/trellis/issues/54)

## [0.1.10](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.9...v0.1.10) (2026-08-20)


### Bug Fixes

* **lint:** scope Biome's dist and coverage excludes to where they land ([#76](https://github.com/MustardSeedNetworks/trellis/issues/76)) ([b57cf00](https://github.com/MustardSeedNetworks/trellis/commit/b57cf00c7ce37c607ae66159ccf51ff2c549947f)), closes [#71](https://github.com/MustardSeedNetworks/trellis/issues/71)

## [0.1.9](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.8...v0.1.9) (2026-08-20)


### Bug Fixes

* **theme:** define the semantic scale the shared shell is written against ([#74](https://github.com/MustardSeedNetworks/trellis/issues/74)) ([99f014d](https://github.com/MustardSeedNetworks/trellis/commit/99f014da3a2a2f863d215e0f25cd5444d9045b03)), closes [#70](https://github.com/MustardSeedNetworks/trellis/issues/70)
* **ui:** serve client routes from the binary instead of 404ing them ([#73](https://github.com/MustardSeedNetworks/trellis/issues/73)) ([38837ad](https://github.com/MustardSeedNetworks/trellis/commit/38837ad57e9bbf4d984dd3c9e4612ea973bd4296)), closes [#69](https://github.com/MustardSeedNetworks/trellis/issues/69)

## [0.1.8](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.7...v0.1.8) (2026-08-20)


### Features

* **coverage:** give the heatmap its own page, with a legend from the render scale ([#68](https://github.com/MustardSeedNetworks/trellis/issues/68)) ([9e4b40e](https://github.com/MustardSeedNetworks/trellis/commit/9e4b40e28507d61346b39bdb8bde558454df877d))
* **import:** give AirMapper ingest its own page ([#60](https://github.com/MustardSeedNetworks/trellis/issues/60)) ([748cf2e](https://github.com/MustardSeedNetworks/trellis/commit/748cf2e47aba067c960ad0b49ab8dbf97c74fb13))


### Bug Fixes

* **nav:** stop listing Reports and Exports as destinations ([#67](https://github.com/MustardSeedNetworks/trellis/issues/67)) ([2bca1cb](https://github.com/MustardSeedNetworks/trellis/commit/2bca1cb6430400c3336210c8fb7961f8581cda6e))


### Continuous Integration

* reconcile skipped releases with a 3-hourly release-please run ([#58](https://github.com/MustardSeedNetworks/trellis/issues/58)) ([eaa2c0e](https://github.com/MustardSeedNetworks/trellis/commit/eaa2c0e4a76fe5c86466b2b75516313472179d10))


### Miscellaneous

* **deps:** update github actions ([#72](https://github.com/MustardSeedNetworks/trellis/issues/72)) ([b99b251](https://github.com/MustardSeedNetworks/trellis/commit/b99b251ef8d87057b993448ab7a6d51b31f8439b))

## [0.1.7](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.6...v0.1.7) (2026-08-18)


### Features

* **ui:** give trellis the family shell and a central page header ([#55](https://github.com/MustardSeedNetworks/trellis/issues/55)) ([b69bc49](https://github.com/MustardSeedNetworks/trellis/commit/b69bc498a071cd308bdf2c0f92f7dd09fd5207d6))

## [0.1.6](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.5...v0.1.6) (2026-08-17)


### Continuous Integration

* make CI conformance a blocking gate ([#50](https://github.com/MustardSeedNetworks/trellis/issues/50)) ([895f1bb](https://github.com/MustardSeedNetworks/trellis/commit/895f1bba95816a2e0d85d34ca3e4e399b303af79))

## [0.1.5](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.4...v0.1.5) (2026-08-17)


### Continuous Integration

* pin staticcheck via go.mod tool directive ([#48](https://github.com/MustardSeedNetworks/trellis/issues/48)) ([9553576](https://github.com/MustardSeedNetworks/trellis/commit/9553576b1bbb050a316f24631a31b72cffb52ecc))
* pin the last unpinned tool installs ([#46](https://github.com/MustardSeedNetworks/trellis/issues/46)) ([0dfd037](https://github.com/MustardSeedNetworks/trellis/commit/0dfd0372054a5aa2794de03f4d99de4eeacba2e2))

## [0.1.4](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.3...v0.1.4) (2026-08-16)


### Continuous Integration

* add security linting to Trellis ([#44](https://github.com/MustardSeedNetworks/trellis/issues/44)) ([997f70e](https://github.com/MustardSeedNetworks/trellis/commit/997f70e5b9d5dbdf717ebf28354118730f6aa4f0))

## [0.1.3](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.2...v0.1.3) (2026-08-16)


### Continuous Integration

* match the fleet's CI shape ([#41](https://github.com/MustardSeedNetworks/trellis/issues/41)) ([d87415d](https://github.com/MustardSeedNetworks/trellis/commit/d87415dee35b97ccdf92190931a3544f388747ff))

## [0.1.2](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.1...v0.1.2) (2026-08-16)


### Continuous Integration

* adopt the fleet governance gates ([#38](https://github.com/MustardSeedNetworks/trellis/issues/38)) ([d4315b3](https://github.com/MustardSeedNetworks/trellis/commit/d4315b32524f4359305d81b706a1e7c0561f7e2e))


### Miscellaneous

* **release:** drop the no-op trigger-release job ([#35](https://github.com/MustardSeedNetworks/trellis/issues/35)) ([1dcf687](https://github.com/MustardSeedNetworks/trellis/commit/1dcf687a2c8548fcb7dc10c0577b32916c63f527))

## [0.1.1](https://github.com/MustardSeedNetworks/trellis/compare/v0.1.0...v0.1.1) (2026-08-16)


### Features

* **api:** connectrpc measured-survey API + trellisd server ([#5](https://github.com/MustardSeedNetworks/trellis/issues/5)) ([badb34a](https://github.com/MustardSeedNetworks/trellis/commit/badb34aa16362740bbe7c8b72ab653c6a75278ab))
* **core:** bootstrap the Trellis Go module + shared Wi-Fi scan model ([#1](https://github.com/MustardSeedNetworks/trellis/issues/1)) ([6979d1b](https://github.com/MustardSeedNetworks/trellis/commit/6979d1b3ea561ab084a274c448106ca903c2ce30))
* **core:** lift the measured-survey engine from Seed into Trellis core ([#2](https://github.com/MustardSeedNetworks/trellis/issues/2)) ([abced41](https://github.com/MustardSeedNetworks/trellis/commit/abced4196a7dee3ecc6245ef088274150c255592))
* **survey:** single-call AirMapper import → survey → store flow ([#4](https://github.com/MustardSeedNetworks/trellis/issues/4)) ([931ab54](https://github.com/MustardSeedNetworks/trellis/commit/931ab54ac8b421efad8854ea6b38dc89c2634744))
* **ui:** download PDF survey report from the detail pane ([#9](https://github.com/MustardSeedNetworks/trellis/issues/9)) ([4896b3e](https://github.com/MustardSeedNetworks/trellis/commit/4896b3efad31f7c99d7b618f090ffe84678328d0))
* **ui:** React survey UI foundation (list, import, heatmap view) ([#7](https://github.com/MustardSeedNetworks/trellis/issues/7)) ([73fdb0e](https://github.com/MustardSeedNetworks/trellis/commit/73fdb0e2cd024b12b904620b692423ea1ecae160))


### Bug Fixes

* **api:** typed not-found errors + harden trellisd ([#6](https://github.com/MustardSeedNetworks/trellis/issues/6)) ([0dd48d8](https://github.com/MustardSeedNetworks/trellis/commit/0dd48d81c3ad5ff7edb711fa221b9d639d999383))


### Documentation

* absorb Seed survey subsystem — measured=migrate proven Go, predictive engine=only greenfield; reorder roadmap (migrate→engine→G1), add 09-SEED-MIGRATION ([05dbf77](https://github.com/MustardSeedNetworks/trellis/commit/05dbf77b99d9f6b245f32775bfdd736443c87018))
* clarify strategy is Seed-scoped; add Seed↔Trellis Wi-Fi boundary (open decision) ([789182c](https://github.com/MustardSeedNetworks/trellis/commit/789182c5c127673cd7a8e201d0d2ae80f184c5e2))
* DECIDED - all Wi-Fi moves out of Seed; Trellis is the Wi-Fi product (Live + Project modes on shared core) ([ef44a72](https://github.com/MustardSeedNetworks/trellis/commit/ef44a72e982d466ce0e57d7dd2a077e7276a7ad1))
* **roadmap:** add Gate G1 — prove engine accuracy vs ground truth before building the full stack ([0216165](https://github.com/MustardSeedNetworks/trellis/commit/02161657045aeef983286ef20d2eb6a4f0336559))


### Tests

* **survey:** end-to-end proof of the measured-survey pipeline ([#3](https://github.com/MustardSeedNetworks/trellis/issues/3)) ([312da42](https://github.com/MustardSeedNetworks/trellis/commit/312da4236452de5ef372c8ddb82940079e7800de))


### Continuous Integration

* bring Trellis to fleet CI/release parity with seed, stem, and niac ([#31](https://github.com/MustardSeedNetworks/trellis/issues/31)) ([069ed18](https://github.com/MustardSeedNetworks/trellis/commit/069ed18e78880a1fb037363dbf9b69ee79382c64))
* cover the UI + wire the fleet Semgrep gate ([#8](https://github.com/MustardSeedNetworks/trellis/issues/8)) ([c53be34](https://github.com/MustardSeedNetworks/trellis/commit/c53be340c6bfca88d74dee0241e3208a5b71280e))


### Miscellaneous

* **deps:** adopt TypeScript 7 and align tooling with the fleet ([#18](https://github.com/MustardSeedNetworks/trellis/issues/18)) ([facb64a](https://github.com/MustardSeedNetworks/trellis/commit/facb64a3988b9e02802740c514acbb89b595c8d4))
* **deps:** pin actions/checkout to v7.0.1 ([#30](https://github.com/MustardSeedNetworks/trellis/issues/30)) ([2494417](https://github.com/MustardSeedNetworks/trellis/commit/24944170689843e79a184b8fbd31be943a2db2a1))
* **deps:** update actions/checkout action to v7.0.1 ([#22](https://github.com/MustardSeedNetworks/trellis/issues/22)) ([0fd7e5a](https://github.com/MustardSeedNetworks/trellis/commit/0fd7e5ad6d9fa50646fd97ec07e27b022b8a461e))
