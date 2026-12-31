#!/usr/bin/env python3
"""Write pkg/workdays/holidays.tab: the public holidays of each country.

The dates come from the Python package holidays (MIT, github.com/vacanza/holidays).
Run it once a year, or when a country changes its holidays:

    pip install holidays
    python3 tools/holidaydata/generate.py > pkg/workdays/holidays.tab

The file has a block for each country and region:

    =NL sat sun           the code and the days of the weekend, then "until 2035"
                          when the package has no holidays after that year
    0101 New Year's Day   the same day in every year
    0427:20-24,26 Name    the same day, in these years (2020 to 2024 and 2026)
    20:0413,21:0405 Name  another day in each year
    +25:0126,25:0208      weekend days that are working days

A region has only what differs from its country: a line that starts with - is
a holiday of the country that the region does not have.
"""
import re
import sys
from collections import defaultdict

import holidays

FIRST, LAST = 2020, 2040
DAYS = ["mon", "tue", "wed", "thu", "fri", "sat", "sun"]


def english(country, region=None):
    kinds = getattr(holidays, country)
    language = next((x for x in ("en_US", "en") if x in kinds.supported_languages), None)
    return holidays.country_holidays(country, subdiv=region, years=range(FIRST, LAST + 1), language=language)


def ranges(years):
    out = []
    for year in sorted(years):
        if out and out[-1][1] == year - 1:
            out[-1][1] = year
        else:
            out.append([year, year])
    return ",".join(f"{a:02}" if a == b else f"{a:02}-{b:02}" for a, b in out)


def lines(days, sign=""):
    """One line for each holiday: on a fixed day, or on a day of each year."""
    names = defaultdict(list)
    for day, name in days:
        names[name].append(day)
    out = []
    for name, dates in names.items():
        by_day = defaultdict(list)
        for day in dates:
            by_day[day.strftime("%m%d")].append(day.year % 100)
        fixed = []
        for text, years in sorted(by_day.items()):
            always = len(years) == LAST - FIRST + 1
            fixed.append(f"{sign}{text} {name}" if always else f"{sign}{text}:{ranges(years)} {name}")
        moving = ",".join(day.strftime("%y:%m%d") for day in sorted(dates))
        out += fixed if len(fixed) < 4 else [f"{sign}{moving} {name}"]
    return sorted(out)


def clean(found):
    return {(day, " ".join(name.split())) for day, name in found.items()}


def main():
    print(f"# Public holidays {FIRST} to {LAST}, from holidays {holidays.__version__} (MIT, github.com/vacanza/holidays).")
    print("# License: holidays.LICENSE. Written by tools/holidaydata/generate.py: do not edit.")
    for country, regions in sorted(holidays.list_supported_countries(include_aliases=False).items()):
        found = english(country)
        nation = clean(found)
        last = min(LAST, found.end_year)
        years = [] if last == LAST else [f"until {last}"]
        print(f"={country}", *(DAYS[d] for d in sorted(found.weekend)), *years)
        print(*lines(nation), sep="\n") if nation else None
        extra = sorted(d for d in getattr(found, "weekend_workdays", ()) if FIRST <= d.year <= LAST)
        if extra:
            print("+" + ",".join(d.strftime("%y:%m%d") for d in extra))
        for region in sorted(r for r in regions if re.fullmatch("[A-Z0-9]{1,3}", r)):
            own = clean(english(country, region))
            changed = lines(nation - own, "-") + lines(own - nation)
            print(f"={country}-{region}")
            if changed:
                print(*changed, sep="\n")


if __name__ == "__main__":
    sys.exit(main())
