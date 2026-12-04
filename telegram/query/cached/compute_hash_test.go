package cached

import (
	"testing"

	"github.com/iamxvbaba/td/tg"
)

func TestFeedGetInterestCategoriesComputeHash(t *testing.T) {
	query := &FeedGetInterestCategories{}
	base := func() *tg.FeedInterestCategories {
		return &tg.FeedInterestCategories{
			Categories: []tg.FeedInterestCategory{{ID: 2}, {ID: 1}},
			Selected:   []int{3, 1},
		}
	}

	first := query.computeHash(base())
	if first == 0 {
		t.Fatal("hash is zero")
	}
	if got := query.computeHash(base()); got != first {
		t.Fatalf("hash is not deterministic: %d != %d", got, first)
	}

	// The hash must not depend on the order of the caller's slices.
	reordered := &tg.FeedInterestCategories{
		Categories: []tg.FeedInterestCategory{{ID: 1}, {ID: 2}},
		Selected:   []int{1, 3},
	}
	if got := query.computeHash(reordered); got != first {
		t.Fatalf("hash depends on slice order: %d != %d", got, first)
	}

	for _, tc := range []struct {
		name   string
		mutate func(*tg.FeedInterestCategories)
	}{
		{"category id", func(v *tg.FeedInterestCategories) { v.Categories[0].ID = 9 }},
		{"selected set", func(v *tg.FeedInterestCategories) { v.Selected = []int{3, 2} }},
	} {
		changed := base()
		tc.mutate(changed)
		if got := query.computeHash(changed); got == first {
			t.Fatalf("hash did not change with a changed %s", tc.name)
		}
	}
}
