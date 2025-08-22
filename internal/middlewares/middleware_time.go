package middlewares

import (
	"time"

	"github.com/elithsar/rss-feed/internal/commands"
)

func MiddlewareIntervalRepeat(
	handler func(
		s *commands.State,
		cmd commands.Command,
		timeBetweenRequests time.Duration,
	) error,
	intervalRepeat time.Duration,
) func(*commands.State, commands.Command) error {
	return func(state *commands.State, cmd commands.Command) error {
		return handler(state, cmd, intervalRepeat)
	}
}
