package breaker

import (
	"context"
	"example.com/go58/probe"
)

func Process(ctx context.Context, values []probe.CircuitProbe, deliver func(probe.CircuitProbe) error) error {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		select { case <-ctx.Done(): return ctx.Err(); default: }
		if _, ok := seen[value.ID]; ok { continue }
		seen[value.ID] = struct{}{}
		if err := probe.Validate(value); err != nil { return err }
		if err := deliver(value.Clone()); err != nil { return err }
	}
	return nil
}
