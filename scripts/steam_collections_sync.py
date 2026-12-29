"""Refresh Nexorious pools and status collections in a closed native Steam client."""

import argparse
import copy
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
import tempfile
import time
import urllib.parse
import urllib.request
import uuid

import yaml


_FILES = (
    "cloud-storage-namespace-1.json",
    "cloud-storage-namespaces.json",
    "cloud-storage-namespace-1.modified.json",
)
_PREFIX = "uc-nexorious-"
_COLLECTION_KEY = "user-collections." + _PREFIX
_REFRESH_SECONDS = 15 * 60
_BACKUP_LIMIT = 10
_PAGE_SIZE = 500
_STATUS_NAMES = {
    "completed": "Completed",
    "playing": "Playing",
    "active": "Active",
    "recently-played": "Recently Played",
    "parked": "Parked",
    "unplayed": "Unplayed",
    "open-ended": "Open-ended",
    "expert": "Expert",
    "retired": "Retired",
}
_DEFAULT_STATUS_COLLECTIONS = ("completed", "playing", "active")
_ENGAGEMENTS = {"playing", "active", "recently_played", "parked", "played_previously", "unplayed", "unknown", "retired"}


class _SyncError(Exception):
    def __init__(self, code):
        super().__init__(code)
        self.code = code


def _require(condition, code):
    if not condition:
        raise _SyncError(code)


def _json_bytes(value):
    return json.dumps(value, separators=(",", ":"), ensure_ascii=True).encode("utf-8")


def _digest(data):
    return hashlib.sha256(data).hexdigest()


def _is_uuid(value):
    try:
        return isinstance(value, str) and str(uuid.UUID(value)) == value
    except ValueError:
        return False


def _app_ids(values, code):
    _require(isinstance(values, list), code)
    _require(all(type(value) is int and 0 < value < 2**32 for value in values), code)
    return set(values)


def _external_app_id(value):
    _require(isinstance(value, str) and re.fullmatch(r"[0-9]{1,10}", value), "api_response")
    appid = int(value)
    _require(0 < appid < 2**32, "api_response")
    return appid


class _NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise _SyncError("api_request")


class _Api:
    def __init__(self, url, key):
        _require(isinstance(url, str), "config")
        parsed = urllib.parse.urlsplit(url)
        loopback = parsed.hostname in {"localhost", "127.0.0.1", "::1"}
        _require(
            (parsed.scheme == "https" or (parsed.scheme == "http" and loopback))
            and parsed.hostname
            and parsed.username is None
            and parsed.password is None
            and not parsed.query
            and not parsed.fragment,
            "config",
        )
        _require(isinstance(key, str) and key and "\r" not in key and "\n" not in key, "config")
        self.url = url.rstrip("/")
        self.key = key
        self.opener = urllib.request.build_opener(_NoRedirect())

    def get(self, path, **query):
        if query:
            path += "?" + urllib.parse.urlencode(query)
        request = urllib.request.Request(
            self.url + path, headers={"Authorization": "Bearer " + self.key}
        )
        try:
            with self.opener.open(request, timeout=45) as response:
                return json.load(response)
        except (OSError, ValueError, _SyncError):
            raise _SyncError("api_request") from None


def _profile(path, name):
    try:
        profile = yaml.safe_load(path.read_text())["profiles"][name]
        return _Api(profile["url"], profile["key"])
    except (OSError, ValueError, TypeError, KeyError, yaml.YAMLError):
        raise _SyncError("config") from None


def _supplement(path):
    if path is None:
        return {}, {}
    try:
        data = json.loads(path.read_bytes())
        _require(isinstance(data, dict) and data.keys() <= {"user_games", "collections"}, "supplement")
        games, collections = data.get("user_games", {}), data.get("collections", {})
        _require(isinstance(games, dict) and isinstance(collections, dict), "supplement")
        _require(all(_is_uuid(gid) for gid in games), "supplement")
        _require(all(isinstance(name, str) and name.strip() and name != "Completed" for name in collections), "supplement")
        return (
            {gid: _app_ids(ids, "supplement") for gid, ids in games.items()},
            {name: _app_ids(ids, "supplement") for name, ids in collections.items()},
        )
    except (OSError, ValueError):
        raise _SyncError("supplement") from None


def _object(value, code):
    _require(isinstance(value, dict), code)
    return value


def _array(value, code):
    _require(isinstance(value, list), code)
    return value


def _game_ids(games, mapped, links, owned_steam=False):
    ids = set()
    for game in _array(games, "api_response"):
        game = _object(game, "api_response")
        gid = game.get("id")
        _require(_is_uuid(gid), "api_response")
        _require(gid not in ids, "api_response")
        steam_owned = False
        for platform in _array(game.get("platforms"), "api_response"):
            platform = _object(platform, "api_response")
            if platform.get("storefront") != "steam":
                continue
            available, external_id = platform.get("is_available"), platform.get("external_game_id")
            _require(type(available) is bool and "external_game_id" in platform
                     and (external_id is None or _is_uuid(external_id)), "api_response")
            steam_ids = mapped.get(gid, set())
            if available and external_id is not None:
                _require(external_id in links and links[external_id] in steam_ids, "steam_mapping_incomplete")
            if platform.get("ownership_status") == "owned":
                steam_owned = True
                if available or external_id is None:
                    _require(bool(steam_ids), "steam_mapping_incomplete")
        if owned_steam:
            _require(steam_owned, "api_response")
        ids.add(gid)
    return ids


def _listed_games(api, mapped, links, visit=None, **filters):
    found = set()
    page, expected_total = 1, None
    while True:
        response = _object(api.get("/api/user-games", per_page=_PAGE_SIZE, page=page, **filters), "api_response")
        total, pages = response.get("total"), response.get("pages")
        _require(type(total) is int and total >= 0, "api_response")
        _require(
            type(pages) is int and pages == max(1, (total + _PAGE_SIZE - 1) // _PAGE_SIZE)
            and type(response.get("page")) is int and response["page"] == page
            and type(response.get("per_page")) is int and response["per_page"] == _PAGE_SIZE
            and (expected_total is None or total == expected_total),
            "api_response",
        )
        expected_total = total
        ids = _game_ids(
            response.get("user_games"), mapped, links,
            owned_steam=filters.get("storefront") == "steam",
        )
        _require(not found.intersection(ids) and len(ids) == min(_PAGE_SIZE, max(0, total - (page - 1) * _PAGE_SIZE)), "api_response")
        found.update(ids)
        if visit is not None:
            for game in response["user_games"]:
                visit(game)
        if page == pages:
            return found
        page += 1


def _mapped_games(api, fallback):
    mapped, links = {}, {}
    for row in _array(api.get("/api/sync/steam/external-games"), "api_response"):
        row = _object(row, "api_response")
        _require(row.get("storefront") == "steam" and "user_game_id" in row, "api_response")
        gid = row["user_game_id"]
        representative = _external_app_id(row.get("external_id"))
        _require(type(row.get("is_available")) is bool, "api_response")
        ids, editions = set(), set()
        for edition in _array(row.get("editions"), "api_response"):
            edition = _object(edition, "api_response")
            appid, eid = _external_app_id(edition.get("external_id")), edition.get("id")
            availability = edition.get("is_available")
            _require(type(availability) is bool and _is_uuid(eid) and appid not in editions, "api_response")
            editions.add(appid)
            if availability:
                ids.add(appid)
                _require(eid not in links, "api_response")
                links[eid] = appid
        _require(representative in editions and row["is_available"] == bool(ids), "api_response")
        if gid is not None:
            _require(_is_uuid(gid), "api_response")
            mapped.setdefault(gid, set()).update(ids)
    for gid, ids in fallback.items():
        mapped.setdefault(gid, set()).update(ids)
    return mapped, links


def _sync_status(api):
    status = _object(api.get("/api/sync/steam/status"), "api_response")
    _require(status.get("storefront") == "steam" and type(status.get("is_syncing")) is bool
             and "last_synced_at" in status
             and (status["last_synced_at"] is None or isinstance(status["last_synced_at"], str)),
             "api_response")
    _require(not status["is_syncing"], "waiting_for_storefront_sync")
    return status["last_synced_at"]


def _status_memberships(game):
    engagement, completed = game.get("engagement"), game.get("completion_status")
    completion_type, mastery = game.get("completion_type"), game.get("mastery")
    retired, wishlisted = game.get("retired"), game.get("is_wishlisted")
    _require(
        isinstance(engagement, str) and engagement in _ENGAGEMENTS
        and completed in ("unknown", "incomplete", "completed")
        and completion_type in ("unclassified", "completable", "open_ended")
        and "mastery" in game and mastery in (None, "unfamiliar", "familiar", "proficient", "expert")
        and type(retired) is bool and retired == (engagement == "retired")
        and type(wishlisted) is bool,
        "status_response",
    )
    if wishlisted:
        return set()
    memberships = set()
    if completed == "completed":
        memberships.add("completed")
    if completion_type == "open_ended":
        memberships.add("open-ended")
    if mastery == "expert":
        memberships.add("expert")
    if engagement in {"playing", "active"}:
        memberships.add("active")
    if engagement in {"playing", "parked", "unplayed", "retired"}:
        memberships.add(engagement)
    if engagement == "recently_played":
        memberships.add("recently-played")
    return memberships


def _fetch_plan(api, fallback, extras, status_collections=_DEFAULT_STATUS_COLLECTIONS):
    last_synced = _sync_status(api)
    mapped, links = _mapped_games(api, fallback)
    _listed_games(api, mapped, links, storefront="steam", ownership_status="owned")
    collections, seen = [], set()

    def collection(cid, name, games, extra_ids):
        ids = set(extra_ids)
        for gid in games:
            ids.update(mapped.get(gid, ()))
        collections.append({"id": _PREFIX + cid, "name": name, "added": sorted(ids), "removed": []})

    for pool in _array(api.get("/api/pools"), "api_response"):
        pool = _object(pool, "api_response")
        pid, name, dynamic = pool.get("id"), pool.get("name"), pool.get("has_filter")
        _require(_is_uuid(pid) and pid not in seen and isinstance(name, str) and name.strip()
                 and type(dynamic) is bool, "api_response")
        seen.add(pid)
        detail = _object(api.get("/api/pools/" + pid), "api_response")
        _require(detail.get("id") == pid and detail.get("name") == name and detail.get("has_filter") is dynamic, "api_response")
        games = _game_ids(detail.get("queue"), mapped, links) | _game_ids(detail.get("candidates"), mapped, links)
        if dynamic:
            games.update(_listed_games(api, mapped, links, pool=pid))
        collection(pid, name, games, extras.get(name, ()))
    groups = {cid: set() for cid in status_collections}

    def classify(game):
        for cid in _status_memberships(game).intersection(groups):
            groups[cid].add(game["id"])

    _listed_games(api, mapped, links, visit=classify)
    for cid, games in groups.items():
        collection(cid, _STATUS_NAMES[cid], games, ())
    _require(_sync_status(api) == last_synced, "waiting_for_storefront_sync")
    return collections


def _validate_plan(plan):
    desired = {}
    for collection in _array(plan, "plan"):
        collection = _object(collection, "plan")
        cid, name = collection.get("id"), collection.get("name")
        _require(
            isinstance(cid, str) and cid.startswith(_PREFIX) and cid not in desired
            and (cid[len(_PREFIX):] in _STATUS_NAMES or _is_uuid(cid[len(_PREFIX):]))
            and isinstance(name, str) and name.strip()
            and collection.get("removed") == [],
            "plan",
        )
        _require(name == _STATUS_NAMES.get(cid[len(_PREFIX):], name), "plan")
        ids = _app_ids(collection.get("added"), "plan")
        desired[cid] = {"id": cid, "name": name, "added": sorted(ids), "removed": []}
    _require(_PREFIX + "completed" in desired, "plan")
    return desired


def _version(value):
    _require(isinstance(value, str) and re.fullmatch(r"[0-9]{1,20}", value), "steam_cache")
    return int(value)


def _transform(rows, namespaces, pending, plan, timestamp):
    desired = _validate_plan(plan)
    rows, namespaces = copy.deepcopy(rows), copy.deepcopy(namespaces)
    _require(isinstance(pending, list) and all(isinstance(key, str) for key in pending), "steam_cache")
    _require(not pending, "waiting_for_pending_uploads")
    _require(isinstance(rows, list) and isinstance(namespaces, list), "steam_cache")
    version, keys, namespace_ids = 0, set(), set()
    for row in rows:
        _require(isinstance(row, list) and len(row) == 2, "steam_cache")
        key, record = row
        _require(isinstance(key, str) and key not in keys and isinstance(record, dict)
                 and record.get("key") == key, "steam_cache")
        keys.add(key)
        version = max(version, _version(record.get("version")))
    for row in namespaces:
        _require(isinstance(row, list) and len(row) == 2, "steam_cache")
        ns, ns_version = row
        _require(type(ns) is int and ns not in namespace_ids, "steam_cache")
        namespace_ids.add(ns)
        if ns == 1:
            version = max(version, _version(ns_version))
    _require(1 in namespace_ids, "steam_cache")

    changed = []

    def entry(key, value=None):
        nonlocal version
        version += 1
        record = {"key": key, "timestamp": timestamp, "version": str(version)}
        if value is None:
            record["is_deleted"] = True
        else:
            record.update(value=_json_bytes(value).decode("utf-8"),
                          conflictResolutionMethod="custom", strMethodId="union-collections")
        changed.append(key)
        return [key, record]

    for index, (key, record) in enumerate(rows):
        if not key.startswith(_COLLECTION_KEY):
            continue
        _require(type(record.get("is_deleted", False)) is bool, "steam_cache")
        cid = key[len("user-collections."):]
        if cid in desired:
            value = desired.pop(cid)
            if record.get("is_deleted"):
                if cid[len(_PREFIX):] not in _STATUS_NAMES or value["added"]:
                    rows[index] = entry(key, value)
                continue
            existing = _object(json.loads(record["value"]), "steam_cache")
            existing["added"] = sorted(_app_ids(existing.get("added"), "steam_cache"))
            if existing != value:
                rows[index] = entry(key, value)
        elif not record.get("is_deleted") and cid[len(_PREFIX):] not in _STATUS_NAMES:
            rows[index] = entry(key)
    for cid, value in desired.items():
        if cid[len(_PREFIX):] not in _STATUS_NAMES or value["added"]:
            rows.append(entry("user-collections." + cid, value))
    if changed:
        for row in namespaces:
            if row[0] == 1:
                row[1] = str(version)
    return rows, namespaces, changed


def _private_directory(path):
    path.mkdir(mode=0o700, parents=True, exist_ok=True)
    info = path.lstat()
    _require(stat.S_ISDIR(info.st_mode) and info.st_uid == os.getuid()
             and info.st_mode & 0o077 == 0, "state_permissions")


def _sync_directory(path):
    fd = os.open(path, os.O_RDONLY | os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def _atomic_write(path, data, mode=0o600, before_replace=None):
    fd, temporary = tempfile.mkstemp(prefix=".steam-collections-", dir=path.parent)
    try:
        with os.fdopen(fd, "wb") as stream:
            os.fchmod(stream.fileno(), mode)
            stream.write(data)
            stream.flush()
            os.fsync(stream.fileno())
        if before_replace is not None:
            before_replace()
        os.replace(temporary, path)
        _sync_directory(path.parent)
    finally:
        Path(temporary).unlink(missing_ok=True)


def _read_private_bytes(path):
    info = path.lstat()
    _require(stat.S_ISREG(info.st_mode) and info.st_uid == os.getuid()
             and info.st_mode & 0o077 == 0, "state_permissions")
    return path.read_bytes()


def _read_private(path):
    try:
        data = json.loads(_read_private_bytes(path))
        _require(data is not None, "state_invalid")
        return data
    except FileNotFoundError:
        return None


def _steam_running():
    try:
        processes = subprocess.check_output(["ps", "-axo", "comm="], text=True, stderr=subprocess.DEVNULL)
    except (OSError, subprocess.SubprocessError):
        raise _SyncError("steam_process_check") from None
    return any(Path(process.strip()).name in {"steam_osx", "nativeSteam"} for process in processes.splitlines())


def _ensure_closed():
    _require(not _steam_running(), "waiting_for_steam_close")


def _snapshot(directory):
    _ensure_closed()
    data, modes = {}, {}
    for name in _FILES:
        path = directory / name
        info = path.lstat()
        _require(stat.S_ISREG(info.st_mode), "steam_cache")
        data[name] = path.read_bytes()
        modes[name] = stat.S_IMODE(info.st_mode)
    return data, modes


def _assert_snapshot(directory, original, modes):
    _require(_snapshot(directory) == (original, modes), "steam_cache_changed")
    _ensure_closed()


def _remove_journal(state):
    (state / "journal.json").unlink()
    _sync_directory(state)


def _recover(directory, state, immediate=False):
    journal = _read_private(state / "journal.json")
    if journal is None:
        return
    journal = _object(journal, "recovery_conflict")
    backup, modes = journal.get("backup"), journal.get("modes")
    originals, updated = journal.get("originals"), journal.get("updated")
    _require(journal.get("target") == _digest(os.fsencode(directory))
             and isinstance(backup, str) and re.fullmatch(r"backup-[0-9]+", backup)
             and isinstance(modes, dict) and modes.keys() == set(_FILES)
             and isinstance(updated, dict) and updated.keys() == set(_FILES)
             and isinstance(originals, dict) and originals.keys() == set(_FILES),
             "recovery_conflict")
    backup_dir = state / backup
    _require(backup_dir.is_dir(), "recovery_conflict")
    _private_directory(backup_dir)
    original = {name: _read_private_bytes(backup_dir / name) for name in _FILES}
    _require(all(_digest(original[name]) == originals[name] for name in _FILES), "recovery_conflict")
    current, current_modes = _snapshot(directory)
    _require(current_modes == modes and all(current[name] == original[name]
             or _digest(current[name]) == updated[name] for name in _FILES), "recovery_conflict")
    if not journal.get("rollback") and all(_digest(current[name]) == updated[name] for name in _FILES):
        _remove_journal(state)
        return
    if not immediate:
        # Steam may already have uploaded the transaction and cleared the pending keys.
        ambiguous = (all(_digest(current[name]) == updated[name] for name in _FILES[:-1])
                     and current[_FILES[-1]] == original[_FILES[-1]])
        _require(not ambiguous, "recovery_conflict")
    for name in _FILES:
        if current[name] != original[name]:
            _assert_snapshot(directory, current, modes)
            _atomic_write(directory / name, original[name], modes[name],
                          before_replace=lambda: _assert_snapshot(directory, current, modes))
            current[name] = original[name]
    _remove_journal(state)


def _prune_backups(state):
    backups = sorted(
        (path for path in state.iterdir() if re.fullmatch(r"backup-[0-9]+", path.name)
         and path.is_dir() and not path.is_symlink()),
        key=lambda path: int(path.name.split("-")[1]),
        reverse=True,
    )
    for backup in backups[_BACKUP_LIMIT:]:
        if {path.name for path in backup.iterdir()} == set(_FILES):
            shutil.rmtree(backup)


def _membership_deltas(before, after, changed):
    old_records, new_records = dict(before), dict(after)

    def members(record):
        if record is None or record.get("is_deleted"):
            return None, set()
        value = _object(json.loads(record["value"]), "steam_cache")
        return value["name"], _app_ids(value.get("added"), "steam_cache")

    deltas = []
    for key in changed:
        old_name, old_ids = members(old_records.get(key))
        new_name, new_ids = members(new_records.get(key))
        deltas.append({
            "collection": new_name or old_name,
            "added": len(new_ids - old_ids),
            "removed": len(old_ids - new_ids),
        })
    return deltas


def _apply(directory, state, plan, dry_run=False, preview=None):
    if _steam_running():
        return "waiting_for_steam_close", 0
    if dry_run:
        _require(not (state / "journal.json").exists(), "recovery_pending")
    else:
        _recover(directory, state)
    original, modes = _snapshot(directory)
    rows, namespaces, pending = (json.loads(original[name]) for name in _FILES)
    result = _transform(rows, namespaces, pending, plan, int(time.time()))
    changed = len(result[2])
    if not changed:
        return "unchanged", 0
    if dry_run:
        if preview is not None:
            preview.extend(_membership_deltas(rows, result[0], result[2]))
        return "would_apply", changed
    updated = {name: _json_bytes(value) for name, value in zip(_FILES, result, strict=True)}
    _assert_snapshot(directory, original, modes)
    backup = state / ("backup-" + str(time.time_ns()))
    backup.mkdir(mode=0o700)
    for name, data in original.items():
        _atomic_write(backup / name, data)
    _sync_directory(state)
    journal = {
        "target": _digest(os.fsencode(directory)), "backup": backup.name,
        "modes": modes, "updated": {name: _digest(data) for name, data in updated.items()},
        "originals": {name: _digest(data) for name, data in original.items()},
    }
    _atomic_write(state / "journal.json", _json_bytes(journal))
    current = original.copy()
    write_started = False
    try:
        for name, data in updated.items():
            _assert_snapshot(directory, current, modes)
            write_started = True
            _atomic_write(directory / name, data, modes[name],
                          before_replace=lambda: _assert_snapshot(directory, current, modes))
            current[name] = data
    except BaseException:
        if write_started:
            journal["rollback"] = True
            _atomic_write(state / "journal.json", _json_bytes(journal))
            _recover(directory, state, immediate=True)
        else:
            _remove_journal(state)
            shutil.rmtree(backup)
            _sync_directory(state)
        raise
    _remove_journal(state)
    _prune_backups(state)
    return "applied", changed


def _plan(api, state, identity, fallback, extras, dry_run, status_collections=_DEFAULT_STATUS_COLLECTIONS):
    if dry_run:
        return _fetch_plan(api, fallback, extras, status_collections)
    plan_path, attempt_path = state / "plan.json", state / "refresh.json"
    now = int(time.time())
    cached = _read_private(plan_path)
    if isinstance(cached, dict) and cached.get("identity") == identity:
        fetched_at = cached.get("fetched_at")
        if type(fetched_at) is int and 0 <= now - fetched_at < _REFRESH_SECONDS:
            return list(_validate_plan(cached.get("collections")).values())
    attempt = _read_private(attempt_path)
    if isinstance(attempt, dict) and attempt.get("identity") == identity:
        attempted_at = attempt.get("attempted_at")
        if type(attempted_at) is int and 0 <= now - attempted_at < _REFRESH_SECONDS:
            raise _SyncError("waiting_for_storefront_sync" if attempt.get("error") == "waiting_for_storefront_sync"
                             else "refresh_pending")
    attempt = {"identity": identity, "attempted_at": now}
    _atomic_write(attempt_path, _json_bytes(attempt))
    try:
        plan = _fetch_plan(api, fallback, extras, status_collections)
    except _SyncError as error:
        attempt["error"] = error.code
        _atomic_write(attempt_path, _json_bytes(attempt))
        raise
    _atomic_write(plan_path, _json_bytes({"identity": identity, "fetched_at": int(time.time()), "collections": plan}))
    return plan


def _run(args, state, directory):
    if not args.dry_run and not _steam_running():
        try:
            _recover(directory, state)
        except _SyncError as error:
            if error.code != "waiting_for_steam_close":
                raise
    api = _profile(args.config, args.profile)
    fallback, extras = _supplement(args.supplement)
    status_collections = tuple(dict.fromkeys(("completed", *args.status_collection))) if args.status_collection else _DEFAULT_STATUS_COLLECTIONS
    identity = _digest(_json_bytes([
        str(directory), api.url, api.key,
        {gid: sorted(fallback[gid]) for gid in sorted(fallback)},
        {name: sorted(extras[name]) for name in sorted(extras)},
        status_collections,
    ]))
    try:
        plan = _plan(api, state, identity, fallback, extras, args.dry_run, status_collections)
    except _SyncError as error:
        if error.code == "waiting_for_storefront_sync":
            return {"status": error.code}
        raise
    preview = []
    try:
        status, changed = _apply(directory, state, plan, args.dry_run, preview)
    except _SyncError as error:
        if error.code not in {"waiting_for_steam_close", "waiting_for_pending_uploads"}:
            raise
        status, changed = error.code, 0
    return {
        "status": status,
        "collections": len(plan),
        "steam_apps": len({appid for collection in plan for appid in collection["added"]}),
        "app_memberships": sum(len(collection["added"]) for collection in plan),
        "changed": changed,
        **({"membership_deltas": preview} if args.dry_run else {}),
    }


def _status(result, state, dry_run, failed=False):
    result = {"timestamp": int(time.time()), **result}
    if not dry_run:
        _atomic_write(state / "status.json", _json_bytes(result))
    print(json.dumps(result), file=sys.stderr if failed else sys.stdout)


class _Arguments(argparse.ArgumentParser):
    def error(self, message):
        self.exit(2, "steam collections sync: invalid arguments\n")


def main() -> int:
    """Run one sync attempt. An operational error returns a nonzero status."""
    parser = _Arguments(description=__doc__)
    parser.add_argument("--once", required=True, action="store_true")
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--steam-userdata", required=True, type=Path)
    parser.add_argument("--config", type=Path, default=Path.home() / ".config/nexorious/config.yaml")
    parser.add_argument("--profile", default="library-curator")
    parser.add_argument("--supplement", type=Path)
    parser.add_argument("--status-collection", choices=_STATUS_NAMES, action="append")
    parser.add_argument("--state-dir", type=Path)
    args = parser.parse_args()
    os.umask(0o077)
    try:
        directory = args.steam_userdata.resolve()
        state = args.state_dir or Path.home() / ".local/state/nexorious/steam-collections" / _digest(os.fsencode(directory))
        _require(directory.name == "cloudstorage" and directory.is_dir(), "steam_cache")
        _require(state.resolve() != directory and directory not in state.resolve().parents, "state_directory")
        if args.dry_run:
            _status(_run(args, state, directory), state, True)
            return 0
        _private_directory(state)
        fd = os.open(state / "sync.lock", os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
        with os.fdopen(fd, "r+") as lock:
            info = os.fstat(lock.fileno())
            _require(stat.S_ISREG(info.st_mode) and info.st_uid == os.getuid()
                     and info.st_mode & 0o077 == 0, "state_permissions")
            try:
                fcntl.flock(lock.fileno(), fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError:
                _status({"status": "busy"}, state, True)
                return 0
            try:
                _status(_run(args, state, directory), state, False)
            except Exception as error:
                _status({"status": "error", "error": error.code if isinstance(error, _SyncError) else "operation_failed"},
                        state, False, failed=True)
                return 1
        return 0
    except Exception as error:
        print(json.dumps({"status": "error", "error": error.code if isinstance(error, _SyncError) else "operation_failed"}),
              file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
