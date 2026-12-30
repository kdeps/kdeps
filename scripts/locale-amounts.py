#!/usr/bin/env python3
# Adds money, percent, short numbers, relative times and duration units to
# pkg/locale/languages/*.json, and writes pkg/amount/currencies.json, from the
# Unicode CLDR data (https://cldr.unicode.org, Unicode License V3).
#
# usage: scripts/locale-amounts.py CLDR_DIR KDEPS_DIR
#
# CLDR_DIR holds the unpacked npm packages cldr-numbers-full, cldr-dates-full,
# cldr-units-full and cldr-core, each in a folder <name>-<version>:
#   for p in cldr-numbers-full cldr-dates-full cldr-units-full cldr-core; do
#     npm pack $p && mkdir $p-49.1.0 && tar xzf $p-49.1.0.tgz -C $p-49.1.0; done
# A second run gives the same files.
import glob, json, os, re, sys
cldr, repo = sys.argv[1], sys.argv[2]
def pkg(name): return glob.glob(f"{cldr}/{name}-*/package")[0]
def main(name, code, file):
    return json.load(open(f"{pkg(name)}/main/{code}/{file}.json"))["main"][code]
UNITS = ["year", "month", "week", "day", "hour", "minute", "second"]
MAJOR = ("USD EUR GBP JPY CNY INR CAD AUD NZD CHF SEK NOK DKK PLN CZK HUF RON BGN TRY RUB UAH BRL MXN ARS CLP COP "
         "PEN ZAR EGP NGN KES ILS AED SAR KRW TWD HKD SGD THB VND IDR MYR PHP PKR BDT ISK").split()
def forms(d, prefix):
    out = {k[len(prefix):]: v for k, v in d.items() if k.startswith(prefix)}
    return {k: v for k, v in out.items() if k == "other" or v != out.get("other")}
def affix(pattern, sign):
    p = pattern.split(";")[0]
    p = re.sub(r"[#,0.]+", "#", p).replace("\u200e", "").replace("\u200f", "").replace("\u061c", "")
    return p.replace("¤", "$") if sign == "¤" else p
en_cur = main("cldr-numbers-full", "en", "currencies")["numbers"]["currencies"]
frac = json.load(open(f"{pkg('cldr-core')}/supplemental/currencyData.json"))["supplemental"]["currencyData"]["fractions"]
table = {}
for code, c in sorted(en_cur.items()):
    digits = int(frac.get(code, frac["DEFAULT"])["_digits"])
    table[code] = [c.get("symbol", code), c.get("symbol-alt-narrow", c.get("symbol", code)), digits]
os.makedirs(f"{repo}/pkg/amount", exist_ok=True)
with open(f"{repo}/pkg/amount/currencies.json", "w") as f:
    f.write("{\n" + ",\n".join(f'  "{k}": {json.dumps(v, ensure_ascii=False)}' for k, v in table.items()) + "\n}\n")
for path in sorted(glob.glob(f"{repo}/pkg/locale/languages/*.json")):
    code = os.path.basename(path)[:-5]
    src = code if os.path.isdir(f"{pkg('cldr-numbers-full')}/main/{code}") else code.split("-")[0]
    num = main("cldr-numbers-full", src, "numbers")["numbers"]
    add = {}
    add["money"] = affix(num["currencyFormats-numberSystem-latn"]["standard"], "¤")
    add["percent"] = affix(num["percentFormats-numberSystem-latn"]["standard"], "%")
    cur = main("cldr-numbers-full", src, "currencies")["numbers"]["currencies"]
    add["symbols"] = {c: cur[c]["symbol"] for c in MAJOR if cur.get(c, {}).get("symbol", c) != table[c][0]}
    short = num["decimalFormats-numberSystem-latn"]["short"]["decimalFormat"]
    add["compact"] = [short.get(f"1{'0'*z}-count-other", "0").replace("'", "") for z in range(3, 15)]
    fields = main("cldr-dates-full", src, "dateFields")["dates"]["fields"]
    rel = {"now": fields["second"]["relative-type-0"], "past": {}, "future": {}}
    for u in UNITS:
        for way in ("past", "future"):
            rel[way][u] = forms(fields[u][f"relativeTime-type-{way}"], "relativeTimePattern-count-")
    add["relative"] = rel
    units = main("cldr-units-full", src, "units")["units"]
    add["durations"] = {w: {u: forms(units[w][f"duration-{u}"], "unitPattern-count-")
                            for u in UNITS + ["millisecond"]} for w in ("long", "short", "narrow")}
    text = open(path).read()
    json.loads(text)
    cut = text.find(',\n  "money": ')  # the lines of an earlier run
    body = text[:cut] if cut >= 0 else text.rstrip().rstrip("}").rstrip()
    lines = [f'  "{k}": {json.dumps(v, ensure_ascii=False)}' for k, v in add.items()]
    open(path, "w").write(body + ",\n" + ",\n".join(lines) + "\n}\n")
    json.load(open(path))
print("ok")
