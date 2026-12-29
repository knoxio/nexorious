"""Exercise the Steam collection export, cache transaction, and refresh schedule."""

from contextlib import redirect_stderr, redirect_stdout
import fcntl
import io
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
import urllib.request
import uuid

import steam_collections_sync as sync


_POOL = str(uuid.UUID(int=1))
_OTHER_POOL = str(uuid.UUID(int=2))
_GAME_A = str(uuid.UUID(int=3))
_GAME_B = str(uuid.UUID(int=4))
_GAME_C = str(uuid.UUID(int=5))
_GAME_D = str(uuid.UUID(int=6))
_NON_STEAM = str(uuid.UUID(int=7))
_ROOT = Path(__file__).resolve().parent.parent


def setUpModule():
    """Create the ignored test-fixture directory in a fresh checkout."""
    (_ROOT / "tmp").mkdir(mode=0o700, exist_ok=True)


def _collection(pid, name, ids):
    return {"id": sync._PREFIX + pid, "name": name, "added": ids, "removed": []}


def _row(cid, name, version, ids):
    key = "user-collections." + cid
    return [key, {
        "key": key, "version": str(version), "timestamp": 100,
        "value": json.dumps({"id": cid, "name": name, "added": ids, "removed": []}),
        "conflictResolutionMethod": "custom", "strMethodId": "union-collections",
    }]


def _api_game(gid, status="not_started", engagement="unknown", completion="unknown", completion_type="unclassified", mastery=None, retired=False, wishlisted=False):
    return {"id": gid, "play_status": status, "hours_played": 100,
            "achievement_progress": {"percent": 100}, "platforms": [],
            "engagement": engagement, "completion_status": completion, "completion_type": completion_type,
            "mastery": mastery, "retired": retired, "is_wishlisted": wishlisted}


def _page(games, page=1, total=None):
    total = len(games) if total is None else total
    return {"user_games": games, "page": page, "per_page": 500,
            "pages": max(1, (total + 499) // 500), "total": total}


def _edition(appid, available=True):
    return {"external_id": str(appid), "id": str(uuid.UUID(int=10000 + int(appid))), "is_available": available}


def _external(gid, appid, *editions):
    return {"storefront": "steam", "user_game_id": gid, "external_id": str(appid),
            "is_available": True, "editions": [_edition(app) for app in (appid, *editions)]}


def _steam_game(gid, appid, available=True, linked=True):
    return {**_api_game(gid), "platforms": [{
        "storefront": "steam", "ownership_status": "owned", "is_available": available,
        "external_game_id": _edition(appid)["id"] if linked else None,
    }]}


class _ApiFixture:
    def __init__(self, responses):
        self.responses = responses
        self.calls = []

    def get(self, path, **query):
        self.calls.append((path, query))
        response = self.responses[(path, tuple(sorted(query.items())))]
        if isinstance(response, BaseException):
            raise response
        return response


def _responses():
    suggestions = [_api_game(_GAME_C)] + [
        _api_game(str(uuid.UUID(int=1000 + i))) for i in range(499)
    ]
    pool = {"id": _POOL, "name": "Dynamic pool", "has_filter": True}
    manual = {"id": _OTHER_POOL, "name": "Manual pool", "has_filter": False}
    query = lambda **kwargs: tuple(sorted(kwargs.items()))
    return {
        ("/api/sync/steam/status", ()): {"storefront": "steam", "is_syncing": False, "last_synced_at": None},
        ("/api/user-games", query(page=1, per_page=500, storefront="steam", ownership_status="owned")): _page(
            [_steam_game(_GAME_A, 11), _steam_game(_GAME_B, 22)]
        ),
        ("/api/sync/steam/external-games", ()): [
            _external(_GAME_A, 11, 12), _external(_GAME_B, 22),
            _external(_GAME_C, 33), _external(_GAME_D, 44), _external(None, 77),
        ],
        ("/api/pools", ()): [pool, manual],
        ("/api/pools/" + _POOL, ()): {
            **pool, "queue": [_api_game(_GAME_A)],
            "candidates": [_api_game(_GAME_B), _api_game(_NON_STEAM)],
        },
        ("/api/pools/" + _OTHER_POOL, ()): {
            **manual, "queue": [], "candidates": [_api_game(_GAME_D)],
        },
        ("/api/user-games", query(page=1, per_page=500, pool=_POOL)): _page(suggestions, total=501),
        ("/api/user-games", query(page=2, per_page=500, pool=_POOL)): _page([_api_game(_GAME_D)], 2, 501),
        ("/api/user-games", query(page=1, per_page=500)): _page([
            _api_game(_GAME_A, "completed", engagement="playing", completion="completed"),
            _api_game(_GAME_B, "in_progress", engagement="active", completion="incomplete", mastery="expert"),
            _api_game(_GAME_C, "in_progress", engagement="parked", completion_type="open_ended"),
            _api_game(_GAME_D, "not_started", engagement="unknown"),
            _api_game(_NON_STEAM, "completed", completion="completed"),
        ]),
    }


class ApiTests(unittest.TestCase):
    def test_union_of_dynamic_suggestions_queue_candidates_and_editions(self):
        api = _ApiFixture(_responses())
        plan = sync._fetch_plan(api, {_GAME_D: {45}}, {"Dynamic pool": {99}})
        self.assertEqual(plan, [
            _collection(_POOL, "Dynamic pool", [11, 12, 22, 33, 44, 45, 99]),
            _collection(_OTHER_POOL, "Manual pool", [44, 45]),
            _collection("completed", "Completed", [11, 12]),
            _collection("playing", "Playing", [11, 12]),
            _collection("active", "Active", [11, 12, 22]),
        ])
        self.assertIn(("/api/user-games", {"per_page": 500, "page": 2, "pool": _POOL}), api.calls)
        self.assertIn(("/api/user-games", {"per_page": 500, "page": 1}), api.calls)
        self.assertFalse(any(query.get("pool") == _OTHER_POOL for _, query in api.calls))

    def test_status_groups_are_independent_and_only_use_explicit_completion(self):
        api = _ApiFixture(_responses())
        plan = sync._fetch_plan(api, {}, {}, status_collections=tuple(sync._STATUS_NAMES))
        groups = {collection["name"]: collection["added"] for collection in plan}
        self.assertEqual(groups["Completed"], [11, 12])
        self.assertEqual(groups["Expert"], [22])
        self.assertEqual(groups["Open-ended"], [33])
        self.assertEqual(groups["Parked"], [33])
        self.assertEqual(groups["Unplayed"], [])
        self.assertEqual(groups["Playing"], [11, 12])
        self.assertEqual(groups["Active"], [11, 12, 22])

    def test_status_response_missing_or_invalid_fields_fails_closed(self):
        key = ("/api/user-games", (("page", 1), ("per_page", 500)))
        for invalid in (
            {"id": _GAME_B, "play_status": "completed", "platforms": []},
            {**_api_game(_GAME_B), "engagement": "unknown", "retired": True},
            {**_api_game(_GAME_B), "completion_status": "maybe"},
        ):
            with self.subTest(invalid=invalid):
                responses = _responses()
                responses[key] = _page([invalid])
                with self.assertRaisesRegex(sync._SyncError, "status_response"):
                    sync._fetch_plan(_ApiFixture(responses), {}, {})

    def test_status_groups_refresh_with_server_aging_and_no_new_sync(self):
        responses = _responses()
        key = ("/api/user-games", (("page", 1), ("per_page", 500)))
        initial = sync._fetch_plan(_ApiFixture(responses), {}, {})
        self.assertEqual(initial[-2]["added"], [11, 12])
        responses[key]["user_games"][0]["engagement"] = "active"
        newer = sync._fetch_plan(_ApiFixture(responses), {}, {})
        self.assertEqual(newer[-2]["added"], [])
        self.assertEqual(newer[-1]["added"], [11, 12, 22])
        self.assertEqual(newer[-3]["added"], [11, 12])

    def test_retired_and_wishlist_memberships_and_legacy_status(self):
        self.assertEqual(sync._status_memberships(_api_game(
            _GAME_A, "completed", engagement="retired", completion="completed", mastery="expert", retired=True,
        )), {"completed", "expert", "retired"})
        self.assertEqual(sync._status_memberships(_api_game(_GAME_B, "completed", engagement="unknown")), set())
        self.assertEqual(sync._status_memberships(_api_game(_GAME_C, engagement="unplayed", wishlisted=True)), set())

    def test_empty_completion_result_remains_in_plan_to_clear_existing_group(self):
        responses = _responses()
        key = ("/api/user-games", (("page", 1), ("per_page", 500)))
        responses[key] = _page([])
        plan = sync._fetch_plan(_ApiFixture(responses), {}, {})
        self.assertEqual(plan[-3], _collection("completed", "Completed", []))

    def test_pagination_fails_closed_on_duplicate_and_missing_rows(self):
        for games in ([_api_game(_GAME_C)], []):
            with self.subTest(games=games):
                responses = _responses()
                key = ("/api/user-games", (("page", 2), ("per_page", 500), ("pool", _POOL)))
                responses[key] = _page(games, 2, 501)
                with self.assertRaisesRegex(sync._SyncError, "api_response"):
                    sync._fetch_plan(_ApiFixture(responses), {}, {})

    def test_rejects_malformed_pool_and_external_records(self):
        cases = [
            ("/api/pools", {"error": "unauthorized"}),
            ("/api/pools", [{"id": _POOL, "name": "Dynamic pool"}]),
            ("/api/pools/" + _POOL, {"id": _POOL, "queue": []}),
            ("/api/sync/steam/external-games", [{**_external(_GAME_A, 11), "external_id": "abc"}]),
            ("/api/sync/steam/external-games", [{**_external(_GAME_A, 23), "storefront": "epic-games-store"}]),
            ("/api/sync/steam/external-games", [{**_external(_GAME_A, 23), "editions": None}]),
        ]
        for path, body in cases:
            with self.subTest(path=path, body=body):
                responses = _responses()
                responses[(path, ())] = body
                with self.assertRaisesRegex(sync._SyncError, "api_response"):
                    sync._fetch_plan(_ApiFixture(responses), {}, {})

    def test_only_affirmatively_available_steam_editions_are_exported(self):
        responses = _responses()
        responses[("/api/sync/steam/external-games", ())] = [
            {**_external(_GAME_A, 11, 12), "editions": [_edition(11, False), _edition(12)]},
            {**_external(_GAME_B, 22), "is_available": False, "editions": [_edition(22, False)]},
            _external(_GAME_C, 33), _external(_GAME_D, 44),
        ]
        responses[("/api/user-games", (("ownership_status", "owned"), ("page", 1), ("per_page", 500), ("storefront", "steam")))] = _page(
            [_steam_game(_GAME_A, 12), _steam_game(_GAME_B, 22, available=False)]
        )
        plan = sync._fetch_plan(_ApiFixture(responses), {}, {})
        self.assertEqual(plan[0]["added"], [12, 33, 44])
        self.assertEqual(plan[-3]["added"], [12])

    def test_active_sync_defers_before_requesting_external_games(self):
        responses = _responses()
        responses[("/api/sync/steam/status", ())]["is_syncing"] = True
        api = _ApiFixture(responses)
        with self.assertRaisesRegex(sync._SyncError, "waiting_for_storefront_sync"):
            sync._fetch_plan(api, {}, {})
        self.assertEqual(api.calls, [("/api/sync/steam/status", {})])

    def test_sync_that_finishes_mid_refresh_invalidates_the_plan(self):
        class FinishingSync(_ApiFixture):
            def get(self, path, **query):
                response = super().get(path, **query)
                if path == "/api/sync/steam/status" and len(self.calls) > 1:
                    return {**response, "last_synced_at": "2026-01-01T00:00:00Z"}
                return response

        with self.assertRaisesRegex(sync._SyncError, "waiting_for_storefront_sync"):
            sync._fetch_plan(FinishingSync(_responses()), {}, {})

    def test_missing_owned_steam_mapping_fails_even_if_game_is_not_in_a_pool(self):
        responses = _responses()
        key = ("/api/user-games", (("ownership_status", "owned"), ("page", 1), ("per_page", 500), ("storefront", "steam")))
        for game in (_steam_game(_NON_STEAM, 77), _steam_game(_NON_STEAM, 77, linked=False)):
            responses[key] = _page([game])
            with self.assertRaisesRegex(sync._SyncError, "steam_mapping_incomplete"):
                sync._fetch_plan(_ApiFixture(responses), {}, {})

    def test_available_edition_link_must_map_to_its_own_user_game(self):
        responses = _responses()
        key = ("/api/user-games", (("ownership_status", "owned"), ("page", 1), ("per_page", 500), ("storefront", "steam")))
        responses[key] = _page([_steam_game(_GAME_B, 12)])
        with self.assertRaisesRegex(sync._SyncError, "steam_mapping_incomplete"):
            sync._fetch_plan(_ApiFixture(responses), {}, {})

    def test_http_is_limited_to_loopback_and_redirects_are_blocked(self):
        with self.assertRaisesRegex(sync._SyncError, "config"):
            sync._Api("http://example.test", "fixture")
        with self.assertRaisesRegex(sync._SyncError, "config"):
            sync._Api("https://user:fixture@example.test", "fixture")
        api = sync._Api("http://localhost:9999", "fixture")
        handler = next(item for item in api.opener.handlers if isinstance(item, sync._NoRedirect))
        request = urllib.request.Request("https://example.test", headers={"Authorization": "Bearer fixture"})
        with self.assertRaisesRegex(sync._SyncError, "api_request"):
            handler.redirect_request(request, None, 302, "Found", {}, "https://elsewhere.test")


class SupplementTests(unittest.TestCase):
    def test_supplement_validates_exact_game_ids_app_ids_and_completion(self):
        with tempfile.TemporaryDirectory(dir=_ROOT / "tmp") as tmp:
            path = Path(tmp) / "supplement.json"
            path.write_text(json.dumps({"user_games": {_GAME_A: [11, 12]}, "collections": {"Pool": [33]}}))
            self.assertEqual(sync._supplement(path), ({_GAME_A: {11, 12}}, {"Pool": {33}}))
            for invalid in (
                {"user_games": {"game-name": [11]}},
                {"collections": {"Pool": [True]}},
                {"collections": {"Completed": [12]}},
                {"collections": {"Pool": [2**32]}},
                {"collections": {"": [1]}},
            ):
                path.write_text(json.dumps(invalid))
                with self.assertRaisesRegex(sync._SyncError, "supplement"):
                    sync._supplement(path)


class SteamTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(dir=_ROOT / "tmp")
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.state = self.root / "state"
        self.state.mkdir(mode=0o700)
        self.directory = self.root / "cloudstorage"
        self.directory.mkdir()
        self.unmanaged = [
            _row("favorite", "Favorites", 120, [1]),
            _row("hidden", "Hidden", 120, [2]),
            _row("partner-ea-access", "EA", 120, [3]),
            _row("uc-custom", "Personal", 120, [4]),
            ["unrelated", {"key": "unrelated", "version": "125", "value": "example"}],
        ]
        self.rows = self.unmanaged + [
            _row(sync._PREFIX + _POOL, "Old name", 60, [5]),
            _row(sync._PREFIX + _OTHER_POOL, "Deleted pool", 65, [6]),
        ]
        self.plan = [_collection(_POOL, "Pool", [10, 20]), _collection("completed", "Completed", [30])]
        self.write_snapshot(self.rows, [[3, "0"], [1, "123"], [4, "1"]], [])
        self.original = self.read_snapshot()
        self.running = patch.object(sync, "_steam_running", return_value=False)
        self.running.start()
        self.addCleanup(self.running.stop)

    def write_snapshot(self, rows, namespaces, pending):
        for name, value in zip(sync._FILES, (rows, namespaces, pending), strict=True):
            (self.directory / name).write_bytes(json.dumps(value, indent=2).encode())

    def read_snapshot(self):
        return {name: (self.directory / name).read_bytes() for name in sync._FILES}

    def test_preserves_unmanaged_updates_versions_and_tombstones_deleted_managed(self):
        status, changed = sync._apply(self.directory, self.state, self.plan)
        self.assertEqual((status, changed), ("applied", 3))
        rows, namespaces, pending = [json.loads((self.directory / name).read_bytes()) for name in sync._FILES]
        self.assertEqual(rows[:len(self.unmanaged)], self.unmanaged)
        self.assertEqual(rows[-2][1]["is_deleted"], True)
        self.assertEqual([row[1]["version"] for row in rows[-3:]], ["126", "127", "128"])
        self.assertEqual(namespaces, [[3, "0"], [1, "128"], [4, "1"]])
        self.assertEqual(pending, [row[0] for row in rows[-3:]])
        backup, = self.state.glob("backup-*")
        self.assertEqual(backup.stat().st_mode & 0o777, 0o700)
        for name, data in self.original.items():
            self.assertEqual((backup / name).read_bytes(), data)
            self.assertEqual((backup / name).stat().st_mode & 0o777, 0o600)

    def test_empty_status_groups_clear_existing_without_creating_new_groups(self):
        working = _row(sync._PREFIX + "playing", "Playing", 60, [30])
        disabled = _row(sync._PREFIX + "retired", "Retired", 61, [31])
        plan = self.plan + [_collection("playing", "Playing", []), _collection("active", "Active", [])]
        rows, _, changed = sync._transform(self.rows + [working, disabled], [[1, "123"]], [], plan, 333)
        records = dict(rows)
        self.assertEqual(json.loads(records[working[0]]["value"])["added"], [])
        self.assertNotIn("user-collections." + sync._PREFIX + "active", records)
        self.assertEqual(records[disabled[0]], disabled[1])
        self.assertIn(working[0], changed)
        self.assertNotIn(disabled[0], changed)

    def test_version_never_below_namespace(self):
        rows, namespaces, pending = sync._transform(self.rows, [[1, "999"]], [], self.plan, 333)
        self.assertEqual(rows[-3][1]["version"], "1000")
        self.assertEqual(namespaces, [[1, "1002"]])
        self.assertEqual(len(pending), 3)

    def test_running_client_does_not_read_or_write_steam_cache(self):
        with patch.object(sync, "_steam_running", return_value=True), patch.object(sync, "_snapshot") as read:
            self.assertEqual(sync._apply(self.directory, self.state, self.plan), ("waiting_for_steam_close", 0))
        read.assert_not_called()
        self.assertEqual(self.read_snapshot(), self.original)
        self.assertEqual(list(self.state.iterdir()), [])

    def test_pending_uploads_defer_and_preserve_every_file(self):
        self.write_snapshot(self.rows, [[1, "123"]], ["user-collections.uc-custom"])
        original = self.read_snapshot()
        with self.assertRaisesRegex(sync._SyncError, "waiting_for_pending_uploads"):
            sync._apply(self.directory, self.state, self.plan)
        self.assertEqual(self.read_snapshot(), original)
        self.assertEqual(list(self.state.iterdir()), [])

    def test_idempotence_after_upload_creates_no_new_backup(self):
        sync._apply(self.directory, self.state, self.plan)
        (self.directory / sync._FILES[-1]).write_bytes(b"[]")
        before = self.read_snapshot()
        self.assertEqual(sync._apply(self.directory, self.state, self.plan), ("unchanged", 0))
        self.assertEqual(self.read_snapshot(), before)
        self.assertEqual(len(list(self.state.glob("backup-*"))), 1)

    def test_read_only_dry_run(self):
        preview = []
        self.assertEqual(sync._apply(self.directory, self.state, self.plan, dry_run=True, preview=preview), ("would_apply", 3))
        self.assertEqual(preview, [
            {"collection": "Pool", "added": 2, "removed": 1},
            {"collection": "Deleted pool", "added": 0, "removed": 1},
            {"collection": "Completed", "added": 1, "removed": 0},
        ])
        self.assertEqual(self.read_snapshot(), self.original)
        self.assertEqual(list(self.state.iterdir()), [])

    def test_write_error_rolls_back_all_three_files(self):
        actual_write = sync._atomic_write
        failed = False

        def fail_after_replace(path, data, mode=0o600, **kwargs):
            nonlocal failed
            actual_write(path, data, mode, **kwargs)
            if path == self.directory / sync._FILES[-1] and not failed:
                failed = True
                raise OSError("fixture")

        with patch.object(sync, "_atomic_write", side_effect=fail_after_replace):
            with self.assertRaises(OSError):
                sync._apply(self.directory, self.state, self.plan)
        self.assertEqual(self.read_snapshot(), self.original)
        self.assertFalse((self.state / "journal.json").exists())

    def test_change_after_snapshot_refuses_to_overwrite_external_change(self):
        actual_write = sync._atomic_write
        cache_path = self.directory / sync._FILES[-1]

        def mutate_after_journal(path, data, mode=0o600, **kwargs):
            actual_write(path, data, mode, **kwargs)
            if path == self.state / "journal.json":
                cache_path.write_bytes(b'["user-collections.uc-custom"]')

        with patch.object(sync, "_atomic_write", side_effect=mutate_after_journal):
            with self.assertRaisesRegex(sync._SyncError, "steam_cache_changed"):
                sync._apply(self.directory, self.state, self.plan)
        self.assertEqual(json.loads(cache_path.read_bytes()), ["user-collections.uc-custom"])
        self.assertEqual((self.directory / sync._FILES[0]).read_bytes(), self.original[sync._FILES[0]])
        self.assertFalse((self.state / "journal.json").exists())

    def test_steam_starting_mid_transaction_defers_recovery_until_closed(self):
        actual_write = sync._atomic_write
        running = False

        def start_steam_after_first_replace(path, data, mode=0o600, **kwargs):
            nonlocal running
            actual_write(path, data, mode, **kwargs)
            if path == self.directory / sync._FILES[0]:
                running = True

        with patch.object(sync, "_steam_running", side_effect=lambda: running):
            with patch.object(sync, "_atomic_write", side_effect=start_steam_after_first_replace):
                with self.assertRaisesRegex(sync._SyncError, "waiting_for_steam_close"):
                    sync._apply(self.directory, self.state, self.plan)
            partial = self.read_snapshot()
            self.assertNotEqual(partial, self.original)
            journal_path = self.state / "journal.json"
            self.assertTrue(journal_path.exists())
            self.assertEqual(sync._apply(self.directory, self.state, self.plan), ("waiting_for_steam_close", 0))
            self.assertEqual(self.read_snapshot(), partial)
            running = False
            sync._recover(self.directory, self.state)
        self.assertEqual(self.read_snapshot(), self.original)
        self.assertFalse(journal_path.exists())

    def test_client_starting_during_temp_write_prevents_first_cache_replace(self):
        running = False
        actual_write = sync._atomic_write

        def write(path, data, mode=0o600, **kwargs):
            nonlocal running
            if path.parent == self.directory:
                before = kwargs["before_replace"]

                def start_before_replace():
                    nonlocal running
                    running = True
                    before()

                kwargs["before_replace"] = start_before_replace
            actual_write(path, data, mode, **kwargs)

        with patch.object(sync, "_steam_running", side_effect=lambda: running):
            with patch.object(sync, "_atomic_write", side_effect=write):
                with self.assertRaisesRegex(sync._SyncError, "waiting_for_steam_close"):
                    sync._apply(self.directory, self.state, self.plan)
        self.assertEqual(self.read_snapshot(), self.original)

    def test_client_starting_during_final_cache_reread_prevents_rename(self):
        running = False
        preparing = False
        actual_write, actual_snapshot = sync._atomic_write, sync._snapshot

        def write(path, data, mode=0o600, **kwargs):
            nonlocal preparing
            preparing = path.parent == self.directory
            actual_write(path, data, mode, **kwargs)

        def read(directory):
            nonlocal running
            snapshot = actual_snapshot(directory)
            if preparing:
                running = True
            return snapshot

        with patch.object(sync, "_steam_running", side_effect=lambda: running):
            with patch.object(sync, "_atomic_write", side_effect=write), patch.object(sync, "_snapshot", side_effect=read):
                with self.assertRaisesRegex(sync._SyncError, "waiting_for_steam_close"):
                    sync._apply(self.directory, self.state, self.plan)
        self.assertEqual(self.read_snapshot(), self.original)

    def test_restart_with_possible_acknowledged_upload_refuses_rollback(self):
        actual_remove = sync._remove_journal
        with patch.object(sync, "_remove_journal", side_effect=OSError("simulated crash")):
            with self.assertRaises(OSError):
                sync._apply(self.directory, self.state, self.plan)
        (self.directory / sync._FILES[-1]).write_bytes(self.original[sync._FILES[-1]])
        acknowledged = self.read_snapshot()
        with self.assertRaisesRegex(sync._SyncError, "recovery_conflict"):
            sync._recover(self.directory, self.state)
        self.assertEqual(self.read_snapshot(), acknowledged)
        self.assertTrue((self.state / "journal.json").exists())
        actual_remove(self.state)

    def test_corrupt_existing_null_journal_blocks_recovery(self):
        sync._atomic_write(self.state / "journal.json", b"null")
        with self.assertRaisesRegex(sync._SyncError, "state_invalid"):
            sync._recover(self.directory, self.state)

    def test_backup_retention_keeps_latest_ten_only(self):
        for index in range(11):
            plan = [_collection("completed", "Completed", [index + 1])]
            sync._apply(self.directory, self.state, plan)
            (self.directory / sync._FILES[-1]).write_bytes(b"[]")
        self.assertEqual(len(list(self.state.glob("backup-*"))), 10)

    def test_missing_or_corrupt_input_does_not_create_backups(self):
        for payload in (b"bad json", b'[["bad", {"version":"1"}]]'):
            with self.subTest(payload=payload):
                path = self.directory / sync._FILES[0]
                path.write_bytes(payload)
                original = self.read_snapshot()
                with self.assertRaises((ValueError, sync._SyncError)):
                    sync._apply(self.directory, self.state, self.plan)
                self.assertEqual(self.read_snapshot(), original)
                self.assertEqual(list(self.state.iterdir()), [])

    def test_nonblocking_lock_prevents_a_second_run(self):
        lock = self.state / "sync.lock"
        with lock.open("w") as owner:
            os.chmod(lock, 0o600)
            fcntl.flock(owner, fcntl.LOCK_EX | fcntl.LOCK_NB)
            arguments = ["sync", "--once", "--steam-userdata", str(self.directory), "--state-dir", str(self.state)]
            previous_umask = os.umask(0o077)
            try:
                with patch("sys.argv", arguments), patch.object(sync, "_run") as run, redirect_stdout(io.StringIO()) as output:
                    self.assertEqual(sync.main(), 0)
            finally:
                os.umask(previous_umask)
        run.assert_not_called()
        self.assertEqual(json.loads(output.getvalue())["status"], "busy")

    def test_cli_arguments_do_not_echo_unrecognized_values(self):
        args = ["sync", "--once", "--steam-userdata", str(self.directory), "--unexpected", "fixture detail"]
        with patch("sys.argv", args), redirect_stderr(io.StringIO()) as output:
            with self.assertRaises(SystemExit) as error:
                sync.main()
        self.assertEqual(error.exception.code, 2)
        self.assertEqual(output.getvalue(), "steam collections sync: invalid arguments\n")

    def test_cli_status_never_prints_exception_details(self):
        arguments = ["sync", "--once", "--steam-userdata", str(self.directory), "--state-dir", str(self.state)]
        previous_umask = os.umask(0o077)
        try:
            with patch("sys.argv", arguments), patch.object(sync, "_run", side_effect=RuntimeError("fixture detail")), redirect_stderr(io.StringIO()) as output:
                self.assertEqual(sync.main(), 1)
        finally:
            os.umask(previous_umask)
        status = json.loads(output.getvalue())
        self.assertEqual(status["error"], "operation_failed")
        self.assertEqual(json.loads((self.state / "status.json").read_bytes()), status)


class RefreshTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(dir=_ROOT / "tmp")
        self.addCleanup(self.tmp.cleanup)
        self.state = Path(self.tmp.name)
        self.plan = [_collection("completed", "Completed", [10])]

    def test_failed_refresh_retains_plan_and_prevents_stale_apply_or_rapid_retries(self):
        with patch.object(sync.time, "time", return_value=100), patch.object(sync, "_fetch_plan", return_value=self.plan) as fetch:
            self.assertEqual(sync._plan(None, self.state, "identity", {}, {}, False), self.plan)
            fetch.assert_called_once()
        saved = (self.state / "plan.json").read_bytes()
        with patch.object(sync.time, "time", return_value=999), patch.object(sync, "_fetch_plan") as fetch:
            self.assertEqual(sync._plan(None, self.state, "identity", {}, {}, False), self.plan)
            fetch.assert_not_called()
        with patch.object(sync.time, "time", return_value=1000), patch.object(sync, "_fetch_plan", side_effect=sync._SyncError("api_request")) as fetch:
            with self.assertRaisesRegex(sync._SyncError, "api_request"):
                sync._plan(None, self.state, "identity", {}, {}, False)
            fetch.assert_called_once()
        self.assertEqual((self.state / "plan.json").read_bytes(), saved)
        with patch.object(sync.time, "time", return_value=1060), patch.object(sync, "_fetch_plan") as fetch:
            with self.assertRaisesRegex(sync._SyncError, "refresh_pending"):
                sync._plan(None, self.state, "identity", {}, {}, False)
            fetch.assert_not_called()
        with patch.object(sync.time, "time", return_value=1900), patch.object(sync, "_fetch_plan", return_value=self.plan) as fetch:
            self.assertEqual(sync._plan(None, self.state, "identity", {}, {}, False), self.plan)
            fetch.assert_called_once()

    def test_dry_run_does_not_persist_plan_or_use_cached_plan(self):
        with patch.object(sync, "_fetch_plan", return_value=self.plan):
            self.assertEqual(sync._plan(None, self.state, "identity", {}, {}, True), self.plan)
        self.assertEqual(list(self.state.iterdir()), [])
        with patch.object(sync, "_fetch_plan", return_value=self.plan):
            sync._plan(None, self.state, "identity", {}, {}, False)
        cached = (self.state / "plan.json").read_bytes()
        new_plan = [_collection("completed", "Completed", [20])]
        with patch.object(sync, "_fetch_plan", return_value=new_plan) as fetch:
            self.assertEqual(sync._plan(None, self.state, "identity", {}, {}, True), new_plan)
            fetch.assert_called_once()
        self.assertEqual((self.state / "plan.json").read_bytes(), cached)


if __name__ == "__main__":
    unittest.main()
