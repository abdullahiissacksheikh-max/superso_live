# Flutter owned tool mirror — closure plan

Approval requested for metadata/next scopes only. No mirror, tool startup, test or runtime is qualified. This task read exactly the permitted two package-configs, advertised cache file metadata and installed Git metadata; it did not follow declared public package roots.

## Observed metadata

- Tool package config: 102 packages (101 declared public pub.dev roots +flutter_tools self), generator declaration3.10.4; toolself language3.8.
- Currentworktree SDK config: 34 packages (30 declared public roots,3 installed Flutter/framework/test/sky_engine roots, SDKself), generator declaration3.10.4; SDKself language3.3.
- Union:115 distinct public rootURIs across109 names. Six names differ: async, crypto, http, http_parser, source_span, vm_service. Both versions must remain separatelypinned; no name-onlydedup.
- Unknown/otherworkspace targets:0 in these declarations. This is lexical classification, not target availability/content validation.
- Selected cache metadata: 1399 regularfiles totaling873460668bytes,5 unfollowedsymlinks. Tester is regular60,841,472bytes; architecture UNVERIFIED. Directorydarwin-x64 is intentionalcache naming, notbinaryarchitectureproof.
- HEAD/refs/packedrefs declaration recorded; commondir/alternates absent inthismetadata snapshot. Objects/index/config/version/cleanliness notinspected. NoGitcommand ran.

| Candidate cache prefix | Regular files | Regular bytes |
|---|---:|---:|
| bin/cache/dart-sdk | 992 | 590907093 |
| bin/cache/artifacts/engine/darwin-x64 | 65 | 246444574 |
| bin/cache/artifacts/material_fonts | 23 | 5034203 |
| bin/cache/pkg/sky_engine | 280 | 7550677 |
| bin/cache/pkg/flutter_gpu | 34 | 161243 |
| bin/cache/artifacts/engine/common | 5 | 23362878 |

Exact names/sizes/types/mtime_ns anddeclared package fields are in companionJSON. No cachefile contents/hash or binaryheaders were read. The5 symlinks stay withinselectedprefix lexically; targets were notfollowed. Source/framework/tool/Gitobject/publicpackage closures remain UNINSPECTED, so this is a partial finite metadata manifest, notpermissionfor fulltreecopy.

## Canonical mirror/stamp strategy

- Futureunchangedregularfilecopy must preserve originalbytes,mode and exactmtime_ns wherefilesystem supports; pre/post source+dest hash/stat underownedcapture, no hardlink toinstalled tree. Currentmetadata is not a consistent byte snapshot and has no filecontenthashes.
- Do not touch/backdate/forge stamps/compilekey/engineversion/pubspec.lock to forcefreshness. Normal launcher writesengine.stamp/realm andtoolcache/lock evenwarm; allnormalwrites mustoccuronlyinownedmirror. Normalupgrade/tool locks remain enabled.
- Pubspec/pubspec.lockcurrentmtimes andstamp contents are notinspected; freshness/compilekey agreement remainsUNRESOLVED. Copying44MBsnapshot and42Bstamp doesnotprove toolstartup canavoidrebuild.
- Changedpackage_config relocation is a declaredderivedmetadataartifact with originalhash/generator as historicalprovenance, exactmapping,newhash and truthfulmodificationmtime. Never claim Pub ran or resetchangedfilemtime to masqueradeasoriginal.
- A copiedsnapshot may embed originalabsolutedependency/sourceURIs; relocationcompatibility unverified. Underprivacyfilter anyoldroot/globalcache access mustdeny. Stoponrebuild/download/pub branch unlessROOTseparatelyapproves canonicaloffline rebuild inownedroot; no directsnapshot/skiplocks/fakeversion/bootstrap/FLUTTER_ALREADY_LOCKED workaround.

## Git truth and privacy

**metadata:** HEAD references stable; declaration resolved from permitted refs/packedrefs metadata only. commondir andobjects/info/alternates absent inthissnapshot. No git process/config/object/version/cleanliness check.

**missing:** Objects/index/shallow/packfile closures and canonicalstartupGit command dependency are notinspected/released. HEAD/refs alone insufficient for git log/describe/version truth.

**future:** RequestexactinstalledpublicGit object/index/packmetadata/source-read release, then finiteobject/ref closure preserving trueHEAD/tag/history. Never manufacturecommit or versionfileclaim. No entire.git copy, hooks/logs/config/privatealternate following.

**config_privacy:** Never read/copy installed.git/config orglobal/systemuserGit settings. Futureownedrepo needs independentlyreviewed minimalownedconfig/commandcontract, with explicit GIT_CONFIG_NOSYSTEM=1/GIT_CONFIG_GLOBAL=/dev/null ifreleased, no ambientinclude/credentialhook/remotefetch. Currentoriginalremote/configunknown; no guessed mirrororiginrepresented as observed.

**blocked_action:** No Git command/init/checkout/objectcopy/configmutation performed or authorized bythisplan.

## Dependency rebasing

**toolself:** tool flutter_tools rootUri ../ staysrelative underidenticalownedtool packages/flutter_tools/.dart_tool placement.

**appself:** SDKself ../ mustreferonlytofutureownedapprovedSDKsnapshot/fixture; currentworktree selfURI is declaredonly, no SDKsource payloadread/copy inthis task.

**installed_roots:** Appflutter/flutter_test/sky_engine URIs maptoownedtool packages/flutter,packages/flutter_test,bin/cache/pkg/sky_engine after thoseexacttrees areapproved; do not leavesystemrootdependency.

**public_roots:** Map eachof115distinctpub.devrootURI intoexplicitownedPUB_CACHE/hosted/pub.dev/exact-name-version; inspect/hash/allowlist onlyafterROOTrelease. Noautomaticglobalcachefallback/no name-onlydedup.

**semantic_invariants:** Keeppackage name/version identity/packageUri lib/ andeachlanguageVersion unchanged; tool generator3.10.4 andclient generator3.10.4 are declarations, notcurrentexecutableversionresults. Configsdeclare toolselflang3.8 andSDKselflang3.3; no automatic languagebump.

**reject:** Unknownscheme/netloc/query/fragment, otherworkspace/privateunknownpath, escapingpackageUri/symlink, missing package/variant =>stop. Actualcurrentclassification has0unknown/otherworkspace targets; allglobalpubrootsremainUNFOLLOWED.

**not_done:** No targetstat/read/hash/contentfollow/copy/download/pub/install orconfigrewrite performed.

## HOME/write/network/IPC policy

- HOMEremainsactual/unchanged. Do not inspectevenexistence ofHOME/.flutter_settings,useranalytics/globalprefs/Gitconfig. OwnedXDG_CONFIG_HOME/PUB_CACHE/TMPDIR arefuturepositivewriteareas, notprooflegacysettingscannotberead.
- RequireROOT-reviewedfilesystempolicydenyinstalledrootwrites andlegacysettings/userpref/data access; alltoolcache/normal locks/app.dart_tool/build/logwrites onlyownedroot. Iflegacyprobepermissionbehaviorprevents normalstartup, stopforownerpolicydecision; no rename/delete/readsettings/unsetHOME orfakecontext.
- Outboundnetworkdenied beforeanynormalstartup; missingassets/dependenciescannottriggerdownload/fallback. Do notreuseNodebrowserprofile asFlutterqualification.
- Functionalclienttestsrequire separatelyreviewed narrowephemeralloopbackIPv4+IPv6 WebSocket communication withflutter_tester evenwithoutVMservice; optionalDDS/VMserviceis distinct. No blanketnetworkallow, no automaticwidening/retry afterfailure.
- No OSprofile/tool/binary/header/IPC launch/test performed; thepermissionpolicyitself remainsUNQUALIFIED.

## Exact next release decisions

1. Reviewthispartialmanifest+startupsourcepolicy; approve preciseinstalledpublicsource-filemetadata/hash enumeration forlaunchers/tool/framework/test packages and pubspec/lockfreshness, not entiretreemirror.
2. Approveonly115nameddeclaredpublicpub.devroot targets for finite regularity/symlink/filemanifest/hash inspection, no otherHOME/globalcache/prefs/privateworkspace; currentlynot followed.
3. ApproveexactGit objects/index/shallow/packmetadata needed toclose normalstartupGitversion contract, excludingconfig/hooks/logs/globalstate. Stopifprivatealternate/commondirappears.
4. Then independentlyreviewcompletefinitecanonicalmirror manifest+dependencyrewrite+mtime/stamptruth andseparatelyauthorizecopy intoownedroot, withinstalledtoolcapturestability andnohardlink writes.
5. Onlyafterprivacy/normal-lock/offline/loopbackpolicyreview mayROOTrelease exactnormalcanonical launcherqualification. ActualSDKclientartifact/source checks arelater andnotserverDart/tenant/KVM/platformproof.

No copy/toolstart/header/version/help/doctor/pub/analysis/test/network/IPC/configwrite occurred. Root must approve the next finite metadata/source scope before it is inspected, and separate mirror creation and qualification later. Actualclient tester/toolqualification doesnot qualifyserverDart/tenantcode/KVM/host/browser/stage/platform behavior.
