package raft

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

type State struct {
	// persistent state
	currentTerm uint64 // last term server has seen
	votedFor    string // candidateId that received vote in the current term
	log         []LogEntry

	// volatile state (all servers)
	commitIndex uint64 // index of highest log entry known to be committed
	lastApplied uint64 // index of highest log entry applied to state machine

	// volatile state (only leader) -- to be reinitialized after election!
	nextIndex  map[string]uint64 // for each server, index of the next log entry to send to that server
	matchIndex map[string]uint64 // for each server, index of the highest log entry known to be replicated on server
}

func NewState() *State {
	return &State{
		currentTerm: 0,
		votedFor:    "",
		log:         []LogEntry{},

		commitIndex: 0,
		lastApplied: 0,

		nextIndex:  make(map[string]uint64),
		matchIndex: make(map[string]uint64),
	}
}

// save in persistent memory currentTerm, votedFor and log
func (s *State) SavePersistentFields() error {

}

func (s *State) AddLogEntry(entry LogEntry) error {

}

func (s *State) ClearLeaderFields() {
	s.nextIndex = make(map[string]uint64)
	s.matchIndex = make(map[string]uint64)
}
