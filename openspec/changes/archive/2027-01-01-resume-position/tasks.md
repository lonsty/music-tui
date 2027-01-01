# Tasks

- [x] Migration v13 `track_resume` table + store API (save/read/clear/list/clear-all) with cascade on track delete
- [x] TUI setting `resume_memory` On/Off in settings overlay (after ReplayGain), restored/saved, global helpers
- [x] Playback resumes saved positions (manual/auto/queue/restore), periodic + on pause/stop/quit flush with end-of-track clearing
- [x] CLI `--list-resume-positions[-json]`, `--clear-resume-positions`; README / CHANGELOG / help / completion
- [x] Tests for store, TUI setting and resume/flush behaviour, CLI; gates, archive and validate
