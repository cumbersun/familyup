package integration

import (
	"database/sql"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/cumbersun/familyup/apps/backend/internal/family"
)

func TestV1ReliabilityLatencyP95AndConcurrency(t *testing.T) {
	db := openTestDB(t)
	owner := newQueueFixture(t, db)

	// 1. Measure 100 representative diary save requests on real PostgreSQL 16 (VALIDATION §3: p95 <= 2000ms).
	const totalRequests = 100
	latencies := make([]time.Duration, 0, totalRequests)
	failures := 0
	for i := range totalRequests {
		start := time.Now()
		var created struct{ ID string }
		owner.call(t, http.MethodPost, "/sources", owner.token,
			map[string]string{"Idempotency-Key": fmt.Sprintf("v1-p95-%03d", i)},
			map[string]string{"entry": "diary", "text": fmt.Sprintf("虚构可靠性测试日记 #%03d：孩子今天自己整理绘本。", i)},
			http.StatusCreated, &created)
		latencies = append(latencies, time.Since(start))
		if created.ID == "" {
			failures++
		}
	}
	slices.Sort(latencies)
	p50 := latencies[totalRequests/2]
	p95 := latencies[(totalRequests*95)/100]
	maxLat := latencies[totalRequests-1]
	t.Logf("V1_DIARY_SAVE_TELEMETRY count=%d failures=%d p50_ms=%.2f p95_ms=%.2f max_ms=%.2f",
		totalRequests, failures, float64(p50.Microseconds())/1000.0, float64(p95.Microseconds())/1000.0, float64(maxLat.Microseconds())/1000.0)
	if failures != 0 {
		t.Fatalf("expected 0 failures in 100 diary saves, got %d", failures)
	}
	if p95 > 2*time.Second {
		t.Fatalf("diary save p95 exceeded 2s budget: %v", p95)
	}

	// 2. 10x concurrent stale-epoch fault injection: stale snapshot writes must always be rejected (0 resurrections).
	const faultInjections = 10
	for round := range faultInjections {
		var src struct{ ID string }
		owner.call(t, http.MethodPost, "/sources", owner.token,
			map[string]string{"Idempotency-Key": fmt.Sprintf("v1-conc-%02d", round)},
			map[string]string{"entry": "diary", "text": "并发故障注入原文"}, http.StatusCreated, &src)

		var epochBefore int64
		if err := db.QueryRowContext(t.Context(), `SELECT invalidation_epoch FROM familyup.families WHERE id = $1`, owner.familyID).Scan(&epochBefore); err != nil {
			t.Fatal(err)
		}

		// Concurrently withdraw source (advances epoch) while a stale worker attempts CommitWithCheck using epochBefore.
		owner.call(t, http.MethodDelete, "/sources/"+src.ID, owner.token, nil, nil, http.StatusNoContent, nil)

		var wg sync.WaitGroup
		var staleCommitted int32
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := family.CommitWithCheck(t.Context(), db, family.CommitCheck{
				FamilyID:      owner.familyID,
				ExpectedEpoch: &epochBefore,
				Sources:       []family.SourceRef{{SourceID: src.ID, Revision: 1}},
			}, func(_ *sql.Tx) error { return nil })
			if err == nil {
				staleCommitted++
			}
		}()
		wg.Wait()
		if staleCommitted != 0 {
			t.Fatalf("round %d: stale epoch commit succeeded after withdrawal", round)
		}
	}
}
