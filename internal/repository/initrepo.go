package repository

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/huiweihuang/go-scaffold-hw/runtime"
	"github.com/huiweihuang/go-scaffold-hw/storage/rdb"
	"github.com/huiweihuang/go-scaffold-hw/storage/redis"
	"github.com/huiweihuang/go-scaffold-hw/storage/storagemanager"
	"github.com/huiweihuang/ai_demo/config"
	"github.com/huiweihuang/ai_demo/internal/knowledge"
	"github.com/huiweihuang/ai_demo/internal/memory"
)

var initOnce sync.Once

func InitRepo(ctx context.Context) (err error) {
	logger := log.WithContext(ctx)
	tokenizer := knowledge.DefaultTokenizer()
	if strings.EqualFold(config.Conf.Search.Tokenizer, "simple") {
		tokenizer = knowledge.NewSimpleTokenizer()
	}
	knowledge.ConfigureSearch(tokenizer, config.Conf.Search.BM25K1, config.Conf.Search.BM25B)
	repos := &Repositories{
		Knowledge: NewInMemoryKnowledgeRepository(),
		Jobs:      NewInMemoryJobRepository(),
		Traces:    NewInMemoryTraceRepository(),
		Memory:    memory.NewInMemoryStore(),
		Vectors:   knowledge.NewInMemoryVectorStore(),
	}

	if config.Conf.Postgres.Enabled() {
		if makeErr := storagemanager.Make(&rdb.Manager{}, "postgres", config.Conf.Postgres.Connector()); makeErr != nil {
			logger.Errorf("initialize postgres failed, fallback to in-memory: %v", makeErr)
		} else {
			db := runtime.GetRDB(ctx, "postgres", logger)
			if repo, repoErr := newPostgresKnowledgeRepository(ctx, db); repoErr == nil {
				repos.Knowledge = repo
			} else {
				logger.Errorf("initialize postgres knowledge repository failed: %v", repoErr)
			}
			if repo, repoErr := newPostgresJobRepository(ctx, db); repoErr == nil {
				repos.Jobs = repo
			} else {
				logger.Errorf("initialize postgres job repository failed: %v", repoErr)
			}
			if repo, repoErr := newPostgresTraceRepository(ctx, db); repoErr == nil {
				repos.Traces = repo
			} else {
				logger.Errorf("initialize postgres trace repository failed: %v", repoErr)
			}
			if strings.EqualFold(config.Conf.Search.VectorStore, "postgres") {
				if vectorStore, vectorErr := newPostgresVectorStore(ctx, db, config.Conf.Search.EmbeddingDimensions); vectorErr == nil {
					repos.Vectors = vectorStore
				} else {
					logger.Errorf("initialize pgvector store failed, fallback to in-memory: %v", vectorErr)
				}
			}
		}
	}

	if config.Conf.Redis.Enabled() {
		redisCfg := redis.Config{Host: config.Conf.Redis.Host, Port: config.Conf.Redis.Port, User: config.Conf.Redis.User, Password: config.Conf.Redis.Password, Database: config.Conf.Redis.Database}
		if makeErr := storagemanager.Make(&redis.Manager{}, "redis", redisCfg); makeErr != nil {
			logger.Errorf("initialize redis failed, fallback to in-memory: %v", makeErr)
		} else if store, storeErr := memory.NewRedisStoreFromClient(runtime.GetRedis(ctx, "redis"), config.Conf.AI.SessionTTL); storeErr == nil {
			repos.Memory = store
		} else {
			logger.Errorf("initialize redis session store failed: %v", storeErr)
		}
	}

	Default = repos
	initOnce.Do(func() { logger.Infof("repository initialized: %s", implementations(repos)) })
	return nil
}

func implementations(r *Repositories) string {
	return fmt.Sprintf("knowledge=%T jobs=%T traces=%T memory=%T", r.Knowledge, r.Jobs, r.Traces, r.Memory)
}

func Close() {
	initOnce = sync.Once{}
	Default = nil
}
