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

A hotel night is about $180, so the stay costs {{ stay }}.

```cm
hotel = $180
stay = hotel * @globals.nights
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

```cm
food = $45 * @globals.nights
trip = stay + food
```

All in, the trip is {{ trip }}.
