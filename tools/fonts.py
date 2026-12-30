"""Builds Nieves Sans and Nieves Mono, renamed Latin subsets of Atkinson
Hyperlegible Next and Mono (SIL OFL 1.1). Figures are tabular by default so
line numbers, counts and hashes align.

    python tools/fonts.py <sans repo> <mono repo>

Needs fonttools and brotli. Source commits:
  atkinson-hyperlegible-next       7925f50f649b3813257faf2f4c0b381011f434f1
  atkinson-hyperlegible-next-mono  154d50362016cc3e873eb21d242cd0772384c8f9
"""

import pathlib
import sys

from fontTools import subset
from fontTools.ttLib import TTFont

OUT = pathlib.Path(__file__).resolve().parents[1] / "ui" / "fonts"
# Latin, punctuation, arrows and the few symbols the interface writes.
RANGES = "U+0020-007E,U+00A0-017F,U+2010-2027,U+2030-203A,U+20AC,U+2122,U+2190-2193,U+2212,U+2264,U+2265,U+2713,U+27E8,U+27E9"


def tabular(font):
    """Points digits at their tabular glyphs when the font has a tnum table."""
    gsub = font["GSUB"].table
    mapping = {}
    for record in gsub.FeatureList.FeatureRecord:
        if record.FeatureTag == "tnum":
            for index in record.Feature.LookupListIndex:
                for table in gsub.LookupList.Lookup[index].SubTable:
                    table = getattr(table, "ExtSubTable", table)
                    mapping.update(getattr(table, "mapping", {}))
    for table in font["cmap"].tables:
        for code in range(0x30, 0x3A):
            glyph = table.cmap.get(code)
            if glyph in mapping:
                table.cmap[code] = mapping[glyph]
    return bool(mapping)


def rename(font, family):
    compact = family.replace(" ", "")
    for record in font["name"].names:
        text = record.toUnicode()
        if record.nameID in (1, 16):
            text = family
        elif record.nameID in (3, 4, 6, 25) or record.nameID >= 256:
            for old in ("Atkinson Hyperlegible Next", "Atkinson Hyperlegible Mono"):
                text = text.replace(old, family).replace(old.replace(" ", ""), compact)
        record.string = text


def build(source, family, name):
    font = TTFont(source)
    changed = tabular(font)
    options = subset.Options()
    options.layout_features = ["*"]
    options.name_IDs = ["*"]
    options.flavor = "woff2"
    options.recalc_timestamp = False
    cutter = subset.Subsetter(options)
    cutter.populate(unicodes=subset.parse_unicodes(RANGES))
    cutter.subset(font)
    rename(font, family)
    font.flavor = "woff2"
    font.recalcTimestamp = False
    font.save(OUT / name)
    print(name, (OUT / name).stat().st_size, "tabular remap" if changed else "tabular by design")


if __name__ == "__main__":
    sans, mono = (pathlib.Path(p) / "fonts" / "variable" for p in sys.argv[1:3])
    OUT.mkdir(exist_ok=True)
    build(sans / "AtkinsonHyperlegibleNext[wght].ttf", "Nieves Sans", "nieves-sans.woff2")
    build(mono / "AtkinsonHyperlegibleMono[wght].ttf", "Nieves Mono", "nieves-mono.woff2")
