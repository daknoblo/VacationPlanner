# 🌴 VacationPlanner

[![CI](https://github.com/daknoblo/VacationPlanner/actions/workflows/ci.yml/badge.svg)](https://github.com/daknoblo/VacationPlanner/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/daknoblo/VacationPlanner)](https://github.com/daknoblo/VacationPlanner/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/daknoblo/VacationPlanner)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![GHCR](https://img.shields.io/badge/ghcr.io-vacationplanner-blue?logo=docker)](https://github.com/daknoblo/VacationPlanner/pkgs/container/vacationplanner)
[![Demo](https://img.shields.io/badge/demo-GitHub%20Pages-green)](https://daknoblo.github.io/VacationPlanner/)

A web-based vacation planner written in **Go** with a modern, lightweight server-rendering
architecture (HTMX + Leaflet), SQLite persistence, Microsoft Foundry AI recommendations,
a **multi-language UI (English / German)**, and a **multi-arch, distroless** Docker image.

## Documentation & demo

**[Documentation and screenshot gallery](https://daknoblo.github.io/VacationPlanner/)**
· **[English demo](https://daknoblo.github.io/VacationPlanner/demo/en/index.html)**
· **[German demo](https://daknoblo.github.io/VacationPlanner/demo/de/index.html)**

The demo renders the **real application templates with synthetic example data**.
It is a static, read-only preview: nothing is saved, no credentials or private trip
data are used, and no AI, geocoding or routing requests are sent. Maps are explicitly
illustrative local graphics rather than live OpenStreetMap tiles. Interactive tabs,
day/week switching and regional idea filters let you explore the UI; editing,
dragging, translations and other backend actions are disabled.

Documentation is generated from this README. On every push to `main`, the Pages
workflow builds both demo languages and captures fresh screenshots from that same
build before publishing the complete site. Pull requests run the same validation
without publishing. The site records its source version; the screenshot manifest
also records the commit, browser version and image hashes. The demo follows `main`,
which can be ahead of the latest released container.

| Trip overview | Budget |
| --- | --- |
| ![Accommodation overview](https://daknoblo.github.io/VacationPlanner/screenshots/en/overview.png) | ![Budget overview](https://daknoblo.github.io/VacationPlanner/screenshots/en/budget.png) |
| Day planner | Travel cheatsheet |
| ![Day planner](https://daknoblo.github.io/VacationPlanner/screenshots/en/day-planner.png) | ![Unified travel vocabulary](https://daknoblo.github.io/VacationPlanner/screenshots/en/cheatsheet.png) |

All views, including mobile and German screenshots, are available in the
[gallery](https://daknoblo.github.io/VacationPlanner/). Generated HTML and PNGs are
published together as a Pages artifact, not checked into the repository.

## Features

### Trips & dashboard

- **Manage vacations** – multiple planned trips, each with a title, destination, date range
  (from/to), free-form notes and an optional **budget**, **number of people** and map location.
- **Dashboard** – a card per trip with a **budget donut** (spent vs. budget), a **countdown**
  ("in X days" / "ongoing" / "past") and quick access to the detail view.
- **Archive** – new trips stay under **Your planned vacations**, including trips entered
  with past dates. After the final calendar day has ended in the configured timezone,
  the card offers **Move to archive** instead of its past label. Archiving is manual:
  it moves the card into **Past vacations**, newest-ended first, without deleting any
  itinerary, expense, document or vocabulary data.
- **Tabbed trip detail** – Overview · General · Arrival & Departure · Accommodation · Day plan ·
  Ideas · Budget · Cheatsheet.

### Arrival & departure (travel)

- **Multi-stop travel** – arrival and departure are each an ordered list of legs with transport
  **mode** (flight / train / car / bus / ferry …), from/to locations (geocoded), depart/arrive
  times, a per-leg **cost** and notes.
- **Distance & duration** – computed per leg via **OpenRouteService** (driving) with a Haversine
  fallback, plus a summed total per direction.
- **Leg chaining** – a leg's destination auto-fills the next leg's origin; everything auto-saves.

### Accommodation (lodging)

- **Lodging cards** – name, geocoded location, check-in/check-out date & time, computed **nights**,
  **cost** (with per-night breakdown) and notes.
- Shown as a strip on the day/week planner and as a **map marker**.

### Day planner & activities

- **Unified items** – activities, sights and ideas share one model: category, description,
  coordinates, planned day, start/end time, cost, a **"visited"** flag and notes.
- **Week view** – real calendar weeks (Mon–Sun), **collapsible per week**, with drag-to-schedule
  and drag-to-move blocks (30-minute snap). Drag an activity's top or bottom edge
  to change its start or end (5-minute snap, minimum 30 minutes); focused handles
  also support the Up/Down arrow keys. Times are saved automatically and reflected
  in the day view. Escape cancels a drag; failed saves restore the previous time
  and show an error. Travel and accommodation blocks remain read-only.
- **Day view** – an hour grid with drag/resize (5-minute snap) and a **"Route of the day"**
  (origin → distance → time between consecutive stops, using the hotel or the previous stop).
- **Activity counts** – day and week headings show assigned activities in brackets,
  including untimed entries. Counts refresh after scheduling, moving or deleting an item;
  accommodations, travel legs and unscheduled ideas do not inflate them.
- **Ideas backlog** – unscheduled items you can **drag onto the calendar** to schedule them.
- **Compact idea references** – source links use primary-color labels. Located ideas
  show a pin after the links instead of a coordinate row; it opens the saved coordinates
  in Google Maps in a separate tab. Unlocated ideas retain their location warning.
- **Ideas-map layout** – a taller map (525px desktop, 400px mobile) sits directly
  below the accommodation selector without explanatory paragraphs. The comparison
  table fits up to ten complete idea rows, adapting to wrapped descriptions and
  viewport changes; remaining ideas stay scrollable. Thin lines separate entries.
- **Regional ideas** – the day/week backlog groups available ideas by geographic region
  and offers a shared region filter. Region metadata is resolved from located items;
  unlocated ideas stay visible in the unknown group. Override or clear the region in
  an item's editor when a different area grouping is more useful.
- **Refresh locations and regions** – the refresh action under **Settings → Routing** queues a bounded background
  retry and reports progress in the header. Ideas without coordinates are searched by
  their saved name/address with trip-location context. When the geocoder omits a named
  landmark, exact Wikipedia article titles and redirects provide a second coordinate
  source; disambiguation pages, non-Earth coordinates and distant matches
  are rejected. No arbitrary reference URLs or article descriptions are downloaded.
  Results for unlocated ideas are saved as **proposals**, never applied automatically.
  Small spelling differences can produce a local, unambiguous proposal; they are not
  asserted to be a correction. Generic plans such as beachcombing still need a concrete location.
  **Check location** beside an unresolved planner idea opens its existing editor and
  focuses the location field directly.
  New and edited ideas have a separate **Place / address** field. An empty field uses
  the idea title for an asynchronous lookup; a circular indicator shows pending requests.
  A preview leaves the original input intact. **Green check** selects its address and
  coordinates; **Save** persists them without changing the title or reference links.
  **Red X** rejects a proposal without changing the input. Rejected saved background
  proposals are remembered across restarts until their geographic source changes.
  Explicit town names at the beginning/end of a search constrain POIs to that town's
  surroundings, rather than showing namesakes overseas. Recognized restaurant, cafe,
  museum, hotel and park categories use matching OSM types; other categories remain
  unrestricted. Results still depend on the configured Photon/Nominatim provider and
  OpenStreetMap coverage: a missing or differently named business cannot be invented.
  Manual region assignments are not overwritten. A failed or ambiguous geocoder lookup
  is not replaced with a guessed region; large batches can be continued with another refresh.
  Each background batch remains limited to 40 lookups and 90 seconds, with paced,
  cached provider requests. Existing coordinates, manually chosen regions and
  concurrent edits are not overwritten. A cost-only save from an already open editor
  also preserves geography resolved since that editor was opened.
- **Accommodation region band** – a horizontal row above each calendar week shows
  where you are staying, including days without activities. Consecutive days in the same
  region are combined. The day view shows the same information. Both accommodation
  regions appear on transfer days (including the local checkout date); gaps and regions
  not yet determined remain explicit. Hover over a band for its accommodation names.
  Background completion refreshes only these bands, preserving the active day/week,
  collapsed weeks, idea filter and planner interactions.
- **Inline editing** and **image thumbnails** (Wikipedia) on activities and idea rows.
- **Saved references** – adding an AI idea preserves its external links and supplied
  coordinates through editing and scheduling. Existing items without saved references
  still offer Wikipedia and Tripadvisor searches; previously discarded original URLs
  cannot be reconstructed.

### Travel cheatsheet

- **Participant introductions** – in addition to the fixed vocabulary, the table
  contains **My name is …** for each person selected for this trip, not everyone in
  Settings. Names are inserted unchanged into one validated, cached translation
  frame; names themselves are not sent to the AI provider. Adding/removing participants
  updates the rows without regenerating the standard list or making another name
  translation call. Identical already-saved custom introductions are reused and shown
  only once; other custom phrases remain unchanged.
- Existing cached sheets receive their missing introduction frame through the bounded
  background worker, without opening the page or regenerating vocabulary. The selected
  AI deployment must be configured. Failed calls require an explicit retry; page reads
  and table polling never queue or dispatch generation. The frame is preserved when
  regenerating a sheet for the same destination/language.
- Creating a vacation automatically queues a fixed selection of 22 useful words and
  phrases with the existing AI deployment: greetings, please/thank you, yes/no, help,
  food, directions and payment. The destination and coordinates guide country/language
  selection. The **Cheatsheet** tab next to Budget shows meaning, local spelling and
  pronunciation, and refreshes automatically while generation runs.
- Results are saved per trip and UI language. Opening the tab does not generate again.
  Changing the destination invalidates the displayed cache; regeneration is explicit,
  and a failed regeneration preserves the previous saved result.
- Add your own words or sentences (up to 500 characters) to translate and save them.
  Originals preserve their case; identical saved input is reused instead of translated
  again. Custom entries survive regeneration of the standard list and are scoped to the
  current destination and target language.
- Standard vocabulary, custom translations and queued/error rows now share **one table**.
  Adding a word queues only that translation, never a regeneration of the standard list.
  The input remains usable while translations run; table polling preserves typed text,
  focus and scroll. Repeated accepted submissions reuse the queue/cache.
- A single worker handles a bounded durable queue without delaying vacation creation.
  Failed or interrupted provider calls are not automatically replayed. Manual recovery
  remains available; explicit custom-translation retries are bound to the failed attempt,
  so repeating the same retry request cannot generate another call.
- AI must already be configured for automatic creation. Existing trips are not
  bulk-generated; their existing create/regenerate controls remain available.

### Map

- **Ideas map** – at the top of **Ideas**, a separate map marks every saved idea
  (including scheduled activities) and all located accommodation records. Orange beds
  are accommodations; numbered blue markers match the comparison table. Select a
  starting accommodation in the dropdown or click its marker to load its saved routes.
  The basemap starts as soon as the tab becomes visible, using the saved destination
  while marker data loads independently. Slow or failed data refreshes keep the last
  displayed markers, roads and table; late responses do not reset a manual viewport.
  The map fits the selected stay, located ideas and actual road detours, rather than
  using a fixed zoom or including unrelated distant stays. Compact labels show a circled
  idea number, saved driving distance and time, with a short description underneath
  (or the saved category when no description exists). They match the table and are laid out
  without overlaps, avoiding map controls and
  markers. Thin dashed connectors associate shifted labels with their roads. Placement
  updates after pan, zoom and resize; if the viewport cannot fit every label, hover or
  zoom to reveal it instead of overlapping labels.
  Hovering or focusing a road turns it magenta and highlights its destination, scrolling
  only the comparison table. Clicking a road, its blue numbered marker or its label
  fits the same complete saved geometry, including detours; keyboard activation works
  too, and cached polling preserves that view. Labels stay in place while hovered or
  focused so they remain easy to activate. Without a saved route, numbered markers
  retain their location popup rather than inventing a route.
  Closing the route popup, clicking the free map or pressing Escape restores the exact
  view from before selecting a route. Switching routes and background refreshes retain
  that return point. Starting-accommodation and region dropdowns share one filter row;
  on narrow screens their labels move above the still-aligned dropdowns.
  **Overview** initially frames all located accommodations, matching the trip's main
  overview. Without accommodations it uses located ideas, or the saved destination
  and its zoom for an empty trip. Returning to Overview restores that trip-wide view.
  The starting-accommodation selector contains each booking once. A separate region
  filter frames its located accommodations and ideas without changing the selected
  starting accommodation or discarding its saved roads. Existing idea-region filters update the
  map too. Panning and zooming limit the comparison table and road labels to ideas
  inside the current viewport; unlocated entries remain available in the overview
  and the original idea list. Polling preserves manually adjusted views.
  Popups show the name, a compact description (or category), the saved origin and
  destination, distance and time, without routing-setup or missing-location paragraphs.
  Map controls remain clipped to the map and below the page header while scrolling.
  Reads never geocode the destination. The table immediately shows the shortest cached
  driving distance per idea, the duration of that same route and its starting accommodation.
  Only current same-trip coordinates/provider results are eligible; missing results
  remain explicit. Equal distances prefer shorter duration, earlier check-in, then ID.
  Reading these values never requests a new route. The selected start is outlined, and accommodation labels
  include the booked dates.
- The compact header shows the saved-route totals on the right; the view
  label and selector share one line. The table contains the idea and a short description,
  centered distance/time, and a horizontally/vertically centered **Plan for day** selector
  instead of repeated route-status text. Small header arrows sort distance or duration
  numerically in either direction, keeping missing values last and marker numbers stable.
  Sorting survives cache refreshes and accommodation changes without moving the map.
  Day choices show the booked accommodation region before the date; transfer days
  include both regions. They reuse the calendar's local-date rules and explicit
  unknown-region/no-accommodation labels. Background updates refresh the labels without
  changing the selected date or requesting provider data.
  Choosing a trip day updates the original idea, not a copy, and refreshes the day planner,
  including moving an existing time block immediately without reloading the page.
  New day assignments remain untimed; existing times, costs, payers, coordinates and links
  are preserved. Polling pauses while choosing a day, and failed saves remain visible.
- Existing descriptions are shortened to one sentence and capped at 140 characters in
  the table and popups without changing the original text. With AI configured, a lifecycle-bound worker
  fills missing descriptions in English and German in one bounded call and caches them
  in SQLite. Existing ideas are included; no page visit is required. The worker sends
  only the idea title, category, location and destination, not notes or participant data.
  Unchanged sources are attempted once, including across restarts; failed or uncertain
  results stay explicitly unavailable rather than being retried on each poll.
  Changes to the identifying fields invalidate the cache; manual descriptions always win.
  Description progress appears in the global background indicator.
- **Driving comparison** – one-way driving distance and time from that accommodation
  appear in each idea's popup and the table. All available road routes from the selected
  accommodation are drawn together, using the configured OpenRouteService
  provider (`ROUTER_API_KEY`, base URL in Settings). These are not live-traffic estimates
  or a combined itinerary. Missing coordinates, disabled routing and failed routes stay
  explicit; no invented driving values or bookings are created. Unlocated ideas link
  to their original location editor.
- A lifecycle worker prepares **every located accommodation–idea pair in the background**,
  even without an open page. Adding records or updating their coordinates (including
  automatic geocoding) makes missing routes eligible within the next two-second scan.
  Existing records are also processed after upgrade. Only one provider request runs at a
  time, with at least two seconds between requests and a 30-second pause after failures.
  Progress is included in the header's background-status label.
- Results, including the provider's road geometry, are persisted in SQLite and reused
  after restart. Coordinates and routing-base-URL comparisons reject stale results and
  automatically invalidate changed pairs; unrelated edits do not recalculate routes.
  There is no automatic expiry or retry of completed failures. In **Settings → Routing →
  Locations and routes**, select a trip and choose **Refresh**.
  This also queues missing location/region enrichment and explicitly retries failed
  routes and incomplete geometry, leaving complete results
  intact. Missing geometry is never replaced by a made-up straight route.
- Page and status polling only read saved results; they never enqueue jobs or contact
  providers. The visible map polls every three seconds and keeps the selected origin and
  manual viewport while new results arrive. Changing the accommodation automatically
  reads this cache and refits the view; there are no refresh/retry buttons on the map.
  No successful route is reset or re-fetched. The map separately lists saved,
  failed and pending route counts across all accommodations; a completed attempt is
  not necessarily a successful route. The static demo uses clearly labeled
  illustrative values/lines and never contacts a routing provider.
- **Upgrading from v2.8.0 with unavailable routes:** after updating, select the affected
  trip under **Settings → Routing** and click **Refresh** once.
  OpenRouteService omits its `segments` list when turn instructions are
  disabled; the corrected parser uses the validated full-route `summary` for the single
  accommodation-to-idea leg. Multi-waypoint requests retain segment details. Previously
  stored failures need this explicit retry; successful cached routes are not discarded.

- Before preparing routes, the background worker also queues a bounded initial location
  lookup for trips with unlocated accommodations or ideas, without requiring a page visit.
  Confirmed and saved idea coordinates become eligible for persistent routing automatically. Ambiguous
  places are not guessed or continuously retried; relevant edits or **Refresh** request
  another attempt. Location refresh works without a routing API key. The planner's old
  explanatory/refresh block is removed; progress remains in the header.
- A small yellow **!** circle after an unlocated idea opens its existing editor directly
  at the location field. This is available in the Ideas list/map table, planner backlog,
  and scheduled day/week blocks, including ideas that already have a manual region.

- **Overview map** – Leaflet + OpenStreetMap shows only located accommodation records,
  including arrival/departure hotels and intermediate stays. Ideas, POIs and travel
  endpoints are excluded. The general item-data API remains available separately.
  Hovering over a marker or opening its popup shows the accommodation name and
  check-in/check-out dates in the configured display timezone.
  Automatic framing leaves approximately 15% padding on each map edge (at least
  30 pixels), with a maximum initial zoom of 13. Refreshes that do not move markers
  preserve the manually chosen zoom and position.
- Missing accommodation coordinates are resolved in the background from saved addresses
  or sufficiently distinctive hotel names. Only specific, unambiguous matches are accepted;
  a city center or an idea location is never substituted for a hotel. Unresolved names are
  shown with an address-check hint and a refresh action. Existing coordinates and financial
  edits are protected by conditional geo-only updates.
  When several POIs share an address, an exactly matching accommodation name takes
  precedence over unrelated restaurants or businesses; equally supported lodging
  locations still require clarification.
- Accommodation regions are reverse-geocoded from their saved coordinates and cached
  separately from idea regions. Location/coordinate changes invalidate the cached
  accommodation region; changing dates, notes or payment details does not.
- **Location pickers** still support clicking to fill coordinates for a new entry;
  **zoom is remembered** per trip and chosen
  sensibly per geocoding result (country → city → address).

### Overview & budget

- **Overview** – a chronological list of travel totals, lodging and activities with color-coded
  categories, weekday/date/time and cost, plus **quick notes**. The adjacent map contains
  accommodation markers only; it is not an activity/idea marker map.
  Activity thumbnails sit on the right so titles, source links and starting-point
  controls align with the text of travel and accommodation entries. On narrow
  screens, dates move above the shared text column.
- **Budget** – budget vs. spent across items, lodging and travel, broken down by category with
  icons, in the configured **currency** (€ / $).
- Larger summary/payer cards, separated booking metadata and amounts, and responsive
  spacing keep the budget readable without changing any accounting calculations.
- Budget tile contents are centered; the unassigned-cost notice links each affected
  original booking directly.
- Budget expenses are a **read-only aggregation of their original bookings**, not a second
  ledger. Source links open the existing hotel, travel leg or POI editor. Missing or
  unavailable payers remain explicit and are excluded from settlement, never guessed.
  Known payers stay selectable even when they are not trip participants.
- Travel autosaves address the original booking UUID. First saves resolve a slot inside
  a transaction, preventing concurrent autosaves from inserting duplicate bookings.
  Existing independent records are not heuristically merged or deleted.

### AI (optional)

- **AI recommendations** – via **Microsoft Foundry / Azure OpenAI**, using explicit
  service-principal authentication. Anchored to the destination with an adjustable **radius**, filtered
  against items already on the trip, with **thumbnails**; add a suggestion as an item in one click.
- **Search-center dropdown** – defaults to the trip's existing saved destination
  center, with options for located accommodations and their regions. Selecting a region uses
  the unweighted geographic midpoint of that region's booked accommodations, not the
  geographic center of the administrative region. The map and search radius use this
  point. Region options refresh after background enrichment or booking edits without
  resetting interests, radius or suggestion count. A custom place/map point remains
  available; a removed region requires a new selection rather than silently falling
  back to the destination. The search map also shows bed markers for the located
  accommodations. Clicking or keyboard-activating one selects that booking and fits
  the entire current search radius; changing the radius refits the view. Selection
  and radius changes do not request AI or geocoding. Accommodation presets are
  re-resolved from current trip bookings before inference, just like regional presets.
- **Compact idea cards** – the saved places/ideas list displays two cards per row
  on wider screens and one on mobile. Inline editors span the list's full width.
  Right-aligned thumbnails are vertically centered and grow with available card width,
  up to 220 px, with a consistent 4:3 crop.
- **Robust AI response parsing** – JSON extraction for chatty models and clear error
  surfacing in the log viewer. Recommendations are requested explicitly in the Ideas tab.
- **Identity-only AI** – automatic account-scoped endpoint and
  deployment discovery, saved text deployment selection and separate metadata/connection checks.
  Only text Chat Completions are used: no embeddings, RAG, vision, image generation, streaming
  chat or tool calls. Destination and suggestion thumbnails are Wikipedia photo lookups, not AI.

### Geocoding & routing

- **Destination autocomplete** – server-proxied **Photon** (default) / Nominatim-compatible
  geocoding with destination bias.
- **Routing** – **OpenRouteService** (or a Haversine fallback) for driving distance/duration
  between stops.
- The daily route displays ordered legs above the day planner, from the overnight hotel
  (or the available base) to assigned stops. It ends at the last stop, without adding a
  return journey or expenses. Supply `ROUTER_API_KEY` for road distance and driving time;
  missing coordinates and straight-line estimates are shown separately from routed totals.
- Opening a trip, its overview or daily route never waits for the routing provider.
  These views read saved distances and times, with explicit estimates until results
  are available. The existing paced routing worker also prepares scheduled daily legs
  using the calendar's stop order, overnight accommodation and selected origins.
  Results and failures survive restarts in SQLite; matching accommodation/idea routes
  are reused. Failed legs require the existing trip-specific refresh in Settings,
  while successful results and original bookings are preserved. Changed coordinates,
  origins and providers cannot supply stale distances to the current itinerary.
  Background completion updates visible overview/day values without reloading the
  page, clearing its current route display or resetting the selected tab.

### Currency

- The **Currency** tab sits between **Budget** and **Cheatsheet**. It shows the saved
  euro reference rate and its date, a short mental-conversion rule and inputs for
  converting in either direction. Rules are explicitly approximate and stay within
  about five percent of the reference rate; bank/card fees are not included.
- Select the local currency once per trip. Unambiguous saved country names or a
  current cached Cheatsheet can preselect a currency when a recent rate is available;
  manual selections take precedence. Unknown or ambiguous countries remain selectable
  rather than receiving a guessed currency.
- [Frankfurter](https://frankfurter.dev/) supplies daily reference rates without an
  API key. A bounded lifecycle worker refreshes a shared SQLite cache every six hours;
  failures are paced across restarts and retain the last valid values. Reads and
  selection changes never contact the provider. No trip or participant data is sent.
  Old rates and failed refreshes are shown explicitly. Changing the currency does not
  alter existing booking costs or the budget's display currency.

### Export & documents

- **Export** – a print-friendly itinerary (per day or whole trip, incl. route cards), a
  **server-generated PDF**, and an **iCal (`.ics`)** feed.
- **Document attachments** – attach files to items, travel legs and lodging; **inline preview**
  (PDF/image) in a modal or download. Files live in the database and are included in backups.

### Settings & operations

- **Multi-language UI** – English and German, switchable under **Settings** (persisted in a
  cookie with an `Accept-Language` fallback). Adding a language is a single catalog entry.
- **Regional settings** – timezone, week start and currency (the IANA database is embedded).
- **Home address**, **geocoder** and **router** base URLs, configured at runtime.
- **AI settings** – read-only discovered endpoint/status, compatible chat deployment selection,
  discovery refresh and automatic connection checking when the selected deployment changes.
  A recheck button remains; no consent checkbox or manual URL/model/API-version form.
- **Custom categories** – manage the pick-list (with an icon picker) used on item/activity forms.
- **Diagnostics** – runtime **log level** switch and an auto-refreshing **log viewer**;
  **statistics** including a document count.
- **Consistent page layout** – every app page and its header share a centered 75%
  desktop width, expanding to the available width on smaller screens. The palm logo
  and **Vacation Planner** sit at the left edge, navigation precedes the right-aligned
  background status with about 1–2 cm spacing, and browser titles start with
  **Vacationplanner** so the app remains identifiable in narrow tabs.
- **Background indicator** – a compact top-right status shows active location/region
  lookups, translation jobs and AI deployment discovery. Geography batches report
  attempted lookups completed/total; mixed or unknown-size work uses an indeterminate
  bar. Active work also has a circular spinner, disabled for reduced-motion preferences.
  The indicator stays visible when jobs finish and reads **No active requests**,
  even if some regions remain unknown; idle is not a claim that every lookup succeeded.
  The first page render shows **Checking status**, and failed status requests show
  **Status unavailable** instead of leaving a stale loading bar on screen.
  Status polling reads local state only and never starts provider requests.
- **Database maintenance** – on-demand **optimize** (VACUUM) and a configurable **auto-vacuum**
  schedule.
- **Backup & restore** – create, download, restore and delete SQLite backups.
- **About page** – build version and repository/docs links.

### Secure by default

- CSRF protection, strict security headers incl. CSP, per-IP rate limiting, request/body limits,
  timeouts, graceful shutdown and a non-root distroless container. AI-generated content is never
  rendered as raw HTML.


## Tech stack

| Area      | Technology                                                            |
| --------- | -------------------------------------------------------------------- |
| Language  | Go 1.27 module/compatibility tests and container build (`CGO_ENABLED=0`) |
| Routing   | `chi/v5` on top of the standard `net/http`                           |
| Database  | SQLite via `modernc.org/sqlite` (pure Go, no CGO), embedded migrations |
| Frontend  | Server-rendered `html/template` + **HTMX** + **Leaflet** (vendored)  |
| i18n      | Tiny dependency-free catalog (`internal/i18n`), English fallback     |
| AI        | Microsoft Foundry identity-only OpenAI v1 `/chat/completions`; ARM discovery |
| Geocoding | Server-proxied Photon (default) / Nominatim-compatible (`internal/geo`) |
| Routing   | OpenRouteService with a Haversine fallback (`internal/route`)         |
| Export    | Print view, server-generated PDF (`internal/pdf`), iCal (`internal/ical`) |
| PDF       | Pure-Go `go-pdf/fpdf` with embedded Go UTF-8 fonts (`internal/pdf`)  |
| Container | Multi-stage → digest-pinned `gcr.io/distroless/static-debian13:nonroot`, multi-arch |
| Quality   | golangci-lint (v2), gosec, govulncheck, CodeQL, Trivy                |

## Architecture

```mermaid
flowchart LR
    Browser["Browser<br/>(HTMX + Leaflet)"] -->|HTTP| Server["Go HTTP server<br/>chi + html/template"]
    Server --> Store["Store<br/>database/sql"]
    Store --> DB[("SQLite file")]
    Server -->|/openai/v1/chat/completions| AI["Microsoft Foundry<br/>discovered account endpoint"]
    Server --> Identity["Azure Identity<br/>explicit service principal"]
    Server -->|account + deployments GET| ARM["Azure Resource Manager<br/>configured accounts only"]
    Server -->|embed| Assets["Templates + static<br/>(in the binary)"]
```

All templates and static assets (including Leaflet & HTMX) are embedded into the binary via
`//go:embed` – no separate frontend asset server or CDN is required. Core planning
and stored data work offline; map tiles, destination photos, geocoding, road routing
and AI features need network access to their respective providers.

## Quick start (Docker Compose)

Requires a running Docker daemon.

```bash
# Optional AI: inject the four required Azure identity variables at runtime (see below).
# recommended for production:
export CSRF_KEY=$(openssl rand -hex 32)

docker compose up --build
```

Then open <http://localhost:8080>

## Local development (without containers)

```bash
# 1) Configuration (optional — sensible defaults exist)
cp .env.example .env
set -a && source .env && set +a

# 2) Run — the SQLite file (DB_PATH, default ./vacation.db) and the
#    migrations are created automatically on startup.
make run     # or: go run ./cmd/server
```

More targets: `make help` (build, test, lint, sec, vuln, docker-build, docker-buildx, up, down).

## Configuration

### Weather (OpenWeatherMap)

Create an OpenWeatherMap account and activate an API key with access to the
**free 5-day / 3-hour forecast** (`/data/2.5/forecast`). One Call and paid
long-range products are not used. Inject `OPENWEATHER_API_KEY` into the server's
runtime environment and recreate the container. Never commit or expose the key
in browser URLs, screenshots or logs; Settings shows only whether it is configured.

In **Settings → Weather**, choose **Off / every 3 / 6 / 12 hours**, or select a trip
and click **Update weather now**. Automatic refresh is off initially. Enabling it
queues eligible locations immediately; the cadence and attempt timestamps survive
restarts. Only non-archived trips intersecting the next 120 hours are fetched.
Manual retries have a ten-minute per-location cooldown; the durable queue is
limited to 100 locations and one paced request at a time.
An OpenWeatherMap rate-limit response pauses all weather requests for one hour;
the pause survives restart and is shown in Settings.

The **Weather** tab covers every trip day. Future dates outside the five-day
forecast window show a calendar-day countdown until weather data are expected.
Availability is an estimate, not a guarantee of provider coverage.
The heading shows the saved data timestamp (a range when displayed locations have
different update times). Cards use labeled rain probability, rain, snow and wind
rows, followed by the covered forecast intervals; attribution sits below the cards.
Compact day tiles and both calendars use bundled, colored SVG weather symbols;
icons require no external service. Daily and weekly calendars show the symbol,
temperature range and maximum rain probability above the planner, without a place
name in the normal text. The location and detailed forecast remain in the tooltip;
missing forecasts and errors stay explicit. Both calendars share the countdown.
Locations follow the booked accommodation dates in the
calendar timezone, including both accommodations on transfer days. Without a
booked accommodation on a day, the saved trip destination is the normal weather
location and is shown once, without a fallback label. A booked accommodation with
missing coordinates uses the trip destination instead: the heading names that
actual forecast location, while a separate notice identifies the unlocated stay.
Missing coordinates are never invented.

Identical coordinates share a SQLite forecast. Page loads and status polling
only read this cache, never call OpenWeatherMap. Failed refreshes retain the last
successful values with an error and timestamp; forecasts older than six hours
are marked stale. Past saved forecasts are predictions, not observed history.
Displayed temperature ranges and rain/snow totals cover only the available
three-hour forecast intervals. Rain probability is the highest interval value,
and the weather symbol represents the forecast nearest noon. Values are grouped
by the application's configured calendar timezone, not inferred local time.

![Weather forecast](https://daknoblo.github.io/VacationPlanner/screenshots/en/weather.png)

AI is optional and uses **Microsoft Foundry identity authentication only**. Leave all five
AI variables empty to disable it, or supply the four required values below. `CSRF_KEY` is
required in production. Non-secret settings are stored in SQLite;
credentials are supplied only through the runtime environment.

| Variable         | Default         | Description                                                              |
| ---------------- | --------------- | ----------------------------------------------------------------------- |
| `AZURE_RESOURCE_ID` | –           | Full Cognitive Services **account** resource ID; anchor of the discovery (its resource group is searched for further accounts); required in identity mode. |
| `AZURE_TENANT_ID` | –             | Entra tenant ID; required in identity mode. |
| `AZURE_CLIENT_ID` | –             | Application/client ID, **not** the service-principal object ID; required in identity mode. |
| `AZURE_CLIENT_SECRET` | –         | Service-principal secret, runtime injection only; required in identity mode. |
| `AZURE_IMAGE_RESOURCE_ID` | –     | Optional separate account (and resource group) for read-only inventory; no image generation is implemented. |
| `GEOCODER_API_KEY` | –             | Optional key for a Photon/Nominatim-compatible geocoder. Base URL in **Settings**. |
| `ROUTER_API_KEY` | –               | Optional OpenRouteService key for driving time/distance between stops. Base URL in **Settings**. |
| `OPENWEATHER_API_KEY` | – | Optional server-only key for OpenWeatherMap's free five-day forecast. Refresh cadence in **Settings → Weather**. |
| `CSRF_KEY`       | ephemeral (dev) | Hex 32-byte HMAC key that signs CSRF tokens. **Set in production** so tokens survive restarts/instances. |
| `APP_ENV`        | `development`   | `production` enables JSON logs, HSTS, secure cookies.                    |
| `HTTP_ADDR`      | `:8080`         | Listen address.                                                         |
| `DB_PATH`        | `vacation.db`   | SQLite database file path (created if missing).                         |

### Microsoft Foundry / Azure OpenAI

Supplying any of `AZURE_RESOURCE_ID`, `AZURE_IMAGE_RESOURCE_ID`, `AZURE_TENANT_ID`,
`AZURE_CLIENT_ID` or `AZURE_CLIENT_SECRET` requires the complete four-field identity
configuration. Incomplete or invalid identity configuration fails clearly; it never silently
uses API keys, an Azure CLI login, managed identity or a developer account instead.
When AI is disabled, Settings shows only the four required environment-variable names and
setup information, not a manual connection form.

The integration follows [ai-ui **v1.2.1**](https://github.com/daknoblo/ai-ui/tree/v1.2.1),
adapted to this application's existing Go architecture and **text-only** recommendations.
It connects directly from the backend to Azure; no AI proxy or Azure CLI in the container is
needed. The official Azure Identity SDK uses an explicit, reused `ClientSecretCredential`.
ARM discovery requests use `https://management.azure.com/.default`; inference uses
`https://cognitiveservices.azure.com/.default`. The SDK refreshes tokens in memory.
Inference sends Bearer authentication, never an `api-key` header in this mode.
Credentials and tokens never reach the browser.

Use a complete **account** ID, not a Foundry project URL, project name or deployment ID:

```text
/subscriptions/<subscription-id>/resourceGroups/<resource-group>/providers/Microsoft.CognitiveServices/accounts/<account-name>
```

1. Inject the four required variables at runtime and start/recreate the container.
2. Identity mode starts **one background metadata refresh at startup** after the server is
   wired, without blocking HTTP startup or generating content. It is canceled and joined
   before SQLite closes on shutdown. Use **Settings → Refresh discovery** for subsequent
   explicit refreshes. Both paths read ARM metadata only: they never invoke a model,
   enumerate every subscription, retrieve keys or create Azure resources. Opening Settings
   (GET) and healthchecks themselves never call Azure. Startup refreshes, like manual
   refreshes, never automatically select or change a saved deployment.
   While startup discovery is running, the AI settings section updates automatically
   from local status; status polling does not trigger additional Azure requests.
3. Settings displays the **actual discovered endpoints and status read-only**. Choose an
   actual compatible chat deployment from the **select list**, which offers the compatible
   deployments of every discovered account as "deployment · account". A changed
   selection is saved and checked automatically.
   A deployment alias such as `<text-deployment-name>` is not the canonical model name.
4. The automatic check (or an explicit recheck) makes **one** inference request with
   `max_completion_tokens=256`, with no automatic retry, and **can incur token charges**.
   Repeated submissions of the same selected deployment do not generate another automatic
   check. Discovery success alone does not prove inference
   access. Foundry recommendations use an `8192` completion-token budget.
   A reasoning model may exhaust the small probe budget before producing visible text;
   that is reported as no text response, not as proof of invalid credentials.

The chat deployment choice is stored **only in SQLite, per configured main account**, keyed by
its hashed resource ID. It records the **account together with the deployment name**
(`<account resource ID>/deployments/<name>`), because the same name can exist in several
accounts. A selection saved by an earlier version (a bare deployment name) keeps working: it
resolves to the main account if that carries the name, otherwise to the single account that
does (an ambiguous name must be selected again), and is rewritten to the qualified form after
the next discovery. Refreshes and cache loads never choose or replace a saved
deployment automatically; an invalid saved choice remains visible and must be corrected
explicitly. Saving an unknown or incompatible deployment is rejected. There are no manual
endpoint, model, API-version, API-key or environment-override controls.

ARM account/deployment discovery is pinned to the documented **2024-10-01** API.
Inference uses **OpenAI v1 only**, appending `/chat/completions` to the automatically resolved
v1 base URL, with the actual deployment name in `model` and **no dated `api-version`**.
The endpoint is derived from validated ARM account endpoint metadata at startup and refresh,
including applicable named endpoint metadata. Resolution deterministically prefers the
matching OpenAI API endpoint among aliases belonging to the same account. No account hostname
is hard-coded, and operators do not need to supply an endpoint manually. Base URLs must be
HTTPS, unambiguous, free of embedded credentials/query/fragment, and attributable to the
configured account. A generic `cognitiveservices.azure.com` root alone is not proof of an
OpenAI inference route; supported account metadata must establish it. Missing or invalid
metadata produces a diagnostic, not an invented endpoint or trust in a foreign host.
Unknown or incompatible model protocols are shown with a reason rather than made selectable.
A global Models API listing is not treated as proof of a deployed or usable model.
The text adapter recognizes a reviewed set of GPT-4o/4.1, GPT-5 text variants,
GPT-6 Astra, GPT-chat-latest and o-series models from the
[official model capabilities](https://learn.microsoft.com/en-us/azure/foundry/foundry-models/concepts/models-sold-directly-by-azure).
It excludes legacy models with incompatible message/output limits, Codex/pro-only APIs,
audio, realtime and unknown future names. Canonical model metadata and deployment
capabilities must both be compatible; a deployment alias cannot bypass this.
Reasoning models omit `temperature`; tool use is not needed by this application.

### Deployments across the whole resource group

Like [ai-ui](https://github.com/daknoblo/ai-ui), discovery is not limited to
`AZURE_RESOURCE_ID`. That account stays the anchor (the same four variables, nothing new to
configure); additionally the ARM *Accounts – List By Resource Group* operation lists the
Cognitive Services accounts of its resource group, and of the `AZURE_IMAGE_RESOURCE_ID`
group if that differs. Accounts of kind **OpenAI** and **AIServices** are inventoried; other
kinds (for example Document Intelligence) are ignored. Deployments added later in other
accounts or regions therefore appear after the next refresh without reconfiguration.

- Each account has its own endpoint, derived from its own validated ARM metadata with the
  rules above, and its own cached catalog, status and errors.
- **Inference goes to the endpoint of the account that hosts the selected deployment**, with
  the Cognitive Services token scope. Before a token is requested, the target must match
  the verified, cached catalog of a discovered account of the configured groups; endpoints
  are never taken from the browser or from unverified metadata.
- Discovery runs at most **four accounts in parallel**, 20 seconds per account, 40 seconds for
  the group stage, with retries only for transient ARM errors. Pagination links are followed
  only on the exact same `management.azure.com` path, so the bearer token never reaches
  another host or operation. At most 256 accounts are considered.
- Failures never abort the refresh as a whole: if the group cannot be listed (typically
  missing **Reader on the resource group**), the configured account and previously discovered
  accounts stay usable and Settings shows a warning; if one account fails, its last good
  catalog is kept (marked stale) and the other accounts are unaffected.
- Newly found accounts are inventory only; nothing is selected automatically.

**Roles for the service principal:** **Reader on the resource group** (to list its accounts)
plus **Cognitive Services OpenAI User** on every account used for chat. Without Reader on the
group, only the accounts configured through `AZURE_RESOURCE_ID` / `AZURE_IMAGE_RESOURCE_ID`
are used, with a warning in Settings.

`AZURE_IMAGE_RESOURCE_ID` optionally reads a **separate account's inventory only**. It uses
the same identity, but independent metadata/cache/error state; equal deployment names in two
accounts are not interchangeable. Accounts may be in different resource groups/subscriptions
if accessible to that identity in the configured tenant. Empty or identical image resource
IDs do not create a second account binding. Image-account failures do not invalidate the main
account, and neither account silently substitutes for the other. There are no image-generation
requests, image deployment selectors or additional image credentials.

### Cloud Shell: inspect first, grant only with consent

The following **Azure Cloud Shell Bash** commands were checked against the official CLI and
role documentation linked below, not executed against your tenant. Replace placeholders;
use the operator's authorized tenant/subscription. The first block is read-only:

```bash
SUBSCRIPTION_ID='<subscription-id>'
RESOURCE_GROUP='<resource-group>'
ACCOUNT_NAME='<account-name>'
CLIENT_ID='<application-client-id>'
ACCOUNT_RESOURCE_ID="/subscriptions/$SUBSCRIPTION_ID/resourceGroups/$RESOURCE_GROUP/providers/Microsoft.CognitiveServices/accounts/$ACCOUNT_NAME"

az cognitiveservices account list --subscription "$SUBSCRIPTION_ID" \
  --query "[?kind=='OpenAI' || kind=='AIServices'].{name:name,group:resourceGroup,id:id,kind:kind}" \
  --output table
az cognitiveservices account deployment list --subscription "$SUBSCRIPTION_ID" \
  --resource-group "$RESOURCE_GROUP" --name "$ACCOUNT_NAME" \
  --query "[].{deployment:name,model:properties.model.name,version:properties.model.version,state:properties.provisioningState}" \
  --output table
OBJECT_ID="$(az ad sp show --id "$CLIENT_ID" --query id --output tsv)"
az role definition list --name 'Cognitive Services OpenAI User' \
  --query "[].permissions" --output json
```

The built-in **Cognitive Services OpenAI User** role currently includes
`Microsoft.CognitiveServices/*/read` (including account/deployment ARM reads) and the
OpenAI chat-completions data action. Reading **one** account therefore needs no extra Reader,
but **finding the other accounts of the resource group does**: assign Reader at the resource
group scope (shown below). Verify the live definition above and effective account permissions before changing anything.
The application needs neither subscription-wide Contributor nor Owner.

**The next commands change cloud permissions and require deliberate operator consent and
permission to assign roles.** Use the SP **object ID** resolved above, never substitute the
client ID. Assign only at the explicit account scope:

```bash
test -n "$OBJECT_ID" && az role assignment create \
  --assignee-object-id "$OBJECT_ID" --assignee-principal-type ServicePrincipal \
  --role 'Cognitive Services OpenAI User' --scope "$ACCOUNT_RESOURCE_ID" --output none
```

To let the application find deployments in all accounts of the resource group, assign Reader at
the **resource group** scope (not the subscription), after checking tenant policy:

```bash
test -n "$OBJECT_ID" && az role assignment create \
  --assignee-object-id "$OBJECT_ID" --assignee-principal-type ServicePrincipal \
  --role Reader --scope "/subscriptions/$SUBSCRIPTION_ID/resourceGroups/$RESOURCE_GROUP" --output none
```

Only if inspection establishes missing ARM read access on a single account (for example with a
different custom inference role), and after checking tenant policy, may an operator instead
deliberately add:

```bash
test -n "$OBJECT_ID" && az role assignment create \
  --assignee-object-id "$OBJECT_ID" --assignee-principal-type ServicePrincipal \
  --role Reader --scope "$ACCOUNT_RESOURCE_ID" --output none
```

For a separate image account that is **only inventoried**, grant only its required ARM read
access at that account's exact scope (for example account-scoped Reader if not already
granted); do not grant inference rights merely for inventory. Never broaden to the subscription.
Role propagation can take several minutes. A 403 can also reflect network restrictions or
policy; do not automatically add roles to work around it.

**Optional new identity:** use your approved Entra/secret-manager provisioning workflow with a
unique application name, no default role assignments, and a **one-year secret lifetime only
if permitted by tenant policy** (otherwise use its shorter limit). The CLI's
`az ad sp create-for-rbac` supports `--years 1`, but returns a password. Creation is deliberately
deferred here rather than printing credentials or writing them to Cloud Shell storage/history,
logs, files or chat. Have an authorized operator transfer the secret directly through the
approved secret-management workflow and inject it at runtime, then use the narrow role
assignment above. Prefer separate identities per application/environment.

### Diagnostics, backups and rotation

- Settings separates configuration, cached metadata and inference verification. It displays
  unsupported deployments and safe diagnostics. Account-scoped discovery metadata, timestamps
  and sanitized error state live in the existing SQLite settings table. Failed refreshes
  preserve the last successful catalog **marked stale**, not as a successful rediscovery.
  Cached metadata is also marked stale after **24 hours**.
  Cached metadata or a saved choice is not evidence that access still works.
- Foundry inference allows at most **four concurrent calls**, rejects excess calls as busy,
  and never automatically retries them. Calls have a **90-second** timeout and **1 MiB**
  request/response limits. Discovery is bounded to **20 seconds per account**, within
  **45 seconds for the configured accounts plus 40 seconds for the resource-group stage**, with at most **100 pages / 10,000 deployments**, **4 MiB per response**
  and **16 MiB total per account**.
- For identity errors, check tenant/client IDs and secret expiry without displaying the
  secret. For 401/403, check identity, role scope, propagation and network policy. For
  deployment-not-found, check the selected alias and account, then explicitly refresh.
  Do not treat arbitrary 400/404 responses as a successful probe or blindly retry a
  costed request whose outcome is unknown.
- Provider error bodies are sanitized before new diagnostics are shown. HTTP redirects
  are forbidden for AI requests so credentials are
  not forwarded to another destination.
- `/healthz`, `/readyz` and the container healthcheck retain their existing local behavior:
  **no Azure calls, token acquisition or model charges**.
- Before upgrading, create and download a backup under **Settings → Backup & restore**.
  Keep the same persistent SQLite volume. The additive migration described below removes
  only obsolete AI configuration rows from the existing settings table.
  Backups include trips, attached documents, non-secret
  selections and discovery metadata, **not** runtime secrets or token caches. Treat backups
  as private data and never bundle secret-manager exports or environment dumps with them.
- Restore using the existing Settings restore workflow, re-inject runtime credentials
  separately, and review the restored selection against the currently configured account.
  Explicitly refresh and, if desired, run the costed text check. Restoring a cache does not
  authorize another resource or select a replacement deployment.
- Rotate by creating a replacement credential through the approved operator workflow,
  updating runtime secret injection, and **recreating the container**. An image rebuild is
  neither required nor a secret-delivery mechanism; restarting an existing container does
  not update its environment. Verify the new identity, then revoke the old credential.
  Do not expose secrets through shell tracing, environment dumps, rendered Compose output,
  debug logs, image build arguments or repository files. All Azure mutations remain explicit
  operator actions, never startup/healthcheck behavior.

### Breaking upgrade: identity-only AI

The trip-experience update additionally applies migration `0018_item_links.sql`
and `0019_cheatsheets.sql` to retain item references and cached travel vocabulary.
Automatic creation and custom translations add `0020_cheatsheet_jobs.sql` and
`0021_cheatsheet_custom_phrases.sql`. Job state and translations are included in
normal SQLite backups; no new environment variables are required.
Incremental phrase jobs and geographic region fields add migrations
`0022_cheatsheet_phrase_jobs.sql` and `0023_item_regions.sql`. Geography enrichment uses
the existing geocoder configuration, one worker, at most one request per second,
40 lookups per batch and a 90-second deadline. A five-minute cooldown avoids repeatedly
requesting unresolved places; the refresh action can explicitly continue a limited batch.
Automatic region labels use a consistent language; manual area names remain untouched.
Migration `0024_vacation_archive.sql` adds a default-off archive flag. Existing vacations
are not archived automatically; normal trip edits retain the manual archive state.
Back up before updating and keep the same database volume. Route views do not add
expense records. Existing costs without a payer remain visible until explicitly
assigned at the original booking.

The API-key provider mode and classic Azure inference adapter have been **removed**.
Generic OpenAI, Ollama, LocalAI and vLLM API-key configurations no longer enable AI.
The application no longer reads `VP_API_KEY`, `AZURE_ENDPOINT`, `AZURE_DEPLOYMENT`,
`AZURE_MODELS` or `AZURE_API_VERSION`; remove these obsolete variables from deployment
configuration. In particular, an old `AZURE_ENDPOINT` workaround is no longer needed:
the account's supported OpenAI endpoint is resolved automatically from validated ARM metadata.

Before upgrading, download a backup. Startup applies additive migration
`0017_remove_legacy_ai_settings.sql`, deleting **only** the obsolete `ai.base_url`, `ai.model`
and `ai.api_version` settings. Trips, attachments, saved Foundry deployment choices and
per-account discovery caches are preserved. Older backups remain restorable through the
existing workflow; migrations are reapplied, so restoring does not re-enable the removed
provider mode.

To use AI after upgrading, inject the four required identity variables, keep the same data
volume, and recreate the container. Review discovery status in Settings, explicitly select
a compatible deployment if none is saved; selection automatically checks it. Existing
saved Foundry choices are never automatically switched to a different deployment.

Verified references:
[ARM account GET](https://learn.microsoft.com/en-us/rest/api/aiservices/accountmanagement/accounts/get?view=rest-aiservices-accountmanagement-2024-10-01),
[ARM deployment list](https://learn.microsoft.com/en-us/rest/api/aiservices/accountmanagement/deployments/list?view=rest-aiservices-accountmanagement-2024-10-01),
[v1 API lifecycle](https://learn.microsoft.com/en-us/azure/foundry/openai/api-version-lifecycle),
[OpenAI User permissions](https://learn.microsoft.com/en-us/azure/role-based-access-control/built-in-roles/ai-machine-learning#cognitive-services-openai-user),
[deployment CLI](https://learn.microsoft.com/en-us/cli/azure/cognitiveservices/account/deployment?view=azure-cli-latest#az-cognitiveservices-account-deployment-list),
[service-principal CLI](https://learn.microsoft.com/en-us/cli/azure/ad/sp?view=azure-cli-latest),
[role assignment CLI](https://learn.microsoft.com/en-us/cli/azure/role/assignment?view=azure-cli-latest#az-role-assignment-create).

## Internationalization (i18n)

- The active language is resolved per request from the `lang` cookie, then the `Accept-Language`
  header, then the default (`en`).
- Users switch languages under **Settings** (`/settings`); the choice is stored in the `lang` cookie.
- Translations live in [internal/i18n/messages.go](internal/i18n/messages.go). To add a language,
  add a `Lang` constant plus a catalog map — a unit test enforces that every locale defines exactly
  the same keys as the English fallback.

## Security

- **CSRF**: stateless, HMAC-signed double-submit token; mandatory for all state-changing requests
  (`POST/PUT/PATCH/DELETE`).
- **Security headers**: strict `Content-Security-Policy` (self-hosted scripts/styles, only OSM tiles
  are external), `X-Content-Type-Options`, `X-Frame-Options: DENY`, `Referrer-Policy`, COOP/CORP,
  `Permissions-Policy`, HSTS (in production).
- **Robustness**: per-IP rate limiting, request body limit, timeouts, graceful shutdown.
- **Container**: distroless, non-root, static binary, no shell.
- **Output escaping**: `html/template` escapes automatically — AI-generated content is never
  rendered as raw HTML (mitigating XSS / prompt-injection impact).

> Note: there is no authentication (yet). Run the app behind a TLS reverse proxy / ingress and add
> access control if needed.

## Testing & quality

```bash
go test -race ./...     # unit tests incl. template rendering, i18n, CSRF, AI parsing
golangci-lint run       # linter suite (incl. gosec, misspell)
govulncheck ./...        # known vulnerabilities in dependencies
gofmt -l .              # formatting check
```

### Regenerating documentation, demo and screenshots

The application still requires **no Node.js runtime or frontend build**. Node.js 22+
and Playwright are development/CI tools used only to verify the static demo and
capture documentation images. The exporter does not load the application's
environment configuration or open its database.
The tooling's `.npmrc` pins the public npm registry so lockfile updates and
Dependabot do not inherit a developer's private registry.

```bash
make demo                           # current templates + README -> dist/
npm ci --prefix tools/screenshots
cd tools/screenshots
npx --no-install playwright install chromium
cd ../..
make screenshots                    # regenerate, validate, capture EN/DE
```

`make demo VERSION=v2.5.0` sets the displayed source label explicitly; it does not
check out or recreate that release's UI. By default the current Git description
(including uncommitted changes) is used. Open `dist/index.html` through a static
HTTP server to browse the generated site. The screenshot command starts and stops
its own loopback-only server on an available port.

Screenshots cover the dashboard/archive, overview, travel, accommodation, day/week
planners, ideas, budget, Cheatsheet, settings, About and mobile layouts, in both
languages. The capture validates project-subpath links, accommodation markers,
combined vocabulary rows and read-only controls. Browser errors, broken requests,
unexpected external requests or mobile overflow fail the build, preventing a bad
site from replacing the published version. Image metadata is written to
`dist/screenshots/manifest.json`. If needed, use `PLAYWRIGHT_CHANNEL=chrome` or
`PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH` to select an already installed browser.

## CI/CD (GitHub Actions)

- **CI** (`ci.yml`): formatting, `go vet`, build, tests (race + coverage), golangci-lint,
  govulncheck (gosec runs inside golangci-lint), Trivy filesystem scan.
- **CodeQL** (`codeql.yml`): static security analysis.
- **Docker** (`docker-publish.yml`): multi-arch (`amd64` + `arm64`) build & push to GHCR with SBOM +
  provenance, followed by a Trivy image scan.
- **Pages** (`pages.yml`): render the real UI with example data, generate documentation
  from README, capture and verify English/German screenshots, then publish one static
  artifact. Only `main` deploys; pull requests cannot publish. GitHub Pages must use
  **GitHub Actions** as its source. The workflow can also be started manually.
- **Dependabot**: weekly updates for Go modules, GitHub Actions, Docker and the
  build-only screenshot tools.

Actions are pinned to version tags (e.g. `@v4`), which track the latest release within that major.

## Project structure

```
cmd/server/            main + health-probe subcommand
cmd/demo/              static demo/documentation exporter (build-only)
internal/
  ai/                  Foundry-backed text recommendations and suggestions
  applog/              structured logging + runtime level + in-memory log ring
  config/              env configuration & logger
  destimg/             destination image lookup/proxy (Wikipedia)
  demo/                read-only static export, sample illustrations and site assets
  foundry/             explicit Azure identity, ARM discovery/catalog cache, guarded inference
  geo/                 server-proxied geocoding (Photon/Nominatim)
  i18n/                translation catalog (en/de) + resolver
  ical/                iCal (.ics) itinerary export
  models/              domain types
  pdf/                 server-generated PDF itinerary
  route/               driving distance/duration (OpenRouteService + Haversine)
  server/              routing, middleware, CSRF, rendering, handlers
  store/               SQLite store, backups + embedded migrations
  version/             build version
web/
  templates/           layout, pages, partials
  static/              CSS, JS, vendored Leaflet/HTMX
tools/screenshots/     isolated Playwright capture/validation tooling
.github/workflows/     CI, CodeQL, Docker, documentation/demo Pages deployment
Dockerfile             multi-stage, multi-arch, distroless
docker-compose.yml     app + SQLite volume
```

## License

Released under the [MIT License](LICENSE).