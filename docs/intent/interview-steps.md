# Interview steps

Confirmed intent.

- **Outcome:** Each job has an ordered list of interview steps. The user ticks them off to track how far along the interview is.
- **Extraction:** If the posting has a section describing the interview process, extraction creates one step per stage. Each step has a short name and a details field holding everything the posting states about it (duration, people, format, topics). If there is no such section, the list is empty.
- **Manual entry:** The new-job form lets the user add, edit and remove steps by hand, whether or not extraction found any. Extracted steps pre-fill the form for review, like skills.
- **Tracking:** The job detail page shows the steps with a done checkbox each, tickable in any order. Steps can be added, renamed, edited, deleted and ticked after creation. New steps are appended at the end.
- **Data:** New `job_interview_steps` table, one job to many steps, same pattern as `job_skills`. Columns: job id, position, name, details, done. Cascade-deletes with the job. Migrated alongside `JobSkill`.
- **UI:** shadcn/ui components.
- **Out of scope:** Progress on the job list (detail page only), dates, scheduling, pass/fail outcomes, extra notes, drag-and-drop reordering, reminders, any progress display richer than a checkbox.
