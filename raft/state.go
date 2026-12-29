package raft

import "sync"

// CommandType ""enum""
type CommandType string

const (
	CommandGet CommandType = "GET"
	CommandSet CommandType = "SET"
	CommandDel CommandType = "DEL"
)

type LogEntry struct {
	// term, index, command, key, value
	term    uint64
	index   uint64
	command CommandType
	key     string
	value   string
}

type PersistentState struct {
	// persistent state
	CurrentTerm uint64     `json:"current_term"` // last term server has seen
	VotedFor    string     `json:"voted_for"`    // candidateId that received vote in the current term
	Log         []LogEntry `json:"log"`
}

type State struct {
	// mutex
	mu sync.RWMutex

	// persistent state
	persistentState PersistentState

	// volatile state (all servers)
	commitIndex uint64 // index of highest log entry known to be committed
	lastApplied uint64 // index of highest log entry applied to state machine

	// volatile state (only leader) -- to be reinitialized after election!
	nextIndex  map[string]uint64 // for each server, index of the next log entry to send to that server
	matchIndex map[string]uint64 // for each server, index of the highest log entry known to be replicated on server
}

func NewStateFromPersistent(pers PersistentState) *State {
	return &State{
		mu: sync.RWMutex{},

		persistentState: pers,

		commitIndex: 0,
		lastApplied: 0,

		nextIndex:  make(map[string]uint64),
		matchIndex: make(map[string]uint64),
	}
}

func NewState() *State {
	pers := PersistentState{
		CurrentTerm: 0,
		VotedFor:    "",
		Log:         []LogEntry{},
	}
	return NewStateFromPersistent(pers)
}

func loadPersistentState(path string) PersistentState {
	//...
}

// save in persistent memory currentTerm, votedFor and log
func (s *State) SavePersistentFields() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return nil
}

func (s *State) AddLogEntries(entry []LogEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return nil
}

func (s *State) ClearLeaderFields() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextIndex = make(map[string]uint64)
	s.matchIndex = make(map[string]uint64)
}

func (s *State) UpdateNextIndex(serverId string, index uint64) {

}

func (s *State) UpdateMatchIndex(serverId string, index uint64) {

}
