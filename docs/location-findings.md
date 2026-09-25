# Location data findings — Task 03

Aris, 2026-09-25. Measured once against the live `/relation` collection with a
throwaway command that was removed after producing these numbers.

## What the data looks like

| Measurement | Value |
|---|---|
| Relations | 52 |
| Distinct location keys | 189 |
| Distinct countries | 47 |
| Total concert dates | 438 |
| Relations with no concerts | none |

Every key matched `place-country` exactly: one hyphen, lowercase letters,
digits, and underscores only. No key had zero or multiple hyphens, and no key
contained characters outside `[a-z0-9_-]`. The longest key is
`willemstad-netherlands_antilles` at 31 characters.

Because the shape is completely consistent, `strings.SplitN(key, "-", 2)` is
safe and no defensive handling of malformed keys is required for this dataset.
Validation still rejects an empty location at startup, as the PRD requires.

## Distribution

The keys are heavily concentrated. The largest countries are `usa` with 126
keys, `uk` with 23, `germany` with 19, and `brazil` with 17. Twenty-three
countries hold a single key each.

The most shared locations are `california-usa` with 13 artists, `london-uk`
with 10, and `new_york-usa` with 9.

## Decisions

### The location filter stays one flat list

189 checkboxes is a lot, but `home.html` already provides the `locsearch` input
that narrows the visible options as the visitor types. That solves the size
problem without changing the frozen template. The rendered markup is roughly
15 KB, which does not justify restructuring an agreed contract.

Options are ordered by country and then by place, so the 126 United States
locations form one block instead of being scattered through an alphabetical
list of labels.

### Labels need a second country exception

`locationLabel` currently uppercases only `usa`. `uk` covers 23 locations — the
second largest country in the dataset — and currently renders as "Uk". The
remaining 45 countries are correct with per-word capitalisation:
`united_arab_emirates` becomes "United Arab Emirates", `new_zealand` becomes
"New Zealand".

### Search must match four forms per location

The audit scripts search for the raw key (`london-uk`), a bare country
(`Japan`), and a readable label (`Texas, USA`). Each location therefore
contributes a normalised set containing:

- the raw key — `london-uk`
- the readable label — `London, UK`
- the place alone — `London`
- the country alone — `UK`

Matching is case-insensitive and applies to the normalised forms.

### Suggestions display readable labels

A location suggestion shows `Saitama, Japan` rather than `saitama-japan`. This
keeps suggestions consistent with the artist page and the filter dialog, and
still satisfies the audit check that typing "Japan" surfaces the three Japanese
locations.