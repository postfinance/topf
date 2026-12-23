# Changelog

## [0.7.0] - 2026-12-23

### Features

- **patches**: Add node classes support ([56992ea](https://github.com/postfinance/topf/commit/56992eae8941aea361226ba7d3695d6c2e9241c1))
- Resolve vals references in nodes provider output ([2a1f20a](https://github.com/postfinance/topf/commit/2a1f20aa807ee089e4404c8208ac48772950d30d))
- Resolve secrets in schematic files ([909be0e](https://github.com/postfinance/topf/commit/909be0efcaa43c7fdeb87249847b167be8b0fe12))
- **talosconfig**: Add --validity and --roles flags ([bb88343](https://github.com/postfinance/topf/commit/bb88343d4c1f94953052c9dad1547e8db5d3fc21))
- **kubeconfig**: Add --user and --groups flags ([6a1ea03](https://github.com/postfinance/topf/commit/6a1ea03c7592ea4a552df065d4570976f9c52281))
- **goreleaser**: Add section for nfpms / linux packages ([a09019e](https://github.com/postfinance/topf/commit/a09019e45d20dd1ec192d05173cb1c547f47b266))
- **BREAKING**: **reset**: Add talosctl wipe flags and remove --full ([640cb98](https://github.com/postfinance/topf/commit/640cb98d36e73afa1ff7f83d49e3a7e585a08bb1))
- **BREAKING**: **reset**: Replace --shutdown with --reboot ([08e453f](https://github.com/postfinance/topf/commit/08e453f997fdf6075be4d8711eef51d433cf01be))
- **BREAKING**: **templates**: Replace sprig with sprout ([5a8b592](https://github.com/postfinance/topf/commit/5a8b5927bb7ac026a6a331cac33187b00e658a62))
- Add Talos API endpoints per node and for the cluster ([9da03d0](https://github.com/postfinance/topf/commit/9da03d01e278d30be6d056cfc96e8eed1680c350))
- Add healthcheck provider ([4473898](https://github.com/postfinance/topf/commit/4473898c881d3b9fa885a6f193d3b4f6abc3a005))
- **BREAKING**: Support Talos 1.15 ([63c3650](https://github.com/postfinance/topf/commit/63c36505541bf0d4ff2cc56d870d3ebec5c7fb6d))
- **BREAKING**: **config**: Require kubernetesVersion ([df8b11b](https://github.com/postfinance/topf/commit/df8b11b0cd8c362627a0dc6d003901dc2fc75bd4))
- **BREAKING**: Replace --skip-post-apply-checks with --skip-stabilization ([d0dee08](https://github.com/postfinance/topf/commit/d0dee084059c13ac591074cdd406131e6f0a4cd7))
- **BREAKING**: **reset**: Shut down after reset by default ([506a68b](https://github.com/postfinance/topf/commit/506a68bb149478ce6b9ef2c2665d0029879ac55d))
- Honor --nodes-filter in talosconfig and clusterinfo ([4306520](https://github.com/postfinance/topf/commit/4306520c103b8a93b141f4589d157a159b30d1e2))

### Bug Fixes

- **completion**: Stop hiding the topf cli completion in help ([ee2abaa](https://github.com/postfinance/topf/commit/ee2abaa79f7bd2d71812669f77c413ff00142a36))
- **secrets**: Resolve symlinks in file cache keys ([223118c](https://github.com/postfinance/topf/commit/223118c94cc5202aaffc4eb97c612db9144a7c46))
- Only load files with yaml extensions as patches. ([6b52816](https://github.com/postfinance/topf/commit/6b528164f6f26dd4569a92e2440a84e81f3f59ca))
- Honor per-node talosVersion for config generation ([b7633fe](https://github.com/postfinance/topf/commit/b7633fe3a06095b3decb81dccec638da02dea8b8))
- **reset**: Exit non-zero when a node fails to reset ([4f854a6](https://github.com/postfinance/topf/commit/4f854a67d6e2b6ebe36122de88dd6cdb8ac262ed))
- **sops**: Fail on sops errors ([4726397](https://github.com/postfinance/topf/commit/47263974ac5fb7cd5eaebf8f4b5c3a5e42dd37bf))
- Default to postfinance in .goreleaser.yml ([df0f26a](https://github.com/postfinance/topf/commit/df0f26a48c3d0316094554a45f1b1b5effa24b16))
- Update deprecated homebrew syntax to use postflight_steps ([be7a511](https://github.com/postfinance/topf/commit/be7a511808f87705d387555e000841a7cfa5e25b))
- **kubeconfig**: Use random serial number ([fb408e9](https://github.com/postfinance/topf/commit/fb408e9f6961eea999851f78c89ab2220bf51f5c))
- Commit date for mtime of package content, apk and arch ([e5bc187](https://github.com/postfinance/topf/commit/e5bc187ed4da6d41b62ebf269834bbf0c2b5c16a))
- **apply**: Always send bootstrap request with --auto-bootstrap ([5a77c7b](https://github.com/postfinance/topf/commit/5a77c7b6c3cc4723671a14584e0e933fa4a347ea))
- **apply**: Wait for static pods to roll out before stabilizing ([223bc06](https://github.com/postfinance/topf/commit/223bc066a3a08044b6d7df370a7e2d0f3995959b))
- **upgrade**: Default --stabilization-duration to 5s ([1e5b43b](https://github.com/postfinance/topf/commit/1e5b43bd7ac06319324f9318c0a25b8bbe5e31e2))
- **apply**: Handle static pods without namespace or ran to completion ([18570c2](https://github.com/postfinance/topf/commit/18570c21581cf5617ef7289bf80ee01b000e18e9))
- **apply**: Log that the bootstrap request was accepted, not completed ([07a90b1](https://github.com/postfinance/topf/commit/07a90b18146700cc3cb4a3df832e9183672d2aa5))
- **upgrade**: Skip the drain on nodes without a kubelet ([c6d67dd](https://github.com/postfinance/topf/commit/c6d67ddf3cadd609e6ef90167c4c30fc0b157e78))
- **upgrade**: Support custom and digest-pinned installer images ([c4f17f0](https://github.com/postfinance/topf/commit/c4f17f035e25ae2f8604675c5eabaa6eb515e17e))
- **BREAKING**: **config**: Resolve relative provider paths against topf.yaml ([486b326](https://github.com/postfinance/topf/commit/486b326d22a39a9301067286e07c565f752e08c1))
- **secrets**: Support files with a single vals reference ([f39b169](https://github.com/postfinance/topf/commit/f39b169889679dc7e023fa21972fda085734868a))
- **config**: Allow nodes to disable secure boot ([1345027](https://github.com/postfinance/topf/commit/1345027094bc48689c81367eda5b06ad3daee596))
- **config**: Reject nodes that are listed more than once ([8793282](https://github.com/postfinance/topf/commit/8793282c629ec610c9215453a9bbbb02cd10b9a6))
- Default --stabilization-duration back to 30s ([8ef7482](https://github.com/postfinance/topf/commit/8ef74824499177e597645fbab36148759c910146))
- --max-parallel percentages are of the worker nodes ([0842788](https://github.com/postfinance/topf/commit/0842788ecb52274c57351aad104ec3f93db556a0))
- **upgrade**: --force has no effect on Talos 1.13 and newer ([ca14986](https://github.com/postfinance/topf/commit/ca1498606650e4aad87564cab0874f069167c6dc))
- **BREAKING**: **nodes**: CamelCase keys in the YAML output ([41203cd](https://github.com/postfinance/topf/commit/41203cddc0dfe85a87c720df4155634665a04fe2))
- **schematic-ids**: Honor --nodes-filter ([0fa3c72](https://github.com/postfinance/topf/commit/0fa3c72d4581aca8af5a77998f9130673a437e38))
- Redact secrets in clusterinfo and nodes output ([c952e36](https://github.com/postfinance/topf/commit/c952e36630d5a0f2549d2abcddf13507ff9ae9c9))
- Don't redact the public certificates of the secrets bundle ([5c2a515](https://github.com/postfinance/topf/commit/5c2a515cf3e050ff411fc02f3126c625ab15ba77))
- Redact with <redacted>, which keeps YAML output valid ([0f0fd7c](https://github.com/postfinance/topf/commit/0f0fd7cefb13cf234ba3987b4359a55f2c0ee88e))
- **upgrade**: Keep the node cordoned with --skip-stabilization ([84f6740](https://github.com/postfinance/topf/commit/84f6740e14fa4b617df3ff393b5386df29285773))
- **secrets**: Encrypt a new bundle with the .sops.yaml next to it ([2e7f6f5](https://github.com/postfinance/topf/commit/2e7f6f5660ed073bea0b057e3d1a1337357dee41))

### Documentation

- Fix vals notes for nodes provider output ([2cb7aa0](https://github.com/postfinance/topf/commit/2cb7aa02a9990436c07ba735af032ca56de5a022))
- Document --max-parallel, --colored, --progress and --json-log flags ([c795b34](https://github.com/postfinance/topf/commit/c795b340b9fde097909a6a596c6c2ed12aa44d72))
- List toJson instead of toYaml ([66bb598](https://github.com/postfinance/topf/commit/66bb598ad14d813bf027dedfb2f48789c29ce527))
- Don't list talhelper as an alternative ([2efdc6b](https://github.com/postfinance/topf/commit/2efdc6be34d0ca26be2c4c922dd79e3e9da2b931))
- Also wait for attaching volumes in the Longhorn example ([b9233dd](https://github.com/postfinance/topf/commit/b9233dd319bb1f90caf37601caf04af66bf7138f))
- Describe Talos 1.15 support and etcd config migration ([427ccb6](https://github.com/postfinance/topf/commit/427ccb6638d05857eb154c740baf5fc6e05e2f71))
- Mention switching to a custom image with the same version ([d084ccf](https://github.com/postfinance/topf/commit/d084ccfd130a88f0f5f593a29364b7d710216c67))
- Shorten the --skip-stabilization warning ([6b02445](https://github.com/postfinance/topf/commit/6b0244529ff26e8aea837b35744629b13c6fe9dd))
- Drop the --skip-stabilization warning ([007b8ee](https://github.com/postfinance/topf/commit/007b8eef81c70a180ef9c110aba6b9cbb7083361))
- Fix outdated and wrong information ([5217d34](https://github.com/postfinance/topf/commit/5217d342a4c61cba5fd011fbcaebda8a1ba76de1))
- Group pages by topic and explain each topic in one place ([99dcce6](https://github.com/postfinance/topf/commit/99dcce60e691fee0c9bc8b959e824ed3f4881b2f))
- Shorten the landing page and the README ([3dd0f57](https://github.com/postfinance/topf/commit/3dd0f5724a0509edc5c1cfffee5a3ab509eb1030))
- Shorten the installation and drop config formats for Talos < 1.14 ([525f522](https://github.com/postfinance/topf/commit/525f5220fa449bf446759e4b8f15ee1a4ed1a6a4))
- Simplify the quickstart and link to details ([746ba91](https://github.com/postfinance/topf/commit/746ba917c2445b7875522dd9a4a12254bc7279d9))
- Explain disk, endpoint and bootstrap in the quickstart ([4cfa51d](https://github.com/postfinance/topf/commit/4cfa51d03ac0719ca61235237d8080a2fc76c1d2))
- Refresh the example cluster and encrypt its secrets ([0b35581](https://github.com/postfinance/topf/commit/0b355816ddb7f60128ebcc4982a8d6ddc095c9d7))
- Explain how to encrypt secrets.yaml and link to the Talos docs ([7be8caa](https://github.com/postfinance/topf/commit/7be8caa6e8b9d931102c19058f6e6b0808fb5f22))
- Clarify where patches are stored ([c65c7b4](https://github.com/postfinance/topf/commit/c65c7b4f762949c50f74f5f7e812ba72a7e244b4))
- Shorten the node fields and make the full example runnable ([9f9a8e6](https://github.com/postfinance/topf/commit/9f9a8e6527d13e46d989d0fcacb4e863ac6c2ef2))
- Keep names in tables on one line ([a4dd514](https://github.com/postfinance/topf/commit/a4dd51462c773c21fc9be30e75469da19610311d))
- Improve the field descriptions of topf.yaml ([d0bdf9e](https://github.com/postfinance/topf/commit/d0bdf9ed598686b956f2af6a4aacea5d5e2fd1ab))
- Clarify paths and providers in topf.yaml ([704ad1a](https://github.com/postfinance/topf/commit/704ad1af0cc3b67f1994ebabf08ab15146ea94b7))
- Link platform, Secure Boot and image factory to the Talos docs ([c9f8200](https://github.com/postfinance/topf/commit/c9f8200afa04cb31d84dae3cd89b6c0024bb150d))
- Clarify which values data can contain ([d85e794](https://github.com/postfinance/topf/commit/d85e794d0f55946053c923f45bcf7aad3a73e195))
- Explain the Talos API endpoints more clearly ([fe5d516](https://github.com/postfinance/topf/commit/fe5d516bce54cb14ed01d3ab1ec3965baf9fa2f2))
- Clarify which addresses endpoints must reach ([e3876c3](https://github.com/postfinance/topf/commit/e3876c3aff1a81bf8322578f6528a00f93f03bc2))
- Explain when endpoints need certSANs ([613ea71](https://github.com/postfinance/topf/commit/613ea713681e3d2d48f1f7b61a8bbbc7bceba5d2))
- Simplify patch files and explain how to delete configuration ([9e2edf4](https://github.com/postfinance/topf/commit/9e2edf46c40f3d4c6d25fc16163b956c238d8f4d))
- Clarify which files can be templates ([32a240a](https://github.com/postfinance/topf/commit/32a240a55c5ef4822c915f6303b9cea7428f06d1))
- Start the templates page with an example ([2b2ad55](https://github.com/postfinance/topf/commit/2b2ad555125cd85d3a18360adc14936f4c3e034b))
- Explain how to handle config format changes in upgrades ([817d250](https://github.com/postfinance/topf/commit/817d2504af2df612477f742c36430b9187923df0))
- Move the upgrade hint into the table ([3e225d2](https://github.com/postfinance/topf/commit/3e225d2012e8fca278d40c507c0487c169b9853b))
- List all options to store secrets ([b61d73d](https://github.com/postfinance/topf/commit/b61d73d66d991f2ba0580e44922ae55260992670))
- Structure the secrets page by kind of secret ([fa831b1](https://github.com/postfinance/topf/commit/fa831b116f68ce2772e799a860db21399db8b120))
- Explain how to reference the secrets bundle with vals ([7b81c09](https://github.com/postfinance/topf/commit/7b81c09f0f3966bf11309161625c438f49b7fce8))
- Start with the schematic file and explain how to register it ([038e789](https://github.com/postfinance/topf/commit/038e789d262f26f09eea184d82b49dc70b75c290))
- Start the image page with the version and explain the platform ([fbf083f](https://github.com/postfinance/topf/commit/fbf083f3473562ab93912bdaed91c72d6251947e))
- Explain schematic IDs before schematic files ([2d29bd0](https://github.com/postfinance/topf/commit/2d29bd0666195f111dbc8194b925672badfa8534))
- Show the per-node override next to the cluster value ([c1411c1](https://github.com/postfinance/topf/commit/c1411c1ea7576cbf2b87d95e7af94679aa1d014d))
- Explain how topf upgrade compares custom images ([6f4779d](https://github.com/postfinance/topf/commit/6f4779db3b8eb438c1d4a5e294b634ec85bcc3ef))
- Move the supported versions to the upgrade guide ([d038716](https://github.com/postfinance/topf/commit/d03871691083cb07568e6f4a471d9254e40a2c33))
- Name the tested Talos versions on the landing page ([9814515](https://github.com/postfinance/topf/commit/9814515e90c3aba57857f179a10a2053ea2e24ac))
- Explain what each provider is for and warn about empty secrets ([b69cb19](https://github.com/postfinance/topf/commit/b69cb193026d3b9db329e16c829776b8c5cae224))
- Add a Vault example for the secrets provider and explain provider paths ([6c1e346](https://github.com/postfinance/topf/commit/6c1e346d9273b4539bac26499796c6ae9fd92aba))
- Fix the Vault references for vals ([986bbf8](https://github.com/postfinance/topf/commit/986bbf8c0b0af46365b9a82579f9570e8ad1ae9b))
- Give all providers the same short structure ([0b8d826](https://github.com/postfinance/topf/commit/0b8d826007dd8791c2e1586e1bb99d87e79d0137))
- Add a Terraform example for the nodes provider ([b6e7815](https://github.com/postfinance/topf/commit/b6e78156a341cc21db6fc1f375b27e30067141fd))
- Add a Prometheus example for the healthcheck provider ([28b0387](https://github.com/postfinance/topf/commit/28b0387fd7d4500decde090956cc25c7e37e5528))
- Mention Kubernetes support, pre-checks and parallel workers in the upgrade guide ([edee06c](https://github.com/postfinance/topf/commit/edee06c12dd74efb844236267fcdd4a7501f4839))
- KubernetesVersion is required ([280f144](https://github.com/postfinance/topf/commit/280f14468cfee633d64d6382455fe00bb497c4bf))
- Mention the stabilization duration in the upgrade guide ([8c715b5](https://github.com/postfinance/topf/commit/8c715b5528d2e20ab6c02b8806c8f36d8514d3fd))
- Shorten the stabilization hint ([b13258b](https://github.com/postfinance/topf/commit/b13258b5dc5a052f0a91a643ef5065b0c35a371a))
- Describe the Kubernetes upgrade step by step, tested on a cluster ([1cc383b](https://github.com/postfinance/topf/commit/1cc383b6e64316f3dc67c0dcc0c61257e7431d56))
- Start Run in CI with a simple pipeline and what the runner needs ([33cdb29](https://github.com/postfinance/topf/commit/33cdb29e440f5b2a039e1d9e8c1be83f847ef82b))
- Upgrade in CI also needs the Kubernetes API ([e9a543c](https://github.com/postfinance/topf/commit/e9a543cb3cdb785250347fdf807b11c2786f55dc))
- Copy topf into a runner image, the published image has no shell ([4cace41](https://github.com/postfinance/topf/commit/4cace41882c0c70fe462626f14f94f977c8d481b))
- Describe the PostFinance setup more precisely ([2690ee1](https://github.com/postfinance/topf/commit/2690ee1f9fa025920184cb8ed14fc31f641b4558))
- More ideas for CI pipelines ([eb02bd9](https://github.com/postfinance/topf/commit/eb02bd9a22a1e22cc6ddc6087436a3df58129572))
- Simplify Run in CI ([bd82d0f](https://github.com/postfinance/topf/commit/bd82d0f97958a21d89476115234125e25ac912f2))
- Replace the PostFinance example in Run in CI with tips ([982fc31](https://github.com/postfinance/topf/commit/982fc31308eca409cba8410a462a012634e91ee9))
- Correct which commands use --nodes-filter, shorten the examples ([7b7d5a0](https://github.com/postfinance/topf/commit/7b7d5a0c3a2491bbb0269c87af84d45c35dad95c))
- Explain the environment variables on the command pages ([3bc8b7c](https://github.com/postfinance/topf/commit/3bc8b7c5d450ed1617c63ccfbbad033c137e050e))
- Inline --nodes-filter into the global flags table ([68c4e63](https://github.com/postfinance/topf/commit/68c4e63e2c0359f352df12e2d4d4699ecbb46397))
- More --nodes-filter examples, --confirm in pipelines ([1100458](https://github.com/postfinance/topf/commit/1100458be19c691b548500317f03663e69b127d1))
- Explain the apply modes and --max-parallel, fewer examples ([7ce845c](https://github.com/postfinance/topf/commit/7ce845c6626319e7e7f6404aac695141231ba268))
- Explain --auto-bootstrap in the apply flags ([35afdbd](https://github.com/postfinance/topf/commit/35afdbd61781bf37399b562c51a537977602bb1c))
- Say when the apply flags are useful ([d6c2471](https://github.com/postfinance/topf/commit/d6c2471b9272fdeb999c976c32167493f067ad00))
- --skip-stabilization replaces --skip-post-apply-checks ([10e5689](https://github.com/postfinance/topf/commit/10e568979abf1f774cfeb4fd1e3df804315f4132))
- Stabilization duration defaults to 30s ([b290f9f](https://github.com/postfinance/topf/commit/b290f9f24a23ae0676594a3a7bf92e125695f10d))
- Simplify the upgrade command page ([104d514](https://github.com/postfinance/topf/commit/104d5147accdfa17ea66478f8f7d9a119d0cd9cd))
- Shorten the --skip-stabilization warning ([7f18c3f](https://github.com/postfinance/topf/commit/7f18c3fd8ad1de4ba276837ed06d3ee64c206873))
- Drop the --skip-stabilization warning ([5a16cab](https://github.com/postfinance/topf/commit/5a16cabeb55bee82992ab9aa759927980adfebe0))
- --force has no effect on Talos 1.13 and newer ([a531fce](https://github.com/postfinance/topf/commit/a531fcee9abc4c16705811e73d0f06f440aede17))
- Uncordon only after a drain ([33291d7](https://github.com/postfinance/topf/commit/33291d7ef2d6d908a41efd1e71336efe03638b8d))
- Explain what happens when --drain-timeout is reached ([faffc12](https://github.com/postfinance/topf/commit/faffc12f3b3a9666c23c155aab2e9a2c7a8ee210))
- Move drain failure and legacy notes into the upgrade flags ([32d3ce8](https://github.com/postfinance/topf/commit/32d3ce85b3c93dcf0e56b2a7fe9b409c1eff944c))
- Drain flags only apply to Talos 1.13 and newer ([1b2642e](https://github.com/postfinance/topf/commit/1b2642ee8ed575088537c186c676f525567f007f))
- Explain what reset leaves behind and how it asks ([5bebca2](https://github.com/postfinance/topf/commit/5bebca2e2e58df9f01c0f8372474f6aa8dc2f3a1))
- Rework the reset page, shut down by default ([ca6da07](https://github.com/postfinance/topf/commit/ca6da07f415ea0212d1753ed155f2f891c58b6ae))
- Drop the reset confirmation sentence ([3662255](https://github.com/postfinance/topf/commit/3662255c6a35da6716797af965bd98d93fd65b2f))
- Rework the render page ([fc91d2d](https://github.com/postfinance/topf/commit/fc91d2de1f213ede9d0eda3e7430e1605151d4c4))
- Render output can be applied by other tools ([bd25fc7](https://github.com/postfinance/topf/commit/bd25fc78c89cc00052d4115eb377ac81fc79ed59))
- Drop the render behavior list ([ad03ac8](https://github.com/postfinance/topf/commit/ad03ac83ac70ed5261953ae1f220abc0bf0146a5))
- Render intro without topf.yaml ([a75b1c2](https://github.com/postfinance/topf/commit/a75b1c292536fb53e2988775e06b47e2f2ffb23d))
- Rework the nodes page ([a1da913](https://github.com/postfinance/topf/commit/a1da9130078b37a5d28f88af0902e0667a59ddf9))
- Show nodes output ([8b33199](https://github.com/postfinance/topf/commit/8b331990ec2740b494bcefa2f24315c489073034))
- Name the node fields in the nodes columns ([1847def](https://github.com/postfinance/topf/commit/1847def99efa2e5d93ce2dc35eca2ed0ff895342))
- Nodes example with all fields ([ce113c7](https://github.com/postfinance/topf/commit/ce113c74df2464ed73d5e4926728b1cda8ac1b5e))
- Simpler nodes example ([4f82ca4](https://github.com/postfinance/topf/commit/4f82ca4fe6bed215f236c8c248eccb9053c1044b))
- Nodes example with three nodes ([610026e](https://github.com/postfinance/topf/commit/610026e64e96ef1c07a60a2228c531a5183c6a6d))
- Describe the nodes YAML output ([01b1661](https://github.com/postfinance/topf/commit/01b16614de3941045fa459f1049bc61d51bbe520))
- Shorter nodes error description ([feb319b](https://github.com/postfinance/topf/commit/feb319b812d60292601f341df312f9d008bdc6b9))
- Rework the schematic-ids page ([717a0aa](https://github.com/postfinance/topf/commit/717a0aafa40481aa2b039d165893c10390e14c09))
- Schematic-ids honors --nodes-filter ([3bbf84b](https://github.com/postfinance/topf/commit/3bbf84b602df811da60fac4d21f39af82fd3efa0))
- Rework the clusterinfo page ([ef95ef2](https://github.com/postfinance/topf/commit/ef95ef2256735bb1ae2bec0238268825d767a5ff))
- Nodes YAML redacts secrets in data ([ef844c3](https://github.com/postfinance/topf/commit/ef844c3a5471ae172af97b3b95bc9a9678e0d5cc))
- Talosconfig and clusterinfo honor --nodes-filter ([6dde59f](https://github.com/postfinance/topf/commit/6dde59fcd162d707f31c31ca1ee72751ba494e6a))
- Rework the secrets command page ([643c1ee](https://github.com/postfinance/topf/commit/643c1eea983250917c333949a5dde431ae5c3232))
- Clusterinfo flags table ([b68a3d7](https://github.com/postfinance/topf/commit/b68a3d7897ee6922799c824e8091892483c783b9))
- Import the secrets bundle of an existing cluster ([d65c9fd](https://github.com/postfinance/topf/commit/d65c9fdb9cd664e74abb1fe4aab85a201c0660cd))
- Fetch the machine config as a resource for the import ([e5be37c](https://github.com/postfinance/topf/commit/e5be37ccd5c98dc390207bf4a650e12d256f71aa))
- Rework the kubeconfig page ([70f6cbb](https://github.com/postfinance/topf/commit/70f6cbba112bd8773f27988f12e9bd306f8df1f0))
- Rework the talosconfig page ([3900bd2](https://github.com/postfinance/topf/commit/3900bd2afbbee8ae08711cc2ef200b54e7cd3817))
- Fix and update the talhelper page ([6213d26](https://github.com/postfinance/topf/commit/6213d2661fa83f248f1b2a6cb41acf1c841ace7d))
- JSON patches are no longer supported ([a5c448c](https://github.com/postfinance/topf/commit/a5c448ce2b6bcd3d0f29ac7cc503650707291fcd))
- Rework the AI skills page ([84aa75f](https://github.com/postfinance/topf/commit/84aa75f1e98cde141d5933fd8dc3da13dc37b768))
- Drop the skills warning ([9082400](https://github.com/postfinance/topf/commit/9082400aa7a4159cf292d12e8579343f7240c074))
- Contributing: docs task, Go version from go.mod ([e4fb4c0](https://github.com/postfinance/topf/commit/e4fb4c003de3f92435dddfd4339f8513d585a69e))
- Use Talos 1.15 in examples and links ([4d62693](https://github.com/postfinance/topf/commit/4d6269305f9de1d273e093eab3e63a58049fbde2))
- Talosctl gen secrets for Vault, mac_only_encrypted for SOPS, vals in templates ([215b10e](https://github.com/postfinance/topf/commit/215b10e2ce1d4429ecce69ee72f854696bb46591))
- Nodes without Kubernetes, containers and VMs; rename Operations to How To ([56e3331](https://github.com/postfinance/topf/commit/56e333177ceb411f2e0597484593bcced03e592a))
- Talos 1.15.0 and Kubernetes 1.38.0 in the docs and example ([9644eb2](https://github.com/postfinance/topf/commit/9644eb2a6c66d3c5fe5af629e3da515bd6307eb9))
- Note that older Talos versions likely work ([9c5e6e2](https://github.com/postfinance/topf/commit/9c5e6e2643f145883f814da395abc67f503c6ea8))
- Shorten the README and point to the documentation ([37fd218](https://github.com/postfinance/topf/commit/37fd21889b95062c3ea2a106c42e6be022027ba4))

### Refactor

- Replace decryption cache with secrets resolver ([a32e032](https://github.com/postfinance/topf/commit/a32e032852132fba13df82a2e3c5e1756da61bc2))
- Add internal patches loader ([44cfe93](https://github.com/postfinance/topf/commit/44cfe93d14cfb905031f6454bae4f116ea3c8436))
- **BREAKING**: Render templates with full config context ([fff9e6d](https://github.com/postfinance/topf/commit/fff9e6dbfacfec01277b64278ee610f1f3687705))
- Add pure config parsing ([c231f66](https://github.com/postfinance/topf/commit/c231f665b48470faccf04a21974aab6013c8423b))
- Move filesystem secrets provider to internal ([f16ccca](https://github.com/postfinance/topf/commit/f16ccca604ea456c6fd70a5c8f2ad3d057e086ec))
- **reset**: Close node clients per iteration ([37c41c0](https://github.com/postfinance/topf/commit/37c41c0c696098956c2351846b5f492f47ec2a0c))
- **client**: Generate client cert directly from secrets ([22027c3](https://github.com/postfinance/topf/commit/22027c380d9f3c39e6862cb57d44cb7400e508ab))

### Testing

- Cover vals evaluation of top-level lists ([88dbfd6](https://github.com/postfinance/topf/commit/88dbfd6a8ffa2217a432a874764b66d962237576))
- **e2e**: Reset to maintenance after upgrade ([e359c30](https://github.com/postfinance/topf/commit/e359c30c40c75f88a3ab15ac6c2502f3d5459ef4))
- **e2e**: Make each e2e test runnable on its own ([698deae](https://github.com/postfinance/topf/commit/698deae2a04357a38ece6da44b936e5a71f48572))
- **e2e**: Apply must wait for static pods to restart ([dddf2a7](https://github.com/postfinance/topf/commit/dddf2a796e79a23a866998eb7bc301e07b3a49bd))
- **e2e**: Use an absolute healthcheck provider path ([13f21fe](https://github.com/postfinance/topf/commit/13f21fea7ea0f5c2580c306664d12f3436ea4b18))
- Set kubernetesVersion in the secure boot test ([e5c4dd0](https://github.com/postfinance/topf/commit/e5c4dd0b8490a78e8b9bc8c81fe67bceb4345ea7))
- **e2e**: Kubernetes 1.37.4 ([ca5a677](https://github.com/postfinance/topf/commit/ca5a677a8fae26fb55079b178e7761786764b545))
- **e2e**: Kubernetes upgrade with talosctl upgrade-k8s, then a clean dry-run ([51ea036](https://github.com/postfinance/topf/commit/51ea03610fc80fe1aa0c1288cd8cc4c43695e2ed))

### Miscellaneous

- Update changelog ([0d81d5e](https://github.com/postfinance/topf/commit/0d81d5e0bc663aad8702445b37ff1d7cd3523f04))
- Push image to the repo owner's registry ([256b49f](https://github.com/postfinance/topf/commit/256b49ff0af60a3d81ffb7cf212147ec3ea19c71))
- Use the repo owner's registry for dev images ([ebbfc78](https://github.com/postfinance/topf/commit/ebbfc7888ba88a16fe16c9ecf940e2a92b47878a))
- **kubeconfig**: Use const for default validity ([835d651](https://github.com/postfinance/topf/commit/835d651a2e5f10dd9fccc0806c7a91593073a532))
- **dependabot**: Group updates and add cooldown ([fcf9ae6](https://github.com/postfinance/topf/commit/fcf9ae648b205e3745cf93f6f6d793d59b5f9d21))
- **deps**: Bump the actions group with 2 updates ([fcd9e49](https://github.com/postfinance/topf/commit/fcd9e49f4b3287f63777dfee2fe7dd9684c165f0))
- **e2e**: Create the cluster with task e2e:cluster ([969d718](https://github.com/postfinance/topf/commit/969d718ac50ba83b9f0785282024e89ae5cd4f24))
- **e2e**: Support macOS in task e2e:cluster ([5e30110](https://github.com/postfinance/topf/commit/5e3011086df67145c3bb765c571b9f0d62d3c0df))
- **test**: Improve endpoints test ([128b99e](https://github.com/postfinance/topf/commit/128b99eec1c4edf4a471d7406a42e435bd7fd934))
- **client**: Simplify insecure client ([85799e5](https://github.com/postfinance/topf/commit/85799e51245627a8968cd41e1610b86cc8266adc))
- **e2e**: Allow overriding e2e cluster settings ([acdbe2e](https://github.com/postfinance/topf/commit/acdbe2eb141348472ca09f4577891ad4b223c72d))
- **docs**: Clean up contributing.md ([69b556d](https://github.com/postfinance/topf/commit/69b556d41e7ca264be1f3dd50710169be786f5b9))
- **e2e**: Gitignore files in e2e patch folder to allow different setups ([9962be2](https://github.com/postfinance/topf/commit/9962be2c3fe650e998e6c0b3bb876a2f958b79ae))
- **release**: Prepend handwritten release notes ([b1f4147](https://github.com/postfinance/topf/commit/b1f4147778fbcbaefeb3d73070499440528a66f1))
- Only publish dev builds and releases after e2e passed ([dbf0c22](https://github.com/postfinance/topf/commit/dbf0c22fb4a04d553c12ded615c7ae18fd70b72e))
- Docs root shows the latest release instead of main ([bcf0610](https://github.com/postfinance/topf/commit/bcf06102612f4c54c7cc7d485229b3389f811707))
- Bump talos to v1.15.0 ([4deacff](https://github.com/postfinance/topf/commit/4deacff4a9187049a1cbc8f65f8f905036394461))

### Build

- **e2e**: Add node classes integration test ([ccf3ebb](https://github.com/postfinance/topf/commit/ccf3ebba1614de177ac6ae255ca7c7e982b85cc5))
- **deps**: Bump github.com/urfave/cli/v3 from 3.13.0 to 3.14.0 ([cc38565](https://github.com/postfinance/topf/commit/cc385659651c9f1317acdd333a6fe635149d03bb))
- **deps**: Bump golang.org/x/sync from 0.23.0 to 0.25.0 ([7a00829](https://github.com/postfinance/topf/commit/7a0082972263070264acea594e6f17c97e339d6f))
- **deps**: Bump github.com/siderolabs/talos and talos/pkg/machinery from 1.14.4 to 1.14.7 ([896c83d](https://github.com/postfinance/topf/commit/896c83da877120f227f545d674030c2e6f76266b))
- **deps**: Bump github.com/siderolabs/image-factory from 1.7.1 to 1.8.0 ([4e7206c](https://github.com/postfinance/topf/commit/4e7206c97419c4c0d1c55fadd35a7761cd764985))
- **deps**: Bump docker/login-action from 4.6.0 to 4.8.0 ([7798046](https://github.com/postfinance/topf/commit/7798046383e49853baf12b7a56bcf43d8e6ad2e1))
- **deps**: Bump goreleaser/goreleaser-action from 7.2.3 to 7.3.0 ([4588271](https://github.com/postfinance/topf/commit/4588271f28e63c319cc884fff3c6caa20c1ab697))
- **deps**: Bump actions/setup-node from 7.0.0 to 7.1.0 ([e08b255](https://github.com/postfinance/topf/commit/e08b255afcdd088f816b648a4afca4d50dc738bb))
- **deps**: Bump orhun/git-cliff-action from 4.9.0 to 4.9.1 ([12d7765](https://github.com/postfinance/topf/commit/12d77655e8b13b86892d59c858431f6477bf8cc0))
- **deps**: Bump the go-minor-patch group with 8 updates ([a46bc3c](https://github.com/postfinance/topf/commit/a46bc3cf763584d657fdec4039523703fb984f27))
- **goreleaser**: Add maintainer email to linux packages ([d1880d8](https://github.com/postfinance/topf/commit/d1880d809332b5a9412e3e7a5e9aec712074b2d2))
- **deps**: Bump go.yaml.in/yaml/v4 from 4.0.0-rc.8 to 4.0.0 ([d29bcd3](https://github.com/postfinance/topf/commit/d29bcd385e71f145f21477b0c32f476023e3eb3b))
- **deps**: Bump the go-minor-patch group with 2 updates ([59b6404](https://github.com/postfinance/topf/commit/59b6404f23745af4f2c15bb7f682ff974df1bde3))
- **deps**: Bump the go-minor-patch group across 1 directory with 4 updates ([1765dba](https://github.com/postfinance/topf/commit/1765dbaa3bbd4d463349e1f6601480db28485687))

### Revert

- Uncordon right after the reboot with --skip-stabilization ([fb7ed00](https://github.com/postfinance/topf/commit/fb7ed00eafa5136f4684f827e196eb3a160faa9b))

### Skills

- Fix outdated and wrong claims ([b458d09](https://github.com/postfinance/topf/commit/b458d09951bb1ce5fcd36aa273e930b41e8a4da5))
## [0.6.2] - 2026-10-23

### Bug Fixes

- **upgrade**: Prefer unattendedInstallConfig image ([7aeead7](https://github.com/postfinance/topf/commit/7aeead7545d6a715e719e2e6241027792f7e1a89))
- **lint**: Use new golangci syntax ([70cdbc8](https://github.com/postfinance/topf/commit/70cdbc83cfbadc023ce4c7c0e3180eedfa577f16))

### Miscellaneous

- Update changelog ([232db62](https://github.com/postfinance/topf/commit/232db62aef7b1e714106edbc62f8bf377f0498ec))

### Build

- **deps**: Bump Talos to 1.14.4 (#177) ([cdc7214](https://github.com/postfinance/topf/commit/cdc721418dbebda0e02de87404b60bb75a5f5420))
## [0.6.1] - 2026-09-29

### Features

- Add shell completion command ([67cc807](https://github.com/postfinance/topf/commit/67cc8074ef90b59acb3ed18c794883950cad4e1f))
- **autocomplete**: Add safeguards and display root flags ([3833ab7](https://github.com/postfinance/topf/commit/3833ab76679bc8455ffa76ec4d6257e3b7e83286))
- Add support for JSON logging (#139) ([dbb6051](https://github.com/postfinance/topf/commit/dbb605161f5ce601fc4dcbfcafe437a070ec5a77))
- Allow skipping node prechecks on upgrade (#138) ([b054fdf](https://github.com/postfinance/topf/commit/b054fdfd5977faa7722ac3ea08f798d8d192806a))
- **log**: Add talos' live reporter mode for upgrades (#154) ([4921201](https://github.com/postfinance/topf/commit/49212013ee8cb8f99b0b30e9f19eb1486bb72936))
- **apply**: Add colored diffs (#156) ([52d3949](https://github.com/postfinance/topf/commit/52d3949e720bfcf1bd56641a9a6734794305f3e9))

### Bug Fixes

- **upgrade**: Replace skip-prechecks with allow-not-ready ([e697499](https://github.com/postfinance/topf/commit/e6974997ad7acbdbcbaebeee78de0bafeecb740a))
- **confirmations**: Prevent concurrent prompts and improve nonTTY usecase ([db40e24](https://github.com/postfinance/topf/commit/db40e240f4716a0a51d1f06c46b5d04e81a90a43))
- Send interactive prompts to stdErr and improve secrets doc ([8ae51c8](https://github.com/postfinance/topf/commit/8ae51c8a49e93c37b5d506c569093ad45e54538a))
- **log**: Set proper level for retry library logs ([35d5c9e](https://github.com/postfinance/topf/commit/35d5c9e2749ad86a7d213e67811fee0dd8b3f50f))

### Documentation

- Migrate example to v1.14.0 and improve migration skill ([2142812](https://github.com/postfinance/topf/commit/2142812ffa1c38ba5dc5a28774526899f1622637))
- **skills**: Add lessons from a real talhelper migration to migrate-talhelper-to-topf ([079186c](https://github.com/postfinance/topf/commit/079186c82a78ae2222f18d51f6e82bc3636306c4))
- **contributing**: Add 'allow edit by maintainers' notice ([bc57db9](https://github.com/postfinance/topf/commit/bc57db9cf569ada8f830115e50d87b21b569aea2))
- **secrets**: Improve secrets creation doc ([1a34ea1](https://github.com/postfinance/topf/commit/1a34ea150378d247b066ed9d269e32d8b6726344))

### Testing

- Add e2e topf integration tests ([22f2dda](https://github.com/postfinance/topf/commit/22f2dda15f5718c3eb5cc803a2e087f2457679aa))

### Miscellaneous

- Update changelog ([49e1494](https://github.com/postfinance/topf/commit/49e1494443dcd921540989ea54579706078681e2))
- Replace logo with SVG version ([9e8a2a5](https://github.com/postfinance/topf/commit/9e8a2a5ecc6178932e01e6a4008be811724b4a50))
- Improve docs around skip-node-prechecks ([4fecfd9](https://github.com/postfinance/topf/commit/4fecfd9ed31e688cbff512d486681691beb754ba))
- **upgrade**: Report image pull start with rep.Running ([55b1597](https://github.com/postfinance/topf/commit/55b15973b8370bab47864d692b5250017575c3f6))

### Build

- Bump talos api+machinery to v1.14.1 ([9491acc](https://github.com/postfinance/topf/commit/9491acc21b8286058040eee085c74f8529f1f7fe))
- **deps**: Bump image factory, urfave/cli and go/sync ([fef2d85](https://github.com/postfinance/topf/commit/fef2d852d08b580f091cf13d65104b5572597515))
- **deps**: Update gh-actions ([af41ea8](https://github.com/postfinance/topf/commit/af41ea80e74473cf25093142b54bd1eac339eef0))
## [0.6.0] - 2026-09-03

### Features

- Add --stabilization-duration flag for apply and upgrade ([c537ffe](https://github.com/postfinance/topf/commit/c537ffe096549dd2b419c62f71200ae23f0d65a7))
- Add support for v1.14 config documents ([4729f2a](https://github.com/postfinance/topf/commit/4729f2ab749efd2f2e1396b418458b52644e2e35))
- Add .Node.RuntimeData templating capabilities ([924a3d8](https://github.com/postfinance/topf/commit/924a3d84f813dde9d713f1ee86f6fe26f4dd671f))

### Bug Fixes

- **interactive**: Prevent looping forever when input cannot be read ([fb82e39](https://github.com/postfinance/topf/commit/fb82e3984626f8e97d03281f6dd7090863d4b068))
- **docs**: Graceful default is now true ([2183171](https://github.com/postfinance/topf/commit/21831714b9adf33a20c9bf8688a4ac8202744ece))
- Reuse upstream unattendedInstall defaults ([9cfe440](https://github.com/postfinance/topf/commit/9cfe440ffb3ab8e7ea30e7b5939bb5a70c4529e8))
- **secrets-redaction**: Handle multi-line PEM secrets and stop redacting public key material ([21c2a50](https://github.com/postfinance/topf/commit/21c2a5064042f654f8328cc1a5798461e59f12c1))

### Documentation

- Remove 'early stage project' warning ([a8c246c](https://github.com/postfinance/topf/commit/a8c246cd2f93c25e4065239c2d88964c94f09863))
- Add skills (talphelper migration and v1.14 migration) ([f6e7c59](https://github.com/postfinance/topf/commit/f6e7c59f78e6beee8d60b42fb1767d704ebcc928))

### Miscellaneous

- Update changelog ([2b367d9](https://github.com/postfinance/topf/commit/2b367d96ad3f137c6f91dff3e3857135af76acf0))
- Refactor cache ([ee1d4dd](https://github.com/postfinance/topf/commit/ee1d4ddd143a872c8e7912c439b088b99125a976))
- **cache**: Fix comment ([77e74ac](https://github.com/postfinance/topf/commit/77e74ac766dd35fe8321c5d876d495d15098dcb4))
- Update command flags to include default value ([f947480](https://github.com/postfinance/topf/commit/f9474801e550bd4d4a8a70d675395c0081e4cdce))
- **reset**: Update default value for graceful flag to true ([fba9adb](https://github.com/postfinance/topf/commit/fba9adbde1a813249be098ec8da4be820b186f8a))
- Move default string to consts to make linter happy ([faba2b3](https://github.com/postfinance/topf/commit/faba2b36f9712a0246181042e07a0f990d115990))

### Ddocs

- Add contributing.md and go vet (#122) ([705f198](https://github.com/postfinance/topf/commit/705f19847ef02f90923f84e1be4f573aae0f893f))
## [0.5.0] - 2026-08-10

### Features

- New LifecycleServiceRPC upgrade API ([ad778d2](https://github.com/postfinance/topf/commit/ad778d2aeda110b04b2741e0f0993abbd18a1aa3))
- **upgrade**: Add delete-if-eviction-fails flag for stubborn PDBs (#107) ([2a60138](https://github.com/postfinance/topf/commit/2a60138c4ef36c43b6d6d175cd8db9a3c241f9e0))
- Add 'staged' upgrade flag with optional annotation/label/taint (#108) ([05d0ad9](https://github.com/postfinance/topf/commit/05d0ad931fbf857caf9652f266b1b5809bec2ca2))

### Documentation

- Lint and add markdownlint job (#109) ([bc7d316](https://github.com/postfinance/topf/commit/bc7d3169be3b9792de71ec747329a77b62e84b0d))

### Miscellaneous

- Update changelog ([0ed051b](https://github.com/postfinance/topf/commit/0ed051b5567f6a40a2e67fedba34a14f0abbc757))

### Build

- Bump go dependencies ([bbbe8cb](https://github.com/postfinance/topf/commit/bbbe8cbc0ee2875565e7035e30f2a7f769323953))
- Upgrade gh-actions and go mods (#110) ([d2c22c6](https://github.com/postfinance/topf/commit/d2c22c6398584d2e637af550e796212f1485765a))
- Gh-action upgrades (#111) ([d33d33a](https://github.com/postfinance/topf/commit/d33d33aca63de7a74f5f35e03de0804d41a26e9a))
## [0.4.2] - 2026-06-22

### Features

- Concurrent upgrade/apply with --max-parallel=... flag ([c0bebc7](https://github.com/postfinance/topf/commit/c0bebc7b736d1017a94d428afc5e70806fd5910c))

### Documentation

- Fixed typo 'you cluster' to 'your cluster' in documentation ([66f0e32](https://github.com/postfinance/topf/commit/66f0e32ccdf966871be3c198982af5531e2f7390))
- Improve README.md and getting-started example ([df22bb6](https://github.com/postfinance/topf/commit/df22bb6dc0f026bcb0188e8dd7e9e456aa706950))
- Extract mkdocs deps to requirements.txt and validate build on PRs (#99) ([6c4328d](https://github.com/postfinance/topf/commit/6c4328d254637dbcf009ecdb3e4d2d32977960f4))

### Miscellaneous

- Update changelog ([c85d2f1](https://github.com/postfinance/topf/commit/c85d2f100e370dbec7944bd635a819f79a0214c8))

### Build

- **gh-actions**: Pin gh actions ([af6fbfb](https://github.com/postfinance/topf/commit/af6fbfb979b37ccd00774a11289f5ad934e48f6b))
- **deps**: Bump golangci/golangci-lint-action (#97) ([589b417](https://github.com/postfinance/topf/commit/589b417f79a26824a467144298fdf93f7c51a4d3))
- **deps**: Bump actions/checkout from 6.0.3 to 7.0.0 (#98) ([2b2ac2c](https://github.com/postfinance/topf/commit/2b2ac2cd23342d14211db6bc56d08708f9b77174))
## [0.4.1] - 2026-06-10

### Features

- **templates**: Register sprig functions in patch template FuncMap ([5ceb732](https://github.com/postfinance/topf/commit/5ceb7320d1f212929dd7bf8b25d23c893a71bf15))
- Cache decrypted files and deduplicates secrets in maskedwriter ([e36a5d1](https://github.com/postfinance/topf/commit/e36a5d12735c12319cbca05752accd9a94f712d2))
- Enable UPX and add back symbols table ([ee31fc3](https://github.com/postfinance/topf/commit/ee31fc327105237f06ea4bbbf6e06a0d1fc8c2c2))

### Bug Fixes

- **bootstrap**: Also attempt bootstrap if etcd is in 'Waiting' state ([454cae7](https://github.com/postfinance/topf/commit/454cae74227e5b9126a68d1225aac7eb094ce36f))
- **secrets-provider**: Missing secrets.yaml prompts to generate one ([c8ed227](https://github.com/postfinance/topf/commit/c8ed227c6f4354c5fb87aee73f466b845731842c))
- **client**: Respect proxy env variables (like talosctl does) ([f2752b2](https://github.com/postfinance/topf/commit/f2752b235d38c800b576f79c816dd3e80c427529))

### Miscellaneous

- Update changelog ([1554f58](https://github.com/postfinance/topf/commit/1554f585a2c163972c90d7751abbc4f3d882445d))
- Add logo ([f16ef32](https://github.com/postfinance/topf/commit/f16ef3255584eb96ece3ee9a9cb393bc6fe0208a))
- Switch documentation color to brown ([9781ecb](https://github.com/postfinance/topf/commit/9781ecb385d9b9f102e282dcd2a9e394e652218f))
- Update example/ with saner defaults ([7998fb6](https://github.com/postfinance/topf/commit/7998fb6b996ba687de60eef50a743ded90a731be))

### Build

- Upgrade all go modules and bump to talos/v1.13.3 ([cc89f48](https://github.com/postfinance/topf/commit/cc89f48fb28587c0f8c8d5e93a49a1a189a51f34))
## [0.4.0] - 2026-05-27

### Features

- **secrets**: Store secrets.yaml in configDir if specified ([cd42cf7](https://github.com/postfinance/topf/commit/cd42cf770706cc3a0220af19b83ea50d79601f61))
- **BREAKING**: Rename configDir to patchesDir and add secretsPath field ([dd8fc17](https://github.com/postfinance/topf/commit/dd8fc17307637ae7872d93012f21b5d6ca14e5c8))
- Implement @path/schematic.yaml resolution ([dc795bc](https://github.com/postfinance/topf/commit/dc795bc7e766e34405ee8a74f38b187affd7d699))
- Implement vals-based file processing ([a8b555e](https://github.com/postfinance/topf/commit/a8b555e836eae7d99125396a3cd86138d7946d4e))
- Add 'schematic-ids' cmd ([81385f7](https://github.com/postfinance/topf/commit/81385f78c00cf58ccd59d7706722837fd8ebc0e1))
- **upgrade-dry-run**: Return exitCode=2 when an upgrade is due ([98a5b3e](https://github.com/postfinance/topf/commit/98a5b3eed66b1d6a7ed1ee72b8e493d6b3586f3f))

### Bug Fixes

- **render**: Generate node configs concurrently ([b77389e](https://github.com/postfinance/topf/commit/b77389e2580ad94b308166d6d0aa460e01561bc3))

### Documentation

- Add vals decryption and make recent changes clearer ([ddd5eb4](https://github.com/postfinance/topf/commit/ddd5eb4644ee88ef434653e5a33e5fbad74cad49))

### Miscellaneous

- Update changelog ([6ec2b7b](https://github.com/postfinance/topf/commit/6ec2b7bb292220af1fa889e3a609bebda3e3f6c6))

### Build

- Refactor secret collection into yamlutils ([2397fd3](https://github.com/postfinance/topf/commit/2397fd343ae1db27486baa61c18b977139d42361))
- Ignore RC builds in changelog ([5209ce4](https://github.com/postfinance/topf/commit/5209ce418ec0f81ffe88a208c1f43a7a5a5b9b87))
## [0.3.0] - 2026-05-12

### Features

- **patches**: Least-precedence installer image patch and env ([407f083](https://github.com/postfinance/topf/commit/407f08370f715c40ea816b8262adde157d11580d))
- Add factory/platform/version/schematicId config surface (#56) ([afb9d1b](https://github.com/postfinance/topf/commit/afb9d1bd48c102b1b2bb99d135a6996fafc1ac04))
- Permit specifying secureboot for images ([3b97283](https://github.com/postfinance/topf/commit/3b97283fe3ba76f4e30869d0c93ed4a954ef87e4))

### Bug Fixes

- Also redact current/running node secrets (#62) ([e99c3c1](https://github.com/postfinance/topf/commit/e99c3c1872a6d436cf323c143d8102c944308148))

### Miscellaneous

- Update changelog ([62700b7](https://github.com/postfinance/topf/commit/62700b71e1175ebe35f81a9a9c718afc626fa1fc))
- Re-generate changelog with correct config ([9f73cf2](https://github.com/postfinance/topf/commit/9f73cf278dc57b98494a91aa45064c3ffbb88252))
- Dependency upgrade (talos > 1.13.0) ([e99bcba](https://github.com/postfinance/topf/commit/e99bcba4116307f39ec48926a0f0788f0006ff85))
- Ask confirmation before creating secrets (#63) ([05c442b](https://github.com/postfinance/topf/commit/05c442b01abd60be2bd16b1490843a25f59019fe))
## [0.2.3] - 2026-04-22

### Features

- Redact sensitive data in dry runs outputs (#43) ([2c55b1a](https://github.com/postfinance/topf/commit/2c55b1a0f9898862c35734e4b87e9aeea12d9c1d))
- Permit specifying custom apply mode (#48) ([3399b9c](https://github.com/postfinance/topf/commit/3399b9c24eb91a0a10ae4c32bc8f5af8f7b9cec5))
- Add --wait-for-maintenance flag to reset (#42) ([1cc03e0](https://github.com/postfinance/topf/commit/1cc03e0c1f7e9daa6d3c0e90e6bca15b8ac7b205))
- Dry-run returns exitCode=2 when changes are detected ([41b1804](https://github.com/postfinance/topf/commit/41b1804aafe86cedc7c6eaefa39bcc80f99ac377))
- Add multi-version doc with 'mike' ([f084f70](https://github.com/postfinance/topf/commit/f084f7002a76075088d6d93d0e7de4b9ba580eb4))
- Permit specifying flags as TOPF_ env vars ([ce24a23](https://github.com/postfinance/topf/commit/ce24a23f6e815264c9fe70ecbaee55ac79c3fa96))

### Bug Fixes

- **readme**: Rename old 'patches' folder to 'all' ([8403519](https://github.com/postfinance/topf/commit/8403519927f46e939dbf2beecb2a9161b97f3f60))
- Process yaml files with leading empty doc ([3d1649c](https://github.com/postfinance/topf/commit/3d1649ce4e5a24b267b13e3beb4e01886dde9e4b))
- **documentation**: Patches folder has been renamed to all ([6de1469](https://github.com/postfinance/topf/commit/6de14690f0de80f2e576020add579e2553cd212b))

### Documentation

- Update according to latest changes ([408173b](https://github.com/postfinance/topf/commit/408173becce37fee243fbe9f4d39de2bea715d27))

### Miscellaneous

- Update changelog ([109da70](https://github.com/postfinance/topf/commit/109da70e841e27afeb8e2b8396c9565f3b2c1ef7))
- **readme**: Update talos/kubernetes versions ([2ee6431](https://github.com/postfinance/topf/commit/2ee64319bd495b40a48a28678ee3481d8b070275))
- Refactor patch loading ([d9b049f](https://github.com/postfinance/topf/commit/d9b049f56d12bb1291d19b624f0b91c7e6b58864))
- Upgrade go-deps ([20bd2d4](https://github.com/postfinance/topf/commit/20bd2d4299617a15c5b3db859fdce9f9bacc748c))

### Build

- **deps**: Bump actions/deploy-pages from 4 to 5 (#38) ([e6cc23e](https://github.com/postfinance/topf/commit/e6cc23ea0df8c01ba291dd7b44de1fd54daf0296))
- **deps**: Bump goreleaser/goreleaser-action from 6 to 7 (#28) ([3dacb07](https://github.com/postfinance/topf/commit/3dacb0706590f4666da7019f7bb0de78e0cb8dc4))
- **deps**: Bump docker/setup-buildx-action from 3 to 4 (#30) ([f9e7ba5](https://github.com/postfinance/topf/commit/f9e7ba550055ce847bdcf47da458183271da039d))
- **deps**: Bump docker/login-action from 3 to 4 (#29) ([5797495](https://github.com/postfinance/topf/commit/5797495babede5ed082cf1e24ef38c3bb3f7598c))
- **deps**: Bump actions/upload-pages-artifact from 4 to 5 (#46) ([5c799f1](https://github.com/postfinance/topf/commit/5c799f1660db1129c1315a9e86591acf2b792939))
- Add pre-release builds support ([c29cade](https://github.com/postfinance/topf/commit/c29cadedfd94146af83dda8698ecd14c3f007ff3))
- Fix goreleaser config field ([0718664](https://github.com/postfinance/topf/commit/07186643473496fcaf5289c6f7873ea7abbb0cfe))
- Prevent changelog generation with pre-release builds ([1263d8a](https://github.com/postfinance/topf/commit/1263d8aac7410bef1ed6305252393c5f2e14be1e))
## [0.2.2] - 2026-04-01

### Bug Fixes

- Use the skewed clock also for loaded secret bundles ([7b83ade](https://github.com/postfinance/topf/commit/7b83ade89e14fb57362d493dec8e07d4e832c7de))

### Miscellaneous

- Update changelog ([9be59c3](https://github.com/postfinance/topf/commit/9be59c352edf3f7e301e0640167466c95cdd9a9e))

### Build

- Add 'install' task ([3138fb4](https://github.com/postfinance/topf/commit/3138fb466d59a06ebf5d14696cdf0391f5bc3a46))
## [0.2.1] - 2026-02-17

### Bug Fixes

- Skew secret cert clock to past to handle time drift ([855755b](https://github.com/postfinance/topf/commit/855755b46f97633be37ae0dd700e23515bb4b52a))
- **lint**: Resolve gosec log injection warning ([23eca64](https://github.com/postfinance/topf/commit/23eca6438a8a0a61994ec6594fa6da66efea5f6b))

### Miscellaneous

- Update changelog ([6bedb54](https://github.com/postfinance/topf/commit/6bedb5426d28d9d0d5a44f646821f0c9d975b9df))
- **ci**: Fix git-cliff warnings for merge commits ([952a107](https://github.com/postfinance/topf/commit/952a107a5f251a36658efa33248ac0353bb52086))

### Build

- **deps**: Bump actions/setup-python from 5 to 6 ([afd3e79](https://github.com/postfinance/topf/commit/afd3e79c27131506d51fd6cf3aec2b8eb4235ece))
- **deps**: Bump actions/checkout from 5 to 6 ([0501cbf](https://github.com/postfinance/topf/commit/0501cbffb236d3e77f32790c77464960e4608471))
- **deps**: Bump actions/setup-go from 5 to 6 ([a54a89e](https://github.com/postfinance/topf/commit/a54a89eb799cd8db47576c58261f98b93b41054b))
- **deps**: Bump golangci/golangci-lint-action from 8 to 9 ([36fd37a](https://github.com/postfinance/topf/commit/36fd37a247cd0ae5426c0ff9ad3ee3f76e013c8e))
- **deps**: Bump actions/upload-pages-artifact from 3 to 4 ([c603e7c](https://github.com/postfinance/topf/commit/c603e7c6b5860871094170795f627164211f696a))
- **deps**: Bump go.yaml.in/yaml/v4 from 4.0.0-rc.3 to 4.0.0-rc.4 ([c1e23c2](https://github.com/postfinance/topf/commit/c1e23c2dbcf0e0463105bc8d67a7ebb4e4dd74aa))
- **deps**: Bump github.com/cosi-project/runtime from 1.13.0 to 1.14.0 ([2bffe91](https://github.com/postfinance/topf/commit/2bffe914d176e85318ac6da93bca3941dd196788))
## [0.2.0] - 2026-02-13

### Features

- **kubeconfig**: Make validity configurable via flag ([85e17b5](https://github.com/postfinance/topf/commit/85e17b58fc5bd21a4b2a802649462034c56f2b32))
- **BREAKING**: Rename `patches` folder to `all` ([415b82d](https://github.com/postfinance/topf/commit/415b82d721e55d1a2ee9403315a3b2f9675e6a46))
- **upgrade**: Make reboot mode configurable (#11) ([1d7f30e](https://github.com/postfinance/topf/commit/1d7f30e542a2d6df38e8e031098cdd18a61d0040))

### Bug Fixes

- **apply**: Only throw warning when --auto-bootstrap has no CP nodes ([2891762](https://github.com/postfinance/topf/commit/289176224d6f83cb58ec173ed6fb8de7fa3a70a3))

### Documentation

- Add early stage disclaimer ([f25d7b4](https://github.com/postfinance/topf/commit/f25d7b47a474216f07db1ebde86c5a9ff2ca1c0c))
- Topf schematic id and philosophy ([ed9f0b0](https://github.com/postfinance/topf/commit/ed9f0b0c099680d893ad75f8a1ca8bf000459e33))
- Installer-image and upgrade improvements ([48ca530](https://github.com/postfinance/topf/commit/48ca530448412f7e16c9093ea50d54c2a5f9b6e0))
- **readme**: Add demo link ([01e67b8](https://github.com/postfinance/topf/commit/01e67b8f15406275fc4344e5bc8729c51ce1ae1c))
- **migration**: Precise secrets relocation ([e129b69](https://github.com/postfinance/topf/commit/e129b691f088ddcf7a17eb90a4ef119efeb2e8da))
- **configuration-model**: Rm slash from role ([b875b9e](https://github.com/postfinance/topf/commit/b875b9e8a210cee3319f9cb6caca4589bbc03cfb))
- **apply**: Add --dry-run flag ([97a9493](https://github.com/postfinance/topf/commit/97a94933ac121ad08b4452d52830113401d6084f))

### Miscellaneous

- **kubeconfig**: Use context in username ([50b9c7f](https://github.com/postfinance/topf/commit/50b9c7f50551e10aa49046d3ae7933af2bd54c4a))
- Fix linter warning ([3b0992d](https://github.com/postfinance/topf/commit/3b0992da8b8c6b175c764a8540446b1c153c1517))
- Don't gitignore cmd/topf folder ([d65e45d](https://github.com/postfinance/topf/commit/d65e45d19bdeddd12b0e21e479a174c9664ec98f))
- **cliff**: Improve changelog and breaking changes visibility ([39f981a](https://github.com/postfinance/topf/commit/39f981a9da8fa312c646264961b0b881c04de058))

### Build

- Add dependabot.yml ([c2facce](https://github.com/postfinance/topf/commit/c2facce6853eec37dbdb8ee162daf07b045ee7ba))
- **deps**: Update go to v1.26.0, talos to 1.12.4 and k8s to 1.35 ([c9d71a9](https://github.com/postfinance/topf/commit/c9d71a9cd9b9e9ca0f6c1395d4066634f376a809))
- Add dev-release workflow ([3a017a7](https://github.com/postfinance/topf/commit/3a017a7a8a1d53e2a675e1b6a724812ed20dd9a3))
## [0.1.3] - 2026-02-11

### Miscellaneous

- Update changelog ([f605c93](https://github.com/postfinance/topf/commit/f605c9386a3a4a86ae2f84925e7e35ff0c04c142))

### Build

- **goreleaser**: 'v' prefix for container tags ([e5efd52](https://github.com/postfinance/topf/commit/e5efd526a63387dd8f5ffed8db0af3e4b91e0745))
## [0.1.2] - 2026-02-10

### Miscellaneous

- Update changelog ([bf838b4](https://github.com/postfinance/topf/commit/bf838b498013b9d4c6751d726725c140fbd56332))

### Build

- **brew**: Remove quarantine flag on topf binary ([b0eb4d6](https://github.com/postfinance/topf/commit/b0eb4d696a98a2367ac198718a279009461ef59f))
## [0.1.1] - 2026-02-10

### Documentation

- Create mkdocs documentation ([d87c57c](https://github.com/postfinance/topf/commit/d87c57c4ff4009f4a94a9e5c1ab1ae742cad5098))

### Miscellaneous

- Update changelog ([e6dee58](https://github.com/postfinance/topf/commit/e6dee58d305f767a476b06ed757b6639e3ed3df3))

### Build

- Configure homebrew integration ([8a65146](https://github.com/postfinance/topf/commit/8a6514617b76e23ac5c43e90a4912c7df9587849))
## [0.1.0] - 2026-02-10

### Features

- Add ability to add arbitrary data in topf.yaml for templating ([e2ca12f](https://github.com/postfinance/topf/commit/e2ca12f53298bbea08eb39dd8604101eea99e581))
- **nodes**: Permit exporting the machineconfigs to a directory ([2051f9e](https://github.com/postfinance/topf/commit/2051f9ede8c308e870ba2a7865ec4df91ba6a66f))
- **talosconfig**: Add all CP as endpoints and all nodes as nodes per default ([624b440](https://github.com/postfinance/topf/commit/624b440d659dd94d3701ef9f532fc2d63048bfc0))
- **topf.yaml**: Decode SOPS-encrypted config and patches ([c07f126](https://github.com/postfinance/topf/commit/c07f1268d887841674d14f1d95a7891990b12920))
- Merge apply and bootstrap cmds ([4cd174a](https://github.com/postfinance/topf/commit/4cd174a30522754d517d1f7fd979217ee4df8c13))
- Add --confirm flag to reset command ([63b6ca9](https://github.com/postfinance/topf/commit/63b6ca98560eb765903aee2fb95241742256bab2))
- Add --config flag for config patches directory ([7b6bb7b](https://github.com/postfinance/topf/commit/7b6bb7ba0a44107bfa926a2003317a990ca5edc7))
- Add allow-not-ready flag ([98b0e62](https://github.com/postfinance/topf/commit/98b0e623bfbbf4f75a36af1b24d52af6bd34c599))
- **bootstrap**: Check whether etcd is bootstrapped first ([8d6c03c](https://github.com/postfinance/topf/commit/8d6c03c16f2f7a981949524dc70ccd78c2930435))
- Add dry-run mode for apply and upgrade ([4f4d1b6](https://github.com/postfinance/topf/commit/4f4d1b610d5f8ff964cd4485bf70935c83bbfe79))

### Bug Fixes

- **nodes**: Output error message correctly with -o yaml ([e6e66fb](https://github.com/postfinance/topf/commit/e6e66fb87c1c0081ff5646e2c83462317c2ef84d))
- **config**: Also filter topf.yaml:nodes entries with the regexp ([313b4a4](https://github.com/postfinance/topf/commit/313b4a4c4b3aaeef5fb59d04b7caf9cd3789536b))
- **patch**: Issue an error for missing keys and apply patches based on role ([a958763](https://github.com/postfinance/topf/commit/a958763d8a93a6645a55a047ffc6e1a4ed5ffb52))
- Log proper result and warn about extraneous args ([f5bd40e](https://github.com/postfinance/topf/commit/f5bd40e447a6eb0e8dda30ba7a8505d231af1b83))
- Prevent access nil pointer and use node getters ([3f9dffe](https://github.com/postfinance/topf/commit/3f9dffeb7db15fd562cdd047b6a8782f21e53742))
- Skip empty patches instead of aborting ([1d0caa5](https://github.com/postfinance/topf/commit/1d0caa58cba2216077e3bf0b2207acf3052a0651))
- **bootstrap**: Check etcd service state instead of counting members ([24d8089](https://github.com/postfinance/topf/commit/24d80890c6bc2a8698e60164a9a01ca4c5fa24d0))
- Use go/yaml/v4 in secrets.go ([7e7a5b4](https://github.com/postfinance/topf/commit/7e7a5b4306f752228dc024e08fdb567bd0f2948b))
- Add validation when retrieving secrets ([bbdf93d](https://github.com/postfinance/topf/commit/bbdf93d297323a48859c98a09612fe78f58b7ab2))

### Documentation

- Update readme with combined bootstrap/apply command ([3c44395](https://github.com/postfinance/topf/commit/3c44395706f806e6711a710d35c16d7857d77e68))
- Update README.md ([b7b26fd](https://github.com/postfinance/topf/commit/b7b26fdda90fe3cbb6044d1b799848f622f9455e))
- Add 'Alternatives' section at the end of the readme ([7e5b8cd](https://github.com/postfinance/topf/commit/7e5b8cd31bf9f4d896c0349725244f6fdedfeb72))
- Use git-cliff for changelog ([6a5416d](https://github.com/postfinance/topf/commit/6a5416d0a15499acb910bfdc49039c4f2464733e))

### Miscellaneous

- Fail early if a patch is considered JSON patch ([1ab45ee](https://github.com/postfinance/topf/commit/1ab45eeba0b152e9c7d676617115d9c1259c34fc))
- Move sops decryption function to utils/ ([ed9963a](https://github.com/postfinance/topf/commit/ed9963a5d7d02901312e9163f20b716389fb121e))
- Add node.Attrs() function for simpler logging ([483331d](https://github.com/postfinance/topf/commit/483331d1794130ab1675ce0777a4a0a0a23f15b9))
- Validate config-dir argument ([29b409b](https://github.com/postfinance/topf/commit/29b409bf8cc1fb8b61f012da6675b48e44aade4b))
- Move config-dir to topf.yaml ([3ccdc10](https://github.com/postfinance/topf/commit/3ccdc109b397864535cb2f4a69b60ce71381d812))
- Rename nodes to nodes-filter ([ad90a46](https://github.com/postfinance/topf/commit/ad90a461a554036652461f62ac9aabbb3e310392))
- **bootstrap**: Improve logging ([cb1db05](https://github.com/postfinance/topf/commit/cb1db05c41ee11f2a37a7d467b1021bf2d1376f4))
- Add SPDX license ([861149b](https://github.com/postfinance/topf/commit/861149b39a9bbd0cc34b03cd49d774dfa7668e11))

### Build

- Add version flag ([266ccbd](https://github.com/postfinance/topf/commit/266ccbd973f6869f65953946ae591f7a26acb1e9))
- Dependencies upgrade ([88e9bb8](https://github.com/postfinance/topf/commit/88e9bb8baac47f09b63fb2c2369c0a8977d36a4e))
- Refactor NewTopfRuntime to use a struct ([83c8323](https://github.com/postfinance/topf/commit/83c832305408d23171dbd7dff9fa6495af57816d))
- Add goreleaser workflow ([1343686](https://github.com/postfinance/topf/commit/134368618feb480f49c4896ac2e15d41e51dbd57))
