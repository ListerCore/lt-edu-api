package postgres

import "testing"

func TestWithoutPoolParams(t *testing.T) {
	got := withoutPoolParams("postgres://u:p@db:5432/app?sslmode=disable&pool_max_conns=20")
	if want := "postgres://u:p@db:5432/app?sslmode=disable"; got != want {
		t.Fatalf("withoutPoolParams() = %q, want %q", got, want)
	}
	plain := "postgres://u:p@db:5432/app?sslmode=disable"
	if got := withoutPoolParams(plain); got != plain {
		t.Fatalf("withoutPoolParams() changed a URL without pool settings: %q", got)
	}
}
