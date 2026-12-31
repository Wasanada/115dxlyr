package main

import (
	"dnflocal/internal/characters"
	"dnflocal/internal/quest"
	"dnflocal/internal/tutorial"
	"testing"
)

func TestBindQuestLevelRefreshMarksMatchingSessionDirty(t *testing.T) {
	qs := &quest.Session{Role: characters.Role{ID: 7}}
	scene := &tutorial.Session{Role: 7}

	bindQuestLevelRefresh(scene, qs)
	if scene.OnLevelUp == nil {
		t.Fatal("level-up callback was not installed for the matching role")
	}
	scene.OnLevelUp()
	if !qs.Dirty {
		t.Fatal("level-up did not request a quest refresh")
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
