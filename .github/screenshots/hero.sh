#!/bin/sh
# Builds hero.png from app-light.png + app-dark.png. Run from .github/screenshots.
set -e
T=$(mktemp -d)
W=1500; CH=900; BAR=52; R=22
win() { # $1 src, $2 bar color, $3 dot color, $4 out
  magick "$1" -resize ${W}x -crop ${W}x${CH}+0+0 +repage "$T/c.png"
  magick -size ${W}x${BAR} xc:"$2" -fill "$3" \
    -draw "circle 30,26 37,26" -draw "circle 54,26 61,26" -draw "circle 78,26 85,26" "$T/b.png"
  magick "$T/b.png" "$T/c.png" -append "$T/w.png"
  H=$((CH+BAR))
  magick -size ${W}x${H} xc:none -fill white -draw "roundrectangle 0,0,$((W-1)),$((H-1)),$R,$R" "$T/m.png"
  magick "$T/w.png" "$T/m.png" -alpha off -compose CopyOpacity -composite \
    \( -size ${W}x${H} xc:none -fill none -stroke "rgba(0,0,0,0.12)" -strokewidth 2 -draw "roundrectangle 1,1,$((W-2)),$((H-2)),$R,$R" \) -compose over -composite "$T/r.png"
  magick "$T/r.png" \( +clone -background "rgba(30,30,60,0.9)" -shadow 35x28+0+24 \) +swap -background none -layers merge +repage "$4"
}
win app-light.png "#e9e9ec" "#c9c9cf" "$T/L.png"
win app-dark.png  "#1c1d20" "#3a3b40" "$T/D.png"
magick -size 2400x1350 gradient:"#eef0ff"-"#d9ddf3" -rotate 0 \
  "$T/L.png" -geometry +80+70 -composite \
  "$T/D.png" -geometry +780+300 -composite \
  \( -size 2400x1350 xc:none -fill white -draw "roundrectangle 0,0,2399,1349,36,36" \) -alpha set -compose DstIn -composite \
  -depth 8 -strip -define png:compression-level=9 hero.png
rm -rf "$T"
