package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/mihb123/kyuc/internal/config"
	"github.com/mihb123/kyuc/internal/i18n"
	"github.com/mihb123/kyuc/internal/meili"
)

const findBatch = 5000

func (s *server) findLoop(ctx context.Context) {
	retry := time.NewTicker(time.Minute)
	defer retry.Stop()
	for {
		if err := s.index(ctx); err != nil && ctx.Err() == nil {
			slog.Warn(i18n.T("cập nhật Meilisearch", "updating Meilisearch failed"), "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-s.wakeFind:
		case <-retry.C:
		}
	}
}

func (s *server) index(ctx context.Context) error {
	if !s.cfg.FindOn() || !meili.Installed(config.DataDir()) {
		return s.st.DropFind(ctx)
	}
	old, err := s.st.FindStamp(ctx)
	if err != nil {
		return err
	}
	stamp, err := s.find.Open(ctx, old)
	if err != nil {
		return err
	}
	if stamp != old {
		if err := s.st.RebuildFind(ctx, stamp); err != nil {
			return err
		}
	}
	for ctx.Err() == nil {
		todo, last, err := s.st.FindTodo(ctx, findBatch)
		if err != nil || len(todo) == 0 {
			return err
		}
		var put []meili.Doc
		var gone []int64
		for _, d := range todo {
			if !d.Exists {
				gone = append(gone, d.ID)
				continue
			}
			put = append(put, meili.Doc{ID: d.ID, Text: d.Text, Place: d.Place, Role: d.Role, Agent: d.Agent, Session: d.Session, TS: d.TS})
		}
		if err := s.find.Update(ctx, put, gone); err != nil {
			return err
		}
		if err := s.st.FindDone(ctx, last); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (s *server) handleFind(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.FindOn() {
		http.Error(w, i18n.T("Meilisearch đang tắt trong config", "Meilisearch is off in the config"), http.StatusServiceUnavailable)
		return
	}
	var q meili.Query
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&q); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	stamp, err := s.st.FindStamp(r.Context())
	if err == nil && !meili.Installed(config.DataDir()) {
		err = meili.ErrNotInstalled
	} else if err == nil && stamp == "" {
		err = errors.New(i18n.T("Meilisearch đang tạo chỉ mục lần đầu", "Meilisearch is building its first index"))
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	ids, err := s.find.Search(r.Context(), q)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	_ = json.NewEncoder(w).Encode(ids)
}

func (c *Client) Find(ctx context.Context, q meili.Query) ([]int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	body, err := json.Marshal(q)
	if err != nil {
		return nil, err
	}
	raw, err := c.post(ctx, "/find", body)
	if err != nil {
		return nil, err
	}
	var ids []int64
	return ids, json.Unmarshal(raw, &ids)
}
