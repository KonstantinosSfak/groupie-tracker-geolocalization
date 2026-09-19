# Template data contract — Phase 0

These are the values the current templates read. They describe presentation
data, not API JSON types or required Go struct names. Spiros, Kostis, and Aris
agreed to freeze the Phase 0 contract on 2026-09-19. Later shared changes require
team review.

Each normal page is parsed separately with `base.html` and executed using the
named `base` template. The page supplies the named `content` template.
`internal-error.html` is parsed alone and executed as `internal-error`.

## Shared base

| Value | Meaning |
|---|---|
| `Title` | Optional page title prefix; the base adds the site name |

## Home

| Value | Meaning |
|---|---|
| `Query` | Current search text, preserved in the form |
| `Stats` | Hero statistics for the current result: shows, locations, countries, and bands, each with `Value` and `Label` |
| `ResultCount` | Number of artists in the current result |
| `Artists` | Result cards with `ID`, `Name`, `ImageURL`, `CreationYear`, and `MemberCount` |
| `YearBounds` | Full-catalogue slider limits: `CreationMin`, `CreationMax`, `AlbumMin`, `AlbumMax` |
| `Filters` | Current optional year values: `CreationMin`, `CreationMax`, `AlbumMin`, `AlbumMax`; empty string means unset |
| `MemberOptions` | Items with `Value`, `Label`, and `Selected` |
| `LocationOptions` | Items with `Value`, `Label`, and `Selected` |
| `ActiveFilters` | Display labels for applied criteria |
| `HasActiveCriteria` | Whether the page should show its reset link |

The search form submits to `/search`. The sliders always display a value:
their full-catalogue limits represent unset bounds. An unset slider has no
`name` attribute and is not submitted. An active bound retains its query
parameter name when the page renders. The later filter script uses each
slider's `data-query-name` to add or remove that name when the user moves a
handle. The `locsearch` input only narrows visible location choices in the
dialog and is intentionally not submitted.

## Artist

| Value | Meaning |
|---|---|
| `Artist` | Detail value with `Name`, `ImageURL`, `CreationYear`, display-ready `FirstAlbum`, `Members`, and `Concerts` |
| `Artist.Concerts` | Location groups with `Location` and display-ready `Dates` |
| `ShowCount` | Number of concert dates, not number of location groups |

Concert joining, date formatting, and show counting happen before rendering.
The template only displays prepared values.

## Client error

| Value | Meaning |
|---|---|
| `Status` | Actual HTTP status number |
| `Heading` | Safe visitor-facing title |
| `Message` | Safe visitor-facing explanation |

`internal-error.html` accepts no data, does not depend on the base, and never
displays the internal diagnostic.

## Browser behavior not yet implemented

The current templates provide stable hooks for suggestions and the filter
dialog. Opening and closing the dialog, focus management, typing suggestions,
location-option narrowing, and live value indicators belong to the later
JavaScript work. Server-rendered catalogue cards and ordinary GET search do not
depend on that JavaScript.
