---
sidebar:
  order: 2
---

# Your library

## Adding games

Go to **Add Game** and search for a title, or for another name IGDB lists for the game, such as "gta 6". Results come from IGDB, so you get the canonical name, cover art, and details without typing them yourself. Each result tells you whether the game is already in your library or wishlist, so you don't add duplicates.

Above the results, choose what the search shows: **Games** leaves out DLC, expansions, packs, mods and updates; **DLC** shows only DLC and expansions; **All** shows everything. The search starts on **Games** every time. When **Games** or **DLC** finds nothing, the search offers to show all results. The match dialog of a sync or import has the same choice. An `igdb:` lookup ignores the choice.

If the title results don't surface the right game, you can search by **IGDB ID** instead. To find a game's ID, go to igdb.com and search for it there; open its page, and you'll find an **"IGDB ID: nnnnn"** field listing the number. Copy that number (not the page URL) and paste it into the Nexorious search box. A bare number looks the game up by ID *and* searches by title, so a game whose name is itself a number still turns up; prefix it with `igdb:` (for example `igdb:1020`) to match only that exact ID. The same trick works in `nexctl` — just pass the ID to `game add`.

Pick a game and you'll see a preview — cover, developer, release date, the platforms IGDB knows about, and rough time-to-beat estimates. From here you:

1. Choose whether it goes to your **library** (a game you own) or your **wishlist** (one you want).
2. Pick the **platforms** you have it on. You can select more than one, and optionally note the storefront for each (for example Steam, GOG, or a physical copy).
3. Optionally fill in ownership details there and then — how you own it, when you got it, and hours played — or leave that for later.

Add it, and it lands in your collection. If a game genuinely isn't in IGDB you won't be able to add it by search; in practice almost everything is there.

## Viewing and editing a game

Click any game to open its page. You'll see the cover, the metadata pulled from IGDB (publisher, genres, release date, game modes, and so on), a link to its IGDB page, your engagement, completion and rating, and a row for each platform you own it on — including any direct links to the game's page on the storefronts you bought it from.

Press **Edit** to change your own details:

- **Engagement & completion** — see your recent activity, classify whether a game has a finish line, record a completion, assess your mastery or retire a game.
- **Rating** — your personal score, one to five stars.
- **Loved** — mark a game as a favourite.
- **Copies** — add or remove copies of the game. Each copy is one platform, and optionally the storefront you got it from; for each one set how you own it (owned, borrowed, rented, via a subscription, or no longer owned), the date you acquired it, hours played and the last time you played. When you choose a platform, the ones IGDB lists for the game come first. Hours for a synced Steam game are filled in from Steam and can't be edited by hand.
- **Tags** — attach your own labels, creating new ones inline as you go.
- **Notes** — free-form notes, with basic formatting.

Total hours played is shown as the sum across all your copies, so you don't add it up yourself.

### DLC and expansions

A game's DLC and expansions are games of their own on IGDB, so you add one like any game, and it gets its own status, copies, tags and notes. A game's page lists the DLC you've added, or wishlisted, as cards under **DLC & expansions**; each shows its status and opens its page. A DLC's page links back to the game it belongs to.

To find a game's DLC, use **Add DLC** on its page. It looks the game's DLC and expansions up on IGDB, marks the ones you already have, and adds the others like any game. When you own the game on one of the DLC's platforms, that copy is ticked for the DLC, in the platform's own store if your copy is physical; with several copies, you tick where you have the DLC. Cosmetic packs, ports and mods aren't listed, and episodes count as games of their own. The button is shown only on a game IGDB lists DLC for, and only with IGDB. A game's metadata refresh notices DLC released after you added it, so the button appears within a day of IGDB listing the game's first DLC.

To remove a game entirely, use the **Remove** button on its page.

## Tracking your progress

Nexorious is as much about working through your backlog as cataloguing it. The main tracking tools are:

- **Engagement** — updates automatically from reliable play history across copies. *Playing* means within the last 14 days, *Active* means 14 to under 30 days, *Recently played* means 30 to under 180 days, and *Parked* means 180 days or more. *Played previously* means there is play evidence without a credible date; *Unplayed* means reliable evidence of zero play, and *Unknown* means the available evidence is insufficient. A historical import of lifetime hours does not set the last-played date. If you want to stop receiving a game's recommendations, manually **Retire** it; restoring it is also manual, even if you play it again.
- **Completion type** — *Completable* for a game with a campaign or achievable main goal, *Open-ended* for a game without one, or *Unclassified* if you haven't decided.
- **Completion** — *Unknown*, *Incomplete*, or *Completed*. Mark a game completed when you've achieved the goal that matters to you, and record the date if known. Replaying does not clear completion.
- **Mastery** — optional self-assessment, from *Unfamiliar* through *Familiar*, *Proficient*, and *Expert*. It is independent of completion and achievement counts.
- **Rating** — your own one-to-five-star score, separate from the IGDB community rating shown alongside it.
- **Hours played** — tracked per platform, and summed for you.
- **Achievements** — how many of a game's achievements you've unlocked, out of how many there are, filled in by a [sync](sync.md) from a storefront that reports them (Steam, Epic Games Store, PlayStation Store, where they are your trophies, and Microsoft Store). When you have a game from several storefronts, the copy with the highest share unlocked counts; the counts are never added together, since each storefront has its own list. A game no sync has counts for shows none, which isn't the same as 0%.
- **Loved** — a simple favourite flag you can filter on.
- **Notes** — anything you want to remember about a game.

## Finding games in your library

The **Library** page is built for digging through a large collection. At the top you have a [search box](#searching-by-title), a sort control with a direction toggle, and a switch between grid and list views.

You can filter by engagement, completion type, completion, mastery, ownership status, platform, and whether a game is loved, and open a "more filters" section for storefront, genre, game mode, theme, player perspective, tags, and [pools](planning.md#seeing-pools-from-the-library). Combine as many as you like; a clear-filters control resets them. Large collections are paged, and you can choose how many games to show at once.

The library shows only games until you change the games and DLC filter: pick **DLC only** to see your DLC, or **Games and DLC** to see both. The DLC you've added still shows on its game's page.

IGDB often has a game more than once: the original and its Game of the Year edition, ports to other platforms, re-releases. Each of these versions you have is its own game in your library, with its own status, copies and notes. Turn on **Show each game once** in the filters to list a game you own in several versions once, marked with how many versions you own. Your other filters apply first, so filtering on *Unplayed* shows a game by a version you haven't played. Selecting all selects only the games listed, and your stats still count every version. A game's page lists your other versions of it. Remakes and remasters are games of their own: a game's page lists the ones you own, and a remake's page links to the game it remakes, or to that game's IGDB page when you don't own it. Games added before this was recorded are grouped after their next metadata refresh.

The **Achievements** filters find games by their achievement counts: **Games with achievements**, a range of achievements missing, and a range of the percentage unlocked, each end included. The shortcuts fill them in: **100%** (no achievements missing), **Almost there** (1 to 5 missing) and **Barely started** (10% or less). Any of them leaves out games without achievement counts. Sort by **Achievements (%)** or **Achievements Missing** to bring the games nearest 100% to the top or bottom; games without achievement counts come last either way. In the list view, the **Achievements** column shows how many you've unlocked out of the total, and its header sorts by the percentage. With **Show each game once** on, a game is listed by the version that matches, so **100%** shows the version you finished.

Retired games remain in your collection. Filter by **Retired** to review or restore them. Older play status filters remain available for compatibility with saved views; new status decisions are made using the independent fields.

Select several games and use **Change status** to update one independent field at a time. A confirmation shows the intended change and the number of selected games. Filter **Completion type** by *Unclassified* to review a large library in batches. You can also retire or restore games, or remove them in bulk.

### Searching by title

The search box finds games by title. It ignores case, accents, punctuation and spaces, and takes your words in any order: "pokemon" finds *Pokémon*, "spider man" and "spiderman" both find *Spider-Man*, and "baldurs gate" finds *Baldur's Gate*. Special letters are found by their plain spelling: *ø* by "o", *æ* by "ae", *ł* by "l" and *ß* by "ss". Numbers and Roman numerals find each other from 2 to 20: "baldurs gate 3" finds *Baldur's Gate III*. Every word has to be in the title.

It also finds games by your notes. There, what you type has to appear exactly as one phrase, though capitals don't matter.

Titles match the same way in a [pool's filter](planning.md), in the [Command menu](getting-started.md#the-command-menu), in `nexctl`, and for an [AI agent](ai-chats.md).

## Library health

**Library Health** runs a set of checks over your collection and lists the games whose data looks wrong or out of date. Nothing is changed until you say so. **Refresh** runs the checks again.

The checks come in two tiers:

- **Inconsistencies** — data that is wrong and probably needs fixing. The Library Health entry in the sidebar shows a badge with how many games these checks flag.
- **Smells** — data that looks out of date or incomplete. It might be worth updating, but it isn't wrong.

| Check | Tier | What it flags | Auto-fix |
|---|---|---|---|
| Storefront-less platform | Inconsistency | A copy that doesn't say which storefront it's from | — |
| Orphan game | Inconsistency | A game in your library with no copies | — |
| Wishlisted yet owned | Inconsistency | A game still on your wishlist that is already in your library | Takes it off the wishlist |
| Missing ownership status | Inconsistency | A copy that doesn't say whether you own it, borrowed it, and so on | — |
| Impossible acquired date | Inconsistency | A date you got the game that is in the future, or before the game was released | — |
| Invalid storefront for platform | Inconsistency | A copy whose platform and storefront don't go together, like a PlayStation game on Steam | — |
| Matched to another game than its store | Inconsistency | A storefront entry matched to another game than the one its store's ID names, another version of it included | — |
| Unrated after beating | Smell | A game you explicitly completed that has no rating | — |
| Unfinished DLC | Smell | A completed, non-retired game with DLC in your library whose completion is still unknown or incomplete. Retired or open-ended DLC, wishlisted DLC and DLC you have not added are excluded | — |

Open a check to see the games it flags. For a check with an auto-fix, **Apply** fixes one game, and **Apply to all** fixes every game the check flags. A check without one leaves the fix to you: open the game and edit it.

**Matched to another game than its store** lists storefront entries rather than games: a game with a Steam and a GOG entry its stores disagree with shows twice. A sync looks up each game's store ID in IGDB, and this check compares what it found with your match; it never asks IGDB itself, so a new answer shows after the next sync. IGDB often links a store's ID to the original game when what you have is another version of it. The check leaves such an entry out when the store's own name for it says it is the version you matched: "Borderlands GOTY" matched to *Borderlands: Game of the Year Edition* isn't flagged. A store's ID can be wrong or out of date, so the check only asks. **Use the store's game** matches that entry, and no other edition of it, to the store's game, as matching it on its storefront's sync page does. If the game it was matched to would be left with no copies, you choose whether to keep it.

If a flagged game is how you want it, **Ignore** it. That check stops flagging the game; the other checks still look at it. For **Matched to another game than its store**, Ignore covers the one storefront entry, until a later sync finds its store names yet another game. **Show ignored** lists the games you've ignored for a check, and **Restore** makes the check flag a game again.

The same works from the command line with [`nexctl doctor`](nexctl.md#the-everyday-commands), and from an AI chat or agent through the `library_smells_*` tools (see [Connecting AI chats and agents](ai-chats.md)).

## Wishlist

The **Wishlist** holds games you want but don't own. Add a game to it the same way you add to your library — just choose "wishlist" as the destination on the add screen.

A wishlisted game's page shows price-and-deal links (for PC and for console) based on the deal region set in your profile, so you can check current prices at a glance. When you do buy it, open the game and use **Move to library**. Tick the platform(s) you got it on: the ones IGDB lists for the game come first, with the rest under **Other platforms**, and a game IGDB lists no platforms for shows them all. As when adding a game, you can note the storefront of each copy, and under **Ownership & playtime** how you own it, when you got it and your hours played. Confirm, and the game moves across. Games also leave your wishlist automatically if they turn up in a storefront sync — once you own it, it's no longer something to want.

## Tags

**Tags** are your own labels — "co-op night," "to finish in 2026," whatever suits you. On the Tags page you create them with a name and a colour, and you can see how many games use each one. Edit or delete a tag at any time; deleting it just removes the label, not the games. You attach tags to a game from its edit page or the [Command menu](getting-started.md#acting-on-a-game).
