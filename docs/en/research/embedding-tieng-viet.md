# Choosing an embedding model for Vietnamese (2026-12-23)

Measured on real chat history, on an i5-9500T using only the CPU. Each question is worded differently from the original text and has one target chunk. The sample is small: one question is worth about 0.03 within each group. Higher MRR is better, 1 means always first.

## Round 4: GPU models and English queries (2026-12-25)

2,043 sessions, 32,218 chunks with vectors. 70 target chunks, each asked in 3 ways: Vietnamese with diacritics, without, and English. A model running locally wrote the questions; they were searched across all projects with the real `kyuc search` command.

| MRR (R@1 / R@5) | With diacritics | Without | English |
|---|---|---|---|
| Before (v0.15.0) | 0.631 (0.51 / 0.79) | 0.648 (0.56 / 0.77) | 0.429 (0.33 / 0.59) |
| Light model, English ranking fixed | 0.631 (0.51 / 0.79) | 0.648 (0.56 / 0.77) | 0.496 (0.39 / 0.70) |
| **With a GPU machine** | **0.775 (0.70 / 0.89)** | **0.735 (0.64 / 0.87)** | **0.757 (0.66 / 0.87)** |

- **Speaker priority:** a weight of 3 keeps agent messages at 52% of the top 5 on 46 queries agents really ran (before: 58%). A weight of 1.2 gives 70%, with an MRR of 0.790 without diacritics. This weight was chosen on the same 70 targets; the other factors were tuned on a separate set.
- **Time:** 1.2–1.3 seconds per query on a Quadro RTX 8000 while the GPU was also running another model; the light model takes 0.6 seconds.
- **Models compared** on 8,146 chunks, vectors only, MRR with diacritics / English: Nemotron-3.5-Embed-8B 0.812 / 0.822; the 1B version 0.741 / 0.733. Cutting 8B to 1024 int8 dimensions: 0.795 / 0.799; 512 dimensions is clearly worse (0.749 with diacritics).
- **Reranking**, 60 questions of each kind, MRR with diacritics / English: the 1B version 0.843 / 0.826; the 8B version 0.850 / 0.848 but about 3 seconds per query, so it was rejected.
- **Rejected:** adding the session title and the previous request to the chunk when reranking: MRR with diacritics fell from 0.839 to 0.778.

## Round 3: the user's words first, commits added (2026-12-25)

68 questions written before looking at any result, searched inside each project, over about 23,000 chunks with vectors including 11,000 commits. Targets: 26 user messages, 14 agent messages, 8 decisions, 20 commits.

| MRR (R@5) | User's words | Decisions | Commits | Agent's words | All |
|---|---|---|---|---|---|
| Before | 0.614 (0.85) | 0.893 (0.88) | 0 (0) | 0.712 (0.71) | 0.486 (0.57) |
| **`kyuc search`** | **0.781 (0.88)** | 0.875 (1.00) | **0.817 (0.95)** | 0.350 (0.64) | **0.714 (0.87)** |
| `kyuc find` | 0.445 (0.50) | 0.656 (0.75) | 0.654 (0.85) | 0.330 (0.57) | 0.508 (0.65) |

On 81 queries agents really ran, the share of agent messages in the top 5 fell from 74% to 32% (`find`: 53%).

- **Trade-off:** when the answer is in an agent message, it drops from first to about third, still usually in the top 5. To get exactly those, filter with `role:assistant`.
- Both halves of the question set show the same trend. The decision group has only 8 questions, so a 0.02 difference is noise.
- **Rejected:** ranking each group separately and then mixing: agent messages fall much further (MRR 0.16–0.33) with no gain for the user's words. A commit weight of 1.6: pushes down even decisions (0.677).
- `kyuc find` doing worse on reworded questions is by design: it only matches words. In exchange its median is 22–29 ms, p95 45–56 ms, against about 200 ms for `search` before this change.

## Round 2: lighter, faster, understands queries without diacritics

62 questions (30 with diacritics, 32 without), 1,263 chunks, mixed with keywords:

| | MRR | R@1 | R@5 | MRR with diacritics | MRR without |
|---|---|---|---|---|---|
| Keywords only | 0.498 | 0.37 | 0.61 | 0.466 | 0.527 |
| Before: EmbeddingGemma 2, skipping queries without diacritics | 0.561 | 0.42 | 0.71 | 0.598 | 0.527 |
| Bekko a8m + restored diacritics | 0.572 | 0.50 | 0.68 | 0.528 | 0.612 |
| **Bekko a25m + restored diacritics** | **0.604** | **0.50** | **0.74** | **0.575** | **0.631** |
| EmbeddingGemma 2 + restored diacritics | 0.640 | 0.53 | 0.77 | 0.598 | 0.679 |

| Model (Q8, llama.cpp b13630) | File | Private RAM | RAM with mapped file | Creating vectors, 3 threads | Query | Start |
|---|---|---|---|---|---|---|
| EmbeddingGemma 2 | 310 MB | 147–260 MB | 446–560 MB | ~1,500 characters/s | 58–62 ms | 1.3–1.7 s |
| **Bekko a25m** | 137 MB | 52–101 MB | 196–245 MB | ~5,000 characters/s | 11 ms | 0.8 s |
| Bekko a8m | 119 MB | 51–109 MB | 178–236 MB | ~16,000 characters/s | 4–5 ms | 0.8 s |

**On the whole history** (15,800 chunks, running the real `kyuc search --all`; harder because many chunks are nearly the same):

| | MRR | R@1 | R@5 | R@10 | Median time | p95 |
|---|---|---|---|---|---|---|
| Keywords only | 0.271 | 0.19 | 0.35 | 0.42 | 150 ms | 190 ms |
| **Current version** | **0.346** | **0.26** | **0.42** | **0.56** | 222 ms | 262 ms |

When the model is not running, the first search takes 0.85–0.87 seconds. While vectors are being created in the background: median 211 ms, slowest 0.96 seconds.

- **Chose a25m:** a higher overall score than the old version at about a third of the cost. Queries with diacritics score slightly lower (0.575 against 0.598), queries without them much higher. EmbeddingGemma + restored diacritics is the most accurate, but creates vectors 3 times slower and uses 2–3 times the private RAM.
- **Restoring diacritics** gets 336 of 357 syllables right and adds the most to the score. Without it, every model is close to 0 on queries without diacritics.
- **Rejected:** Bekko static (a plain lookup table, very light, but it drops diacritics and loses even to keywords); Granite 97M (worse than a8m, 3 times slower); EmbeddingGemma Q4 (no gain in RAM or speed); the PhoBERT models (need word segmentation first, heavy at ~540 MB).
- Changing the RRF k (5–40) or the vector weight (0.7–2) on the whole history stays within noise, so k = 20 and weight 1 were kept.
- Similarity floor: 0.30 does not change the score, from 0.35 it starts to drop.

## Round 1

40 questions, 1,540 chunks, EmbeddingGemma 2:

| | R@1 | R@5 | MRR |
|---|---|---|---|
| Keywords only | 0.30 | 0.68 | 0.466 |
| Vectors only | 0.17 | 0.33 | 0.245 |
| RRF mix, k = 20 | 0.42 | 0.72 | 0.561 |
| RRF mix, k = 60 | 0.28 | 0.50 | 0.407 |

No improvement: two-syllable phrases, dropping filler words, a separate search for rare words. Qwen3-Embedding 0.6B is on par with EmbeddingGemma 2 but uses twice the RAM.
