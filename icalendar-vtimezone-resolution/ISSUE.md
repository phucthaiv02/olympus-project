# A TZID'd DATE-TIME resolves to a different instant depending on the timezone provider and on whether the zone comes from a VTIMEZONE

## What I am trying to do

I read calendars from many producers (Outlook, vzic/tzurl-style VTIMEZONEs, Google). Some use Olson TZIDs, others ship their own
`VTIMEZONE` with a custom TZID. I need `event.start` to be the instant that RFC 5545 defines, no matter whether I call
`icalendar.use_zoneinfo()` or `icalendar.use_pytz()`, and no matter whether the zone is an Olson zone or a `VTIMEZONE` in the file.

## Example (pinned 452c298, every TZID unique so the TZP cache does not interfere)

VTIMEZONE `Custom/East` (east of UTC):

```
BEGIN:DAYLIGHT
DTSTART:20000326T020000
RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=-1SU;UNTIL=20050327T010000Z
TZOFFSETFROM:+0100
TZOFFSETTO:+0200
TZNAME:S1
END:DAYLIGHT
BEGIN:STANDARD
DTSTART:20001029T030000
RRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU
TZOFFSETFROM:+0200
TZOFFSETTO:+0100
TZNAME:W
END:STANDARD
BEGIN:DAYLIGHT
DTSTART:20060326T020000
RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=-1SU
TZOFFSETFROM:+0100
TZOFFSETTO:+0200
TZNAME:S2
END:DAYLIGHT
```

| DTSTART;TZID=... | RFC 5545 | zoneinfo | pytz |
|---|---|---|---|
| Custom/East 20050715T120000 (last onset 2005-03-27 02:00 local = 01:00Z = UNTIL, inclusive) | +02:00 | +01:00 | +02:00 |
| Custom/East 20101031T023000 (occurs twice) | +02:00 (first occurrence) | +02:00 | +01:00 |
| Custom/East 20100328T023000 (does not occur) | +01:00 (offset before the gap) | +02:00 | +01:00 |
| Olson America/New_York 20071104T013000 (RFC's own example) | -04:00 | -04:00 | -05:00 |
| custom STANDARD with RRULE **and** `RDATE:20210701T030000`, 20210715T120000 | +01:00 | +01:00 | +02:00 (RDATE ignored) |

The same holds for VTIMEZONEs that icalendar writes itself: `Timezone.from_tzid("Europe/Berlin")` writes the spring
onsets as `03:00` with `TZOFFSETFROM:+0100`, which RFC 5545 reads as 02:00Z instead of 01:00Z (the onset is the local
time before the change). Clients that read the file by the RFC are one hour off on that day.

## Expected

* RFC 5545 §3.3.5: a local time that occurs twice is the first occurrence; a local time that does not occur uses the
  UTC offset before the gap (the same as PEP 495 `fold=0`).
* RFC 5545 §3.6.5: the onsets of an observance are DTSTART plus every RRULE and RDATE instance; DTSTART and RDATE are
  local times in TZOFFSETFROM; RRULE `UNTIL` is UTC and inclusive.
* Both providers, and Olson vs. VTIMEZONE zones, give the same instant; `astimezone()` round trips and sets `fold`
  like `zoneinfo`; pickling keeps the instant; generated VTIMEZONEs follow the same rule.
