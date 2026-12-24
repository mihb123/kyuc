# Search

## Goal

Ask in plain Vietnamese or English and get the right chat or decision, even with different words than the chat used.

## What it does today

- Keywords and meaning, for queries with or without Vietnamese diacritics.
- Filters inside the query (`agent:`, `title:`, `wrote:`…): see [cli.md](../cli.md#kyuc-search).
- `kyuc ask`: sends the passages found to `ask_command` and answers with refs.

## Code map

- `internal/search/query.go` — `Parse`: extracts filters and excluded phrases
- `internal/app/scope.go`, `period.go` — turn filters and times into a `store.Filter`
- `internal/store/search.go` — `Filter`, `MatchText`, `EachVector`, `Latest`
- `internal/search/search.go` — `Run`: mixes both searches, drops duplicates
- `internal/embed/` — runs the model, creates vectors
- `internal/accent/`, `internal/store/accent.go` — restore diacritics
- `internal/app/ask.go` — `Ask`

## How it works

1. Extract the filters; with no words left, return the newest messages that match them.
2. Keywords: take 200 chunks by BM25 over two columns, `raw` (with diacritics) and `folded` (without).
3. In parallel, unless there is a `"phrase"`: restore diacritics in a query that has none, then take the 200 chunks closest in meaning, with a similarity of at least 0.30.
4. Mix by rank (RRF, k = 20); decisions still in effect are multiplied by 1.3.
5. Drop duplicates, cut excerpts to 320 characters.

A query that still has no Vietnamese diacritics after step 3, such as an English one, ranks by keyword; chunks that are only close in meaning come after.

## Meaning

The model is [Bekko a25m](https://huggingface.co/hotchpotch/bekko-embedding-v1-a25m-GGUF) (MIT license, Q8, 137 MB) run by `llama-server`, a child process of `kyuc serve` that stops after 30 idle minutes. It runs on Linux amd64 and arm64, and both give matching vectors (cosine 0.9999). Both downloads are pinned by version and sha256; the model is data only, with no code. Every chunk of 40 characters or more has one 384-dimension int8 vector.

- Vectors are created in the background with 2 CPU threads (`threads`), giving way to queries.
- While fewer than 80% of the chunks have vectors, results rank by keyword and chunks close in meaning are only appended.
- Changing the model in code (`embed.Model`) recreates every vector.
- Turn it off with `"embedding": false`.

**Restoring diacritics:** the model barely understands Vietnamese without diacritics. `kyuc` counts words and word pairs in your own chat history, then picks the most likely accented form of the query. That form is used only for the search by meaning; keywords still use the original query.

## Rules and notes

- Before changing the ranking or the model, measure before and after and record it in [research](../research/embedding-tieng-viet.md).
- Archived sessions are hidden unless the query has `is:archived`.
