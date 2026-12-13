package library

import (
	"fmt"
	"sort"
)

// MaxRollingWindow is the most episodes a show's rolling window may keep ahead.
const MaxRollingWindow = 100

// RollingPlan is what a rolling window changes in a show.
type RollingPlan struct {
	// HasBaseline is false when none of the show's episodes is known to be
	// watched: the window has no starting point, so nothing changes.
	HasBaseline bool
	// Monitor and Unmonitor list the episodes that change.
	Monitor   []int64
	Unmonitor []int64
}

// PlanRollingWindow works out which episodes of a show to monitor so that the
// n episodes after the furthest one watched are wanted. watched holds
// {season, episode} pairs that were played. Specials are left out of the
// count and never touched. An episode that has a file (or is downloading) is
// never changed, whatever its place. Every other episode is monitored when it
// is inside the window and not monitored otherwise (the ones already watched
// included). With nothing watched there is no baseline and nothing changes, so
// a show set to follow only new episodes is not pulled back to its first one.
func PlanRollingWindow(eps []Episode, watched map[[2]int]bool, n int) RollingPlan {
	var plan RollingPlan
	if n <= 0 {
		return plan
	}
	reg := make([]Episode, 0, len(eps))
	for _, e := range eps {
		if e.Season > 0 {
			reg = append(reg, e)
		}
	}
	sort.SliceStable(reg, func(i, j int) bool {
		if reg[i].Season != reg[j].Season {
			return reg[i].Season < reg[j].Season
		}
		return reg[i].Episode < reg[j].Episode
	})
	last := -1
	for i, e := range reg {
		if watched[[2]int{e.Season, e.Episode}] {
			last = i
		}
	}
	if last < 0 {
		return plan
	}
	plan.HasBaseline = true
	for i, e := range reg {
		if e.Status != StatusMissing || e.FilePath != "" {
			continue // already here or on its way: left alone
		}
		inside := i > last && i <= last+n
		switch {
		case inside && !e.Monitored:
			plan.Monitor = append(plan.Monitor, e.ID)
		case !inside && e.Monitored:
			plan.Unmonitor = append(plan.Unmonitor, e.ID)
		}
	}
	return plan
}

// WatchedEpisodes returns the {season, episode} pairs of a show that a media
// server says were played.
func (r *Repo) WatchedEpisodes(seriesID int64) (map[[2]int]bool, error) {
	rows, err := r.db.Query(`SELECT season, episode FROM watched WHERE kind = 'episode' AND title_id = ? AND plays > 0`, seriesID)
	if err != nil {
		return nil, fmt.Errorf("list watched episodes of series %d: %w", seriesID, err)
	}
	defer rows.Close()
	out := map[[2]int]bool{}
	for rows.Next() {
		var s, e int
		if err := rows.Scan(&s, &e); err != nil {
			return nil, fmt.Errorf("scan watched episode: %w", err)
		}
		out[[2]int{s, e}] = true
	}
	return out, rows.Err()
}

// SetSeriesRollingWindow sets how many episodes a show keeps ahead of the last
// one watched (0 = off).
func (r *Repo) SetSeriesRollingWindow(id int64, n int) error {
	if n < 0 || n > MaxRollingWindow {
		return fmt.Errorf("set series %d rolling window: %d is not between 0 and %d", id, n, MaxRollingWindow)
	}
	if _, err := r.db.Exec(`UPDATE series SET rolling_window = ? WHERE id = ?`, n, id); err != nil {
		return fmt.Errorf("set series %d rolling window: %w", id, err)
	}
	return nil
}

// ApplyRollingWindow applies the show's rolling window (when it has one) to its
// episodes' monitored flags, from the watch data on record. Only the monitored
// flag changes; no file is touched. When the show has episodes to monitor,
// its own Monitored switch is turned on too. It reports the plan it applied.
func (r *Repo) ApplyRollingWindow(s Series) (RollingPlan, error) {
	if s.RollingWindow <= 0 {
		return RollingPlan{}, nil
	}
	eps, err := r.ListEpisodes(s.ID)
	if err != nil {
		return RollingPlan{}, err
	}
	watched, err := r.WatchedEpisodes(s.ID)
	if err != nil {
		return RollingPlan{}, err
	}
	plan := PlanRollingWindow(eps, watched, s.RollingWindow)
	if len(plan.Monitor)+len(plan.Unmonitor) == 0 {
		return plan, nil
	}
	tx, err := r.db.Begin()
	if err != nil {
		return plan, fmt.Errorf("begin rolling window of series %d: %w", s.ID, err)
	}
	defer tx.Rollback()
	for _, set := range []struct {
		ids []int64
		on  bool
	}{{plan.Monitor, true}, {plan.Unmonitor, false}} {
		for _, id := range set.ids {
			if _, err := tx.Exec(`UPDATE episodes SET monitored = ? WHERE id = ?`, set.on, id); err != nil {
				return plan, fmt.Errorf("rolling window of series %d: episode %d: %w", s.ID, id, err)
			}
		}
	}
	if len(plan.Monitor) > 0 && !s.Monitored {
		if _, err := tx.Exec(`UPDATE series SET monitored = 1 WHERE id = ?`, s.ID); err != nil {
			return plan, fmt.Errorf("rolling window of series %d: %w", s.ID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return plan, fmt.Errorf("commit rolling window of series %d: %w", s.ID, err)
	}
	return plan, nil
}
