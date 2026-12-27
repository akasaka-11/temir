// This file is required for Expo/React Native SQLite migrations - https://orm.drizzle.team/quick-sqlite/expo

import journal from './meta/_journal.json';
import m0000 from './0000_init.sql';
import m0001 from './0001_cardio_and_template_sets.sql';
import m0002 from './0002_template_reps_range.sql';
import m0003 from './0003_workout_body_weight.sql';
import m0004 from './0004_progress_photos.sql';

  export default {
    journal,
    migrations: {
      m0000,
m0001,
m0002,
m0003,
m0004
    }
  }
  