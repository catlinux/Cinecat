package auth

import (
	"strconv"
	"testing"
	"time"
)

func TestRateLimiterAcotaElNumeroDeEntradas(t *testing.T) {
	limiter := newRateLimiter(5, time.Minute)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// Cada clave caduca un poco después que la anterior, así la primera es la
	// más antigua cuando la tabla se llena.
	for i := 0; i < maxRateLimitEntries; i++ {
		key := "clave-" + strconv.Itoa(i)
		if !limiter.allow(key, base.Add(time.Duration(i))) {
			t.Fatalf("el primer intento de %q debía permitirse", key)
		}
	}
	if len(limiter.entries) != maxRateLimitEntries {
		t.Fatalf("entradas = %d, se esperaban %d", len(limiter.entries), maxRateLimitEntries)
	}

	if !limiter.allow("clave-nueva", base.Add(time.Duration(maxRateLimitEntries))) {
		t.Fatal("una clave nueva debía permitirse tras desalojar la más antigua")
	}
	if len(limiter.entries) != maxRateLimitEntries {
		t.Fatalf("entradas = %d tras desalojar, se esperaban %d", len(limiter.entries), maxRateLimitEntries)
	}
	if _, ok := limiter.entries["clave-0"]; ok {
		t.Fatal("debía desalojarse la entrada que caducaba antes")
	}
	if _, ok := limiter.entries["clave-nueva"]; !ok {
		t.Fatal("la clave nueva debía guardarse")
	}
}

func TestRateLimiterNoDesalojaSiLaClaveYaExiste(t *testing.T) {
	limiter := newRateLimiter(5, time.Minute)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	for i := 0; i < maxRateLimitEntries; i++ {
		limiter.allow("clave-"+strconv.Itoa(i), base.Add(time.Duration(i)))
	}
	if !limiter.allow("clave-0", base.Add(time.Duration(maxRateLimitEntries))) {
		t.Fatal("un intento de una clave existente debía permitirse")
	}
	if len(limiter.entries) != maxRateLimitEntries {
		t.Fatalf("entradas = %d, se esperaban %d", len(limiter.entries), maxRateLimitEntries)
	}
	if _, ok := limiter.entries["clave-0"]; !ok {
		t.Fatal("no debía desalojarse una clave que ya existía")
	}
}
