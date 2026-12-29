package integration

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/cumbersun/familyup/apps/backend/internal/auth"
	"github.com/cumbersun/familyup/apps/backend/internal/family"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestFamilyAccess(t *testing.T) {
	databaseURL := os.Getenv("FAMILYUP_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("run npm run check:local to initialize a PostgreSQL test fixture")
	}
	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		t.Fatal("invalid PostgreSQL fixture configuration")
	}
	db := stdlib.OpenDB(*config)
	t.Cleanup(func() { _ = db.Close() })

	sessions := auth.New(db)
	mux := http.NewServeMux()
	for _, route := range append(sessions.Routes(), family.Routes(db, sessions)...) {
		mux.HandleFunc(route.Method+" "+route.Path, route.Handler)
	}

	call := func(method, path, token string, body any, status int, output any) {
		t.Helper()
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(method, path, bytes.NewReader(payload))
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != status {
			t.Fatalf("%s %s: got %d, want %d", method, path, response.Code, status)
		}
		if output != nil {
			if err := json.Unmarshal(response.Body.Bytes(), output); err != nil {
				t.Fatal(err)
			}
		}
	}
	type household struct {
		ID       string
		Timezone string
	}
	type fixture struct {
		username string
		token    string
		family   household
		scope    family.Scope
	}
	ctx := t.Context()

	create := func() fixture {
		t.Helper()
		f := fixture{username: "test-" + strings.ToLower(rand.Text())[:18]}
		input := map[string]string{"username": f.username, "password": "fictional-test-password"}
		call(http.MethodPost, "/auth/register", "", input, http.StatusCreated, nil)
		t.Cleanup(func() {
			if _, err := db.Exec("DELETE FROM familyup.users WHERE auth_subject = $1", f.username); err != nil {
				t.Error("could not clean up fictional account")
			}
		})
		var login struct{ Token string }
		call(http.MethodPost, "/auth/login", "", input, http.StatusOK, &login)
		f.token = login.Token
		call(http.MethodGet, "/family", f.token, nil, http.StatusOK, &f.family)
		var userID string
		if err := db.QueryRowContext(ctx, "SELECT id FROM familyup.users WHERE auth_subject = $1", f.username).Scan(&userID); err != nil {
			t.Fatal(err)
		}
		scope, err := family.ForIdentity(ctx, db, userID)
		if err != nil {
			t.Fatal(err)
		}
		f.scope = scope
		return f
	}

	first, second := create(), create()
	if first.family.ID == "" || second.family.ID == "" || first.family.ID == second.family.ID {
		t.Fatal("accounts must have separate households")
	}

	call(http.MethodGet, "/family", "", nil, http.StatusUnauthorized, nil)
	for _, pair := range [][2]fixture{{first, second}, {second, first}} {
		self, other := pair[0], pair[1]
		var current household
		call(http.MethodGet, "/family?family_id="+other.family.ID, self.token, nil, http.StatusOK, &current)
		if current != self.family {
			t.Fatal("client query changed the resolved household")
		}
		call(http.MethodPatch, "/family", self.token,
			map[string]string{"family_id": other.family.ID, "timezone": "UTC"}, http.StatusBadRequest, nil)
		call(http.MethodGet, "/family", other.token, nil, http.StatusOK, &current)
		if current != other.family {
			t.Fatal("foreign household changed")
		}
	}

	call(http.MethodPatch, "/family?family_id="+second.family.ID, first.token,
		map[string]string{"timezone": "UTC"}, http.StatusOK, nil)
	var current household
	call(http.MethodGet, "/family", first.token, nil, http.StatusOK, &current)
	if current.ID != first.family.ID || current.Timezone != "UTC" {
		t.Fatal("owner update was not applied to their household")
	}
	call(http.MethodGet, "/family", second.token, nil, http.StatusOK, &current)
	if current != second.family {
		t.Fatal("other household timezone changed")
	}

	firstJob, err := first.scope.Enqueue(ctx, db, "fixture", "same-key")
	if err != nil || firstJob.FamilyID != first.family.ID {
		t.Fatal("first job must carry its household")
	}
	secondJob, err := second.scope.Enqueue(ctx, db, "fixture", "same-key")
	if err != nil || secondJob.ID == firstJob.ID || secondJob.FamilyID != second.family.ID {
		t.Fatal("deduplication leaked across households")
	}
	for _, attempt := range []struct {
		scope family.Scope
		own   family.Job
		other family.Job
	}{
		{first.scope, firstJob, secondJob},
		{second.scope, secondJob, firstJob},
	} {
		repeated, err := attempt.scope.Enqueue(ctx, db, "fixture", "same-key")
		if err != nil || repeated != attempt.own {
			t.Fatal("duplicate job changed identity")
		}
		own, err := attempt.scope.Job(ctx, db, attempt.own.ID)
		if err != nil || own != attempt.own {
			t.Fatal("scoped job read did not return the original job")
		}
		if _, err := attempt.scope.Job(ctx, db, attempt.other.ID); !errors.Is(err, sql.ErrNoRows) {
			t.Fatal("job lookup must be scoped to the household")
		}
	}

	type result struct {
		job family.Job
		err error
	}
	start := make(chan struct{})
	results := make(chan result, 4)
	for _, f := range []fixture{first, first, second, second} {
		go func() {
			<-start
			job, err := f.scope.Enqueue(ctx, db, "fixture", "concurrent-key")
			results <- result{job, err}
		}()
	}
	close(start)
	jobsByFamily := make(map[string]string)
	for range 4 {
		got := <-results
		if got.err != nil || got.job.ID == "" {
			t.Fatal("parallel enqueue did not produce a job")
		}
		if previous := jobsByFamily[got.job.FamilyID]; previous != "" && previous != got.job.ID {
			t.Fatal("parallel enqueue produced duplicate jobs in one household")
		}
		jobsByFamily[got.job.FamilyID] = got.job.ID
	}
	if jobsByFamily[first.family.ID] == "" || jobsByFamily[second.family.ID] == "" ||
		jobsByFamily[first.family.ID] == jobsByFamily[second.family.ID] {
		t.Fatal("parallel enqueue mixed household scopes")
	}

	call(http.MethodPost, "/auth/logout", first.token, nil, http.StatusNoContent, nil)
	call(http.MethodGet, "/family", first.token, nil, http.StatusUnauthorized, nil)
}
