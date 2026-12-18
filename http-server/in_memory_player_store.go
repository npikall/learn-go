package main

type InMemoryPlayerStore struct {
	store map[string]int
}

func NewInMemoryPlayerStore() *InMemoryPlayerStore {
	return &InMemoryPlayerStore{
		store: map[string]int{},
	}
}

func (im *InMemoryPlayerStore) GetPlayerScore(name string) int {
	return im.store[name]
}

func (im *InMemoryPlayerStore) RecordWin(name string) {
	im.store[name]++
}

func (im *InMemoryPlayerStore) GetLeagueTable() []Player {
	var league []Player
	for name, wins := range im.store {
		league = append(league, Player{name, wins})
	}
	return league
}
