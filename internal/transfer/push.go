package transfer

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/mihb123/kyuc/internal/remote"
	"github.com/mihb123/kyuc/internal/store"
)

const (
	batchBytes = 4 << 20
	recheck    = time.Hour
)

type Receipt struct {
	Counts store.Manifest   `json:"counts"`
	Merged []store.SameName `json:"merged"`
	Rules  []store.Rule     `json:"rules"`
}

func Receive(ctx context.Context, st *store.Store, r io.Reader) (Receipt, error) {
	var out Receipt
	before, err := st.ProjectUIDs(ctx)
	if err != nil {
		return out, err
	}
	uids, err := Read(ctx, st, r)
	if err != nil {
		return out, err
	}
	fresh, err := st.ProjectUIDs(ctx)
	if err != nil {
		return out, err
	}
	for uid := range before {
		delete(fresh, uid)
	}
	if len(fresh) > 0 {
		if out.Merged, err = st.MergeSameName(ctx, fresh); err != nil {
			return out, err
		}
	}
	if out.Rules, err = st.Rules(ctx); err != nil {
		return out, err
	}
	out.Counts, err = st.Counted(ctx, uids)
	return out, err
}

type sent struct {
	head store.Head
	open []int64
}

type Pusher struct {
	theirs  store.Manifest
	checked time.Time
	meta    [32]byte
	sent    map[string]sent
	stuck   map[string]int
}

func NewPusher() *Pusher { return &Pusher{sent: map[string]sent{}, stuck: map[string]int{}} }

type Progress func(done, total int)

func (p *Pusher) Push(ctx context.Context, st *store.Store, c *remote.Client, progress Progress) (Report, error) {
	var rep Report
	if p.theirs == nil || time.Since(p.checked) > recheck {
		var theirs store.Manifest
		if err := c.Do(ctx, http.MethodGet, "/rpc/manifest", nil, &theirs); err != nil {
			return rep, err
		}
		p.theirs, p.checked = theirs, time.Now()
	}
	ours, err := st.Manifest(ctx)
	if err != nil {
		return rep, err
	}
	heads, err := st.Heads(ctx)
	if err != nil {
		return rep, err
	}
	var todo []string
	for _, uid := range p.theirs.Missing(ours) {
		if n, ok := p.stuck[uid]; !ok || n != ours[uid] {
			todo = append(todo, uid)
		}
	}
	for uid, s := range p.sent {
		if h, ok := heads[uid]; ok && h.Meta != s.head.Meta && p.theirs[uid] >= 0 && !slices.Contains(todo, uid) {
			todo = append(todo, uid)
		}
	}
	slices.Sort(todo)
	b := &batch{}
	if err := p.addMeta(ctx, st, b); err != nil {
		return rep, err
	}
	for i := 0; i < len(todo) || b.gz != nil; {
		for ; i < len(todo) && b.size < batchBytes; i++ {
			if err := p.add(ctx, st, b, todo[i], heads[todo[i]]); err != nil {
				return rep, err
			}
		}
		again, err := p.flush(ctx, st, c, b, ours, &rep)
		if err != nil {
			return rep, err
		}
		if progress != nil && len(todo) > 0 {
			progress(i, len(todo))
		}
		todo = append(todo, again...)
		b = &batch{}
	}
	return rep, nil
}

type batch struct {
	buf   bytes.Buffer
	gz    *gzip.Writer
	size  int
	meta  [32]byte
	items []item
}

type item struct {
	uid   string
	whole bool
	sent  sent
}

func (b *batch) Write(p []byte) (int, error) {
	if b.gz == nil {
		b.gz = gzip.NewWriter(&b.buf)
	}
	b.size += len(p)
	return b.gz.Write(p)
}

func (p *Pusher) addMeta(ctx context.Context, st *store.Store, b *batch) error {
	var raw bytes.Buffer
	if err := st.ExportMeta(ctx, &raw); err != nil {
		return err
	}
	if b.meta = sha256.Sum256(raw.Bytes()); b.meta == p.meta {
		return nil
	}
	_, err := b.Write(raw.Bytes())
	return err
}

func (p *Pusher) add(ctx context.Context, st *store.Store, b *batch, uid string, head store.Head) error {
	old, delta := p.sent[uid]
	var keep func(store.Message) bool
	if delta {
		keep = func(m store.Message) bool { return m.ID > old.head.Last || slices.Contains(old.open, m.ID) }
	}
	open, err := st.ExportSession(ctx, b, uid, keep)
	b.items = append(b.items, item{uid, !delta, sent{head, open}})
	return err
}

func (p *Pusher) flush(ctx context.Context, st *store.Store, c *remote.Client, b *batch, ours store.Manifest, rep *Report) ([]string, error) {
	if b.gz == nil {
		return nil, nil
	}
	if err := b.gz.Close(); err != nil {
		return nil, err
	}
	var got Receipt
	if err := c.Do(ctx, http.MethodPost, "/rpc/push", &b.buf, &got); err != nil {
		return nil, err
	}
	if err := st.PutRules(ctx, got.Rules); err != nil {
		return nil, err
	}
	if b.meta != [32]byte{} {
		p.meta = b.meta
	}
	rep.Merges = append(rep.Merges, got.Merged...)
	var again []string
	for _, it := range b.items {
		p.theirs[it.uid] = got.Counts[it.uid]
		if p.theirs[it.uid] >= ours[it.uid] {
			rep.Pushed++
			p.sent[it.uid] = it.sent
			delete(p.stuck, it.uid)
			continue
		}
		delete(p.sent, it.uid)
		if it.whole {
			p.stuck[it.uid] = ours[it.uid]
		} else {
			again = append(again, it.uid)
		}
	}
	return again, nil
}
