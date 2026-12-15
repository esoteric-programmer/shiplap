# HarfBuzz comparison

`hb.py` shapes the cases of a JSON file with the system's HarfBuzz
(through ctypes) and writes glyph ids, clusters, advances and offsets in
font units:

```sh
python3 hb.py cases.json ref.json
OTL_HB_CASES=cases.json OTL_HB_REF=ref.json go test ./internal/otl -run HarfBuzz
```

A case is `{"font": path, "index": n, "text": string, "features":
["smcp", "liga=0"…], "lang": "tr", "script": ISO 15924 code, "rtl": bool}`.
With HarfBuzz 8.3, all cases match: 684 with 25 fonts (Latin, Greek,
Cyrillic and Hebrew texts with features, combining marks, ligatures,
fractions and code ligatures) in `cases.json`, the 35 of `arab.json`, and
generated random syllables (about 3000 per shaper) for the Indic, Khmer,
Myanmar, USE, Thai/Lao, Hangul and joining-script shapers with Noto, GNU
FreeFont, DejaVu, TLWG and Unifont fonts.
