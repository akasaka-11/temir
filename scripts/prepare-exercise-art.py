"""Prepares exercise drawings for the app (see assets/exercises/ATTRIBUTION.md).

Usage: python -I scripts/prepare-exercise-art.py <workout-guide dir> <everkinetic dir>
  workout-guide dir: files "<slug>-<frame>.png" (white lines on transparent)
  everkinetic dir:   files "<slug>-<frame>.png" (black lines on white)

For each exercise it writes assets/exercises/<name_key>-{thumb,1,2}.png and the
typed list src/features/exercises/exerciseArt.generated.ts.
"""
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from PIL import Image, ImageChops, ImageFilter, ImageOps

ROOT = Path(__file__).resolve().parent.parent
OUT = ROOT / "assets" / "exercises"
FRAME_SIZE, THUMB_SIZE = 480, 168

# name_key: workout-guide slug. Frame 3 is the start of the movement, frame 1 the end.
GUIDE = {
    "incline_bench_press": "incline-bench-press",
    "decline_bench_press": "decline-bench-press",
    "dumbbell_bench_press": "dumbbell-bench-press",
    "incline_dumbbell_press": "incline-dumbbell-press",
    "dumbbell_fly": "dumbbell-fly",
    "cable_crossover": "cable-fly",
    "chest_press_machine": "machine-chest-press",
    "push_up": "push-up",
    "chest_dip": "chest-dip",
    "deadlift": "deadlift",
    "pull_up": "pull-up",
    "chin_up": "chin-up",
    "lat_pulldown": "lat-pulldown",
    "barbell_row": "barbell-row",
    "dumbbell_row": "one-arm-dumbbell-row",
    "seated_cable_row": "seated-row",
    "t_bar_row": "t-bar-row",
    "back_extension": "back-extension",
    "shrug": "shrug",
    "overhead_press": "overhead-press",
    "dumbbell_shoulder_press": "seated-dumbbell-press",
    "arnold_press": "arnold-press",
    "lateral_raise": "lateral-raise",
    "front_raise": "front-raise",
    "rear_delt_fly": "rear-delt-fly",
    "face_pull": "face-pull",
    "upright_row": "upright-row",
    "barbell_curl": "drag-curl",
    "dumbbell_curl": "bicep-curl",
    "hammer_curl": "hammer-curl",
    "preacher_curl": "preacher-curl",
    "cable_curl": "cable-curl",
    "concentration_curl": "concentration-curl",
    "triceps_pushdown": "tricep-pushdown",
    "skull_crusher": "skull-crusher",
    "overhead_triceps_extension": "dumbbell-overhead-tricep-extension",
    "close_grip_bench_press": "close-grip-bench-press",
    "bench_dip": "bench-dip",
    "squat": "squat",
    "front_squat": "front-squat",
    "goblet_squat": "goblet-squat",
    "leg_press": "leg-press",
    "hack_squat": "hack-squat",
    "leg_extension": "leg-extension",
    "bulgarian_split_squat": "bulgarian-split-squat",
    "romanian_deadlift": "romanian-deadlift",
    "leg_curl": "lying-leg-curl",
    "good_morning": "good-morning",
    "hip_thrust": "hip-thrust",
    "glute_bridge": "glute-bridge",
    "hip_abduction": "hip-abduction-machine",
    "standing_calf_raise": "standing-calf-raise",
    "seated_calf_raise": "seated-calf-raise",
    "plank": "plank",
    "crunch": "crunch",
    "hanging_leg_raise": "hanging-leg-raise",
    "cable_crunch": "cable-crunch",
    "russian_twist": "russian-twist",
    "wrist_curl": "wrist-curl",
    "farmers_walk": "farmer-carry",
    "kettlebell_swing": "kettlebell-swing",
    "treadmill_run": "running",
    "incline_walk": "treadmill-incline-walk",
    "stationary_bike": "cycling",
    "rowing_machine": "rowing",
    "elliptical": "elliptical",
    "stair_climber": "stair-climber",
    "jump_rope": "jump-rope",
    "chest_supported_row": "chest-supported-row",
    "ez_bar_curl": "ez-bar-curl",
    "pec_deck": "pec-deck",
    "straight_arm_pulldown": "straight-arm-pulldown",
    "cable_lateral_raise": "cable-lateral-raise",
    "incline_dumbbell_curl": "incline-dumbbell-curl",
    "seated_leg_curl": "seated-leg-curl",
}
# name_key: Everkinetic slug, used where the set above shows another movement.
EVERKINETIC = {
    "bench_press": "wide-grip-bench-press",
    "incline_machine_press": "incline-chest-press",
    "lunge": "dumbbell-lunges",
}
# name_key: explicit frames (slug, number).
SPECIAL = {
    "clean_and_press": [("deadlift", 3), ("push-press", 1)],
    "outdoor_run": [("high-knees", 3), ("high-knees", 1)],
    "ab_wheel_rollout": [("ab-wheel", 2)],
}
# Exercises whose first frame is easier to recognise in a small picture.
THUMB_FROM_START = {"squat", "front_squat", "deadlift", "romanian_deadlift", "chest_dip", "bench_dip", "dumbbell_fly"}


def load(path: Path, dark_on_light: bool) -> Image.Image:
    """Returns the line mask: white lines on black."""
    if dark_on_light:
        mask = ImageOps.invert(Image.open(path).convert("L"))
        mask = mask.point(lambda v: 0 if v < 40 else v)
    else:
        mask = Image.open(path).convert("RGBA").getchannel("A")
        luminance = Image.open(path).convert("RGBA").convert("L")
        mask = ImageChops.multiply(mask, luminance)
    # Some frames are drawn in grey: bring all of them to full white.
    top = mask.getextrema()[1] or 255
    return mask.point(lambda v: min(255, round(v * 255 / top)))


def bounds(mask: Image.Image):
    return mask.point(lambda v: 255 if v > 60 else 0).getbbox()


def stroke_width(mask: Image.Image) -> float:
    solid = mask.point(lambda v: 255 if v > 127 else 0)
    area = solid.histogram()[255]
    inner = solid.filter(ImageFilter.MinFilter(3)).histogram()[255]
    edge = max(1, area - inner)
    return 2 * area / edge


def render(mask: Image.Image, box, size: int, stroke: float) -> Image.Image:
    """Crops to box, fits into a square and thickens thin lines to about `stroke` px."""
    scale = 3
    big = size * scale
    part = mask.crop(box)
    ratio = big * 0.92 / max(part.size)
    part = part.resize((round(part.width * ratio), round(part.height * ratio)), Image.LANCZOS)
    canvas = Image.new("L", (big, big), 0)
    canvas.paste(part, ((big - part.width) // 2, (big - part.height) // 2))
    missing = stroke * scale - stroke_width(canvas)
    grow = int(max(0, missing) // 2) * 2 + 1
    if grow >= 3:
        canvas = canvas.filter(ImageFilter.MaxFilter(min(grow, 9)))
    canvas = canvas.resize((size, size), Image.LANCZOS)
    # 16 levels are enough for smooth edges and keep the files small.
    result = Image.frombytes("P", (size, size), canvas.point(lambda v: v // 16).tobytes())
    result.putpalette([255] * 48)
    result.info["transparency"] = bytes(round(i * 255 / 15) for i in range(16))
    return result


def main(guide_dir: Path, everkinetic_dir: Path) -> None:
    OUT.mkdir(parents=True, exist_ok=True)
    frames = {}
    for key, slug in GUIDE.items():
        frames[key] = [load(guide_dir / f"{slug}-{n}.png", False) for n in (3, 1)]
    for key, slug in EVERKINETIC.items():
        frames[key] = [load(everkinetic_dir / f"{slug}-{n}.png", True) for n in (1, 2)]
    for key, parts in SPECIAL.items():
        frames[key] = [load(guide_dir / f"{slug}-{n}.png", False) for slug, n in parts]

    def write(entry) -> str:
        key, masks = entry
        boxes = [bounds(m) for m in masks]
        # One shared box keeps the figure in place between frames.
        if key in SPECIAL:
            shared = boxes
        else:
            box = (min(b[0] for b in boxes), min(b[1] for b in boxes), max(b[2] for b in boxes), max(b[3] for b in boxes))
            shared = [box] * len(masks)
        for index, (mask, box) in enumerate(zip(masks, shared), 1):
            image = render(mask, box, FRAME_SIZE, 3.4)
            image.save(OUT / f"{key}-{index}.png", optimize=True, transparency=image.info["transparency"], bits=4)
        pick = 0 if key in THUMB_FROM_START else len(masks) - 1
        image = render(masks[pick], boxes[pick], THUMB_SIZE, 2.6)
        image.save(OUT / f"{key}-thumb.png", optimize=True, transparency=image.info["transparency"], bits=4)
        required = ", ".join(f"require('../../../assets/exercises/{key}-{i}.png')" for i in range(1, len(masks) + 1))
        return f"  {key}: {{\n    thumb: require('../../../assets/exercises/{key}-thumb.png'),\n    frames: [{required}],\n  }},"

    with ThreadPoolExecutor(4) as pool:
        lines = list(pool.map(write, frames.items()))

    (ROOT / "src/features/exercises/exerciseArt.generated.ts").write_text(
        "// Generated by scripts/prepare-exercise-art.py, do not edit by hand.\n"
        "import type { ImageSourcePropType } from 'react-native';\n\n"
        "export type ExerciseArt = { thumb: ImageSourcePropType; frames: readonly ImageSourcePropType[] };\n\n"
        "/** Drawings by exercise name key. Exercises without a correct drawing are left out. */\n"
        "export const EXERCISE_ART: Readonly<Record<string, ExerciseArt>> = {\n" + "\n".join(lines) + "\n};\n",
        encoding="utf-8",
        newline="\n",
    )
    print(len(frames), "exercises,", sum(p.stat().st_size for p in OUT.glob("*.png")) // 1024, "KB")


main(Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve())
