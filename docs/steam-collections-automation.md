# Automatic Steam collections

The optional macOS exporter mirrors Nexorious planning pools and independent game status groups into Steam collections. Pool filters classify new library games on the server as metadata becomes available. Enable a daily frequency for each connected storefront in its sync settings to import purchases without a manual request.

The exporter reads the existing nexctl configuration. It never copies credentials into its own settings, accepts untrusted redirects, infers completion from playtime or achievements, or stops or launches Steam. It mirrors explicit completion into the existing Completed collection, plus Playing and Active by default. Active includes both currently playing and active games. Status groups use the server’s current engagement and independent completion and mastery fields. Device and travel collections still depend on their curated inventory tags; a purchase does not establish installation or compatibility.

## Behaviour

Run the job once per minute. It refreshes its desired export at most every 15 minutes and waits while native Steam is running. When Steam is closed and has no unacknowledged cloud changes, it applies the managed collections. Steam provides no shared cache-writing lock, so a client launch between the final process check and the file replacement remains a timing race. The exporter checks immediately before replacements and retains recovery evidence on unexpected changes. Steam uploads them on its next normal launch; other clients receive them through Steam cloud. A continuously running client can retain an older copy until its next normal restart. Status groups refresh on the same schedule, including engagement aging without any new storefront sync.

Only IDs prefixed `uc-nexorious-` belong to this exporter. Favorites, Hidden, partner collections and personal collections are preserved. Removing a Nexorious pool deletes only its managed Steam counterpart. Other-store titles without exact Steam app IDs are omitted, rather than matched by title. Empty status groups are not created; a group already managed by the exporter is cleared if it becomes empty. Optional status groups that are no longer selected are left unchanged.

The three coordinated cloud cache files are backed up before changes. Writes are atomic per file, with transaction recovery and concurrency protection. Unchanged plans do not create new backups. A failed API refresh does not apply an older desired plan. Loss of private-network access delays the refresh until connectivity returns.

## Requirements and first run

Use Python 3.14 and the dependencies in `scripts/steam-collections-requirements.txt`. Sign in once using `nexctl account login` and an appropriate profile. Credentials remain in the existing nexctl configuration.

```sh
collection_app="$HOME/Library/Application Support/Nexorious/steam-collections"
python3 -m venv "$collection_app/venv"
"$collection_app/venv/bin/python" -m pip install -r scripts/steam-collections-requirements.txt
"$collection_app/venv/bin/python" scripts/steam_collections_sync.py --once --dry-run \
  --profile library-curator \
  --steam-userdata "$HOME/Library/Application Support/Steam/userdata/ACCOUNT_ID/config/cloudstorage" \
  --state-dir "$HOME/Library/Application Support/Nexorious/steam-collections/state"
```

Replace ACCOUNT_ID with the directory for the intended Steam account. The dry run validates current API data without editing Steam and previews how many app memberships would be added and removed in each changed collection. Repeat `--status-collection` to select additional or different groups; Completed always remains enabled. Choices are `playing`, `active`, `recently-played`, `parked`, `unplayed`, `open-ended`, `expert`, and `retired` (as well as `completed`). For example, `--status-collection active --status-collection expert` exports Completed, Active and Expert. Unknown or undated play history never qualifies for Unplayed. Remove `--dry-run` to perform a guarded run. Keep the executable and its virtual environment on the internal disk so the job can run when an external games drive is disconnected.

An optional `--supplement` JSON file supplies exact app-ID mappings for additional exact Steam app IDs on catalogue games, and collection membership for demos or playtests not yet represented by the catalogue:

```json
{
  "user_games": {"user-game-uuid": [123456]},
  "collections": {"Mac — installed": [234567]}
}
```

These are explicit inventory records, not discovery rules. Review them after changing installed games. No API key belongs in this file.

## macOS background job

Install the script, requirements and a dedicated virtual environment in `~/Library/Application Support/Nexorious/steam-collections`. Create `~/Library/LaunchAgents/dev.nexorious.steam-collections.plist` with these properties:

- `Label`: `dev.nexorious.steam-collections`
- `ProgramArguments`: absolute paths to the virtual-environment Python and script, followed by the same `--once`, profile, account, state and optional supplement arguments used above.
- `RunAtLoad`: true
- `StartInterval`: 60
- `ProcessType`: Background

Use private permissions for the settings, state and backup directories. Load it with `launchctl bootstrap gui/$(id -u) <absolute-plist-path>`. The job runs while this macOS user is logged in and the computer is awake; it resumes on subsequent wake/login opportunities. It runs independently of the editor.

Check its live state using `launchctl print gui/$(id -u)/dev.nexorious.steam-collections` and the status file in the configured state directory. Waiting for Steam to close is a normal state. Pending Steam uploads must first be acknowledged by Steam; the exporter never clears them itself. A `recovery_conflict` status requires inspection of the retained journal and backup before retrying: the exporter will not guess whether Steam has already acknowledged a partially completed transaction.

To pause the exporter, use `launchctl bootout gui/$(id -u)/dev.nexorious.steam-collections`. Keep backups until any desired recovery is complete. Restoring an old cloud cache after a successful upload is not a cloud rollback: old collections must be reapplied as new versioned changes.

## Validation

```sh
python3 -m py_compile scripts/steam_collections_sync.py
python3 -m unittest discover -s scripts -p 'test_steam_collections_sync.py' -v
```

The standalone workflow runs these checks on changes to the exporter. Storage handling follows the [SteamLibraryOrganizer implementation](https://github.com/okabeeer/SteamLibraryOrganizer/blob/main/steam_organizer/steam/collections.py). This format is maintained by third parties and may change with Steam client updates.
