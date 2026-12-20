package parser

import (
	"bytes"
	"context"
	"os"
	"sync"
	"testing"
	"time"
)

// Ingest workers parse documents in parallel, with no lock around the PDF
// library (#105). Many parses at once must be race-free and must each finish:
// the lock this replaced made every PDF wait behind any slow one. Run under
// -race.
func TestPDFsParseConcurrently(t *testing.T) {
	b, err := os.ReadFile("testdata/tables-example.pdf")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 12)
	start := time.Now()
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p := &PDF{ParseTimeout: 60 * time.Second}
			doc, err := p.Parse(context.Background(), bytes.NewReader(b))
			if err == nil && (doc == nil || len(doc.Sections) == 0) {
				t.Error("parsed with no sections")
			}
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("12 concurrent parses in %s", time.Since(start))
}
