#!/usr/bin/env bash
# Poses the male figure and renders exercises; run it in the work folder made by figures.sh.
# usage: render.sh <blender.exe> <poses.json> [names...]      (no names: all of them)
# SIZE=480 SAMP=32 FRAMES=12345t (t = the small picture for lists)
B=$1; P=$2; shift 2; [ $# = 0 ] && set -- $(cat names.txt)
export FRAMES=${FRAMES:-12345t}; W=$(cygpath -m "$PWD" 2>/dev/null || pwd)
line() { [ $# = 0 ] && return; python pose.py "$P" posed "$@"; "$B" -b --factory-startup --python shoot.py -- "$W" "$P" "$W/posed" "$W/shots" "${SIZE:-480}" "${SAMP:-32}" "$@"; }
a=(); b=(); c=(); i=0
for n in "$@"; do case $((i++ % 3)) in 0) a+=("$n");; 1) b+=("$n");; 2) c+=("$n");; esac; done
line "${a[@]}" & line "${b[@]}" & line "${c[@]}" & wait
