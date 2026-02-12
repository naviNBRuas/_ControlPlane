package bus

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestPublishSubscribe(t *testing.T) {
	b := New(2)
	sub := b.Subscribe("widgets")
	defer sub.Cancel()

	ev := Event{Topic: "widgets", Payload: map[string]any{"id": 1}}
	if err := b.Publish(context.Background(), ev); err != nil {
		t.Fatalf("publish failed: %v", err)
	}

	select {
	case got := <-sub.C:
		if got.Topic != ev.Topic {
			t.Fatalf("expected topic %s, got %s", ev.Topic, got.Topic)
		}
	case <-time.After(time.Second):
		t.Fatalf("timeout waiting for event")
	}
}

func TestCancelRemovesSubscriber(t *testing.T) {
	b := New(1)
	sub := b.Subscribe("widgets")
	sub.Cancel()

	// Publish should not panic or deliver.
	_ = b.Publish(context.Background(), Event{Topic: "widgets"})
	select {
	case _, ok := <-sub.C:
		if ok {
			t.Fatalf("expected channel to be closed")
		}
	default:
	}
}

func TestPublishRetriesWhenNotBestEffort(t *testing.T) {
	b := NewWithOptions(Options{Buffer: 0, BestEffort: false, Retries: 2, Backoff: 5 * time.Millisecond})
	sub := b.Subscribe("widgets")
	defer sub.Cancel()

	done := make(chan struct{})
	go func() {
		// Drain after a short pause to force at least one retry
		time.Sleep(5 * time.Millisecond)
		<-sub.C
		close(done)
	}()

	if err := b.Publish(context.Background(), Event{Topic: "widgets"}); err != nil {
		t.Fatalf("publish failed: %v", err)
	}

	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("expected event delivered after retries")
	}
}

func TestDoubleCancel(t *testing.T) {
	b := New(1)
	sub := b.Subscribe("topic")
	
	// First cancel
	sub.Cancel()
	
	// Second cancel should not panic
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("Cancel panicked on second call: %v", r)
			}
		}()
		sub.Cancel()
	}()
}

func TestWildcardSubscription(t *testing.T) {
	b := New(2)
	// Match "user.created", "user.deleted", etc.
	// Regex: ^user\..*
	sub := b.SubscribePattern(`^user\..*`)
	defer sub.Cancel()

	events := []Event{
		{Topic: "user.created", Payload: 1},
		{Topic: "user.deleted", Payload: 2},
		{Topic: "order.created", Payload: 3}, // Should not match
	}

	for _, e := range events {
		_ = b.Publish(context.Background(), e)
	}

	// Expect 2 events
	for i := 0; i < 2; i++ {
		select {
		case got := <-sub.C:
			if got.Topic == "order.created" {
				t.Fatalf("received unexpected topic: %s", got.Topic)
			}
		case <-time.After(100 * time.Millisecond):
			t.Fatalf("timeout waiting for event %d", i)
		}
	}

	// Verify empty
	select {
	case e := <-sub.C:
		t.Fatalf("received unexpected event: %v", e)
	default:
	}
}

func TestBusClose(t *testing.T) {
	b := New(1)
	sub := b.Subscribe("foo")
	
	b.Close()

	// 1. Channel should be closed
	select {
	case _, ok := <-sub.C:
		if ok {
			t.Fatalf("channel should be closed")
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatalf("timeout waiting for close")
	}

	// 2. Publish should fail
	if err := b.Publish(context.Background(), Event{Topic: "foo"}); !errors.Is(err, ErrBusClosed) {
		t.Fatalf("expected ErrBusClosed, got %v", err)
	}

	// 3. New Subscribe should return closed channel
	sub2 := b.Subscribe("bar")
	select {
	case _, ok := <-sub2.C:
		if ok {
			t.Fatalf("new sub channel should be closed")
		}
	default:
	}
}

func TestConcurrentAccess(t *testing.T) {
	b := New(100)
	var wg sync.WaitGroup
	
	// 10 concurrent subscribers
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sub := b.Subscribe("concurrent")
			defer sub.Cancel()
			for range sub.C {
				// drain
			}
		}()
	}

	// 10 concurrent publishers
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				b.Publish(context.Background(), Event{Topic: "concurrent"})
			}
		}()
	}

	// Random closer
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(50 * time.Millisecond)
		b.Close()
	}()

	wg.Wait()
}
