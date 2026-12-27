# Exercise figure

A 3D model of a person (bones, muscles, hands, plain head) that is posed for an exercise and drawn
as white line art, five frames per movement. Original work: no third-party drawings are used.
Only the rendered images go into the app.

```
go build -o fig.exe .
./fig.exe squat,lunge draft   # quick check: frames 1, 3, 5
./fig.exe body_back           # the body alone, to check muscles (also body_front, body_side)
./fig.exe all                 # every exercise, all frames, into out/ (about 20 s each)
python -I sheet.py out/sheet.png 320 squat lunge   # frames 1, 3, 5 of several exercises side by side
python -I make-gif.py out/squat.gif squat
python -I review.py out/review.png 380 squat lunge  # all five final frames, one exercise per row
python gallery.py out/gallery.html                 # every animation on one page
```

To update the app: `./fig.exe all`, `./fig.exe all thumb` (small pictures for lists: thick outline, no fine
lines), then `python export.py`. It writes `assets/exercises/` and `exerciseArt.generated.ts`.

Working muscles are red: `work.go` lists the main (bright) and helping (paler) muscles of every exercise.

The names are the app's `nameKey`s; all 83 built-in exercises are covered. The view is framed
automatically so that nothing is cut off in any frame. Warnings such as `arm cannot reach, 2.0 cm short`
mean the pose is impossible for the bone lengths and needs correcting.
Cardio exercises are cycles (`loop`): their frames repeat 1-5 instead of going up and back down;
rendering them leaves a marker `out/<name>.loop` that `make-gif.py` reads.

- `body.go` the body itself: change it once and every exercise changes
- `shapes.go` the two muscle shapes: spindle (biceps) and fan-shaped sheet (lat, pectoral)
- `rig.go` posing: give the pelvis, feet and grip, knees and elbows are found from the bone lengths
- `gear.go` parts of equipment: plates, dumbbells, benches, cushions, cable tower, weight stack
- `exercises.go`, `ex_*.go` one short function per exercise plus its camera
- `sdf.go`, `main.go` geometry, rendering and line extraction

Needs Go 1.21+; the GIF script needs Python with Pillow.

The app's muscle map comes from the same body: `fig.exe muscles`, then `python export-map.py`. Run both after changing `work.go`.
