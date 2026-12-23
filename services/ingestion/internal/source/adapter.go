package source

import "context"

type Adapter interface {
	Fetch(ctx context.Context) ([]Listing, error)
}
