# Endpoint gap closure (2026-12-16)

Stacked on `feat/sync-full-mirror` (DD-PDX/addigy-cli#3), which mirrors devices, policies, Smart
Software and more through `sync`.

Addigy's live v2 spec (`https://api.addigy.com/api/v2/documentation/godoc_swagger.json`)
lists 292 public operations. The CLI covered about 200, because the original generator
dropped most of the rest even though they were already in Addigy's May 2026 spec. This
branch adds 124 commands for the missing public operations, plus `spec.json` entries for
the existing `o devices commands run/output` commands, which were missing from it.

## How the new commands are built

There is no in-repo generator, so the missing operations are described as data in
`internal/cli/endpoints_<area>.go` and turned into commands by `internal/cli/endpoint_defs.go`.
They carry the same `pp:endpoint` / `pp:method` / `pp:path` / `mcp:read-only` annotations as
generated commands, so `TestEndpointSmoke`, `TestManifestCoverage`, `api`, `which` and the MCP
tree walker see no difference. Each also has a `tools-manifest.json` tool, an
`internal/mcp/code_orch_added.go` entry and a `spec.json` operation.

- Writes keep the client's confirmation guardrail (`--yes`, or an interactive yes). Device-impacting
  MDM commands require the target device flag and lead their help with a warning.
- POST reads go through `client.PostQuery`. The few documented reads that carry ids and do not end
  in `/query` (CVE table/devices/patch report, DDM statuses) are added to its allowlist as
  `readOnlySearchTemplates`; a placeholder matches exactly one path segment and near-misses stay
  behind the mutation prompt.
- Reads that return secrets or personal data (`o devices reveal-managed-user-password`,
  `o end-users scim get`, `mdm device location`) skip the disk cache and local store and are not
  marked read-only for MCP.
- Required paging/sort fields default to the spec's defaults (or page 1, per_page 100, asc).
- Every command accepts `--body` / `--stdin` for the whole JSON body.
- `o policies rules` calls `/o/{organization_id}/policies/rules/` with a trailing slash, which the live
  API needs (it redirects otherwise; found by the sync work in PR #3). `spec.json` keeps Addigy's path.

All commands are checked by the mock-server smoke test and `--dry-run`. Read commands were also
run against a live tenant; see [Live check](#live-check-2026-12-17).

## Live check (2026-12-17)

Read commands were run against the Automa organization with a key that has partial permissions.
No write was sent: the runs never passed `--yes`, so the client refused any write.

- **Worked (36):** `configuration whoami`; `o devices policy-assignments`, `managed-users`; `o facts
  list`, `get-custom`, `custom-usage`; `o end-users query`, `get`, `groups`, `devices`,
  `device-imports`, `scim query`; `o policies rules`, `o policies prebuilt-apps get`, `oa policies
  prebuilt-apps-query`; `oa smart-software query`, `o smart-software get`; `oa community scripts|facts
  query/featured/get`; `oa alerts stats` (all 5); `system-updates installed-ddm`, `device-updates`,
  `catalog`; `o ddm-updates effective-setting`, `pending-updates`; `o ddm device-statuses`;
  `oa integrations entra-ca accounts-status`; `events query`; `oa files get`; `oa installed-apps
  query`; `managed-app-configurations search`.
- **Fixed after the check:** the four end-user/SCIM queries returned HTTP 500 until both sort fields
  were sent, so they now default; `events query` needs a page number, so `--page` defaults to 1;
  `oa community * get` takes the `_id` field; `oa installed-apps query` needs `agent_ids` in
  `--query`; `effective-setting --os-type` is case-sensitive (`macOS`). Help text says so.
- **Reached the API but the tenant has no data or feature:** `o integrations autotask|connectwise
  accounts` (integration not enabled); `o devices tickets` (HTTP 500, same through Addigy's hosted MCP).
- **HTTP 403 because the tenant lacks the feature:** all `o integrations sentinelone` reads (no
  SentinelOne integration) and `prebuilt-apps cves summary|table` (no Prebuilt Apps CVE license).
  Addigy answers these with 403 rather than a "not enabled" message.
- **HTTP 403, cause not confirmed:** `oa exports sources` (key permission or license).
- **Not run:** every write; the sensitive reads (managed admin password, SCIM credentials, device
  location); reads that needed ids the tenant did not have (ticket notes, threat notes, single
  Autotask/ConnectWise account, export download, CVE devices/patch report).

## Added

| Area | Command | Method | Path | Kind |
|---|---|---|---|---|
| alerts | `oa alerts stats levels` | POST | `/oa/alerts/stats/levels/query` | read |
| alerts | `oa alerts stats names` | POST | `/oa/alerts/stats/names/query` | read |
| alerts | `oa alerts stats remediations` | POST | `/oa/alerts/stats/remediations/query` | read |
| alerts | `oa alerts stats statuses` | POST | `/oa/alerts/stats/statuses/query` | read |
| alerts | `oa alerts stats users` | POST | `/oa/alerts/stats/users/query` | read |
| devices | `o devices assign` | POST | `/o/{organization_id}/devices/assign` | write |
| devices | `o devices unassign` | POST | `/o/{organization_id}/devices/unassign` | write |
| devices | `o devices managed-users` | GET | `/o/{organization_id}/devices/{agent_id}/managed-users` | read |
| devices | `o devices rotate-managed-user-password` | PATCH | `/o/{organization_id}/devices/{agent_id}/managed-users` | write |
| devices | `o devices reveal-managed-user-password` | GET | `/o/{organization_id}/devices/{agent_id}/managed-users/{account_name}/password` | sensitive |
| devices | `o devices policy-assignments` | GET | `/o/{organization_id}/devices/{agent_id}/policy-assignments` | read |
| devices | `o devices tickets` | GET | `/o/{organization_id}/devices/{agent_id}/tickets` | read |
| devices | `o devices close-ticket` | PUT | `/o/{organization_id}/devices/{agent_id}/tickets/{ticket_id}/close` | write |
| devices | `o devices delete` | DELETE | `/o/{organization_id}/devices/{sn}` | write |
| devices | `o temp-admins schedule` | POST | `/o/{organization_id}/temp-admins/devices/{agent_id}/accounts/{account_name}` | write |
| devices | `o temp-admins cancel` | DELETE | `/o/{organization_id}/temp-admins/devices/{agent_id}/accounts/{account_name}` | write |
| devices | `o tickets notes` | GET | `/o/{organization_id}/tickets/{ticket_id}/notes` | read |
| devices | `o tickets add-note` | POST | `/o/{organization_id}/tickets/{ticket_id}/notes` | write |
| end-users | `o end-users query` | POST | `/o/{organization_id}/end-users/query` | read |
| end-users | `o end-users get` | GET | `/o/{organization_id}/end-users/{end_user_id}` | read |
| end-users | `o end-users groups` | POST | `/o/{organization_id}/end-users/groups/query` | read |
| end-users | `o end-users devices` | POST | `/o/{organization_id}/end-users/devices/query` | read |
| end-users | `o end-users device-imports` | POST | `/o/{organization_id}/end-users/devices/import/metadata/query` | read |
| end-users | `o end-users assign-device` | POST | `/o/{organization_id}/end-users/devices` | write |
| end-users | `o end-users unassign-devices` | POST | `/o/{organization_id}/end-users/devices/delete` | write |
| end-users | `o end-users scim get` | GET | `/o/{organization_id}/end-users/scim` | sensitive |
| end-users | `o end-users scim query` | POST | `/o/{organization_id}/end-users/scim/query` | read |
| end-users | `o end-users scim enable` | POST | `/o/{organization_id}/end-users/scim` | write |
| end-users | `o end-users scim rename` | PUT | `/o/{organization_id}/end-users/scim` | write |
| end-users | `o end-users scim rotate-token` | PUT | `/o/{organization_id}/end-users/scim/rotate-token` | write |
| end-users | `o end-users scim delete` | POST | `/o/{organization_id}/end-users/scim/delete` | write |
| end-users | `o end-users scim disable-all` | DELETE | `/o/{organization_id}/end-users/scim` | write |
| facts | `o facts list` | GET | `/o/{organization_id}/facts` | read |
| facts | `o facts get-custom` | GET | `/o/{organization_id}/facts/custom/{id}` | read |
| facts | `o facts custom-usage` | GET | `/o/{organization_id}/facts/custom/{id}/usage` | read |
| integrations | `o integrations autotask accounts` | GET | `/o/{organization_id}/integrations/autotask/accounts` | read |
| integrations | `o integrations autotask account` | GET | `/o/{organization_id}/integrations/autotask/accounts/{account_id}` | read |
| integrations | `o integrations connectwise accounts` | GET | `/o/{organization_id}/integrations/connectwise/accounts` | read |
| integrations | `o integrations connectwise account` | GET | `/o/{organization_id}/integrations/connectwise/accounts/{account_id}` | read |
| integrations | `o integrations sentinelone account` | GET | `/o/{organization_id}/integrations/sentinelone/account` | read |
| integrations | `o integrations sentinelone status` | GET | `/o/{organization_id}/integrations/sentinelone/accounts/status` | read |
| integrations | `o integrations sentinelone activities` | GET | `/o/{organization_id}/integrations/sentinelone/accounts/activities` | read |
| integrations | `o integrations sentinelone alerts` | GET | `/o/{organization_id}/integrations/sentinelone/accounts/alerts` | read |
| integrations | `o integrations sentinelone sites` | GET | `/o/{organization_id}/integrations/sentinelone/accounts/sites` | read |
| integrations | `o integrations sentinelone threats` | GET | `/o/{organization_id}/integrations/sentinelone/accounts/threats` | read |
| integrations | `o integrations sentinelone threat-notes` | GET | `/o/{organization_id}/integrations/sentinelone/accounts/threats/{threat_id}/notes` | read |
| integrations | `o integrations sentinelone vulnerable-apps` | GET | `/o/{organization_id}/integrations/sentinelone/accounts/vulnerabilities/applications` | read |
| integrations | `o integrations sentinelone cves` | GET | `/o/{organization_id}/integrations/sentinelone/accounts/vulnerabilities/cves` | read |
| integrations | `o integrations sentinelone vulnerable-endpoints` | GET | `/o/{organization_id}/integrations/sentinelone/accounts/vulnerabilities/endpoints` | read |
| integrations | `o integrations sentinelone scan` | POST | `/o/{organization_id}/integrations/sentinelone/accounts/vulnerabilities/scan` | write |
| integrations | `oa integrations entra-ca accounts-status` | POST | `/oa/integrations/entra-ca/accounts/status/query` | read |
| mdm | `mdm device erase` | POST | `/mdm/commands/erase-device` | write |
| mdm | `mdm device lock` | POST | `/mdm/commands/device/lock` | write |
| mdm | `mdm device shutdown` | POST | `/mdm/commands/device/shutdown` | write |
| mdm | `mdm device lost-mode-enable` | POST | `/mdm/commands/device/lost-mode/enable` | write |
| mdm | `mdm device lost-mode-disable` | POST | `/mdm/commands/device/lost-mode/disable` | write |
| mdm | `mdm device lost-mode-play-sound` | POST | `/mdm/commands/device/lost-mode/play-sound` | write |
| mdm | `mdm device location` | GET | `/mdm/commands/device/lost-mode/location` | sensitive |
| mdm | `mdm device request-location` | POST | `/mdm/commands/device/lost-mode/location` | write |
| mdm | `mdm device clear-passcode` | DELETE | `/mdm/commands/device-passcode` | write |
| mdm | `mdm device clear-restrictions-password` | DELETE | `/mdm/commands/device/restrictions/password` | write |
| mdm | `mdm device rotate-filevault-key` | POST | `/mdm/commands/device/filevault/key/rotate` | write |
| mdm | `mdm device unlock-user` | POST | `/mdm/commands/device-user/unlock` | write |
| mdm | `mdm device remote-desktop-enable` | POST | `/mdm/commands/device/remote-desktop/enable` | write |
| mdm | `mdm device remote-desktop-disable` | POST | `/mdm/commands/device/remote-desktop/disable` | write |
| mdm | `mdm device airplay-start` | POST | `/mdm/commands/device/airplay/request` | write |
| mdm | `mdm device airplay-stop` | POST | `/mdm/commands/device/airplay/stop` | write |
| mdm | `mdm device refresh-users` | POST | `/mdm/commands/device/user/list` | write |
| mdm | `mdm settings app-analytics` | POST | `/mdm/settings/app_analytics` | write |
| mdm | `mdm settings bluetooth` | POST | `/mdm/settings/bluetooth` | write |
| mdm | `mdm settings data-roaming` | POST | `/mdm/settings/data_roaming` | write |
| mdm | `mdm settings diagnostic-submission` | POST | `/mdm/settings/diagnostic_submission` | write |
| mdm | `mdm settings personal-hotspot` | POST | `/mdm/settings/personal_hotspot` | write |
| mdm | `mdm settings voice-roaming` | POST | `/mdm/settings/voice_roaming` | write |
| mdm | `mdm settings device-name` | POST | `/mdm/settings/device/name` | write |
| mdm | `mdm settings wallpaper` | POST | `/mdm/settings/wallpaper` | write |
| mdm | `mdm profiles update-payloads` | PUT | `/mdm/configurations/profiles/payloads` | write |
| other | `configuration whoami` | GET | `/configuration/whoami` | read |
| other | `events query` | POST | `/events/query` | read |
| other | `managed-app-configurations assign` | PUT | `/managed-app-configurations/assign` | write |
| other | `managed-app-configurations search` | GET | `/managed-app-configurations/search` | read |
| other | `o files delete` | DELETE | `/o/{organization_id}/files/{file_id}` | write |
| other | `oa files get` | GET | `/oa/files/{file_id}` | read |
| other | `oa exports sources` | GET | `/oa/exports/sources` | read |
| other | `oa exports download` | GET | `/oa/exports/sources/{source_id}/download` | read |
| other | `oa installed-apps query` | POST | `/oa/installed-apps/agent/query` | read |
| other | `prebuilt-apps cves summary` | POST | `/prebuilt-apps/cves/dashboard-summary` | read |
| other | `prebuilt-apps cves table` | POST | `/prebuilt-apps/cves/table` | read |
| other | `prebuilt-apps cves devices` | POST | `/prebuilt-apps/cves/{cve_id}/devices` | read |
| other | `prebuilt-apps cves patch-report` | POST | `/prebuilt-apps/cves/{cve_id}/patch-report` | read |
| other | `prebuilt-apps cves exclude` | POST | `/prebuilt-apps/cves/exclusions` | write |
| other | `prebuilt-apps cves remove-exclusion` | DELETE | `/prebuilt-apps/cves/exclusions` | write |
| other | `self-service-configurations update` | PUT | `/self-service-configurations` | write |
| other | `o webhooks clear-schedule` | DELETE | `/o/{organization_id}/webhooks/schedule` | write |
| policies | `o policies rules` | GET | `/o/{organization_id}/policies/rules/` | read |
| policies | `o policies assign-os-user` | POST | `/o/{organization_id}/policies/{policy_id}/os-users/{asset_id}` | write |
| policies | `o policies unassign-os-user` | DELETE | `/o/{organization_id}/policies/{policy_id}/os-users/{asset_id}` | write |
| policies | `o policies assign-smart-software` | POST | `/o/{organization_id}/policies/{policy_id}/smart-software/{asset_id}` | write |
| policies | `o policies unassign-smart-software` | DELETE | `/o/{organization_id}/policies/{policy_id}/smart-software/{asset_id}` | write |
| policies | `o policies prebuilt-apps create` | POST | `/o/{organization_id}/policies/prebuilt-apps/configurations` | write |
| policies | `o policies prebuilt-apps get` | GET | `/o/{organization_id}/policies/prebuilt-apps/configurations/{id}` | read |
| policies | `o policies prebuilt-apps update` | PUT | `/o/{organization_id}/policies/prebuilt-apps/configurations/{id}` | write |
| policies | `o policies prebuilt-apps delete` | DELETE | `/o/{organization_id}/policies/prebuilt-apps/configurations/{id}` | write |
| policies | `oa policies prebuilt-apps-query` | POST | `/oa/policies/prebuilt-apps/configurations/query` | read |
| policies | `o os-users delete` | DELETE | `/o/{organization_id}/os-users/{asset_id}` | write |
| scripts | `o scripts create` | POST | `/o/{organization_id}/scripts` | write |
| scripts | `o scripts update` | PUT | `/o/{organization_id}/scripts` | write |
| scripts | `oa community scripts query` | POST | `/oa/community/scripts/query` | read |
| scripts | `oa community scripts featured` | GET | `/oa/community/scripts/featured` | read |
| scripts | `oa community scripts get` | GET | `/oa/community/scripts/{id}` | read |
| scripts | `oa community facts query` | POST | `/oa/community/facts/query` | read |
| scripts | `oa community facts featured` | GET | `/oa/community/facts/featured` | read |
| scripts | `oa community facts get` | GET | `/oa/community/facts/{id}` | read |
| smart-software | `o smart-software create` | POST | `/o/{organization_id}/smart-software` | write |
| smart-software | `o smart-software get` | GET | `/o/{organization_id}/smart-software/{id}` | read |
| smart-software | `o smart-software delete` | DELETE | `/o/{organization_id}/smart-software/{id}` | write |
| smart-software | `o smart-software new-version` | POST | `/o/{organization_id}/smart-software/{id}/new-version` | write |
| smart-software | `oa smart-software query` | POST | `/oa/smart-software/query` | read |
| system-updates | `system-updates installed-ddm` | GET | `/system-updates/installed/ddm` | read |
| system-updates | `system-updates device-updates` | GET | `/system-updates/updates` | read |
| system-updates | `system-updates catalog` | GET | `/system-updates/updates/available` | read |
| system-updates | `o ddm-updates effective-setting` | GET | `/o/{organization_id}/ddm-updates/devices/effective-setting` | read |
| system-updates | `o ddm-updates pending-updates` | POST | `/o/{organization_id}/ddm-updates/devices/status/pending-updates` | read |
| system-updates | `o ddm device-statuses` | POST | `/o/{organization_id}/ddm/devices/statuses` | read |

## Public operations not added

| Method | Path | Reason |
|---|---|---|
| POST | `/mdm/configurations/custom-profile` | multipart `.mobileconfig` upload; the client only sends JSON. Use the console. |
| POST | `/o/{organization_id}/end-users/devices/import` | multipart CSV upload; same reason. |
| POST | `/o/{organization_id}/monitoring/alerts/{action}` | covered by the separate alert-actions change. |
| POST | `/oa/monitoring/alerts/query` | same. |
| POST | `/o/{organization_id}/devices` | duplicate: `devices` (POST `/devices`) already searches devices, and sync uses it. |
| POST, PUT, DELETE | `/o/{organization_id}/facts/custom` | duplicate: `facts` commands cover `/facts/custom`. |
| POST, DELETE | `/o/{organization_id}/facts/custom/policy` | duplicate: `facts` commands cover `/facts/custom/policy`. |
| POST | `/oa/facts/custom/query` | duplicate: `facts` covers `/facts/custom/query`. |
| POST, DELETE | `/o/{organization_id}/device-script-assignments` | duplicate: `device-script-assignments create/delete`. |
| POST | `/oa/integrations/entra-ca/accounts/metadata/query` | overlap: `oa create-integrations` reads the same data at the older azure-ca path (which Addigy now marks private). |
| GET | `/oa/integrations/entra-ca/tenants/metadata` | overlap: `oa list-integrations`, same caveat. |

Kept despite partial overlap: `events query` (replaces the removed POST `/system-events/query`;
`system-events create-systemevents` is a different search endpoint) and `system-updates
device-updates` / `catalog` (different endpoints from `system-updates list` / `list-systemupdates`).

`x-private` operations (123) were not considered.

## Commands whose endpoint is no longer in Addigy's live spec

These commands still exist but call paths Addigy no longer documents. They may fail or have
moved; verify before relying on them. Not changed in this branch.

| Command source | Method and path | Likely replacement |
|---|---|---|
| `promoted_o.go` (bare `addigy-cli o`) | POST `/o/integrations/azure-ca/tenants/expand-request` | none; note that running `o` with no subcommand sends this POST |
| `system-events_create.go` | POST `/system-events/query` | `events query` (POST `/events/query`) |
| `o_prebuilt-apps_create.go` | POST `/o/{org}/prebuilt-apps/configurations` | `o policies prebuilt-apps create` |
| `o_prebuilt-apps_update.go` | PUT `/o/{org}/prebuilt-apps/configurations/{id}` | `o policies prebuilt-apps update` |
| `o_prebuilt-apps_delete.go` | DELETE `/o/{org}/prebuilt-apps/configurations/{id}` | `o policies prebuilt-apps delete` |
| `o_prebuilt-apps_update-o.go`, `o_prebuilt-apps_delete-o.go` | PUT/DELETE `.../configurations/{id}/assignment` | assignment is part of the policy configuration now |
| `oa_create-prebuiltapps.go` | POST `/oa/prebuilt-apps/configurations/query` | `oa policies prebuilt-apps-query` |
| `prebuilt-apps_create-prebuiltapps.go`, `prebuilt-apps_update.go`, `prebuilt-apps_delete.go` | POST/PUT/DELETE `/prebuilt-apps/apps[/{id}]` | none public (catalog administration) |
| `prebuilt-apps_create.go`, `prebuilt-apps_update-prebuiltapps.go`, `prebuilt-apps_delete-prebuiltapps.go` | POST/PUT/DELETE `/prebuilt-apps/versions[/{id}]` | none public |
| `maintenance_create-staged*.go`, `maintenance_update-staged.go`, `maintenance_delete-staged.go` | `/maintenance/staged[/confirm,/query]` | none; staged maintenance appears to be gone |
| `o_monitoring_create.go`, `o_monitoring_create-o.go`, `o_monitoring_update.go`, `o_monitoring_delete.go` | `/o/{org}/monitoring/stage[/confirm]` | none; staged monitoring appears to be gone |
| `mdm_create-configurations-3.go`, `mdm_update.go` | POST/PUT `/mdm/configurations/profiles/stage` | `mdm profiles update-payloads` for edits |
| `o_community_create.go` | POST `/o/{org}/community/report` | none |
| `o_devices_create.go` | POST `/o/{org}/devices/filters/prompt` | `devices` (POST `/devices`) |
