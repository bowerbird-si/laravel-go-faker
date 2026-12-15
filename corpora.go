package faker

import (
	"bytes"
	"compress/gzip"
	"embed"
	"io"
	"sync"
)

//go:embed corpora/*.txt.gz
var corporaFS embed.FS

var (
	corporaMu    sync.Mutex
	corporaCache = map[string]string{}
)

func loadCorpus(locale string) string {
	corporaMu.Lock()
	defer corporaMu.Unlock()
	if s, ok := corporaCache[locale]; ok {
		return s
	}
	raw, err := corporaFS.ReadFile("corpora/" + locale + ".txt.gz")
	if err != nil {
		return ""
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return ""
	}
	defer func() { _ = zr.Close() }()
	data, err := io.ReadAll(zr)
	if err != nil {
		return ""
	}
	s := string(data)
	corporaCache[locale] = s
	return s
}
