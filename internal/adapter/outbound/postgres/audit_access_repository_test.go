package postgres

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"api/internal/core/domain"
)

// Sign-in history (M15 C4, migration 0045). Runs against a migrated database only:
// LTEDU_TEST_DATABASE_URL=postgres://... go test ./internal/adapter/outbound/postgres/
func TestAuditAccessSQL(t *testing.T) {
	dsn := os.Getenv("LTEDU_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("LTEDU_TEST_DATABASE_URL not set")
	}
	c, err := New(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	ctx := context.Background()
	cleanup := func() {
		_, _ = c.pool.Exec(ctx, `DELETE FROM audit.events WHERE user_id IN (SELECT id FROM iam.users WHERE email LIKE 'access-test-%')`)
		_, _ = c.pool.Exec(ctx, `DELETE FROM iam.users WHERE email LIKE 'access-test-%'`)
		_, _ = c.pool.Exec(ctx, `DELETE FROM iam.institutions WHERE slug LIKE 'access-test-%'`)
	}
	cleanup()
	t.Cleanup(cleanup)

	one := func(sql string, args ...any) string {
		t.Helper()
		var id string
		if err := c.pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return id
	}
	institution := func(slug string, active bool) string {
		return one(`INSERT INTO iam.institutions (slug, name, kind, is_active) VALUES ($1, $1, 'eba', $2) RETURNING id`, slug, active)
	}
	user := func(email string) string {
		return one(`INSERT INTO iam.users (email, full_name) VALUES ($1, 'Rosa Quispe') RETURNING id`, email)
	}
	grant := func(userID, instID string, roleCode string) {
		t.Helper()
		var err error
		if instID == "" {
			_, err = c.pool.Exec(ctx, `INSERT INTO iam.user_roles (user_id, role_id, role_scope) SELECT $1, id, scope FROM iam.roles WHERE code = $2`, userID, roleCode)
		} else {
			_, err = c.pool.Exec(ctx, `INSERT INTO iam.user_roles (user_id, role_id, role_scope, institution_id) SELECT $1, id, scope, $3 FROM iam.roles WHERE code = $2`, userID, roleCode, instID)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	type row struct{ institution, role string }
	rowsOf := func(userID string) []row {
		t.Helper()
		rows, err := c.pool.Query(ctx, `SELECT coalesce(institution_id::text, ''), role FROM audit.events WHERE user_id = $1 AND module = 'access' ORDER BY institution_id NULLS LAST`, userID)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []row
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.institution, &r.role); err != nil {
				t.Fatal(err)
			}
			out = append(out, r)
		}
		return out
	}

	a, b, inactive := institution("access-test-a", true), institution("access-test-b", true), institution("access-test-c", false)
	repo := NewAuditRepository(c)
	signIn := func(userID string) domain.AccessEvent {
		return domain.AccessEvent{UserID: userID, Action: domain.AuditSignIn, Entity: domain.AccessEntitySession, EntityID: "s-1",
			Summary: "Inició sesión con contraseña", IP: "203.0.113.7", UserAgent: "Mozilla/5.0 Chrome", Method: domain.MFAPassword}
	}

	t.Run("R1 one row per institution with the role held there", func(t *testing.T) {
		u := user("access-test-multi@colegio.pe")
		grant(u, a, "director")
		grant(u, a, "teacher")
		grant(u, b, "secretary")
		if err := repo.RecordAccess(ctx, signIn(u)); err != nil {
			t.Fatal(err)
		}
		got := rowsOf(u)
		want := map[string]string{a: "director", b: "secretary"}
		if len(got) != 2 || want[got[0].institution] != got[0].role || want[got[1].institution] != got[1].role {
			t.Fatalf("rows = %+v, want %v", got, want)
		}
	})

	t.Run("R2 inactive institutions get nothing", func(t *testing.T) {
		u := user("access-test-inactive@colegio.pe")
		grant(u, a, "teacher")
		grant(u, inactive, "director")
		if err := repo.RecordAccess(ctx, signIn(u)); err != nil {
			t.Fatal(err)
		}
		if got := rowsOf(u); len(got) != 1 || got[0].institution != a {
			t.Fatalf("rows = %+v", got)
		}
	})

	t.Run("R3 platform-only account gets one row without institution", func(t *testing.T) {
		u := user("access-test-super@colegio.pe")
		grant(u, "", "superadmin")
		if err := repo.RecordAccess(ctx, signIn(u)); err != nil {
			t.Fatal(err)
		}
		if got := rowsOf(u); len(got) != 1 || got[0].institution != "" || got[0].role != "superadmin" {
			t.Fatalf("rows = %+v", got)
		}
		// With an institution role too, only the institution gets it
		grant(u, b, "director")
		if err := repo.RecordAccess(ctx, signIn(u)); err != nil {
			t.Fatal(err)
		}
		if got := rowsOf(u); len(got) != 2 || got[0].institution != b {
			t.Fatalf("rows = %+v", got)
		}
	})

	t.Run("R4 account without roles and unknown account get nothing", func(t *testing.T) {
		u := user("access-test-none@colegio.pe")
		if err := repo.RecordAccess(ctx, signIn(u)); err != nil {
			t.Fatal(err)
		}
		if got := rowsOf(u); len(got) != 0 {
			t.Fatalf("rows = %+v", got)
		}
		if err := repo.RecordAccess(ctx, signIn("00000000-0000-7000-8000-000000000000")); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("R5 access rows are append-only and keep only the whitelisted detail", func(t *testing.T) {
		u := user("access-test-append@colegio.pe")
		grant(u, a, "teacher")
		if err := repo.RecordAccess(ctx, signIn(u)); err != nil {
			t.Fatal(err)
		}
		if _, err := c.pool.Exec(ctx, `UPDATE audit.events SET summary = 'x' WHERE user_id = $1`, u); err == nil {
			t.Fatal("an access event could be edited")
		}
		var ip, agent, method, name string
		if err := c.pool.QueryRow(ctx, `SELECT changes->>'ip', changes->>'user_agent', changes->>'method', user_name FROM audit.events WHERE user_id = $1`, u).
			Scan(&ip, &agent, &method, &name); err != nil {
			t.Fatal(err)
		}
		if ip != "203.0.113.7" || agent != "Mozilla/5.0 Chrome" || method != "password" || name != "Rosa Quispe" {
			t.Fatalf("detail = %s %s %s %s", ip, agent, method, name)
		}
	})

	t.Run("R6 exactly one concurrent failure reports the lock", func(t *testing.T) {
		auth := NewAuthRepository(c)
		u := user("access-test-lock@colegio.pe")
		var mu sync.Mutex
		locked := 0
		var wg sync.WaitGroup
		for range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				res, err := auth.RecordFailedSignIn(ctx, u, 5, 15*time.Minute)
				if err != nil {
					t.Error(err)
					return
				}
				if res.LockedNow {
					mu.Lock()
					locked++
					mu.Unlock()
					if res.Attempts != 5 || res.LockedUntil == nil {
						t.Errorf("lock = %+v", res)
					}
				}
			}()
		}
		wg.Wait()
		if locked != 1 {
			t.Fatalf("%d failures reported the lock, want 1", locked)
		}
		// Once the lock runs out the streak restarts and nothing is locked
		if _, err := c.pool.Exec(ctx, `UPDATE iam.users SET locked_until = now() - interval '1 second' WHERE id = $1`, u); err != nil {
			t.Fatal(err)
		}
		res, err := auth.RecordFailedSignIn(ctx, u, 5, 15*time.Minute)
		if err != nil || res.Attempts != 1 || res.LockedNow || res.LockedUntil != nil {
			t.Fatalf("after the lock: %+v %v", res, err)
		}
	})

	t.Run("R7 all modules leaves sign-ins out; access filter and cursor work (IDOR: per institution)", func(t *testing.T) {
		u := user("access-test-list@colegio.pe")
		grant(u, a, "teacher")
		if err := repo.Record(ctx, domain.AuditEvent{InstitutionID: a, UserID: u, Role: "director", Module: "structure", Action: "update",
			Entity: "section", EntityID: "x", Summary: "Cambio"}); err != nil {
			t.Fatal(err)
		}
		for range 3 {
			if err := repo.RecordAccess(ctx, signIn(u)); err != nil {
				t.Fatal(err)
			}
		}
		all, err := repo.Events(ctx, a, domain.AuditFilter{UserID: u, Limit: 10})
		if err != nil || len(all) != 1 || all[0].Module != "structure" {
			t.Fatalf("all modules: %+v %v", all, err)
		}
		access, err := repo.Events(ctx, a, domain.AuditFilter{Module: domain.ModuleAccess, UserID: u, Limit: 2})
		if err != nil || len(access) != 2 || access[0].Action != domain.AuditSignIn {
			t.Fatalf("access: %+v %v", access, err)
		}
		older, err := repo.Events(ctx, a, domain.AuditFilter{Module: domain.ModuleAccess, UserID: u, BeforeAt: &access[1].CreatedAt, BeforeID: access[1].ID, Limit: 10})
		if err != nil || len(older) != 1 {
			t.Fatalf("cursor: %+v %v", older, err)
		}
		// Institution B never sees A's sign-ins
		other, err := repo.Events(ctx, b, domain.AuditFilter{Module: domain.ModuleAccess, UserID: u, Limit: 10})
		if err != nil || len(other) != 0 {
			t.Fatalf("institution B sees %d of A's sign-ins", len(other))
		}
	})
}
