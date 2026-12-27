package main

import (
	"fmt"
	"math"
	"strings"
)

// Muscle is a muscle that can be marked as working. Every muscle shape of the body carries one.
type Muscle int

const (
	mNone   Muscle = iota
	mPecUp         // chest, collarbone part
	mPecLow        // chest, breastbone part
	mDeltF         // front shoulder
	mDeltS         // side shoulder
	mDeltR         // rear shoulder
	mTriceps
	mBiceps
	mForearm
	mAbs
	mOblique
	mLat
	mTrapUp  // neck to shoulder
	mTrapMid // between the shoulder blades
	mBlade   // infraspinatus and teres major
	mErector
	mGlute
	mHipSide // gluteus medius and the tensor in front of it
	mQuads
	mAdductor
	mHam
	mCalf   // gastrocnemius
	mSoleus // the wide muscle under it
	mShin
)

var muscleNames = map[string][]Muscle{
	"chest": {mPecUp, mPecLow}, "upperChest": {mPecUp}, "lowerChest": {mPecLow},
	"frontDelt": {mDeltF}, "sideDelt": {mDeltS}, "rearDelt": {mDeltR},
	"triceps": {mTriceps}, "biceps": {mBiceps}, "forearm": {mForearm},
	"abs": {mAbs}, "obliques": {mOblique},
	"lats": {mLat}, "upperTraps": {mTrapUp}, "midTraps": {mTrapMid}, "blade": {mBlade}, "erectors": {mErector},
	"glutes": {mGlute}, "hipSide": {mHipSide}, "quads": {mQuads}, "adductors": {mAdductor}, "hams": {mHam},
	"calves": {mCalf}, "soleus": {mSoleus}, "shins": {mShin},
}

// Work is what an exercise trains: main muscles are drawn red, helpers in a weaker red.
type Work struct {
	main, help string
	side       int // 0 = both sides, 1 = only the left one, 2 = only the right one
}

var work = map[string]Work{
	"bench_press":            {main: "chest", help: "frontDelt triceps"},
	"incline_bench_press":    {main: "upperChest frontDelt", help: "lowerChest triceps"},
	"decline_bench_press":    {main: "lowerChest", help: "upperChest frontDelt triceps"},
	"close_grip_bench_press": {main: "triceps", help: "chest frontDelt"},
	"dumbbell_bench_press":   {main: "chest", help: "frontDelt triceps"},
	"incline_dumbbell_press": {main: "upperChest frontDelt", help: "lowerChest triceps"},
	"dumbbell_fly":           {main: "chest", help: "frontDelt"},
	"cable_crossover":        {main: "lowerChest", help: "upperChest frontDelt"},
	"chest_press_machine":    {main: "chest", help: "frontDelt triceps"},
	"incline_machine_press":  {main: "upperChest frontDelt", help: "lowerChest triceps"},
	"push_up":                {main: "chest", help: "frontDelt triceps abs"},
	"chest_dip":              {main: "lowerChest triceps", help: "upperChest frontDelt"},
	"pec_deck":               {main: "chest", help: "frontDelt"},

	"deadlift":              {main: "glutes hams erectors", help: "quads upperTraps midTraps lats forearm"},
	"pull_up":               {main: "lats", help: "biceps blade midTraps rearDelt forearm"},
	"chin_up":               {main: "lats biceps", help: "blade midTraps forearm"},
	"lat_pulldown":          {main: "lats", help: "biceps blade midTraps"},
	"barbell_row":           {main: "lats midTraps", help: "blade rearDelt biceps erectors"},
	"dumbbell_row":          {main: "lats", help: "midTraps blade rearDelt biceps", side: 1},
	"seated_cable_row":      {main: "lats midTraps", help: "blade rearDelt biceps"},
	"t_bar_row":             {main: "lats midTraps", help: "blade rearDelt biceps erectors"},
	"chest_supported_row":   {main: "lats midTraps", help: "blade rearDelt biceps"},
	"back_extension":        {main: "erectors glutes", help: "hams"},
	"shrug":                 {main: "upperTraps", help: "forearm"},
	"straight_arm_pulldown": {main: "lats", help: "blade triceps"},

	"overhead_press":          {main: "frontDelt sideDelt", help: "triceps upperTraps upperChest"},
	"dumbbell_shoulder_press": {main: "frontDelt sideDelt", help: "triceps upperTraps"},
	"arnold_press":            {main: "frontDelt sideDelt", help: "triceps upperTraps"},
	"lateral_raise":           {main: "sideDelt", help: "frontDelt upperTraps"},
	"cable_lateral_raise":     {main: "sideDelt", help: "frontDelt upperTraps", side: 1},
	"front_raise":             {main: "frontDelt", help: "sideDelt upperChest"},
	"rear_delt_fly":           {main: "rearDelt", help: "midTraps blade"},
	"reverse_pec_deck":        {main: "rearDelt", help: "midTraps blade"},
	"face_pull":               {main: "rearDelt blade", help: "midTraps sideDelt"},
	"upright_row":             {main: "sideDelt upperTraps", help: "frontDelt biceps"},

	"barbell_curl":               {main: "biceps", help: "forearm"},
	"dumbbell_curl":              {main: "biceps", help: "forearm"},
	"hammer_curl":                {main: "biceps forearm"},
	"preacher_curl":              {main: "biceps", help: "forearm"},
	"cable_curl":                 {main: "biceps", help: "forearm"},
	"concentration_curl":         {main: "biceps", help: "forearm", side: 1},
	"ez_bar_curl":                {main: "biceps", help: "forearm"},
	"incline_dumbbell_curl":      {main: "biceps", help: "forearm"},
	"triceps_pushdown":           {main: "triceps"},
	"skull_crusher":              {main: "triceps"},
	"overhead_triceps_extension": {main: "triceps"},
	"bench_dip":                  {main: "triceps", help: "frontDelt lowerChest"},
	"wrist_curl":                 {main: "forearm"},

	"squat":                 {main: "quads glutes", help: "adductors hams erectors"},
	"front_squat":           {main: "quads", help: "glutes adductors erectors"},
	"goblet_squat":          {main: "quads glutes", help: "adductors hams"},
	"leg_press":             {main: "quads", help: "glutes adductors hams"},
	"hack_squat":            {main: "quads", help: "glutes adductors"},
	"leg_extension":         {main: "quads"},
	"lunge":                 {main: "quads glutes", help: "adductors hams"},
	"bulgarian_split_squat": {main: "quads glutes", help: "adductors hams", side: 1},
	"romanian_deadlift":     {main: "hams glutes", help: "erectors forearm"},
	"good_morning":          {main: "hams glutes", help: "erectors"},
	"hip_thrust":            {main: "glutes", help: "hams quads"},
	"glute_bridge":          {main: "glutes", help: "hams"},
	"hip_abduction":         {main: "hipSide", help: "glutes"},
	"leg_curl":              {main: "hams", help: "calves"},
	"seated_leg_curl":       {main: "hams", help: "calves"},
	"standing_calf_raise":   {main: "calves", help: "soleus"},
	"seated_calf_raise":     {main: "soleus", help: "calves"},

	"plank":             {main: "abs obliques", help: "frontDelt glutes"},
	"crunch":            {main: "abs", help: "obliques"},
	"hanging_leg_raise": {main: "abs", help: "obliques forearm"},
	"cable_crunch":      {main: "abs", help: "obliques"},
	"russian_twist":     {main: "obliques", help: "abs"},
	"ab_wheel_rollout":  {main: "abs obliques", help: "lats"},

	"farmers_walk":     {main: "forearm upperTraps", help: "obliques quads calves"},
	"kettlebell_swing": {main: "glutes hams", help: "erectors quads"},
	"clean_and_press":  {main: "quads glutes frontDelt sideDelt", help: "hams erectors upperTraps triceps"},

	"treadmill_run":   {main: "quads hams calves", help: "glutes soleus"},
	"outdoor_run":     {main: "quads hams calves", help: "glutes soleus"},
	"incline_walk":    {main: "glutes hams calves", help: "quads soleus"},
	"stationary_bike": {main: "quads", help: "glutes hams calves"},
	"rowing_machine":  {main: "quads lats", help: "glutes hams midTraps biceps erectors"},
	"elliptical":      {main: "quads glutes", help: "hams calves"},
	"stair_climber":   {main: "quads glutes", help: "hams calves"},
	"jump_rope":       {main: "calves soleus", help: "quads forearm"},
	"swimming":        {main: "lats frontDelt sideDelt", help: "triceps chest midTraps glutes"},
}

const helpHeat = .5 // strength of the red for helping muscles

// heat lists how strongly each muscle of an exercise is marked, 0..1.
func heatOf(name string) map[Muscle]float64 {
	w, ok := work[name]
	if !ok && !strings.HasPrefix(name, "body_") {
		panic("no working muscles for " + name)
	}
	heat := map[Muscle]float64{}
	put := func(list string, v float64) {
		for _, n := range strings.Fields(list) {
			ms, ok := muscleNames[n]
			if !ok {
				panic(fmt.Sprintf("%s: unknown muscle %q", name, n))
			}
			for _, m := range ms {
				heat[m] = v
			}
		}
	}
	put(w.help, helpHeat)
	put(w.main, 1)
	return heat
}

// tag says which muscle a shape belongs to. zone is used where one shape covers several muscles.
type tag struct {
	m    Muscle
	side int // 1 left, 2 right
	zone func(q V) (Muscle, int, float64)
}

// heatAt is the strength of the red at a point of the surface.
func (s *Scene) heatAt(label int, q V, heat map[Muscle]float64, only int) float64 {
	if label <= 0 || label >= len(s.tags) {
		return 0
	}
	t, k := s.tags[label], 1.0
	if t.zone != nil {
		t.m, t.side, k = t.zone(q)
	}
	if t.m == mNone || (only != 0 && t.side != only) {
		return 0
	}
	return heat[t.m] * k
}

// above splits a shape by a plane through c with normal n: hi on the side of n, lo on the other.
func above(c, n V, hi, lo Muscle, side int) func(V) (Muscle, int, float64) {
	return func(q V) (Muscle, int, float64) {
		if q.sub(c).dot(n) > 0 {
			return hi, side, 1
		}
		return lo, side, 1
	}
}

// seat is the part of the shorts that covers the buttocks.
func seatZone(p Pose) func(V) (Muscle, int, float64) {
	step := func(a, b, x float64) float64 {
		x = math.Max(0, math.Min(1, (x-a)/(b-a)))
		return x * x * (3 - 2*x)
	}
	return func(q V) (Muscle, int, float64) {
		o := q.sub(p.pelvis)
		i := 0
		if o[2] < 0 {
			i = 1
		}
		h, f, out := o.dot(p.up), o.dot(p.front), math.Abs(o[2])
		// Behind the side seam; on the outer side of the hip the muscle reaches further to the front.
		k := step(1.5, -1.5, f-4.5*step(9, 15, out)*step(-6, 2, h))
		thigh := p.knee[i].sub(p.hip[i]).norm()
		k *= step(16, 12, q.sub(p.hip[i]).dot(thigh)) * step(9, 6, h)
		if side := step(7, 11, out) * step(18, 11, q.sub(p.hip[i]).dot(thigh)) * step(9, 6, h); k < .5 && side > 0 {
			return mHipSide, i + 1, side
		}
		return mGlute, i + 1, k
	}
}
