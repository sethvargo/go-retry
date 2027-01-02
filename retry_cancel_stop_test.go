package retry_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sethvargo/go-retry"
)

func TestDoPreservesCancellationAtBackoffStop(t *testing.T) {
	t.Parallel()

	for _, where := range []string{"callback", "backoff", "not canceled"} {
		t.Run(where, func(t *testing.T) {
			t.Parallel()

			cancelErr := errors.New("interrupted")
			retryErr := errors.New("try again")
			ctx, cancel := context.WithCancelCause(context.Background())
			defer cancel(nil)
			backoff := func(uint64) (time.Duration, bool) {
				if where == "backoff" {
					cancel(cancelErr)
				}
				return 0, true
			}

			got := retry.Do(ctx, backoff, func(context.Context) error {
				if where == "callback" {
					cancel(cancelErr)
				}
				return retry.RetryableError(retryErr)
			})

			if where == "not canceled" {
				if got != retryErr {
					t.Fatalf("Do returned %v, want the original retry error", got)
				}
			} else if !errors.Is(got, cancelErr) || !errors.Is(got, retryErr) {
				t.Fatalf("Do returned %v, want both %v and %v", got, cancelErr, retryErr)
			}
		})
	}
}
