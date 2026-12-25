package embed

import (
	"context"
	_ "embed"
	"encoding/binary"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mihb123/kyuc/internal/fetch"
	"github.com/mihb123/kyuc/internal/i18n"
)

const (
	FineModel = "nemotron-3.5-embed-8b-q8-1024"
	FineDim   = 1024
	FineBatch = 32
	maxQuery  = 1000
	slots     = 8
)

type file struct{ name, url, sum, size string }

var (
	fineFile = file{"Nemotron-3.5-Embed-8B-Q8_0.gguf", "https://huggingface.co/W4D/Nemotron-3.5-Embed-8B-GGUF/resolve/08d9bfb2e938fa0eb1e5d71edca79e52ab64be50/", "dca5d7d993a50b954768cbc2052aa7a2e3a1632d0cff2e35055be5d8bd445c2b", "8.5 GB"}
	rankFile = file{"Nemotron-3.5-Rerank-1B-f16.gguf", "https://huggingface.co/vitalyff/Nemotron-3.5-Rerank-1B-GGUF/resolve/dac210feab2516e1270a94ad8950d8665a93d868/", "7cdbb108ceca09d794066ae40970b95020e68a42bbe1836b264298ea42df5df9", "2.3 GB"}
	cudaTars = []file{
		{"cudart-llama-" + llamaTag + "-bin-ubuntu-cuda-12.8-x64.tar.gz", "https://github.com/ggml-org/llama.cpp/releases/download/" + llamaTag + "/", "eec46738e48741290f6afb957963e81de49723f95a85234f4677afd1f7ac558c", "594 MB"},
		{"llama-" + llamaTag + "-bin-ubuntu-cuda-12.8-x64.tar.gz", "https://github.com/ggml-org/llama.cpp/releases/download/" + llamaTag + "/", "a385f93ac52391c86dd34396bf67179d998f2a31e3feb5ec580cf72e450a1be1", "253 MB"},
	}
)

//go:embed rerank_head.bin
var headBytes []byte

var ErrNoGPU = i18n.Errorf("chưa cài model GPU, chạy: kyuc model gpu on", "the GPU models are not installed, run: kyuc model gpu on")

type GPU struct {
	fine, rank *Engine
	head       []float32
	warming    sync.WaitGroup
}

func gpuDir(dir string) string { return filepath.Join(dir, "gpu") }

func (f file) path(dir string) string { return filepath.Join(gpuDir(dir), "models", f.name) }

func GPUInstalled(dir string) bool {
	return exist(fineFile.path(dir), rankFile.path(dir), serverPath(gpuDir(dir)))
}

func NewGPU(dir string) *GPU {
	args := []string{"--pooling", "mean", "-ngl", "999", "-fa", "on", "-c", "16384", "-np", strconv.Itoa(slots), "-b", "4096", "-ub", "4096"}
	g := &GPU{head: make([]float32, len(headBytes)/4)}
	for i := range g.head {
		g.head[i] = math.Float32frombits(binary.LittleEndian.Uint32(headBytes[4*i:]))
	}
	device := func(ctx context.Context) ([]string, error) {
		env, err := device(ctx)
		return append(env, "CUDA_CACHE_PATH="+filepath.Join(gpuDir(dir), "cache"), "CUDA_CACHE_MAXSIZE=4294967296"), err
	}
	g.fine = engine(gpuDir(dir), spec{name: "fine", model: fineFile.path(dir), server: serverPath(gpuDir(dir)), dim: FineDim, args: args, env: device, missing: ErrNoGPU, wait: 3 * time.Minute})
	g.rank = engine(gpuDir(dir), spec{name: "rank", model: rankFile.path(dir), server: serverPath(gpuDir(dir)), args: args, env: device, missing: ErrNoGPU, wait: 3 * time.Minute})
	return g
}

func (g *GPU) Close() { g.warming.Wait(); g.fine.Close(); g.rank.Close() }

func (g *GPU) Query(ctx context.Context, q string) ([][]byte, error) {
	g.fine.asking.Add(1)
	defer g.fine.asking.Add(-1)
	g.warming.Go(func() { g.rank.warm(ctx) })
	return g.fine.embed(ctx, []string{"query: " + cutRunes(q, maxQuery)})
}

func (g *GPU) Documents(ctx context.Context, docs []string) ([][]byte, error) {
	in := make([]string, len(docs))
	for i, d := range docs {
		in[i] = "passage: " + d
	}
	var out [][]byte
	for part := range slices.Chunk(in, slots) {
		if err := g.fine.giveWay(ctx); err != nil {
			return nil, err
		}
		v, err := g.fine.embed(ctx, part)
		if err != nil {
			return nil, err
		}
		out = append(out, v...)
	}
	return out, nil
}

func (g *GPU) Rank(ctx context.Context, q string, docs []string) ([]float64, error) {
	mark := strings.NewReplacer("[", "[\u200c", "<", "<\u200c")
	in := make([]string, len(docs))
	for i, d := range docs {
		in[i] = "query: " + mark.Replace(cutRunes(q, maxQuery)) + "\n\npassage: " + mark.Replace(d)
	}
	vecs, err := g.rank.vectors(ctx, map[string]any{"input": in, "add_special": false, "embd_normalize": -1}, len(in))
	if err != nil {
		return nil, err
	}
	out := make([]float64, len(vecs))
	for i, v := range vecs {
		if len(v) != len(g.head) {
			return nil, i18n.Errorf("model xếp hạng trả vector %d chiều", "the ranking model returned a vector with %d dimensions", len(v))
		}
		for j, x := range v {
			out[i] += float64(x) * float64(g.head[j])
		}
	}
	return out, nil
}

func cutRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func device(ctx context.Context) ([]string, error) {
	out, err := exec.CommandContext(ctx, "nvidia-smi", "--query-gpu=index,memory.free", "--format=csv,noheader,nounits").Output()
	if err != nil {
		return nil, i18n.Errorf("không đọc được GPU NVIDIA bằng nvidia-smi: %w", "cannot read the NVIDIA GPU with nvidia-smi: %w", err)
	}
	best, free := "", 0
	for line := range strings.Lines(string(out)) {
		id, mem, _ := strings.Cut(strings.TrimSpace(line), ", ")
		if n, err := strconv.Atoi(mem); err == nil && n > free {
			best, free = id, n
		}
	}
	if best == "" {
		return nil, i18n.Errorf("máy này không có GPU NVIDIA", "this machine has no NVIDIA GPU")
	}
	return []string{"CUDA_DEVICE_ORDER=PCI_BUS_ID", "CUDA_VISIBLE_DEVICES=" + best}, nil
}

func TryGPU(ctx context.Context, dir string) error {
	g := NewGPU(dir)
	defer g.Close()
	if _, err := g.Query(ctx, "kyuc"); err != nil {
		return err
	}
	_, err := g.Rank(ctx, "kyuc", []string{"kyuc"})
	return err
}

func InstallGPU(ctx context.Context, dir string, progress func(string)) error {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return i18n.Errorf("model GPU chỉ chạy trên Linux amd64 có GPU NVIDIA", "the GPU models only run on Linux amd64 with an NVIDIA GPU")
	}
	if _, err := device(ctx); err != nil {
		return err
	}
	root := gpuDir(dir)
	for _, d := range []string{"models", "log", "run"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o700); err != nil {
			return err
		}
	}
	if !exist(serverPath(root)) {
		for _, f := range cudaTars {
			progress(i18n.T("tải ", "downloading ") + f.name + " (" + f.size + ")")
			tgz := filepath.Join(root, f.name)
			if err := fetch.File(ctx, f.url+f.name, f.sum, tgz); err != nil {
				return err
			}
			if err := errors.Join(unpack(tgz, root), os.Remove(tgz)); err != nil {
				return err
			}
		}
	}
	for _, f := range []file{fineFile, rankFile} {
		if exist(f.path(dir)) {
			continue
		}
		progress(i18n.T("tải ", "downloading ") + f.name + " (" + f.size + ")")
		if err := fetch.File(ctx, f.url+f.name, f.sum, f.path(dir)); err != nil {
			return err
		}
	}
	return nil
}
