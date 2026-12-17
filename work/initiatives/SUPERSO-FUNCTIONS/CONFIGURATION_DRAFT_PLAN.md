# Complete configuration revision draft proposal

Source-only DG05 proposal, 2026-12-12. No source edits or tests. Root decision/release required. Current frozen Overview/Audit/M33/request-ID sources remain unchanged.

## Concrete gap

M22 already supplies every ConfigurationCreate field, but ConfigurationPanel has no Load action and always submits hardcoded retry_policy none/1/none. Loading only the visible environment/grants/ref/limit/invocation controls would silently replace a supported existing retry policy. No M23 service helper currently exists; it is unnecessary for loading the complete visible M22 row. Use current M21 only after explicit user save.

| Field | Current editor and actual contract | Complete-load requirement |
|---|---|---|
| environment_variables | JSON object editor; currently JS.length<=4096 rather than actual byte bound; starts{}. Native: Required nonnil object;<=50 uppercase names; values validUTF8/noNUL<=4096bytes; encoded map<=32768bytes | Validate all keys/values/encoded bound; stringify a detached complete map; no filter/truncate/inheritance |
| secrets | JSON refs editor starts[]; only array/count checked before server; write-only value form is separate. Native: Required array<=20; exact name/secret_id/version_id; unique names/nonzero UUIDs/no env name overlap; server checks current same-tenant/version/nonrevoked/nonpurged metadata and total plaintext-length ceiling without exposing values | Copy metadata refs only, exact nested shape; never call Secrets value/decrypt path; retain every named binding or reject whole load |
| grants | JSON grant editor starts[]; only array/count locally; no qualified action picker. Native: Required array<=20; unique service; mode caller/service; max_calls0..100; max_bytes0..262144;1..20 unique actions/resources; action<=64bytes; resource<=200runes/normalized; actual create currently admits database/storage/realtime only, caller onlydatabase; current ValidateGrants+ParseAction authoritative | Preserve complete supplied structurally bounded grant objects and strings; no action/resource name invention/chooser. Deny currently unavailable service/caller class instead of dropping. Exact action/resource qualification remains server-side; successful load is not grant acceptance |
| limits | Four numeric controls; safe initial256/500/30/64. Native: Exact integer memory_mib128..512/cpu_millis100..1000/deadline_seconds1..60/tmp_mib1..64 | Validate every required exact field/integer bound then clone all four; unknown/missing fields deny |
| invocation_policy | Mode select (anonymous disabled), keys whitespace/comma input, rate1..60; defaultauthenticated/empty/60. Native: Exact mode/allowed_key_ids/max_per_minute; authenticated/server admitted, anonymousErrUnavailable; rate1..60; nonzero unique keyUUIDs; server requires nonempty keys and currentactiveunexpired/permitted/trusted-server key conditions | Deny anonymous/unknown; preserve exact UUID list/rate/mode via detached typed state and display. Backend revalidates currentkey/owner/tenant policy on create; no fakekey or owner fallback |
| retry_policy | NO state/control; body() always overwrites with none/1/none; prose says noautomaticretries. Native: Exact mode none/idempotent; attempts1..3; none requires1; side_effects none/broker_idempotent. Current TS discriminated union agrees | Preferred new typed readonly-preserved policy state, all3 fields copied; visible actualpolicy summary and risknotice; newdraft remainsnone/1/none. No newretryediting/capability flag. Unknown/missing policy denies atomically. Alternative minimal deny every nondefaultpolicy load requires root choice; never silently replace |
| record ancestry/metadata | History shows complete JsonValue only; no load control. Existing parent may remount but editor itself has no explicitscopekey. Native: M22 full Configuration also id/project_id/environment/created_at/function_id/revision; M21 only six create fields; additionalPropertiesfalse | Validate actualrowID/nonzero, project/function/env equal currentprops, positive safe revision; strip only declared metadata deliberately. Unknowncreate/nested/toprecordfields deny, not dropped. Key inner editor by project/function/env and stampvisit/alive guard; old A-B-A callback/historyread cannot load old refs into current scope |

## Preferred minimal safe design

**api:** Use existing M22 visible full record via svc.configurations, then existing M21 svc.createConfiguration only on explicit save; no M23 helper or endpoint needed

**files:** frontend/src/pages/projects/functions/panels/ConfigurationPanels.tsx ConfigurationPanel-only/wrapper/helper; SecretsPanel untouched; NEW frontend/tests/functions/configuration-draft.test.tsx

**atomicity:** Build and validate complete detached EditorDraft before one setDraft call; no setters run on failure. Keep one editor state object for JSONstrings/limits/invocation/retry/source-revision context. No partial field mutation, filter/drop/default of missingfield, or payload reference retention

**control:** Each current history row: Load revision as draft (replaces unsaved edits). Disabled while mutation busy. Explain complete replacement and no deployment change. Visible source revision/id summary and readonly actualretry policy; no new save/autodeploy sideeffects. CurrentJSONeditors/limits/invocationcontrols remain

**scope:** Exported ConfigurationPanel becomes keyed inner editor using projectID/functionID/environment before any editor/history request renders. Same key in History scope. New instance/visit identity and unmountalive guard prevent old callbacks; load also validates row ancestry. A-B-A creates newvisit. Do not rely on parent path key or useAction alone

**retry:** Preserve supported loaded currentpolicy readonly; newdraftsafe default. Change misleading noautomaticretries prose to explicit newdraftdefault/loadedpolicy preservation. No editable retrycontrols or service grants/action activation. Root must approve this preservation decision before code

**unsupported:** Anonymous mode, missing/unknownnestedfields/metadata, wrongscope, malformedJSON/scalars/bounds/UUIDs, unknownretryenum or currentlyunsupported service class => static error and leave entire existingdraft/source context unchanged. Raw payload/details never dumped in error. Server remains currentqualification authority

**bounds:** Validate shape/counts/stringUTF8 byte bounds before deepclone/serialization; use body320KiB and env32KiB actualnativecaps. Allowedkeylist has no standalone nativecountlimit: derive an allocationpreflight from minimum canonicalUUID representation under totalbodycap rather than inventing a lowercontractmaximum. Reject oversized data without partialtruncate

**server_authority:** Load does not prove refs/keys/grants remain qualified. Actual M21 sameTX revalidates owner/project/function, current granted resources/key state/ref versions and canonicalizes ordering. Caller must inspect servererror; never fetch plaintext or treat oldmetadata as liveauthorization

## Future checks after exact release

- Pure helper validfullroundtrip of allsix fields incl idempotent2/3, none/broker_idempotent and nondefault limits/policy; noalias mutation
- Missing/null/unknownnested/top fields/wrongtypes/overbounds/Unicode/UUID/duplicate/overlap/anonymous/unavailableclass deny atomically
- Full M22 row -> load -> no mutation -> explicit M21 body contains exactly six fields and matches all original semanticfields including every retryfield; no metadata extras/defaultmerge
- Changing one nonsecret editor value preserves untouched retry/grants/refs/limits/invocation; unsaved replacement label/source summary truthful
- No methods readingsecretvalue, no new serviceactionnames, no grant qualification successclaim; serverdeny shown
- Project/function/env immediate reset and stalehistory late A-B-A callback cannot load/send oldconfig; same-scope refresh does not overwrite unsaved draft
- Busy/load race disabled; current useAction sameintent/replay and shared requestID capture unchanged
- New mockedtests +fresh applicable existing UI suites/appTS after source coordination; no browser/network/DB/backend/provider tests

## Decisions requested

- Approve readonly preservation of supported loaded retry_policy rather than silently forcingnone or addingretryediting
- Approve exact two-file configpanel-only/newtest source release after current QA freeze
- Approve explicit unsupported whole-load denial with existingdraft preserved and metadata-only read

## Limits

No implementation/test/API/DB/network/provider/secret-value access or held-source verification. Native config source was read only to establish existing validation/current-check boundaries; no new grant action inventory or tenant policy was invented. Default/newdraft behavior remains safe. Loading supported historical metadata is editing intent, not runtime/trigger/service qualification. This report is in approval; independent implementation review remains separate.
