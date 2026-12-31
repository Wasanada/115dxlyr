package main

import (
	"dnflocal/internal/characters"
	"dnflocal/internal/quest"
	"dnflocal/internal/tutorial"
	"testing"
)

func TestBindQuestLevelRefreshMarksMatchingSession(t *testing.T) {
	qs := &quest.Session{Role: characters.Role{ID: 7}}
	scene := &tutorial.Session{Role: 7}

	bindQuestLevelRefresh(scene, qs)
	if scene.OnLevelUp == nil {
		t.Fatal("level-up callback was not installed for the matching role")
	}
	scene.OnLevelUp()
	if !qs.AvailableDirty || qs.Dirty {
		t.Fatalf("level-up requested wrong refresh: dirty=%t availableDirty=%t", qs.Dirty, qs.AvailableDirty)
	}

	// A reused scene must never mark another role's quest session dirty.
	other := &tutorial.Session{Role: 8}
	bindQuestLevelRefresh(other, qs)
	if other.OnLevelUp != nil {
		t.Fatal("level-up callback installed on a scene for another role")
	}
	bindQuestLevelRefresh(scene, nil)
	if scene.OnLevelUp != nil {
		t.Fatal("level-up callback survived removal of the quest session")
	}
}

func TestQuestRefreshPacketsLevelUpSendsOnlyAvailableList(t *testing.T) {
	packets := []quest.Packet{
		{Name: "quest_triggers_restored", Kind: 0, ID: 291},
		{Name: "quests_completed_restored", Kind: 0, ID: 342},
		{Name: "quests_available", Kind: 0, ID: 21},
	}
	levelUp := questRefreshPackets(packets, true)
	if len(levelUp) != 1 || levelUp[0].ID != 21 {
		t.Fatalf("level-up refresh packets=%+v, want only NOTI21", levelUp)
	}
	if got := questRefreshPackets(packets, false); len(got) != len(packets) {
		t.Fatalf("full refresh dropped packets: %+v", got)
	}
}
