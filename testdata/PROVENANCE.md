# Independent Evaluation Corpus Provenance

## Source and Licensing

- **Primary Source**: United Nations Universal Declaration of Human Rights (UDHR) official translations, curated in XML by the UDHR in XML project (`eric-muller/udhr`, pinned commit `e6a1b6f`).
- **License**: Public Domain (United Nations Universal Declaration of Human Rights).
- **Extraction & Deduplication**: Extracted `<title>` and `<para>` elements with length >= 12 bytes, normalized internal whitespace to single spaces, and deduplicated globally by exact string equality.
- **In-Repo CI Fixture**: `testdata/independent_udhr.tsv` (`140` genuinely distinct paragraphs—5 per language across `28` languages—`38231` bytes, SHA-256: `25c8f7ac5b0a4ad98850e2276b5efac2d89e248b424dd416ba358ee044157e86`), evaluated offline in `go test`.
- **Full Upstream Audit**: All `1,810` deduplicated UDHR paragraphs across the same `28` upstream files (`454,400` bytes, SHA-256: `beea0d45beae46571a83c8a400d69681ffb7739d818f1c7e84ff2f1e6312097d`) were evaluated unsubsampled with the same harness prior to release.
- **Tuning Disclosure**: Edge cases observed in this UDHR corpus informed detector tuning during development, so this dataset serves as an independent-source evaluation and regression corpus rather than a strictly unseen held-out set.

## Upstream File Checksums

| Code | Language | Distinct Texts | Upstream SHA-256 |
|---|---|---:|---|
| `eng` | English | 61 | `df73275821449df4db2b164e59bda812c834d80cacc8792a6f41d6fc331ce204` |
| `fra` | French | 61 | `d8c5970618f276065532f7aee7467e0dde3dda7fb4e5e38ea925466067e1515d` |
| `deu_1996` | German | 61 | `c9cdfc09db8e9dac2f6571a51a87178c6d8bce80f0db888ca23fdf002179a917` |
| `spa` | Spanish | 61 | `64d56ed9fe6c5a40183319f5139be106f2f78a097e39d7652f5c59973e25fc04` |
| `por_PT` | Portuguese | 59 | `44ae42b32b26774c2db781da9031a9579559fb22b226714a0b9a9e5b4e1393fc` |
| `ita` | Italian | 61 | `c4d03506dadff0c1ad5e57dffea44a062739752f7019a9d93aa3d449d2f8f8ff` |
| `pol` | Polish | 61 | `12716a61c3a279c3f361ff621f0f01067ec8a340f6481bac7b234345b43928b3` |
| `ces` | Czech | 63 | `a7788842d3b26666cb8299bea5a82913b12ef586494089fcaa4cbbe9c7c2aedf` |
| `ron_2006` | Romanian | 81 | `aefbb8c5837472da4bcd35db12cf9fd64b199add883c9a24fc4e1100c6ed99b7` |
| `tur` | Turkish | 61 | `62131873664c76ba30592ccb5b2cfc0ade4bf5dbec57dffdeae4c9fbeb375118` |
| `ell_monotonic` | Greek | 61 | `961f32b7aca8371e4709352c9c096b28c6876867aa45e233736547c46fe35748` |
| `ukr` | Ukrainian | 60 | `6e1b8150d1c631cff56cc7ba0266a80df138c583c2cb79637c28af5558e87058` |
| `rus` | Russian | 61 | `4d91ee6b21c4f2fd26bae1a62b6f2922b2a33335b1559ccfaea29bdaf2ec2972` |
| `arb` | Arabic | 61 | `a04e769170f8acaf9afe84b723e0a9865950cca9ec35e47b08da831a7e86dcec` |
| `heb` | Hebrew | 59 | `0597afefe72eefa4975f6f6470750f3d4f05260836bf3bf492e7dcb274bf6717` |
| `hin` | Hindi | 83 | `281c094420709de0166af8e25be8193f5e3b8a4d0649a77ba51e8d6ed16f1438` |
| `tam` | Tamil | 82 | `21066b8453169598c498f73707daa1ef2fa9de1ee16c7a50789b8c9aa882237b` |
| `ben` | Bengali | 61 | `3494562845f5fc55580cb029336c744e2bfb9babcff0b04925b61f4da6549ae6` |
| `tha` | Thai | 59 | `4794405502643a3f60568df3d7e841465650c374d02ad3af9fde952e984200b1` |
| `cmn_hans` | Chinese | 59 | `b72660bd2a51835a6dec1a74d87c2f22a41b706be865cc102efcf2317e77f0c7` |
| `jpn` | Japanese | 59 | `6baad6c56d629abed7c824ffe0d9f6ad168838ccdd348d0053bc9d51431c7ecb` |
| `kor` | Korean | 58 | `1d2da9c033c6a662da4726e93e72b791a6a00a3d718361513aa40fb0b85795df` |
| `vie` | Vietnamese | 63 | `ec4f9826b59a2aa29cd5562bb17b624657a51bb7275ebf44470129fbe09e6e5f` |
| `nob` | Norwegian | 86 | `fdeb0f9081735b337cdd2d872a397a950077b2d55950fe15a11ffd54b95511a3` |
| `swe` | Swedish | 64 | `1f94adf8c312ad6a906303627152b889701394b009ef32f087336549799d416e` |
| `fin` | Finnish | 85 | `08d70e353f873aaa8d7563bc04d508dcca6281af513ef94614d4fa64bd3fb3e3` |
| `isl` | Icelandic | 59 | `0c94224fc19987dee6952eef723ac97f830f18d2390b5a8aac929ddb2deb5c07` |
| `hun` | Hungarian | 60 | `f28144225aa49d73d3b1bc68c50061f6cfbaad3f79868d5b4a09158ee00836c9` |
