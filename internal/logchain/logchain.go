// Package logchain, değiştirilemez (hash zincirli) işlem günlüğü üretir.
// Her kayıt bir öncekinin özetini taşır; sonradan bir kayıt değişirse
// doğrulama kırılır. Adli zincirde "kim, ne zaman, ne yaptı" izi budur.
package logchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

// Entry, günlüğün tek kaydıdır. Hash alanı diğer alanların özetidir.
type Entry struct {
	Seq    int    `json:"seq"`
	At     string `json:"at"`
	Event  string `json:"event"`
	Detail string `json:"detail,omitempty"`
	Prev   string `json:"prev"`
	Hash   string `json:"hash"`
}

// Log, bellekte tutulan zincirdir; dosyaya JSON olarak yazılır.
type Log struct {
	entries []Entry
}

// New boş bir günlük döndürür.
func New() *Log { return &Log{} }

// Append yeni kayıt ekler ve eklenen kaydı döndürür. at sıfırsa UTC şimdi
// kullanılır. Boş event kabul edilmez.
func (l *Log) Append(at time.Time, event, detail string) (Entry, error) {
	if event == "" {
		return Entry{}, fmt.Errorf("günlük olayı boş olamaz")
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	e := Entry{
		Seq:    len(l.entries) + 1,
		At:     at.UTC().Format(time.RFC3339Nano),
		Event:  event,
		Detail: detail,
		Prev:   l.LastHash(),
	}
	h, err := ComputeHash(e)
	if err != nil {
		return Entry{}, err
	}
	e.Hash = h
	l.entries = append(l.entries, e)
	return e, nil
}

// Entries, günlüğün kopyasını döndürür.
func (l *Log) Entries() []Entry {
	out := make([]Entry, len(l.entries))
	copy(out, l.entries)
	return out
}

// LastHash, son kaydın özetini döndürür (boş günlükte "").
func (l *Log) LastHash() string {
	if len(l.entries) == 0 {
		return ""
	}
	return l.entries[len(l.entries)-1].Hash
}

// hashPayload, özete giren alanlardır. Hash alanı kendini kapsamaz.
type hashPayload struct {
	Seq    int    `json:"seq"`
	At     string `json:"at"`
	Event  string `json:"event"`
	Detail string `json:"detail,omitempty"`
	Prev   string `json:"prev"`
}

// ComputeHash, kaydın Hash alanı hariç içeriğinin SHA-256 özetini verir.
func ComputeHash(e Entry) (string, error) {
	b, err := json.Marshal(hashPayload{
		Seq:    e.Seq,
		At:     e.At,
		Event:  e.Event,
		Detail: e.Detail,
		Prev:   e.Prev,
	})
	if err != nil {
		return "", fmt.Errorf("günlük kaydı kodlanamadı: %w", err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// Verify, zincirin sıra/önceki-hash/özet bütünlüğünü denetler.
func Verify(entries []Entry) error {
	prev := ""
	for i, e := range entries {
		if e.Seq != i+1 {
			return fmt.Errorf("günlük %d. kayıt: sıra %d, beklenen %d", i+1, e.Seq, i+1)
		}
		if e.Prev != prev {
			return fmt.Errorf("günlük %d. kayıt: önceki özet uyuşmuyor", i+1)
		}
		want, err := ComputeHash(e)
		if err != nil {
			return err
		}
		if e.Hash != want {
			return fmt.Errorf("günlük %d. kayıt: özet uyuşmuyor", i+1)
		}
		prev = e.Hash
	}
	return nil
}
