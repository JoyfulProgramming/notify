# Notify, slice by slice

One Go module per view, command or screen on the event model board, coupled only by an
event bus, built into a single binary with NATS inside.

```
events/          event structs shared by all slices
kit/             what a slice may use: bus, live read models, routes, page layout
slices/<name>/   one slice
cmd/notify/      the binary: NATS, password, slice registration
cmd/slicectl/    creates and checks slices
```

## Commands

```sh
bin/serve                          # http://127.0.0.1:8080, no password
bin/emit ProjectCreated '{"projectId":"2M","number":2,"shorthand":"2M","name":"Mum","colour":"Green","scheduleId":"evenings","createdAt":"2027-01-01T09:00:00Z"}'
bin/emit ProjectDeleted '{"projectId":"2M","shorthand":"2M","name":"Mum","deletedAt":"2027-01-01T10:00:00Z"}'
bin/notify send                  # publish a Signal Captured, with defaults
bin/notify send -f Rich -i grp_1 --group-name "Wed/Sat Play" -b "Who is in?"
bin/test                         # slice rules, then every module on its own
bin/build                        # dist/notify-linux-amd64
bin/deploy [machine]               # main goes to "notify", a branch to its own machine
```

## Adding a slice

1. Commit the board to git, so `boards/` is current.
2. `go run ./cmd/slicectl check` lists the slices not built, with their IDs.
3. `go run ./cmd/slicectl new <board-slice-id> [name]`. A name is the chapter,
   then the slice without the words the chapter already says, and without
   "view": `create-project-colour-palette`. That is the default. If the view is
   already built, pass its module's name, even from another chapter, to record
   that the module covers this slice too.
4. Add any new event to `events/`, then write the slice and its tests.
   `slices/create-project-settings-list` is the example to follow.

Do not edit `go.work`, `cmd/notify/slices_gen.go` or the slice lines of
`cmd/notify/go.mod`; `slicectl generate` writes them.

## Rules for a slice

- Import only the standard library, `kit`, `events` and `datastar-go`. Never
  another slice, never NATS.
- Expose `Register(ctx context.Context, d kit.Deps) error`.
- Build state by applying events, one at a time. A command checks its rules
  against state it built itself; it never asks a view slice.
- `applyEvent` must not change the state it is given; it returns a new one.
- If a slice cannot decode an event or `applyEvent` panics, only that slice stops.
  `/healthz` then answers 503 and names it.

## Routes

Plural kebab-case nouns, the HTTP method carries the action, IDs go in the
path. Each method and path has one owner. A browser gets the page; the Datastar
request to the same URL gets the live stream.

| Slice | Route |
|---|---|
| ProjectSettingsListView (built) | `GET /projects` |
| CreateProjectScreen (built) | `GET /projects/new` |
| CreateProject | `POST /projects` |
| ProjectDetailView / DeleteProject | `GET` / `DELETE /projects/{projectId}` |
| ProjectDeletionImpactView | `GET /projects/{projectId}/deletion-impact` |
| ProjectSlotsView | `GET /project-slots` |
| ProjectListView | `GET /project-choices` |
| ProjectColourPaletteView (built) | `GET /project-colours` |
| ProjectColourSelectionView | `GET /project-colour-selections/current` |
| SelectNextProjectColour | `POST /project-colour-selections` |
| ScheduleOptionsView (built) | `GET /schedules` |
| ScheduleTimeSlotsView (built) | `GET /schedules/{scheduleId}/time-slots` |
| SignalsListView | `GET /signals` |
| SignalsByContactView / SignalsByGroupView | `GET /signal-groupings/contact` / `GET /signal-groupings/group` |
| ArchivedSignalsView / ArchiveSignals | `GET` / `POST /archived-signals` |
| AssignFlowView | `GET /signal-assignments/new` |
| AssignSignalsToProject (Contact) / (Group) | `POST /contact-assignments` / `POST /group-assignments` |
| GroupsView | `GET /groups` |
| Sender Rules View | `GET /sender-rules` |
| ContactsView / RenameContact | `GET /contacts` / `PATCH /contacts/{contactId}` |
| MergeContacts | `POST /contact-merges` |
| SplitContact | `POST /contacts/{contactId}/splits` |
| automations and their to-do views | none |

The app itself owns `/sessions`, `/assets/` and `/healthz`.

## Not built yet

Durable consumers for automations and conflict checks on write for commands
arrive with the first slice that needs them.
