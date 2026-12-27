# Exercise figure

A 3D model of a person (bones, muscles, hands, plain head) that is posed for an exercise and drawn
as white line art, five frames per movement. Original work: no third-party drawings are used.
Not part of the app bundle; only the rendered images would be.

```
go build -o fig.exe .
./fig.exe squat draft      # quick check: frames 1, 3, 5
./fig.exe all              # every exercise, all frames, into out/
python -I make-gif.py out/squat.gif squat
```

- `body.go` the body itself: change it once and every exercise changes
- `rig.go` posing: give the pelvis, feet and grip, knees and elbows are found from the bone lengths
- `gear.go` barbell, benches, posts
- `exercises.go` one short function per exercise plus its camera
- `sdf.go`, `main.go` geometry, rendering and line extraction

Needs Go 1.21+; the GIF script needs Python with Pillow.
