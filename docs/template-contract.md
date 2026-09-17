# Template data contract — foundation draft

These are the values the current templates read. They describe presentation
data, not API JSON types or required Go struct names. Spiros, Kostis, and Aris
should review them before treating the foundation as frozen.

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
| `Stats` | Optional items with `Value` and `Label` for the hero |
| `ResultCount` | Number of artists in the current result |
| `Artists` | Result cards with `ID`, `Name`, `ImageURL`, `CreationYear`, `MemberCount`, and display-ready `FirstAlbum` |
| `Filters` | Current optional year values: `CreationMin`, `CreationMax`, `AlbumMin`, `AlbumMax`; empty string means unset |
| `MemberOptions` | Items with `Value`, `Label`, and `Selected` |
| `LocationOptions` | Items with `Value`, `Label`, and `Selected` |
| `ActiveFilters` | Display labels for applied criteria |
| `HasActiveCriteria` | Whether the page should show its reset link |

The search form submits to `/search`. Optional year inputs remain empty when
unset; the query parser must treat an empty submitted value as no bound. The
`locsearch` input is only for narrowing visible location choices in the dialog
and is intentionally not submitted.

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
