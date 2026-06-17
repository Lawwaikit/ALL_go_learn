package shorturl

import "testing"

func TestURLStore_SimpleShortenResolve(t *testing.T) {
	store := NewURLStore()

	longURL := "https://example.com/test"
	shortURL := store.Shorten(longURL)

	if shortURL == "" {
		t.Fatalf("Shorten returned empty string for %s", longURL)
	}

	resolved, ok := store.Resolve(shortURL)
	if !ok {
		t.Fatalf("Resolve failed for shortURL: %s", shortURL)
	}
	if resolved != longURL {
		t.Errorf("Resolve returned wrong URL. got = %s, want = %s", resolved, longURL)
	}
}

func TestURLStore_Deduplication(t *testing.T) {
	store := NewURLStore()

	longURL := "https://example.com/duplicate"
	short1 := store.Shorten(longURL)
	short2 := store.Shorten(longURL)

	if short1 != short2 {
		t.Errorf("Expected duplicate URLs to map to same short code. got = %s, want = %s", short2, short1)
	}
}

func TestURLStore_ResolveNotFound(t *testing.T) {
	store := NewURLStore()

	_, ok := store.Resolve("nonexistent")
	if ok {
		t.Errorf("Expected resolve for nonexistent short URL to return ok = false")
	}
}

func TestURLStore_MultipleEntries(t *testing.T) {
	store := NewURLStore()

	urls := []string{
		"https://a.com",
		"https://b.com/page",
		"https://c.com/resource?id=1",
	}

	shortSet := make(map[string]string)

	for _, url := range urls {
		short := store.Shorten(url)
		shortSet[short] = url
	}

	for short, expectedLong := range shortSet {
		got, ok := store.Resolve(short)
		if !ok {
			t.Errorf("Resolve failed for short: %s", short)
		}
		if got != expectedLong {
			t.Errorf("Mismatch: got = %s, want = %s", got, expectedLong)
		}
	}
}
