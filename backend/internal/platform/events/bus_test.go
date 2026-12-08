package events

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testEvent struct{ ID int }

func (testEvent) EventName() string { return "test.happened" }

func TestBus_PublishDeliversToSubscribersInOrder(t *testing.T) {
	bus := NewBus()
	var got []string
	bus.Subscribe("test.happened", func(_ context.Context, e Event) error {
		got = append(got, "first")
		assert.Equal(t, 7, e.(testEvent).ID)
		return nil
	})
	bus.Subscribe("test.happened", func(context.Context, Event) error {
		got = append(got, "second")
		return nil
	})
	bus.Subscribe("other.event", func(context.Context, Event) error {
		got = append(got, "other")
		return nil
	})

	require.NoError(t, bus.Publish(context.Background(), testEvent{ID: 7}))
	assert.Equal(t, []string{"first", "second"}, got)
}

func TestBus_PublishRunsAllHandlersAndJoinsErrors(t *testing.T) {
	bus := NewBus()
	boom := errors.New("boom")
	called := 0
	bus.Subscribe("test.happened", func(context.Context, Event) error { called++; return boom })
	bus.Subscribe("test.happened", func(context.Context, Event) error { called++; return nil })

	err := bus.Publish(context.Background(), testEvent{})
	require.ErrorIs(t, err, boom)
	assert.Equal(t, 2, called)
}

func TestBus_PublishWithoutSubscribers(t *testing.T) {
	require.NoError(t, NewBus().Publish(context.Background(), testEvent{}))
}
