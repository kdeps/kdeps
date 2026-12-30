# Places, distances and addresses

An agent that finds the nearest shop, plans a delivery or takes an order works with places: a pair of coordinates, a distance, a country, a postal code, a postal address. People and other systems write these in many ways: `52°31′12″N 13°24′18″E`, a link of Google Maps, `Deutschland`, `sw1a1aa`. A model that works out a distance or checks a postal code itself often gets it wrong. kdeps does it in a step.

| You want | Write | Result |
|---|---|---|
| The distance between two places | [`distance('52.52, 13.405', '48.8566, 2.3522')`](#distances) | `877.465` (kilometres) |
| The places of a list that are closest | [`nearest(here, shops, 3)`](#the-nearest-places) | The three closest, each with its `distance` |
| Coordinates out of what a person typed or a map link | [`parseCoordinates(text).lat`](#coordinates), `.lon` | `52.52`, `13.405` |
| A link that shows a place on a map, or the route to it | [`mapLink(place)`](#map-links) | `https://www.openstreetmap.org/?mlat=52.52&mlon=13.405#map=16/52.52/13.405` |
| The name, the code, the money or the time zone of a country | [`country('Deutschland').code`](#countries), `.currency`, `.timezone` | `DE`, `EUR`, `Europe/Berlin` |
| To check a postal code and write it in its form | [`parsePostcode('sw1a1aa', 'GB').postcode`](#postal-codes) | `SW1A 1AA` |
| To check a postal address | [`checkAddress(record).valid`](#postal-addresses), `.reason` | `false`, `an address in DE needs a street and a postal code` |
| An address as its country writes it | [`formatAddress(record)`](#postal-addresses) | Lines in the right order |
| The coordinates of an address | [An `http_request` step to a geocoding service](#find-the-coordinates-of-an-address) | `lat` and `lon` |

The functions that start with `parse`, and `checkAddress` and `country`, never fail for a wrong text. They give `valid: false` and a `reason` that you can show to the person.

## A place

Every function that takes a place accepts it in three forms:

```yaml
'52.52, 13.405'                  # a text: every form that parseCoordinates reads
[52.52, 13.405]                  # a list: the latitude first, then the longitude
{lat: 52.52, lon: 13.405}        # a record
```

A record can also have `latitude` and `longitude`, or `lng` or `long`. A row of a database or a result of an API with such fields is a place as it is. A record with the place under `location`, `coordinates`, `position`, `geo` or `point` counts too, and so does a GeoJSON `Point` or `Feature`.

The latitude says how far north a place is (-90 to 90). The longitude says how far east (-180 to 180). South and west are below zero.

## Coordinates

`parseCoordinates(text)` reads a pair of coordinates as a person, a GPS or a map writes it.

```yaml
parseCoordinates('52.52, 13.405').text                    # 52.52, 13.405
parseCoordinates('52°31′12″N 13°24′18″E').text            # 52.52, 13.405
parseCoordinates('N 52 31.2 E 13 24.3').text              # 52.52, 13.405
parseCoordinates('13.405 E, 52.52 N').text                # 52.52, 13.405: the letters say which is which
parseCoordinates('geo:52.52,13.405').text                 # 52.52, 13.405
parseCoordinates('https://www.google.com/maps/place/Berlin/@52.5069704,13.2846501,11z').text
                                                          # 52.50697, 13.28465
```

It reads the address of a page of Google Maps, OpenStreetMap and Apple Maps when the address has the coordinates in it. A short link such as `maps.app.goo.gl/...` does not have them.

| Value | For `52°31′12″N 13°24′18″E` |
|---|---|
| `valid` | `true` |
| `reason` | `''`. For a text that is not a pair of coordinates: why |
| `lat` | `52.52`. `nil` when the text is not valid |
| `lon` | `13.405` |
| `text` | `52.52, 13.405`: the form to store |
| `dms` | `52°31′12″N 13°24′18″E`: degrees, minutes and seconds |

A pair without letters has the latitude first. When the first number is over 90, the pair is probably the other way around, and the `reason` says so:

```yaml
parseCoordinates('151.2, -33.8').reason
# the latitude 151.2 is over 90: the latitude comes first and the longitude second
```

`isCoordinates(value)` is true for a text, a list or a record that is a place.

## Distances

`distance(from, to)` gives the distance in kilometres between two places, as the crow flies. A third value gives the unit: `'km'`, `'m'`, `'mi'` (miles), `'nmi'` (nautical miles) or `'ft'`.

```yaml
distance('52.52, 13.405', '48.8566, 2.3522')              # 877.465
distance('52.52, 13.405', '48.8566, 2.3522', 'mi')        # 545.231
distance(get('shop'), get('customer'), 'm')               # two records with lat and lon
distance(52.52, 13.405, 48.8566, 2.3522)                  # four numbers work too
round(distance(get('a'), get('b')))                       # 877
```

The distance is over the surface of the earth in a straight line. It is right to about 0.5%. A road is longer: ask a routing service for the distance by road.

`bearing(from, to)` gives the direction in degrees: 0 is north, 90 east, 180 south and 270 west. `compass(degrees)` writes it as `N`, `NE`, `E`, `SE`, `S`, `SW`, `W` or `NW`.

```yaml
bearing('52.52, 13.405', '48.8566, 2.3522')               # 246.7
compass(bearing(get('here'), get('shop')))                # SW
```

## The nearest places

`nearest(place, list)` gives the records of a list in the order of their distance, the closest first. Each record gets a `distance`.

<div v-pre>

```yaml
# resources/near.yaml
actionId: near
validations:
  check:
    - isCoordinates(get('where'))
  error:
    code: 400
    message: "Give your place as coordinates: {{ parseCoordinates(get('where')).reason }}"
before:
  - "{{ set('shops', [{name: 'Mitte', lat: 52.52, lon: 13.405}, {name: 'Potsdam', lat: 52.3906, lon: 13.0645}, {name: 'Leipzig', lat: 51.3397, lon: 12.3731}]) }}"
apiResponse:
  response:
    shops: "{{ nearest(get('where'), get('shops'), {within: 50, count: 2}) }}"
```

</div>

For `where` of `52.5163, 13.3777` the answer is:

```json
{"shops": [
  {"name": "Mitte", "lat": 52.52, "lon": 13.405, "distance": 1.892},
  {"name": "Potsdam", "lat": 52.3906, "lon": 13.0645, "distance": 25.412}
]}
```

| Write | Result |
|---|---|
| `nearest(place, list)` | Every record that has a place, the closest first |
| `nearest(place, list, 3)` | The three closest |
| `nearest(place, list, {within: 50})` | The ones within 50 kilometres |
| `nearest(place, list, {within: 30, unit: 'mi', count: 5})` | At most five within 30 miles, with `distance` in miles |

A record without a place that kdeps can read is left out. The list can be the rows of a [`sql` step](/workflow/resources/sql) or the `data` of an [`http_request` step](/workflow/resources/http-client).

A table with many rows is faster when the database leaves out the rows that are far away. `bounds(place, radius)` gives the box on the map around a place, for two `BETWEEN` conditions:

<div v-pre>

```yaml
# resources/shops.yaml
actionId: shops
before:
  - set('box', bounds(get('where'), 50))
component:
  name: sql
  with:
    connectionName: main
    query: SELECT name, lat, lon FROM shops WHERE lat BETWEEN $1 AND $2 AND lon BETWEEN $3 AND $4
    params:
      - "{{ get('box').minLat }}"
      - "{{ get('box').maxLat }}"
      - "{{ get('box').minLon }}"
      - "{{ get('box').maxLon }}"
```

</div>

The corners of the box are further away than the radius, so give the rows to `nearest(place, rows, {within: 50})` after it.

## Map links

`mapLink(place)` gives the address of a map page that shows a place. The place is a pair of coordinates, or a name or an address that the map searches.

```yaml
mapLink('52.52, 13.405')
# https://www.openstreetmap.org/?mlat=52.52&mlon=13.405#map=16/52.52/13.405
mapLink('Brandenburg Gate, Berlin', 'google')
# https://www.google.com/maps/search/?api=1&query=Brandenburg+Gate%2C+Berlin
mapLink(get('shop'), {service: 'apple', zoom: 12})
# https://maps.apple.com/?ll=52.52,13.405&q=52.52%2C13.405&z=12
mapLink(get('shop'), {service: 'google', from: get('customer')})
# https://www.google.com/maps/dir/?api=1&origin=48.8566%2C2.3522&destination=52.52%2C13.405
```

| Setting | Meaning |
|---|---|
| `service` | `'osm'` (OpenStreetMap, the default), `'google'`, `'apple'` or `'geo'`. `geo` gives `geo:52.52,13.405`, which a phone opens in its own map app |
| `zoom` | 1 (the world) to 19 (a house) |
| `from` | A place to start from. The link then shows the route |

The link needs no key and kdeps calls no service to make it. Put it in a chat message, in an email or in [a QR code](/workflow/qr-codes).

## Countries

`country(text)` gives what kdeps knows about a country. The text is the code of two or three letters, or the name in any language.

```yaml
country('DE').name                    # Germany
country('Deutschland').code           # DE
country('Japon').code                 # JP
country('usa').code3                  # USA
country('DE', 'fr').name              # Allemagne: the name in French
country('NL').flag                    # 🇳🇱
country('JP').currency                # JPY
country('NL').callingCode             # 31
country('BR').continent               # Americas
country('JP').timezone                # Asia/Tokyo
```

| Value | For `country('Netherlands')` |
|---|---|
| `valid` | `true`. `false` for a text that is not a country, with a `reason` |
| `code` | `NL` |
| `code3` | `NLD` |
| `number` | `528`: the number of the United Nations |
| `name` | `Netherlands`, or the name in the language of the second value |
| `english` | `Netherlands` |
| `flag` | `🇳🇱` |
| `currency` | `EUR`: the code for [`formatMoney`](/workflow/amounts) |
| `callingCode` | `31`: the number after the `+` of a phone number |
| `continent` | `Europe`. One of `Africa`, `Americas`, `Antarctica`, `Asia`, `Europe`, `Oceania` |
| `timezone` | `Europe/Amsterdam`: the main time zone of the country, for [`formatDate`](/reference/expression-functions#formatdate-date-format-zone-language) |
| `timezones` | Every time zone of the country. The United States have 29 |

So an agent writes a price and a time for the country of a customer:

```yaml
formatMoney(get('price'), country(get('land')).currency)
formatDate(now(), 'HH:mm', country(get('land')).timezone)
```

`countries()` lists every country with its `code`, `name` and `flag`, in the order of the alphabet, for a list to choose from. `countries('fr')` gives the names in French.

[`parsePhone(text, country)`](/workflow/contact-details#phone-numbers) and the functions for postal codes and addresses accept the name of a country too.

## Postal codes

`parsePostcode(text, country)` checks that a text has the shape of a postal code of a country, and writes it as the country does.

```yaml
parsePostcode('sw1a1aa', 'GB').postcode              # SW1A 1AA
parsePostcode('1012ab', 'Netherlands').postcode      # 1012 AB
parsePostcode('902101234', 'US').postcode            # 90210-1234
parsePostcode('123', 'US').reason                    # 123 is not a ZIP code of US
parsePostcode('90210', 'US').label                   # ZIP code
isPostcode('K1A 0B1', 'CA')                          # true
```

The check is of the shape. It does not say that the post delivers to the code. A country that does not exist is an error, and `kdeps validate` finds one that stands in quotes.

## Postal addresses

An address is a record. Each country writes its parts in its own order and needs its own parts: a state in the United States, none in Germany, the postal code before the city in the Netherlands.

| Part | Other names that kdeps reads |
|---|---|
| `name` | `fullName`, `recipient`, or `firstName` and `lastName` |
| `organization` | `company` |
| `street` | `address`, `address1`, `line1`. A text or a list of lines. More lines in `street2`, `address2`, `line2` |
| `city` | `town`, `locality` |
| `state` | `province`, `region`, `county`, `prefecture`. A code or a name |
| `postcode` | `zip`, `zipCode`, `postalCode` |
| `country` | `countryCode`. A code or a name. An address needs it |
| `district` | `suburb`, `neighborhood`: only some countries write it |

The names count in any case, and with `_` or without: `postal_code`, `PostalCode`. So a row of a shop system or a form works as it is. Other fields of the record are ignored.

`checkAddress(record)` says whether the address has what its country needs:

<div v-pre>

```yaml
# resources/order.yaml
actionId: order
validations:
  check:
    - checkAddress(get('shipTo')).valid
  error:
    code: 400
    message: "{{ checkAddress(get('shipTo')).reason }}"
apiResponse:
  response:
    address: "{{ checkAddress(get('shipTo')).address }}"
    label: "{{ formatAddress(get('shipTo'), {from: 'NL'}) }}"
```

</div>

| Value | For `{name: 'Ann Lee', street: '1600 Amphitheatre Pkwy', city: 'Mountain View', state: 'california', zip: '94043', country: 'usa'}` |
|---|---|
| `valid` | `true` |
| `reason` | `''`. Otherwise what is wrong: `an address in US needs a city and a ZIP code`, `Narnia is not a state of US`, `10001 is not a ZIP code of CA` |
| `missing` | `[]`. The parts that are not there, such as `['city', 'postcode']` |
| `address` | The address to store: `{name: 'Ann Lee', organization: '', street: '1600 Amphitheatre Pkwy', district: '', city: 'Mountain View', state: 'CA', postcode: '94043', country: 'US'}` |
| `text` | The address in lines, as `formatAddress` writes it |

The check is of the parts, the state and the shape of the postal code. It does not say that the street or the house is there: an address service does that.

`formatAddress(record)` writes the address in the order of its country, one part on each line:

```yaml
formatAddress({name: 'Jan de Vries', company: 'Acme', street: 'Damrak 1', city: 'Amsterdam', postcode: '1012lg', country: 'NL'})
# Acme
# Jan de Vries
# Damrak 1
# 1012 LG Amsterdam
# Netherlands
```

| Setting | Meaning |
|---|---|
| `from: 'NL'` | Write the address for an envelope that leaves from this country: capitals where the post wants them, and the country only when it is another one, in the language of the sender and in English |
| `language: 'fr'` | The language of the name of the country (English when you leave it out) |
| `country: false` | Leave out the line with the country |
| `html: true` | `<br>` between the lines and each part in a `<span>`, for a web page or an email |
| `latin: true` | For an address in China, Japan, Korea and some other countries: the order for Latin letters |

```yaml
formatAddress({name: 'Ann Lee', street: '10 Downing St', city: 'London', postcode: 'sw1a2aa', country: 'UK'}, {from: 'NL'})
# Ann Lee
# 10 Downing St
# LONDON
# SW1A 2AA
# VERENIGD KONINKRIJK - UNITED KINGDOM
```

`addressFields(country)` says what a form for an address of a country asks: `fields` (the parts in the order of the country), `required`, `labels` (the word of the country for a part: `ZIP code`, `Post town`, `Prefecture`), `states` (each with `code` and `name`, for a list to choose from) and `postcodePattern`.

```yaml
addressFields('US').required          # ['street', 'city', 'state', 'postcode']
addressFields('US').labels.postcode   # ZIP code
addressFields('CA', 'fr').states      # [{code: 'AB', name: 'Alberta'}, ...]
```

## Find the coordinates of an address

kdeps has the data for the functions above inside it, so they work without a network. To find the coordinates of an address (to geocode it), an agent asks a service that has a map of the world. An [`http_request` step](/workflow/resources/http-client) does that. This one asks Nominatim, the service of OpenStreetMap:

<div v-pre>

```yaml
# resources/find.yaml
actionId: find
component:
  name: http_request
  with:
    url: https://nominatim.openstreetmap.org/search
    query:
      q: "{{ get('address') }}"
      format: jsonv2
      limit: 1
    headers:
      User-Agent: shop-finder/1.0 (you@example.com)
```

```yaml
# resources/near.yaml
actionId: near
flow:
  requires: [find]
validations:
  check:
    - len(get('find').data ?? []) > 0
  error:
    code: 404
    message: No place has this address
before:
  - set('here', get('find').data[0])
apiResponse:
  response:
    found: "{{ get('here').display_name }}"
    where: "{{ parseCoordinates(get('here')).text }}"
    map: "{{ mapLink(get('here')) }}"
```

</div>

The first result of the service is a record with `lat` and `lon`, so it is a place for `distance`, `nearest` and `mapLink` as it is.

The public Nominatim service is for light use: at most one request in a second, and a `User-Agent` that names your app and how to reach you. Read [its usage policy](https://operations.osmfoundation.org/policies/nominatim/). For more requests, use a paid geocoding service or your own Nominatim. The step is the same with another `url` and other names in `query`.

## Angles

The functions of trigonometry take and give an angle in radians: `sin`, `cos`, `tan`, `asin`, `acos`, `atan` and `atan2(y, x)`. `radians(degrees)` and `degrees(radians)` change the unit, and `pi()` is 3.14159... `log(number)` is the natural logarithm, `log10(number)` the one of base 10, and `exp(number)` is e to a power.

```yaml
sin(radians(30))            # 0.5
degrees(atan2(1, 1))        # 45
```

## When something goes wrong

| You see | Do this |
|---|---|
| `haversine()`, `geocode()`, `countryName()`, `isZip()`, `validateAddress()` ... `is not a function of kdeps; write ...` | `kdeps validate` names the function to write. |
| `the first place is not a place: write coordinates as '52.52, 13.405', [52.52, 13.405] or {lat: 52.52, lon: 13.405}` | The value is a name or an address, or it has no value. Check it with `isCoordinates`, or [find its coordinates](#find-the-coordinates-of-an-address) first. |
| `the latitude 151.2 is over 90: the latitude comes first and the longitude second` | Change the order. GeoJSON and some APIs give the longitude first. |
| `52,52 13,40` gives a wrong place | Write a decimal number with a point: `52.52, 13.40`. A pair with two decimal commas is read only when a space or `;` stands between the two numbers. |
| `unknown unit "yards"` | The units are `km`, `m`, `mi`, `nmi` and `ft`. [`convert`](/workflow/amounts) changes a length to another unit. |
| `unknown country "Narnia"` | Write the code of two letters or the name of a country. `country(text).valid` says whether kdeps knows a text. |
| `checkAddress` says `valid: false` for an address that is right | Look at `reason`. A state must be one of `addressFields(country).states`. Leave the check out for a country where the list is not complete for you. |
| `country == 'DE'` is false, or fails | `country` is a function. Read a value with `get('country')`. |

## See also

- [Email addresses, phone numbers and names](/workflow/contact-details)
- [Money, units and durations](/workflow/amounts): `convert(5, 'mi', 'km')`, `formatMoney`
- [Web addresses](/workflow/web-addresses) and [QR codes](/workflow/qr-codes)
- [Expression functions reference](/reference/expression-functions#places)
