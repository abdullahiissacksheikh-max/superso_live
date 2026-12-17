# Inert worker control config and protected material review

Independent static review · 2026-12-14 · pending → in-progress → passed for the four source files within the trusted-caller boundary. Reviewer owns this report only.

## Findings

No blocking implementation finding within scope. The reader source matches the previously reviewed credentials.go digest. No credential files were opened.

* DecodeControlConfig is data-only. It bounds input, depth and node count, rejects duplicate decoded keys, missing or extra fields, nulls and trailing input, and checks exact field case before typed decoding. Only disabled development and staging data pass. Numeric private or loopback addresses, TLS, migration/proxy refusal, registry, stage-specific references, pool totals and replay bounds are checked. The 64-byte ASCII basenames fit the reader and are distinct under case folding. Replay key IDs have their own restricted alphabet.
* UseControlMaterial checks the supplied lowercase SHA-256 against exact config bytes before decoding, verifies the requested stage and rejects config aliases of the four requested role files. It reuses the protected reader on Linux and Darwin with caller-supplied root and UID. The config cap is 16 KiB, each TLS input is limited to 64 KiB and replay material must be exactly 32 bytes. Successful reads are covered by deferred clearing, including partial progress and callback error. Failed reads are cleared by the reader. The callback receives those four borrowed slices in declared order. Errors return a fixed category.
* The helper performs no DB credential lookup, target verification, migration, listener startup or activation. The caller must independently authorize the config digest, trusted directory and stage. A config digest pins reference names only. It does not attest individual credential contents, freshness, directory provenance or atomic rotation across reads. The trusted composer must avoid retaining or logging borrowed buffers, validate material and avoid activating services during composition. Cancellation checks are cooperative.

## Fixture limits

Eleven decoder methods and three loader methods are authored. The bad-pin test also uses malformed JSON, and the canceled or disallowed-stage cases also have invalid roots and digest lengths. Those negatives cannot independently detect loss of the intended guard. Use an otherwise successful synthetic setup varying only the pin, expected stage or context. An error-returning composer can additionally check buffer clearing and suppression of callback error text. These gaps limit regression evidence. No Go, test, reader, environment, database or service execution was performed. Held verification remains open.

| workerconfig file | SHA-256 |
|---|---|
| control_config.go | dd1514d829c17868d589e0d2468300e2039051c87bcf0d61ba15217126d3f03f |
| control_config_test.go | bc32d0574db90736024fefb8e1ab9ff86e7dd0b94413365f9622a574e738df9d |
| control_material.go | 4a13cbc325357e394a3201701685f76170093e7e189feb74781c84c7243cf6e2 |
| control_material_test.go | cb706a1f03c342279d26a4f8ac8fb5301272bd92322a1d13e03a4f73dba4a167 |
| credentials.go, dependency | 5c7b73237506a0c60ba54e2aa4e7e6e8d1663e47e63660663ea00cd8388a5dd4 |
