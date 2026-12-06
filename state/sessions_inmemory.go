package state

import (
	"iter"
	"slices"
	"sync"
)

type Sessions struct {
	o        sync.Once
	lock     sync.RWMutex
	event    chan struct{}
	Sessions map[string]*Session
}

func (s *Sessions) init() {
	s.o.Do(func() {
		s.Sessions = make(map[string]*Session)
		s.event = make(chan struct{})
	})
}

// Names returns the names in the current session
func (s *Sessions) Names() []string {
	var names []string
	for key := range s.Sessions {
		names = append(names, key)
	}

	slices.Sort(names)

	return names
}

// Get returns the session
func (s *Sessions) Get(name string) (*Session, bool) {
	s.init()

	s.lock.RLock()
	session, ok := s.Sessions[name]
	s.lock.RUnlock()
	return session, ok
}

func (s *Sessions) Fetch(name string) *Session {
	session, ok := s.Get(name)

	if !ok {
		s.lock.Lock()
		// check again, someone might have created
		// it while we were reading
		session, ok = s.Sessions[name]
		if !ok {
			session = newSession(name)
			s.Sessions[name] = session
			close(s.event)
			s.event = make(chan struct{})
		}
		s.lock.Unlock()
	}

	return session
}

func (s *Sessions) Delete(name string) {
	s.init()

	s.lock.Lock()
	defer s.lock.Unlock()

	delete(s.Sessions, name)
	close(s.event)
	s.event = make(chan struct{})
}

// Wait blocks until a new session has appeared.
func (s *Sessions) Wait() chan struct{} {
	s.lock.RLock()
	c := s.event
	s.lock.RUnlock()
	return c
}

type Session struct {
	Name    string
	event   chan struct{}
	lock    sync.RWMutex
	context []Msg
	// TODO: We should make another type that allows tracking a TTL
	// for this. Then we don't leave stale messages in here.
	active map[string]*Msg
}

func newSession(name string) *Session {
	s := &Session{
		Name:   name,
		event:  make(chan struct{}),
		active: make(map[string]*Msg),
	}
	return s
}

// Messages returns the contexts as [Message] interfaces
func (s *Session) Messages() []Message {
	s.lock.RLock()
	defer s.lock.RUnlock()

	msgs := make([]Message, len(s.context))
	for x := range s.context {
		msgs[x] = &s.context[x]
	}
	return msgs
}

// Push places the latest message into the context
func (s *Session) Push(msg Message) {
	_ = s.push(msg, true)
}

func (s *Session) push(msg Message, lock bool) *Msg {
	if lock {
		s.lock.Lock()
		defer s.lock.Unlock()
	}

	close(s.event)
	s.event = make(chan struct{})
	s.context = append(s.context, MessageToMsg(msg))

	return &s.context[len(s.context)-1]
}

func (s *Session) append(msgID string, msg Message, lock bool) *Msg {
	if lock {
		s.lock.Lock()
		defer s.lock.Unlock()
	}

	active, ok := s.active[msgID]
	if !ok {
		return nil
	}

	close(s.event)
	s.event = make(chan struct{})

	switch {
	case msg.Content() != "":
		active.content = active.content + msg.Content()
	case msg.Thought() != "":
		active.thought = active.thought + msg.Thought()
	}

	return active
}

// Sync is a [ResponseSync] implementation that is used to store the response
// in the context.
func (s *Session) Sync(msgID string) ResponseSync {
	return func(msg Message, finished bool) error {
		s.lock.Lock()
		defer s.lock.Unlock()

		if _, ok := s.active[msgID]; !ok {
			s.active[msgID] = s.push(msg, false)
		} else {
			s.append(msgID, msg, false)
		}

		if finished {
			delete(s.active, msgID)
		}

		return nil
	}
}

// Contexts returns an iterator which locks the session context until it is exhausted
func (s *Session) Contexts(from int) iter.Seq2[*Msg, int] {
	s.lock.RLock()
	return func(yield func(msg *Msg, index int) bool) {
		defer s.lock.RUnlock()

		for x := from; x < len(s.context); x++ {
			if !yield(&s.context[x], x) {
				return
			}
		}
	}
}

// ActiveMessage returns a message at the given index if it is currently
// active. If not active, or the message doesn't exist, an empty Msg and
// false is returned.
func (s *Session) ActiveMessage(index int) (Msg, bool) {
	s.lock.RLock()
	defer s.lock.RUnlock()

	msg := s.message(index, false)
	for _, active := range s.active {
		if msg == active {
			return *msg, true
		}
	}

	return Msg{}, false
}

// message returns a pointer to the message at the given index,
// if there is no message nil is returned
func (s *Session) message(index int, lock bool) *Msg {
	if lock {
		s.lock.RLock()
		defer s.lock.RUnlock()
	}

	if len(s.context) <= index {
		return nil
	}

	return &s.context[index]
}

// Clear removes all the context for the session
func (s *Session) Reset(msgs ...Message) {
	s.lock.Lock()
	defer s.lock.Unlock()

	close(s.event)
	s.event = make(chan struct{})
	s.context = make([]Msg, len(msgs))
	for x := range msgs {
		s.context[x] = MessageToMsg(msgs[x])
	}
}

// return a channel which will return when the next event has occured. This calls
// an internal lock to fetch the appropriate channel.
func (s *Session) Wait() chan struct{} {
	s.lock.RLock()
	c := s.event
	s.lock.RUnlock()
	return c
}
