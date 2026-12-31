"""Makes arabic/*.ttf from IBM Plex Sans Arabic 1.005 (github.com/IBM/plex, SIL Open Font License).

Windows cuts off whatever lies below the line height written in the font, and in Plex the dots of a
final yeh lie a little below it. This moves that limit down and changes the names, as the licence asks
of changed fonts. No letter is changed.

    python3 arabic-font.py <folder with the original ttf files> <output folder>
"""
import sys
from fontTools.ttLib import TTFont

for style, weight in (("Regular", 400), ("Medium", 500), ("Bold", 700)):
    f = TTFont(f"{sys.argv[1]}/IBMPlexSansArabic-{style}.ttf", recalcTimestamp=False)
    for table, up, down in (("OS/2", "usWinAscent", "usWinDescent"), ("OS/2", "sTypoAscender", "sTypoDescender"), ("hhea", "ascent", "descent")):
        setattr(f[table], up, 1020)
        setattr(f[table], down, 490 if down == "usWinDescent" else -490)
    f["OS/2"].sTypoLineGap = f["hhea"].lineGap = 0
    family = "Wesh Yani Arabic" + (" Medium" if style == "Medium" else "")
    sub = "Bold" if style == "Bold" else "Regular"
    full = family + (" Bold" if style == "Bold" else "")
    names = f["name"]
    for i in (1, 2, 3, 4, 6, 7, 16, 17, 18, 21, 22, 25):
        names.removeNames(nameID=i)
    for i, s in {1: family, 2: sub, 3: "1.005;WeshYani;" + full, 4: full, 6: "WeshYaniArabic-" + style}.items():
        names.setName(s, i, 3, 1, 0x409)
    names.setName("Changed from an IBM Corp. font: line height and names only.", 10, 3, 1, 0x409)
    if "DSIG" in f:  # the signature was for the original file
        del f["DSIG"]
    f.save(f"{sys.argv[2]}/WeshYaniArabic-{style}.ttf")
