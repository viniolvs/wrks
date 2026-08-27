package azuredevops

import (
	"context"
	"errors"
	"testing"
)

func TestCollectOffsetPages(t *testing.T) {
	items, err := CollectOffsetPages(context.Background(), func(_ context.Context, skip int) ([]int, error) {
		switch skip {
		case 0:
			return []int{1, 2}, nil
		case 2:
			return []int{3}, nil
		case 3:
			return nil, nil
		default:
			t.Fatalf("unexpected offset %d", skip)
			return nil, nil
		}
	})
	if err != nil {
		t.Fatalf("CollectOffsetPages() error = %v", err)
	}
	if len(items) != 3 || items[2] != 3 {
		t.Fatalf("CollectOffsetPages() = %#v", items)
	}
}

func TestCollectOffsetPagesReturnsNoPartialResultOnFailure(t *testing.T) {
	want := errors.New("page failed")
	items, err := CollectOffsetPages(context.Background(), func(_ context.Context, skip int) ([]int, error) {
		if skip == 0 {
			return []int{1}, nil
		}
		return nil, want
	})
	if !errors.Is(err, want) || items != nil {
		t.Fatalf("CollectOffsetPages() items=%#v error=%v", items, err)
	}
}

func TestCollectContinuationPages(t *testing.T) {
	items, err := CollectContinuationPages(context.Background(), func(_ context.Context, token string) (ContinuationPage[int], error) {
		switch token {
		case "":
			return ContinuationPage[int]{Items: []int{1}, ContinuationToken: "next"}, nil
		case "next":
			return ContinuationPage[int]{Items: []int{2}}, nil
		default:
			t.Fatalf("unexpected token %q", token)
			return ContinuationPage[int]{}, nil
		}
	})
	if err != nil {
		t.Fatalf("CollectContinuationPages() error = %v", err)
	}
	if len(items) != 2 || items[1] != 2 {
		t.Fatalf("CollectContinuationPages() = %#v", items)
	}
}

func TestCollectContinuationPagesReturnsNoPartialResultOnFailure(t *testing.T) {
	want := errors.New("page failed")
	items, err := CollectContinuationPages(context.Background(), func(_ context.Context, token string) (ContinuationPage[int], error) {
		if token == "" {
			return ContinuationPage[int]{Items: []int{1}, ContinuationToken: "next"}, nil
		}
		return ContinuationPage[int]{}, want
	})
	if !errors.Is(err, want) || items != nil {
		t.Fatalf("CollectContinuationPages() items=%#v error=%v", items, err)
	}
}

func TestCollectPagesStopsBeforeFetchingWhenContextIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	_, err := CollectOffsetPages(ctx, func(context.Context, int) ([]int, error) {
		called = true
		return nil, nil
	})
	if !errors.Is(err, context.Canceled) || called {
		t.Fatalf("CollectOffsetPages() error=%v called=%t", err, called)
	}
}
