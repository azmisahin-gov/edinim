package logchain

import (
	"testing"
	"time"
)

func TestAppendAndVerify(t *testing.T) {
	l := New()
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	if _, err := l.Append(at, "acquire.start", "kaynak E:"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Append(at.Add(time.Second), "readonly.set", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Append(at.Add(2*time.Second), "acquire.done", "3 dosya"); err != nil {
		t.Fatal(err)
	}
	if err := Verify(l.Entries()); err != nil {
		t.Fatalf("zincir doğrulanamadı: %v", err)
	}
}

func TestVerifyDetectsTamper(t *testing.T) {
	l := New()
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	if _, err := l.Append(at, "a", "bir"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Append(at, "b", "iki"); err != nil {
		t.Fatal(err)
	}
	entries := l.Entries()

	entries[0].Detail = "değiştirildi"
	if err := Verify(entries); err == nil {
		t.Fatal("değiştirilmiş kayıt yakalanmadı")
	}

	entries = l.Entries()
	entries[1].Prev = ""
	if err := Verify(entries); err == nil {
		t.Fatal("kopuk zincir yakalanmadı")
	}

	entries = l.Entries()
	entries[1].Seq = 7
	if err := Verify(entries); err == nil {
		t.Fatal("sıra atlaması yakalanmadı")
	}
}

func TestEmptyLogVerifies(t *testing.T) {
	if err := Verify(nil); err != nil {
		t.Fatalf("boş günlük doğrulanmalı: %v", err)
	}
}

func TestAppendRejectsEmptyEvent(t *testing.T) {
	if _, err := New().Append(time.Time{}, "", ""); err == nil {
		t.Fatal("boş olay kabul edildi")
	}
}
