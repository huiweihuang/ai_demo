package repository

import (
	"context"
	"testing"

	scaffoldlog "github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/huiweihuang/ai_demo/config"
)

func TestInitRepoFallsBackToInMemory(t *testing.T) {
	previous := config.Conf
	config.Conf = &config.Config{}
	scaffoldlog.Init(scaffoldlog.Config{Output: "stdout", Level: "error", Formatter: "text"})
	t.Cleanup(func() { config.Conf = previous; Close() })

	if err := InitRepo(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, ok := Default.Knowledge.(*inMemoryKnowledgeRepository); !ok {
		t.Fatalf("unexpected knowledge repository: %T", Default.Knowledge)
	}
	if _, ok := Default.Jobs.(*inMemoryJobRepository); !ok {
		t.Fatalf("unexpected job repository: %T", Default.Jobs)
	}
	if _, ok := Default.Traces.(*inMemoryTraceRepository); !ok {
		t.Fatalf("unexpected trace repository: %T", Default.Traces)
	}
}
