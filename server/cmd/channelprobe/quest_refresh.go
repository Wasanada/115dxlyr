package main

import (
	"dnflocal/internal/quest"
	"dnflocal/internal/tutorial"
)

// bindQuestLevelRefresh lets combat experience raised in a tutorial/scene
// session request the existing end-of-frame quest refresh. Refresh reloads the
// persisted total and both role copies. A level-up emits only NOTI21; the
// trigger and completion snapshots (NOTI291/342) accompany quest state changes.
func bindQuestLevelRefresh(scene *tutorial.Session, qs *quest.Session) {
	if scene == nil {
		return
	}
	if qs == nil || scene.Role == 0 || scene.Role != qs.Role.ID {
		scene.OnLevelUp = nil
		return
	}
	scene.OnLevelUp = func() { qs.AvailableDirty = true }
}

func questRefreshPackets(packets []quest.Packet, availableOnly bool) []quest.Packet {
	if !availableOnly {
		return packets
	}
	for _, p := range packets {
		if p.ID == 21 {
			return []quest.Packet{p}
		}
	}
	return nil
}
