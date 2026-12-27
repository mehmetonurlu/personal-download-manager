package core

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ---------- scheduler ("Scheduler") ----------
//
// Downloads marked Scheduled only run inside the daily time window
// (SchedStart–SchedStop, optionally on selected weekdays). When the window
// closes, the running scheduled downloads are paused and wait for the next one.

// parseClock turns "HH:MM" into minutes after midnight.
func parseClock(s string) (int, bool) {
	p := strings.SplitN(strings.TrimSpace(s), ":", 2)
	if len(p) != 2 {
		return 0, false
	}
	h, err1 := strconv.Atoi(p[0])
	m, err2 := strconv.Atoi(p[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

func normClock(s, def string) string {
	if v, ok := parseClock(s); ok {
		return fmt.Sprintf("%02d:%02d", v/60, v%60)
	}
	return def
}

func dayAllowed(days []int, wd time.Weekday) bool {
	if len(days) == 0 {
		return true
	}
	for _, d := range days {
		if d == int(wd) {
			return true
		}
	}
	return false
}

// InSchedule reports whether t falls inside the scheduler's window.
// A window that crosses midnight (23:00–06:00) belongs to the day it starts on.
func InSchedule(s Settings, t time.Time) bool {
	start, ok1 := parseClock(s.SchedStart)
	stop, ok2 := parseClock(s.SchedStop)
	if !ok1 || !ok2 || start == stop {
		return false
	}
	now := t.Hour()*60 + t.Minute()
	if start < stop {
		return now >= start && now < stop && dayAllowed(s.SchedDays, t.Weekday())
	}
	if now >= start {
		return dayAllowed(s.SchedDays, t.Weekday())
	}
	if now < stop {
		return dayAllowed(s.SchedDays, t.AddDate(0, 0, -1).Weekday())
	}
	return false
}

// schedOpen reports whether scheduled downloads may run now. Caller holds m.mu.
func (m *Manager) schedOpenLocked() bool {
	return m.settings.SchedEnabled && InSchedule(m.settings, time.Now())
}

// enforceScheduleLocked pauses running scheduled downloads while the scheduler is on and its
// window is closed (they continue in the next window). Caller holds m.mu.
func (m *Manager) enforceScheduleLocked() {
	if !m.settings.SchedEnabled || InSchedule(m.settings, time.Now()) {
		return // scheduler off: scheduled downloads simply run
	}
	for id, j := range m.jobs {
		if d := m.downloads[id]; d != nil && d.Scheduled && j.stopReason == "" {
			j.stopReason = "sched"
			d.Phase = "Waiting for the scheduler…"
			m.publishLocked(d)
			go j.kill()
		}
	}
}

// scheduler watches the time window and starts/pauses scheduled downloads.
func (m *Manager) scheduler() {
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	was := false
	for range t.C {
		m.mu.Lock()
		open := m.schedOpenLocked()
		opened := open && !was
		was = open
		m.enforceScheduleLocked()
		waiting := 0
		if opened {
			for _, d := range m.downloads {
				if d.Scheduled && d.Status == StQueued {
					waiting++
				}
			}
		}
		m.mu.Unlock()
		if opened {
			if waiting > 0 {
				m.Broker.Publish("toast", map[string]string{"kind": "info", "msg": "Scheduler: scheduled downloads are starting."})
			}
			m.schedule()
		}
	}
}

// ---------- "When done" (after all downloads finish) ----------

// AfterDone returns the current choice: "" | "sleep" | "shutdown".
func (m *Manager) AfterDone() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.afterDone
}

// SetAfterDone sets what happens when every download is finished.
// It is deliberately not saved: after a restart it is back to "nothing".
func (m *Manager) SetAfterDone(a string) string {
	if a != "sleep" && a != "shutdown" {
		a = ""
	}
	m.mu.Lock()
	m.afterDone = a
	m.mu.Unlock()
	m.CancelPower() // also forgets what finished before: only what finishes from now on counts
	m.Broker.Publish("afterDone", map[string]interface{}{"action": a})
	return a
}

// allDoneLocked: nothing is running or waiting in the queue (paused and failed ones don't count),
// and nobody is watching a video in the player.
func (m *Manager) allDoneLocked() bool {
	if len(m.jobs) > 0 || m.playing > 0 {
		return false
	}
	for _, d := range m.downloads {
		if d.Status == StQueued || d.Status == StStarting || d.Status == StDownloading || d.Status == StProcessing {
			return false
		}
	}
	return true
}

var powerCountdown = 60 * time.Second // a variable only so tests can shorten it

// notePowerLocked is called when a download ends for good (finished or failed): once nothing
// is left running or waiting, the "When done" countdown starts. Caller holds m.mu.
func (m *Manager) notePowerLocked() {
	if m.afterDone == "" {
		return
	}
	m.powerPending = true
	m.checkPowerLocked()
}

// checkPowerLocked starts the countdown when something finished earlier and now everything
// is done (also when the last open video player is closed). Caller holds m.mu.
func (m *Manager) checkPowerLocked() {
	if m.powerPending && m.afterDone != "" && m.allDoneLocked() {
		m.powerPending = false
		m.startPowerCountdownLocked()
	}
}

// startPowerCountdownLocked shows the 60 s countdown; the computer sleeps/shuts down
// unless the user cancels. Caller holds m.mu.
func (m *Manager) startPowerCountdownLocked() {
	action := m.afterDone
	if action == "" || m.powerTimer != nil {
		return
	}
	deadline := time.Now().Add(powerCountdown)
	var t *time.Timer
	t = time.AfterFunc(powerCountdown, func() {
		m.mu.Lock()
		if m.powerTimer != t { // cancelled (or replaced) meanwhile
			m.mu.Unlock()
			return
		}
		m.powerTimer = nil
		if m.afterDone != action || !m.allDoneLocked() {
			// something started again during the countdown (a new download, the scheduler,
			// the player): wait until that is finished too
			m.powerPending = m.afterDone != ""
			m.mu.Unlock()
			m.Broker.Publish("powerCountdown", map[string]interface{}{"action": ""})
			return
		}
		m.afterDone = ""
		m.mu.Unlock()
		m.Broker.Publish("afterDone", map[string]interface{}{"action": ""})
		m.Broker.Publish("powerCountdown", map[string]interface{}{"action": ""})
		m.Save(true)
		if m.platform != nil {
			if err := m.platform.Power(action); err != nil {
				msg := "The computer could not be put to sleep: "
				if action == "shutdown" {
					msg = "The computer could not be shut down: "
				}
				m.Broker.Publish("toast", map[string]string{"kind": "error", "msg": msg + err.Error()})
			}
		}
	})
	m.powerTimer = t
	payload := map[string]interface{}{"action": action, "deadline": deadline.UnixMilli(), "seconds": int(powerCountdown / time.Second)}
	m.Broker.Publish("powerCountdown", payload)
	if m.platform != nil {
		go func() {
			m.platform.ShowWindow()
			msg := "The computer will go to sleep in 60 seconds. Open the app to cancel."
			if action == "shutdown" {
				msg = "The computer will shut down in 60 seconds. Open the app to cancel."
			}
			m.notify("Downloads finished", msg)
		}()
	}
}

// CancelPower stops a running countdown (the user pressed "Cancel").
func (m *Manager) CancelPower() bool {
	m.mu.Lock()
	ok := m.cancelPowerLocked()
	m.powerPending = false
	m.mu.Unlock()
	return ok
}

// cancelPowerLocked stops a running countdown because something started again; the
// countdown comes back once that is finished too. Caller holds m.mu.
func (m *Manager) cancelPowerLocked() bool {
	t := m.powerTimer
	if t == nil {
		return false
	}
	m.powerTimer = nil
	t.Stop()
	m.powerPending = m.afterDone != ""
	m.Broker.Publish("powerCountdown", map[string]interface{}{"action": ""})
	return true
}
