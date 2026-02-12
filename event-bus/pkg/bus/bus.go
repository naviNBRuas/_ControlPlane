package bus

import (
	"context"
	"errors"
	"regexp"
	"sync"
	"time"
)

var (
	ErrTopicRequired = errors.New("topic required")
	ErrBusClosed     = errors.New("bus is closed")
)

// Event represents a typed event delivered on the bus.
type Event struct {
	Topic     string
	Payload   any
	Metadata  map[string]string
	Timestamp time.Time
}

// Subscription represents a consumer stream.
type Subscription struct {
	C      <-chan Event
	cancel func()
}

// Cancel stops the subscription.
func (s Subscription) Cancel() { s.cancel() }

// subscriber is an internal wrapper for safe channel handling.
type subscriber struct {
	mu     sync.Mutex
	ch     chan Event
	closed bool
}

func newSubscriber(buffer int) *subscriber {
	return &subscriber{
		ch: make(chan Event, buffer),
	}
}

func (s *subscriber) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.ch)
	}
}

func (s *subscriber) publish(ctx context.Context, e Event, retries int, backoff time.Duration, bestEffort bool) error {
	for attempt := 0; attempt <= retries; attempt++ {
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			return nil // Subscription cancelled/closed, ignore.
		}

		select {
		case s.ch <- e:
			s.mu.Unlock()
			return nil // Delivered
		case <-ctx.Done():
			s.mu.Unlock()
			return ctx.Err()
		default:
			if bestEffort {
				s.mu.Unlock()
				return nil // Drop
			}
			// Buffer full, not best effort.
			// Unlock to allow Cancel() to happen while we wait.
			s.mu.Unlock()
		}

		if attempt < retries {
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	return nil
}

// Bus is an in-memory fan-out bus.
type Bus struct {
	mu           sync.RWMutex
	subs         map[string][]*subscriber
	wildcardSubs map[*regexp.Regexp][]*subscriber
	buffer       int
	retries      int
	backoff      time.Duration
	bestEffort   bool
	closed       bool
}

// Options configures the in-memory bus.
type Options struct {
	Buffer     int
	Retries    int
	Backoff    time.Duration
	BestEffort bool
}

// New creates a Bus with optional channel buffer.
func New(buffer int) *Bus {
	return NewWithOptions(Options{Buffer: buffer, BestEffort: true, Retries: 0, Backoff: 10 * time.Millisecond})
}

// NewWithOptions creates a bus with additional delivery semantics.
func NewWithOptions(opts Options) *Bus {
	buf := opts.Buffer
	if buf < 1 {
		buf = 1
	}
	if opts.Backoff <= 0 {
		opts.Backoff = 10 * time.Millisecond
	}
	return &Bus{
		subs:         make(map[string][]*subscriber),
		wildcardSubs: make(map[*regexp.Regexp][]*subscriber),
		buffer:       buf,
		retries:      opts.Retries,
		backoff:      opts.Backoff,
		bestEffort:   opts.BestEffort,
	}
}

// Subscribe registers a subscriber for a specific topic.
func (b *Bus) Subscribe(topic string) Subscription {
	return b.subscribe(topic, nil)
}

// SubscribePattern registers a subscriber for a regex pattern.
func (b *Bus) SubscribePattern(pattern string) Subscription {
	re := regexp.MustCompile(pattern)
	return b.subscribe("", re)
}

func (b *Bus) subscribe(topic string, pattern *regexp.Regexp) Subscription {
	sub := newSubscriber(b.buffer)
	var once sync.Once

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		sub.close() // Close immediately
		return Subscription{C: sub.ch, cancel: func() {}}
	}

	if pattern != nil {
		b.wildcardSubs[pattern] = append(b.wildcardSubs[pattern], sub)
	} else {
		b.subs[topic] = append(b.subs[topic], sub)
	}
	b.mu.Unlock()

	cancel := func() {
		once.Do(func() {
			// 1. Remove from Bus maps to prevent new Publishes from finding it.
			b.mu.Lock()
			if !b.closed { // If bus is closed, maps are already cleared/nil
				if pattern != nil {
					subs := b.wildcardSubs[pattern]
					for i, s := range subs {
						if s == sub {
							b.wildcardSubs[pattern] = append(subs[:i], subs[i+1:]...)
							break
						}
					}
					if len(b.wildcardSubs[pattern]) == 0 {
						delete(b.wildcardSubs, pattern)
					}
				} else {
					subs := b.subs[topic]
					for i, s := range subs {
						if s == sub {
							b.subs[topic] = append(subs[:i], subs[i+1:]...)
							break
						}
					}
					if len(b.subs[topic]) == 0 {
						delete(b.subs, topic)
					}
				}
			}
			b.mu.Unlock()

			// 2. Safe close the subscriber channel
			sub.close()
		})
	}

	return Subscription{C: sub.ch, cancel: cancel}
}

// Publish delivers an event to all subscribers of its topic.
func (b *Bus) Publish(ctx context.Context, e Event) error {
	if e.Topic == "" {
		return ErrTopicRequired
	}
	if e.Timestamp.IsZero() {
		e.Timestamp = time.Now().UTC()
	}

	b.mu.RLock()
	if b.closed {
		b.mu.RUnlock()
		return ErrBusClosed
	}

	// Snapshot subscribers to avoid holding bus lock during delivery
	var targets []*subscriber

	// Exact matches
	if exact, ok := b.subs[e.Topic]; ok {
		targets = append(targets, exact...)
	}

	// Wildcard matches
	for re, subs := range b.wildcardSubs {
		if re.MatchString(e.Topic) {
			targets = append(targets, subs...)
		}
	}
	b.mu.RUnlock()

	if len(targets) == 0 {
		return nil
	}

	// Deliver
	for _, sub := range targets {
		if err := sub.publish(ctx, e, b.retries, b.backoff, b.bestEffort); err != nil {
			return err
		}
	}
	return nil
}

// Close shuts down the bus and closes all subscription channels.
func (b *Bus) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return
	}
	b.closed = true

	// Close all exact subscribers
	for _, subs := range b.subs {
		for _, sub := range subs {
			sub.close()
		}
	}
	b.subs = nil

	// Close all wildcard subscribers
	for _, subs := range b.wildcardSubs {
		for _, sub := range subs {
			sub.close()
		}
	}
	b.wildcardSubs = nil
}
