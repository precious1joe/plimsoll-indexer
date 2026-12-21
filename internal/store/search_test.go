package store

import (
	"context"
	"testing"
)

func TestFullTextSearch(t *testing.T) {
	if testing.Short() {
		images.SkipShort(t)
	}
	db := newDatabase(t)
	ctx := context.Background()

	s, err := Open(ctx, db.URL)
	if err != nil {
		t.Fatalf("Open store: %v", err)
	}
	defer s.Close()

	// Insert dummy asset and reporter to test search queries
	_, err = s.pool.Exec(ctx, `INSERT INTO assets (code, issuer, sac, ledger, tx_hash) VALUES ('USDC', 'GISSUER...', 'GSAC...', 100, 'hash1') ON CONFLICT DO NOTHING`)
	if err != nil {
		t.Fatalf("insert asset: %v", err)
	}

	_, err = s.pool.Exec(ctx, `INSERT INTO reporters (sym, reporter, role, name, ledger, tx_hash) VALUES ('USDC', 'GREPORTER...', 1, 'ACME Trust', 100, 'hash2') ON CONFLICT DO NOTHING`)
	if err != nil {
		t.Fatalf("insert reporter: %v", err)
	}

	assets, err := s.SearchAssets(ctx, "USDC", 10)
	if err != nil {
		t.Fatalf("SearchAssets: %v", err)
	}
	if len(assets) == 0 || assets[0].Code != "USDC" {
		t.Errorf("SearchAssets returned %v, want USDC asset", assets)
	}

	reporters, err := s.SearchReporters(ctx, "ACME", 10)
	if err != nil {
		t.Fatalf("SearchReporters: %v", err)
	}
	if len(reporters) == 0 || reporters[0].Name != "ACME Trust" {
		t.Errorf("SearchReporters returned %v, want ACME Trust reporter", reporters)
	}
}
