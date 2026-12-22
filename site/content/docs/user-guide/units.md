---
title: "Units & Measurement"
weight: 1
---

CalcMark has built-in support for physical units, data sizes, and unit conversion. This page covers supported units, conversion syntax, measurement conventions, and the speed-rate bridge.

### Supported Units {#units}

CalcMark supports units across 15 categories:

- **Acceleration**: standard-gravity, m/s^2, cm/s^2, ft/s^2
- **Amount**: mol, kmol, mmol, umol (also `µmol`), nmol
- **Area**: cm², m², km², ha, in², ft², yd², mi², acre (also `sqft`, `sq ft`, `ft2`, `sqm`)
- **DataSize**: bit, byte, KB, MB, GB, TB, PB (decimal), KiB, MiB, GiB, TiB (binary), and Kb, Mb, Gb, Tb (bits)
- **Energy**: J, kJ, cal, kcal, kWh
- **Force**: newton, kilonewton, dyne, kilogram-force, pound-force, poundal
- **Frequency**: hertz, kilohertz, megahertz, gigahertz, terahertz
- **Impulse**: newton-second, pound-force-second
- **Length**: m, cm, mm, km, in, ft, yd, mi, nmi (nautical mile)
- **Mass**: mg, g, kg, metric ton (t), oz, lb
- **Power**: W, kW, MW, hp
- **Pressure**: pascal, kilopascal, megapascal, bar, millibar, atmosphere, torr, psi
- **Speed**: m/s, km/h, mph, knot
- **Temperature**: C, F, K
- **Volume**: mL, L, tsp, tbsp, cup, pt, qt, gal

Time units (`second`, `minute`, `hour`, `day`, `week`, `month`, `year`) are used in durations and rates but are not a conversion category.

Run `cm help constants` for the complete list with aliases and descriptions.

#### Data Sizes {#data-sizes}

KB, MB, GB, TB and PB are decimal, as disk and network vendors use them: 1 GB is 1,000 MB. KiB, MiB, GiB and TiB are binary: 1 GiB is 1,024 MiB. A capital `B` means bytes and a lowercase `b` after a capital prefix means bits, so `Mb` is a megabit and `MB` is a megabyte.

```calcmark
drive = 1 TB in GiB
memory = 16 GiB in GB
link = 100 Mb in MB
```

All-lowercase `kb`, `mb`, `gb` and `tb` are read as bytes, since that is how most people type them. A lone `b` is a bit and a lone `B` is a byte.

#### Hyphenated Units

Some units have hyphenated names: `pound-force`, `kilogram-force`, `newton-second`, `pound-force-second`, `standard-gravity`, and `kilowatt-hour`. Write them with hyphens in both expressions and conversion targets:

```calcmark
thrust = 50 pound-force
impulse = 110 pound-force-seconds in newton-seconds
```

### Unit Conversion {#unit-conversion}

Convert between compatible units using `in`, `to` or `as`. All three mean the same:

```calcmark
distance = 5 miles
distance_km = distance in km

temp_c = 20 celsius
temp_f = temp_c in fahrenheit

file_size = 1.5 GB
file_size_mb = file_size in MB

thrust = 10 newtons in pound-force

wifi = 2.4 gigahertz in megahertz

sample = 250 mmol in mol
```

At the end of a sum, the conversion applies to the whole sum:

```calcmark
route = 1 km + 500 m in m
meeting = 2 hours + 30 min in minutes
```

`route` is 1,500 m and `meeting` is 150 minutes. To convert only one part, put it in parentheses: `1 km + (500 m in cm)`.

### Ratios {#ratios}

A rate does not have to be per unit of time. Write an amount per any unit with `/` or `per`: grams per mole, moles per litre, dollars per kilogram, kilometres per litre.

```calcmark
molar_mass = 18.015 g/mol
concentration = 0.5 mol/L
price = $4 per kg
seats = 8 people per table
```

A ratio cancels against its own denominator, converting units where needed. Dividing an amount by a ratio gives the denominator back, and dividing two different kinds of amount gives a ratio:

```calcmark
water = 18.015 g/mol * 500 mmol
moles = 36 g / 18.015 g/mol
molarity = 0.5 mol / 0.25 L
fuel = 600 km / 15 km/L
```

Convert either side of a ratio with `in` or `as`:

```calcmark
strength = 2 mol/L in mmol/mL
```

After a slash, a word must be a known unit (`g/mol`, `$/kg`), so `total/count` stays a division. After `per`, any word works (`8 people per table`). If that word looks like a misspelled time unit (`per dya`) or names a span CalcMark has no unit for (`per fortnight`), the result is still a ratio, and the editor shows a hint suggesting the time rate you probably meant. Where a symbol is both a time unit and another unit, time wins: `kg/m` is per minute. Molarity's `M` is not a unit, because `M` means million (`2M` is 2,000,000); write `mol/L`.

`AVOGADRO` is the number of particles in one mole, exactly 6.02214076e23 per mol:

```calcmark
molecules = 2 mol * AVOGADRO
```

### Speed-Rate Bridge {#speed-rate-bridge}

Speed units like `mph` and `kph` are quantities — they work in arithmetic just like meters or kilograms. But sometimes you want to treat speed as a rate: "if I drive 60 mph for 2 hours, how far do I go?"

CalcMark bridges between speed quantities and rates automatically:

```calcmark
trip = 60 mph over 2 hours

commute = 100 kph * 30 minutes
```

You can also convert between speed units and rate notation:

```calcmark
highway = 60 kph in m/s

cruise = 60 km/h in mph
```

The bridge only fires for Speed-category units. Other quantities multiplied by durations still produce an error — `10 kg * 5 hours` won't silently succeed.

### Measurement Conventions {#measurement-conventions}

Some units are ambiguous. A "gallon" in the US (3.785 L) is different from a "gallon" in the UK (4.546 L). An "ounce" of gold (troy, 31.10g) differs from an "ounce" of flour (standard, 28.35g).

By default, CalcMark uses US Customary definitions. Add `measurement:` to your frontmatter to declare different conventions:

```calcmark
---
measurement:
  volume: imperial
---

milk = 2 pint
milk_in_ml = milk in ml
```

`milk` resolves as 2 imperial pints, and `milk_in_ml` shows `1,137 ml` (not 946 ml as it would with US pints).

Three independent axes are available:

| Axis | Options | Default | Affected Units |
|------|---------|---------|---------------|
| `volume` | `us`, `imperial` | `us` | gallon, quart, pint, fl oz, cup |
| `mass` | `standard`, `troy` | `standard` | ounce, pound |
| `ton` | `short`, `long`, `metric` | `short` | ton |

"Standard" mass means avoirdupois -- the everyday weight system (1 oz = 28.35g). Troy is for precious metals (1 troy oz = 31.10g).

#### Inline Qualifiers

Override the convention for a single expression with an explicit prefix:

```text
gold = 10 troy oz       → always troy, regardless of frontmatter
beer = 1 imp gal        → always imperial gallon
cargo = 5 short ton     → always US short ton
```

Prefixes: `us`, `imp`/`imperial`, `troy`, `short`, `long`, `metric`.

#### Strict Annotation

When `measurement:` is present, the formatter annotates bare ambiguous units in output so readers know which definition is active. `2 oz` displays as `2 us oz`. Set `strict: false` to suppress this:

```yaml
measurement:
  volume: imperial
  strict: false
```

Measurement conventions compose with `scale` and `convert_to` — see the [Language Reference](/docs/language-reference/#measurement-conventions) for the full composition table and pipeline order.

---

**Related guides:** [Unit Conversion & Measurement](/guides/unit-conversion/) | [Recipe Scaling](/guides/recipe-scaling/)
