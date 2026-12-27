CREATE TABLE `progress_photos` (
	`id` text PRIMARY KEY NOT NULL,
	`taken_at` integer NOT NULL,
	`body_weight_kg` real,
	`created_at` integer NOT NULL,
	`updated_at` integer NOT NULL,
	`deleted_at` integer
);
--> statement-breakpoint
CREATE INDEX `progress_photos_taken_at_idx` ON `progress_photos` (`taken_at`);