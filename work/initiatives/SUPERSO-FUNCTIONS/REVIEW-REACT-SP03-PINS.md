# React SP03 independent archive binding review

2026-12-14 · pending → in-progress → passed within the static binding scope. Reviewer owns this report only.

Compared the five helper inputs under .run/functions/react-sp03-helper-ty8p2tj4 against their counterparts under .run/functions/react-flow-helper-review-9n4gnvjd. No blocking finding.

* assemble.py changed only ARCHIVE_PATH and ARCHIVE_SHA. build-current.mjs, prepare_flow_tests.mjs and test-tool-policy.json are byte-identical. The parsed approved-manifest.json is unchanged outside archive.
* The new archive object equals the SP03 private-archive-ledger.json projection for path, size, digest and all 721 member names, sizes and digests. The member names are unchanged. Only six contents differ, the .js, .js.map and .d.ts.map files for client/HttpClient and functions/functions under package/dist/src.
* The actual .run/functions/js-sp03-5uyk4b35/archives/supersosdk-0.5.2-private.tgz measures 315477 bytes with SHA-256 c67c0331f629da8a60188209cdf970bc89d3312491b8b159d4770e7b223af159. This matches both helper pins, the ledger and the saved archive-member-verification.json readback reporting 721 matched without extraction.

Reviewed SHA-256 values are 9825c33588877e74db99c02821440a40f651e26d8fe9da323e9c98713375e3de for assemble.py and 6355d3955d8646384cb1175d4a68bdfe06d373c3a4dfc98a862e3169ee9cd3d7 for approved-manifest.json.

No helper, build or tests executed. Member readback is retained author evidence. No independent unpacking, browser or stage claim.
