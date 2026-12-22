// SPDX-License-Identifier: BUSL-1.1

// macapp_run serves application events on the calling thread, which must be
// the process's first, until macapp_stop.
void macapp_run(void);

// macapp_stop ends macapp_run, from any thread, before or during it.
void macapp_stop(void);
