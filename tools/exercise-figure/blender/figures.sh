#!/usr/bin/env bash
# Builds the male and female figures from the Blender Studio base meshes.
# usage: figures.sh <blender.exe> <human_base_meshes.blend> <empty work folder>
set -e
B=$1; SRC=$2; W=$3; mkdir -p "$W/map" "$W/posed" "$W/shots"
cp "$(dirname "$0")"/*.py "$(dirname "$0")"/*.sh "$(dirname "$0")"/names.txt "$W/"; cd "$W"
for s in male female; do "$B" -b "$SRC" --python prep.py -- . $s; done   # sculpt -> one even mesh
"$B" -b "$SRC" --python mr.py -- .                                       # same points on both bodies
python body.py male female                                               # muscle regions and relief
python cloth1.py; "$B" -b --python remesh.py -- .; python cloth2.py male female   # shorts, top, shoes
