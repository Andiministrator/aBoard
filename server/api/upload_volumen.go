package api

import (
	"sync"
	"time"
)

// uploadVolumen begrenzt die hochgeladenen Bytes je Board und Fenster
// (F-3184). Die Stundengrenze in Dateien (F-3144) allein ließ 600 × 50 MB je
// Board und Stunde zu.
//
// Ablauf je Upload: vorab prüft vor dem Lesen des Bodys, ob das Fenster schon
// voll ist; buche zählt die Bytes erst, wenn die Datei gespeichert ist. Ein
// einzelner Upload kann die Grenze deshalb um höchstens eine Datei (bzw. eine
// je gleichzeitig laufendem Upload) überschreiten — dafür kostet ein
// abgewiesener Versuch weder Speicher noch Platte, und abgelehnte Dateien
// zählen nicht mit. Gegen Last durch Fehlversuche wirkt die Dateizahl-Grenze,
// die jeden Versuch zählt.
type uploadVolumen struct {
	mu       sync.Mutex
	max      int64
	fenster  time.Duration
	eimer    map[string]*volumenEimer
	now      func() time.Time
	zugriffe int
}

type volumenEimer struct {
	bytes int64
	seit  time.Time
}

func newUploadVolumen(maxBytes int64, fenster time.Duration) *uploadVolumen {
	return &uploadVolumen{max: maxBytes, fenster: fenster, eimer: map[string]*volumenEimer{}, now: time.Now}
}

// vorab: false + Wartezeit, wenn das Fenster für key schon voll ist.
func (v *uploadVolumen) vorab(key string) (bool, time.Duration) {
	v.mu.Lock()
	defer v.mu.Unlock()
	now := v.now()
	v.raeumen(now)
	e, ok := v.eimer[key]
	if !ok || now.Sub(e.seit) >= v.fenster {
		return true, 0
	}
	if e.bytes >= v.max {
		return false, v.fenster - now.Sub(e.seit)
	}
	return true, 0
}

// buche zählt n gespeicherte Bytes für key.
func (v *uploadVolumen) buche(key string, n int64) {
	if n <= 0 {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	now := v.now()
	e, ok := v.eimer[key]
	if !ok || now.Sub(e.seit) >= v.fenster {
		v.eimer[key] = &volumenEimer{bytes: n, seit: now}
		return
	}
	e.bytes += n
}

// raeumen löscht abgelaufene Eimer gelegentlich (wie rateLimiter, F-1570).
// Aufruf nur unter v.mu.
func (v *uploadVolumen) raeumen(now time.Time) {
	if v.zugriffe++; v.zugriffe < rateLimiterRaeumAlle {
		return
	}
	v.zugriffe = 0
	for k, e := range v.eimer {
		if now.Sub(e.seit) >= v.fenster {
			delete(v.eimer, k)
		}
	}
}
