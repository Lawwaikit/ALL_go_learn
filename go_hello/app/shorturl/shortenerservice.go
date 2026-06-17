package shorturl

type ShortenerService struct {
	store *URLStore
	stats *VisitCounter
}

func NewShortenerService() *ShortenerService {
	return &ShortenerService{
		store: NewURLStore(),
		stats: NewVisitCounter(),
	}
}

func (s *ShortenerService) Shorten(longURL string) (shortURL string) {
	shortURL = s.store.Shorten(longURL)
	return
}

func (s *ShortenerService) Resolve(shortURL string) (longURL string, ok bool) {
	longURL, ok = s.store.Resolve(shortURL)
	if ok {
		// 自动记录访问
		s.stats.Visit(shortURL, longURL)
	}
	return
}
func (s *ShortenerService) Visit(shortURL string) {
	long, ok := s.store.Resolve(shortURL)
	if ok {
		s.stats.Visit(shortURL, long)
	}
}
func (s *ShortenerService) GetVisitCount(shortURL string) int {
	return s.stats.GetVisitCount(shortURL)
}
func (s *ShortenerService) TopK(domain string, k int) []URLRecord {
	return s.stats.TopK(domain, k)
}
