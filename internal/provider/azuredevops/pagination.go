package azuredevops

import (
	"context"
	"fmt"
)

// OffsetPageFetcher fetches one page using the Azure $skip pagination style.
type OffsetPageFetcher[T any] func(context.Context, int) ([]T, error)

// CollectOffsetPages retrieves pages sequentially until the fetcher returns an
// empty page. It returns no partial result when any page fails.
func CollectOffsetPages[T any](ctx context.Context, fetch OffsetPageFetcher[T]) ([]T, error) {
	var all []T
	for skip := 0; ; {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		page, err := fetch(ctx, skip)
		if err != nil {
			return nil, fmt.Errorf("fetch page at offset %d: %w", skip, err)
		}
		if len(page) == 0 {
			return all, nil
		}

		all = append(all, page...)
		skip += len(page)
	}
}

// ContinuationPage is a page returned by Azure continuation-token endpoints.
type ContinuationPage[T any] struct {
	Items             []T
	ContinuationToken string
}

// ContinuationPageFetcher fetches one page using a continuation token.
type ContinuationPageFetcher[T any] func(context.Context, string) (ContinuationPage[T], error)

// CollectContinuationPages retrieves pages until Azure returns no next token.
// It returns no partial result when any page fails.
func CollectContinuationPages[T any](ctx context.Context, fetch ContinuationPageFetcher[T]) ([]T, error) {
	var all []T
	var token string
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		page, err := fetch(ctx, token)
		if err != nil {
			return nil, fmt.Errorf("fetch page with continuation token: %w", err)
		}
		all = append(all, page.Items...)
		if page.ContinuationToken == "" {
			return all, nil
		}
		token = page.ContinuationToken
	}
}
