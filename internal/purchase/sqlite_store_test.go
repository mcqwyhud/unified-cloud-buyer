package purchase

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func TestSQLiteStoreClaimsAcrossInstances(t *testing.T) {
	filename:=filepath.Join(t.TempDir(),"purchases.db")
	first,err:=OpenSQLiteStore(filename); if err!=nil { t.Fatal(err) }; defer first.Close()
	second,err:=OpenSQLiteStore(filename); if err!=nil { t.Fatal(err) }; defer second.Close()
	var winners atomic.Int32
	var wg sync.WaitGroup
	for _,store:=range []*SQLiteStore{first,second} {
		wg.Add(1)
		go func(s *SQLiteStore){ defer wg.Done(); _,claimed,claimErr:=s.Claim(context.Background(),"same-key","same-hash"); if claimErr!=nil { t.Errorf("claim: %v",claimErr); return }; if claimed { winners.Add(1) } }(store)
	}
	wg.Wait()
	if winners.Load()!=1 { t.Fatalf("expected one claim winner, got %d",winners.Load()) }
}

func TestSQLiteStoreRejectsDifferentRequestForSameKey(t *testing.T) {
	store,err:=OpenSQLiteStore(filepath.Join(t.TempDir(),"purchases.db")); if err!=nil { t.Fatal(err) }; defer store.Close()
	if _,claimed,err:=store.Claim(context.Background(),"key","hash-a"); err!=nil||!claimed { t.Fatalf("first claim: claimed=%v err=%v",claimed,err) }
	if _,_,err:=store.Claim(context.Background(),"key","hash-b"); !errors.Is(err,ErrIdempotencyConflict) { t.Fatalf("expected conflict, got %v",err) }
}

func TestSQLiteStoreSubmittingCannotBeClaimedAgain(t *testing.T) {
	store,err:=OpenSQLiteStore(filepath.Join(t.TempDir(),"purchases.db")); if err!=nil { t.Fatal(err) }; defer store.Close()
	record,claimed,err:=store.Claim(context.Background(),"key","hash"); if err!=nil||!claimed { t.Fatalf("claim: %v",err) }
	if err:=store.MarkSubmitting(context.Background(),record.Key,record.OwnerToken); err!=nil { t.Fatal(err) }
	again,claimed,err:=store.Claim(context.Background(),"key","hash"); if err!=nil { t.Fatal(err) }
	if claimed||again.Status!="submitting" { t.Fatalf("unexpected second claim: claimed=%v status=%s",claimed,again.Status) }
}

func TestSQLiteStoreCanTakeOverReservedClaim(t *testing.T) {
	store,err:=OpenSQLiteStore(filepath.Join(t.TempDir(),"purchases.db")); if err!=nil { t.Fatal(err) }; defer store.Close()
	first,claimed,err:=store.Claim(context.Background(),"key","hash"); if err!=nil||!claimed { t.Fatalf("first claim: %v",err) }
	second,claimed,err:=store.Claim(context.Background(),"key","hash"); if err!=nil||!claimed { t.Fatalf("takeover: claimed=%v err=%v",claimed,err) }
	if first.OwnerToken==second.OwnerToken { t.Fatal("reservation owner token was not replaced") }
	if err:=store.MarkSubmitting(context.Background(),"key",first.OwnerToken); !errors.Is(err,ErrPurchaseInProgress) { t.Fatalf("stale owner should not submit: %v",err) }
	if err:=store.MarkSubmitting(context.Background(),"key",second.OwnerToken); err!=nil { t.Fatal(err) }
}
