package main

import (
	"dnflocal/internal/quest"
	"dnflocal/internal/tutorial"
)

// bindQuestLevelRefresh lets combat experience raised in a tutorial/scene
// session request the existing end-of-frame quest refresh. Refresh reloads the
// persisted total, updates both role copies to the resulting level, and emits
// the fresh available-quest list (including newly unlocked follow-up quests).
func bindQuestLevelRefresh(scene *tutorial.Session, qs *quest.Session) {
	if scene == nil {
		return
	}
	if qs == nil || scene.Role == 0 || scene.Role != qs.Role.ID {
		scene.OnLevelUp = nil
		return
	}
	scene.OnLevelUp = func() { qs.Dirty = true }
}
