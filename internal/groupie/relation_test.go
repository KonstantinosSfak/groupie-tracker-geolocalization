package groupie

import (
	"encoding/json"
	"os"
	"testing"
)

func TestDecodeRelationFixture(t *testing.T) {
	var collection relationCollectionJSON
	data, err := os.ReadFile("../../testdata/relation.json")
	if err != nil {
		t.Fatalf("read relation fixture: %v", err)
	}

	err = json.Unmarshal(data, &collection)

	if err != nil {
		t.Fatalf("unsucceded decoding")
	}
}
