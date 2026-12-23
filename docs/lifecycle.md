# Library lifecycle

Library lifecycle removes titles that nobody watches any more. It gives a warning first, and it removes nothing until you have seen a dry run. It is **off** until an administrator switches it on under **Settings > Basics > Media types** (the setup wizard and the What's new window offer it too). While it is off, nothing runs and every `/api/lifecycle` answer is empty.

It uses the same three rules as the [cleanup rules](./media-servers.md#cleanup-rules) and the same watch data. So **What's been watched** has to be on, and every media server has to have answered in the last two days. When you switch a rule on, reading what's been watched is switched on too. While Library lifecycle is on, it replaces the daily cleanup. The cleanup rules keep their settings, but they stop running by themselves.

## How it works

1. **Set the rules.** The card under the module cards on Settings > Basics > Media types has the three rules (movies watched a while ago, movies nobody watched, episodes watched a while ago). It also has **Days on the shelf first** (14 at first, 1 to 365) and **Always keep titles tagged**.
2. **Dry run.** The **Dry run** button saves the rules and lists the titles they would put on the shelf. Nothing is changed and nothing is removed.
3. **Act for real.** The switch can only be turned on after a dry run with the rules as they are now. If you change a rule, it asks for a new dry run. It asks once more before it switches on. While it is on, the rules are locked.
4. **The Leaving soon shelf.** Titles that match a rule are put on the shelf, with the days they have left. The first ones go on right away, then more once a day. The shelf is on **Home** for every signed-in account, and each title has a **Keep** button.
5. **Removal.** When a title has used up its days and still matches, its files are removed the same way the cleanup removes them. They go to the recycle bin if it is on (Settings > System > Server), otherwise they are deleted. The title stays in the library as missing and Mediarium stops looking for it. Every removal is written to Activity ("Library lifecycle removed ...").

A title that stops matching (watched again, or downloaded again) leaves the shelf by itself. A run never removes a title that it put on the shelf in the same run, because the days start when the title goes on the shelf. One run removes at most 50 titles.

## Keep

**Keep** on the shelf protects a title from then on. For a movie it protects that movie. For an episode it protects the whole show. Anyone signed in can press it, the same as they can already tag or unmonitor a title. The administrator sees the kept titles in the card and can press **Stop keeping**.

Tags work as before: a movie or show with one of the **Always keep titles tagged** tags is never put on the shelf.

## Switching it off

Switching **Act for real** off empties the shelf, so the days start again next time. Switching the module off hides the shelf and stops the daily run. The rules and the kept titles are remembered.

## For scripts

| Route | Who | What |
|---|---|---|
| `GET /api/lifecycle/shelf` | any account | the titles on the shelf, soonest first, with `daysLeft` |
| `POST /api/lifecycle/keep` | any account | `{"kind": "movie" \| "episode", "id": 3}` |
| `GET /api/lifecycle` | administrators | rules, last run, kept titles |
| `PUT /api/lifecycle` | administrators | save the rules; `actForReal: true` needs a dry run with the same rules |
| `POST /api/lifecycle/dry-run` | administrators | what the saved rules would put on the shelf |
| `POST /api/lifecycle/unkeep` | administrators | `{"kind": "movie" \| "series", "id": 3}` |

The settings are `modules.lifecycle`, `lifecycle.rules` and `lifecycle.status` (see the [settings keys](./reference/settings-keys.md)).
