---
title: "Trip budget"
date: 2026-12-20
tags: [travel, money]
draft: false
calcmark:
  globals:
    nights: 4
---

# Trip budget

{{< note >}}Prices checked in December.{{< /note >}}

A hotel night is about $180, so the stay costs $720.00.

```calcmark
hotel = $180 → $180.00
stay = hotel * @globals.nights → $720.00
```


The packing script is plain Python and stays as written:

```python
total = 180 * 4  # not CalcMark
print(total)
```

A plain fence stays too:

```
stay = 1
```

```calcmark
food = $45 * @globals.nights → $180.00
trip = stay + food → $900.00
```


All in, the trip is $900.00.
