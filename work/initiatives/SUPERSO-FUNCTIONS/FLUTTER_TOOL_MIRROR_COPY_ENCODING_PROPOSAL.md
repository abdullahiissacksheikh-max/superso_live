# Copy encoding environment — fresh proposal only

New control: `.run/functions/flutter-copy-proposal-a73a47bcac50`; new mirror output remains nonexistent. Both first-party proposal files are syntax-parsed only, never executed. The original failed control and key-only diagnostic remain unchanged.

The launcher constructs `0x{os.getuid():X}:0:0`, sets only the explicit __CF_USER_TEXT_ENCODING key in its clean six-key child environment and replaces itself with the pinned-profile/Python orchestrator using execve. No inherited encoding value or preference is read. The orchestrator independently constructs that same process-local setting for the copyhelper child and requires exactly the six expected key names; arbitrary extras remain denied. Actual HOME is carried through unchanged. Runtime records capture only envKEYS and hash of the constructed setting.

Pinned helper/manifest/Python/profile, fresh direct mirror path, separate0700control/TMP,180s/ownedprocessgroup/logbounds, stopfirstfailure, fullfiniteoutputverification and no copiedcode/startup gates remain unchanged. The launcher also pins the exact orchestrator hash before exec. Exact hashes/paths are in the JSON proposal.

Root cited public Apple source supports this compatibility policy. It does not establish which native routine inserted the observed diagnostic key. No global or user setting/credential/cache is changed. Root must statically review and explicitly release any new actual attempt; current copy task remains blocked.

## LC01 static correction

Root found the first proposal had retained old relative CONTROL/OUTPUT constants despite updated declaredpaths. No execution occurred. Exact initial proposal files/hashes are preserved under LC01-before. Both actual AST-assigned constants now match the new proposal control/output paths and contain no old control/output names; launcher pinnedSCRIPTsha and proposal hashes are refreshed. Only paths and coupledscriptpin changed. Correction awaits root static review.
