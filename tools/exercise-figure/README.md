# Exercise figure

Makes the exercise pictures (five frames per movement, plus a small one for lists) and the muscle map.
Only the finished images go into the app.

1. **Go** (`fig.exe`) knows the exercises: poses, equipment, camera and working muscles.
2. **Python + Blender** (`blender/`) put a realistic body into those poses and render it.

The bodies come from the Human Base Meshes bundle v1.4.1 by Blender Studio (public domain, CC0; no credit
needed): https://www.blender.org/download/demo-files/. The muscle regions and relief, the plain face, the
clothes and the equipment are made by the scripts here.

## Making the pictures

Needs Go 1.21+, Python 3.12 with numpy, scipy and Pillow, Blender 5.2, Git Bash. `W` is any empty folder.

```
go build -o fig.exe .
./fig.exe poses                       # out/poses.json: every pose with its equipment and camera
./fig.exe muscles                     # out/muscles.json: working muscles of every exercise
bash blender/figures.sh <blender.exe> <human_base_meshes.blend> W     # once: both figures

cd W
bash render.sh <blender.exe> <full path to out/poses.json>                    # all exercises
SIZE=1100 FRAMES=15 bash render.sh <blender.exe> <...> squat lunge            # a closer look at two
python sheet.py sheet.png 1,5 6 squat lunge                                   # side by side
<blender.exe> -b --factory-startup --python map.py -- W male                  # muscle map, also female

python export.py W        # assets/exercises and exerciseArt.generated.ts
python export-map.py W    # assets/muscles, muscleMap.generated.ts, exerciseMuscles.generated.ts
```

## Where things are

- `work.go` main (bright red) and helping (paler) muscles of every exercise
- `exercises.go`, `ex_*.go` one short function per exercise plus its camera
- `rig.go` posing: give the pelvis, feet and grip, knees and elbows are found from the bone lengths
- `gear.go` equipment; `blender/gear.py` turns it into meshes
- `poses.go` writes `out/poses.json`
- `blender/prep.py`, `mr.py`, `muscles.py`, `body.py` base mesh, muscle regions and relief
- `blender/cloth1.py`, `remesh.py`, `cloth2.py` shorts, sports top, shoes, hair
- `blender/pose.py` bends the body: bone weights, twist of the limbs, grip, tight skin at the armpits
- `blender/studio.py`, `shoot.py`, `map.py` light, materials and rendering

The names are the app's `nameKey`s; all 83 built-in exercises are covered (`blender/names.txt`). The view is
framed automatically. Warnings such as `arm cannot reach, 2.0 cm short` mean the pose is impossible for the
bone lengths. Cardio exercises are cycles (`loop`): their frames repeat instead of going there and back.

`fig.exe squat draft` still draws the old line-art figure (`body.go`, `shapes.go`, `sdf.go`). It is a quick
way to check a new pose; the app no longer uses it.
