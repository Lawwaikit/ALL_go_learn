package shorturl

import (
	"hello/pkg/encoder/base62"
)

type Base62Encoder struct{}

func (b *Base62Encoder) Encode(num uint64) string {
	return base62.Encode(num)
}

func NewBase62Encoder() *Base62Encoder {
	return &Base62Encoder{}
}

type URLStore struct {
	idCounter uint64
	encoder   *Base62Encoder

	longToShort map[string]string // 去重查重
	shortToLong map[string]string // 还原查询
}

func (s *URLStore) Shorten(longURL string) (shortURL string) {
	if shortURL = s.longToShort[longURL]; shortURL != "" {
		return shortURL
	}
	s.idCounter += 1
	shortURL = s.encoder.Encode(s.idCounter)
	s.longToShort[longURL] = shortURL
	s.shortToLong[shortURL] = longURL
	return
}

func (s *URLStore) Resolve(shortURL string) (longURL string, ok bool) {
	if longURL, ok = s.shortToLong[shortURL]; ok {
		return
	}
	return "", false
}

func NewURLStore() *URLStore {
	return &URLStore{
		idCounter:   0,
		encoder:     NewBase62Encoder(),
		longToShort: make(map[string]string),
		shortToLong: make(map[string]string),
	}
}
