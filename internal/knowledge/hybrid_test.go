package knowledge

import (
	"testing"

	"github.com/huiweihuang/ai_demo/internal/domain"
)

func TestFuseHitsCombinesBM25AndVectorRanks(t *testing.T) {
	bm25 := []domain.RetrievalHit{{Document: domain.Document{ID: "a"}, Score: 2}, {Document: domain.Document{ID: "b"}, Score: 1}}
	vector := []domain.RetrievalHit{{Document: domain.Document{ID: "b"}, VectorScore: 0.9}, {Document: domain.Document{ID: "c"}, VectorScore: 0.8}}
	hits := fuseHits(bm25, vector, 3, HybridOptions{FusionTopK: 3, RRFK: 60, Alpha: 0.5})
	if len(hits) != 3 || hits[0].Document.ID != "b" {
		t.Fatalf("unexpected fusion result: %+v", hits)
	}
	if hits[0].BM25Score == 0 || hits[0].VectorScore == 0 {
		t.Fatalf("expected both component scores: %+v", hits[0])
	}
}
