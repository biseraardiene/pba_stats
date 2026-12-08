# PBA Game Statistics — Product and Technical Design

## 1. Overview

PBA Game Statistics is a browser-based application for exploring Philippine
Basketball Association (PBA) games and their statistics. It should make it
easy for fans to find a game, understand its result, and inspect team and
player performance without needing to navigate raw data.

This document describes the initial product direction and a practical MVP.
The data provider, update cadence, and technology stack are not yet selected;
recommendations that depend on those choices are called out below.

## 2. Goals and non-goals

### Goals

- Browse games by season, conference, date, and team.
- View game results and available team and player box-score statistics.
- Make comparisons and trends understandable with clear tables and
  lightweight visualizations.
- Work well on desktop and mobile browsers, with accessible controls and
  readable data displays.
- Keep statistics traceable to their source and communicate when data is
  incomplete or delayed.

### Initial non-goals

- Live play-by-play, betting, fantasy recommendations, or predictions.
- User accounts, comments, and social features.
- Maintaining an independent authoritative PBA data feed.
- Advanced statistical models that require data not supplied by the chosen
  source.

## 3. Users and primary tasks

The initial audience is PBA fans who want to:

1. Find a past or recent game.
2. Check the final score and game context.
3. See which players contributed and how teams compared.
4. Compare a player's or team's performance across games, where the available
   data supports it.

The interface should also remain useful to casual visitors: use familiar
basketball terminology, explain unfamiliar metrics, and avoid requiring users
to understand the data model.

## 4. MVP experience

### Games

- A games page with season/conference and date filters.
- A list of games showing date, teams, final score, and game status.
- Clear empty, loading, and data-unavailable states.
- A game detail page reachable from each result.

### Game detail

- Game date, conference/season context, teams, and final score.
- Team comparison and box-score tables for the fields available from the
  selected data source.
- Player names, teams, and statistics presented consistently.
- Sorting on useful table columns, with sensible defaults.
- Source attribution and, when available, the time the data was last updated.

### Later enhancements

- Team and player profile pages.
- Season and conference standings.
- Search and richer filters.
- Per-game trend charts and cross-season comparisons.
- Live scores, only if a reliable, licensed, sufficiently timely feed is
  available.

## 5. Information architecture

Suggested navigation:

- **Games** — browse and filter games.
- **Game details** — score, context, team comparison, and box scores.
- **Teams** — future team profiles and schedules.
- **Players** — future player profiles and game logs.

The MVP can launch with Games and Game details only. Do not expose navigation
to pages that are not implemented.

## 6. Data and domain model

Keep the application’s internal model independent of the provider's raw
format. A minimal model is:

- **Season**: provider-independent ID, display name, and optional date range.
- **Conference**: ID, name, and associated season.
- **Team**: stable ID, display name, and optional abbreviation.
- **Player**: stable ID and display name.
- **Game**: stable ID, season/conference, scheduled time, status, home and away
  teams, and final scores when available.
- **TeamGameStats**: game, team, and available aggregate statistics.
- **PlayerGameStats**: game, player, team, participation details, and available
  box-score statistics.
- **Data provenance**: source, retrieval/update time, and any known freshness
  or completeness information.

Use stable IDs rather than names as relationships; names and team affiliations
can change. Preserve provider IDs as source identifiers, but avoid making them
the public application IDs. Represent unavailable statistics as unavailable,
not as zero. Store time consistently (UTC internally, localized for display)
and distinguish scheduled, in-progress, completed, postponed, and cancelled
games when those states are available.

The exact statistical fields must follow the selected source. Common box-score
fields may include minutes, points, rebounds, assists, steals, blocks,
turnovers, and shooting totals, but the application must not imply a field is
official or complete unless the source supports it.

## 7. Data sourcing and ingestion

Selecting a lawful, dependable source is a prerequisite for implementation.
Evaluate, in order:

1. An official PBA feed or API with permitted display and retention rights.
2. A licensed sports-data provider that covers the PBA and supplies the
   required historical depth and fields.
3. A permitted manual or curated import for an initial static-data prototype.

Before adopting any source, confirm its terms allow the intended access,
storage, transformation, and public display. Do not assume that public
availability permits automated collection or republication. Avoid building
the product around undocumented endpoints or scraping without authorization.

Recommended ingestion flow:

1. Retrieve or import source data through a provider-specific adapter.
2. Validate required IDs, game/team relationships, data types, and score and
   stat consistency where possible.
3. Normalize into the internal model while retaining source identifiers and
   provenance.
4. Upsert records so repeated imports are safe; record failures and
   last-successful update time.
5. Serve normalized data to the web application through a stable API.

The ingestion schedule should reflect source terms and freshness guarantees.
For a historical MVP, scheduled batch imports are simpler than live polling.
Show the last successful update and surface ingestion failures operationally;
never present stale or missing data as current.

## 8. Application architecture

Use a small separation of responsibilities:

- **Web client**: routes, filters, responsive layouts, tables, and charts.
- **Application API**: query and filter normalized games and statistics;
  enforce validation and return explicit not-found or unavailable responses.
- **Data store**: persist seasons, teams, players, games, statistics, and
  provenance with appropriate unique constraints and indexes.
- **Ingestion adapter**: convert the chosen provider/import format to the
  internal model.

The client should not depend directly on a provider's API or credentials.
Keep provider-specific parsing out of UI code. The initial framework uses Go
and its standard library for the HTTP server and API, with a small embedded
browser page. A persistent database and hosting platform remain open until
the data provider and team constraints are known.

### Initial API shape

Exact routes may follow the chosen framework, but the application needs
equivalents of:

- `GET /games?season=&conference=&team=&date=`
- `GET /games/{gameId}`
- `GET /games/{gameId}/team-stats`
- `GET /games/{gameId}/player-stats`

List endpoints should support pagination and stable sorting. Responses should
include enough metadata to distinguish missing statistics from zero values
and to communicate update time and source where appropriate.

## 9. UX, accessibility, and presentation

- Prioritize responsive layouts; wide box scores may use horizontal scrolling
  on small screens, while keeping player/team identifiers visible where
  practical.
- Use semantic headings and tables with column headers; do not communicate
  results through color alone.
- Support keyboard navigation, visible focus, sufficient contrast, and
  accessible labels for filters and chart summaries.
- Format dates and numbers consistently, and label units/percentages.
- Keep visualizations supplementary: provide the underlying values in an
  accessible table or text summary.
- Explain abbreviations and derived metrics, and do not introduce derived
  statistics until their formula and inputs are verified.

## 10. Reliability, security, and operations

- Validate and constrain query parameters; use parameterized database
  operations.
- Keep provider credentials server-side and out of source control and browser
  bundles.
- Apply reasonable request limits and pagination to public endpoints.
- Log ingestion failures and data-validation errors without exposing secrets.
- Back up persisted data and document how to re-run an import.
- Monitor API and ingestion health, as well as data freshness.
- Respect source attribution and usage restrictions in both storage and UI.

## 11. Testing strategy

- Unit tests for normalization, validation, and calculations (if any).
- Ingestion tests using representative fixtures, including missing and
  malformed optional fields.
- API tests for filters, pagination, not-found behavior, and unavailable
  statistics.
- UI tests for the games list and game detail states.
- Accessibility checks for keyboard operation, table semantics, and contrast.
- A small end-to-end check that navigates from a filtered games list to a
  game detail page.

## 12. Delivery plan

1. **Resolve data access**: choose a provider or permitted import; document
   fields, terms, historical coverage, update cadence, and attribution.
2. **Build the data foundation**: define normalized entities, ingestion, and
   validation; import a small representative sample.
3. **Deliver the MVP**: implement the games list, filters, game detail, and
   box-score tables.
4. **Validate with users and data**: check correctness against the source,
   mobile usability, and accessibility.
5. **Expand deliberately**: add profiles, standings, charts, or live updates
   only when data quality and product value justify them.

## 13. Open decisions

- Which data source is authorized and sufficiently complete?
- What seasons and conferences are in the initial release?
- Which box-score fields and derived metrics are required?
- Is the first release historical/batch-updated or does it require live data?
- Which database, deployment environment, and operational owner are
  available?
- What attribution, retention, caching, and display restrictions apply?
- Which timezone should be the default for game dates and times?
